package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"

	domain_errors "github.com/HabibElias/attendergolang/internal/domain/errors"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"gorm.io/gorm"
)

var backupNamePattern = regexp.MustCompile(`^attender-\d{8}-\d{6}\.db\.enc$`)

// BackupInfo describes one encrypted backup file.
type BackupInfo struct {
	Name      string    `json:"name"`
	SizeBytes int64     `json:"sizeBytes"`
	CreatedAt time.Time `json:"createdAt"`
	SHA256    string    `json:"sha256"`
	Offsite   bool      `json:"offsite"`
}

// RestoreReport is the result of a restoration test.
type RestoreReport struct {
	Name      string    `json:"name"`
	OK        bool      `json:"ok"`
	Integrity string    `json:"integrity"`
	Users     int64     `json:"users"`
	TestedAt  time.Time `json:"testedAt"`
}

// BackupConfig locates backup storage.
type BackupConfig struct {
	PrimaryDir, OffsiteDir string
	Keep                   int
}

// BackupService creates AES-256-GCM encrypted SQLite snapshots (3-2-1 copies).
type BackupService struct {
	db     *gorm.DB
	cipher *security.Cipher
	cfg    BackupConfig
	audit  *AuditService
}

func NewBackupService(db *gorm.DB, cipher *security.Cipher, cfg BackupConfig, audit *AuditService) *BackupService {
	if cfg.Keep <= 0 {
		cfg.Keep = 14
	}
	return &BackupService{db: db, cipher: cipher, cfg: cfg, audit: audit}
}

// Create snapshots the live database, encrypts it, and writes primary + offsite copies.
func (s *BackupService) Create(ctx context.Context, trigger string) (*BackupInfo, error) {
	info, err := s.create(ctx)
	ev := AuditEvent{Category: CatSystem, Action: "backup.created", Outcome: OutcomeOK, Details: map[string]interface{}{"trigger": trigger}}
	if err != nil {
		ev.Action, ev.Outcome, ev.Details["error"] = "backup.failed", OutcomeNo, err.Error()
	} else {
		ev.Resource = "backup:" + info.Name
	}
	s.audit.Record(ctx, ev)
	return info, err
}

func (s *BackupService) create(ctx context.Context) (*BackupInfo, error) {
	for _, dir := range []string{s.cfg.PrimaryDir, s.cfg.OffsiteDir} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, err
		}
	}
	name := "attender-" + time.Now().UTC().Format("20060102-150405") + ".db.enc"
	tmp := filepath.Join(s.cfg.PrimaryDir, ".snapshot-"+name+".tmp")
	defer secureDelete(tmp)
	if err := s.db.WithContext(ctx).Exec("VACUUM INTO ?", tmp).Error; err != nil {
		return nil, fmt.Errorf("snapshot: %w", err)
	}
	plain, err := os.ReadFile(tmp)
	if err != nil {
		return nil, err
	}
	sealed, err := s.cipher.Seal(plain)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(sealed)
	digest := hex.EncodeToString(sum[:])
	for _, dir := range []string{s.cfg.PrimaryDir, s.cfg.OffsiteDir} {
		if err := writeImmutable(filepath.Join(dir, name), sealed); err != nil {
			return nil, err
		}
		if err := writeImmutable(filepath.Join(dir, name+".sha256"), []byte(digest+"  "+name+"\n")); err != nil {
			return nil, err
		}
	}
	s.prune()
	return &BackupInfo{Name: name, SizeBytes: int64(len(sealed)), CreatedAt: time.Now().UTC(), SHA256: digest, Offsite: true}, nil
}

// writeImmutable writes a file read-only so it cannot be silently overwritten.
func writeImmutable(path string, data []byte) error {
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o400)
}

// secureDelete overwrites a file with random bytes before removing it.
func secureDelete(path string) {
	st, err := os.Stat(path)
	if err != nil {
		return
	}
	_ = os.Chmod(path, 0o600)
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil {
		buf := make([]byte, st.Size())
		_, _ = rand.Read(buf)
		_, _ = f.WriteAt(buf, 0)
		_ = f.Sync()
		_ = f.Close()
	}
	_ = os.Remove(path)
}

// prune keeps the newest Keep backups in each location and wipes the rest.
func (s *BackupService) prune() {
	for _, dir := range []string{s.cfg.PrimaryDir, s.cfg.OffsiteDir} {
		names := listBackupNames(dir)
		for i := 0; i < len(names)-s.cfg.Keep; i++ {
			secureDelete(filepath.Join(dir, names[i]))
			secureDelete(filepath.Join(dir, names[i]+".sha256"))
		}
	}
}

func listBackupNames(dir string) []string {
	entries, _ := os.ReadDir(dir)
	var names []string
	for _, e := range entries {
		if backupNamePattern.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

// List returns backups newest first.
func (s *BackupService) List() ([]BackupInfo, error) {
	names := listBackupNames(s.cfg.PrimaryDir)
	out := make([]BackupInfo, 0, len(names))
	for i := len(names) - 1; i >= 0; i-- {
		st, err := os.Stat(filepath.Join(s.cfg.PrimaryDir, names[i]))
		if err != nil {
			continue
		}
		digest, _ := os.ReadFile(filepath.Join(s.cfg.PrimaryDir, names[i]+".sha256"))
		_, offErr := os.Stat(filepath.Join(s.cfg.OffsiteDir, names[i]))
		sha := ""
		if len(digest) >= 64 {
			sha = string(digest[:64])
		}
		out = append(out, BackupInfo{Name: names[i], SizeBytes: st.Size(), CreatedAt: st.ModTime().UTC(), SHA256: sha, Offsite: offErr == nil})
	}
	return out, nil
}

// Decrypt validates the checksum and returns the plaintext SQLite bytes.
func (s *BackupService) Decrypt(name string) ([]byte, error) {
	if !backupNamePattern.MatchString(name) {
		return nil, domain_errors.ErrNotFound
	}
	sealed, err := os.ReadFile(filepath.Join(s.cfg.PrimaryDir, name))
	if errors.Is(err, os.ErrNotExist) {
		sealed, err = os.ReadFile(filepath.Join(s.cfg.OffsiteDir, name))
	}
	if err != nil {
		return nil, domain_errors.ErrNotFound
	}
	if digest, derr := os.ReadFile(filepath.Join(s.cfg.PrimaryDir, name+".sha256")); derr == nil && len(digest) >= 64 {
		sum := sha256.Sum256(sealed)
		if hex.EncodeToString(sum[:]) != string(digest[:64]) {
			return nil, errors.New("checksum mismatch")
		}
	}
	return s.cipher.Open(sealed)
}

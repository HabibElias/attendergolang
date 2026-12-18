// Command backup manages encrypted database backups outside the API process.
//
//	go run ./cmd/backup create             # encrypted snapshot (primary + offsite)
//	go run ./cmd/backup list
//	go run ./cmd/backup verify <name>      # restoration test into a temp DB
//	go run ./cmd/backup restore <name>     # replace DB_PATH (stop the API first)
//	go run ./cmd/backup anonymize <out.db> # pseudonymized copy for non-production
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/HabibElias/attendergolang/internal/application/services"
	"github.com/HabibElias/attendergolang/internal/config"
	"github.com/HabibElias/attendergolang/internal/database"
	gormRepo "github.com/HabibElias/attendergolang/internal/infrastructure/persistence/gorm"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: backup create|list|verify <name>|restore <name>|anonymize <out.db>")
	}
	config.InitConfig()
	database.Connect(config.CFG)
	database.Migrate()
	h := config.CFG.Hardening
	cipher, err := security.NewCipher(h.DataKey)
	if err != nil {
		log.Fatal(err)
	}
	audit := services.NewAuditService(gormRepo.NewAuditRepository(database.DB), cipher, h.AuditFile)
	svc := services.NewBackupService(database.DB, cipher, services.BackupConfig{PrimaryDir: h.BackupDir, OffsiteDir: h.BackupOffsiteDir, Keep: h.BackupKeep}, audit)
	if err := run(context.Background(), svc, os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, svc *services.BackupService, args []string) error {
	arg := func() string {
		if len(args) < 2 {
			log.Fatalf("%s needs an argument", args[0])
		}
		return args[1]
	}
	switch args[0] {
	case "create":
		info, err := svc.Create(ctx, "cli")
		if err == nil {
			fmt.Printf("created %s (%d bytes, sha256 %s)\n", info.Name, info.SizeBytes, info.SHA256)
		}
		return err
	case "list":
		items, err := svc.List()
		for _, b := range items {
			fmt.Printf("%s  %8d bytes  offsite=%v  %s\n", b.Name, b.SizeBytes, b.Offsite, b.CreatedAt.Format("2006-01-02 15:04"))
		}
		return err
	case "verify":
		rep, err := svc.TestRestore(ctx, arg())
		if err == nil {
			fmt.Printf("restore test ok=%v integrity=%s users=%d\n", rep.OK, rep.Integrity, rep.Users)
		}
		return err
	case "restore":
		return restore(svc, arg())
	case "anonymize":
		return anonymize(ctx, arg())
	}
	return fmt.Errorf("unknown command %q", args[0])
}

func restore(svc *services.BackupService, name string) error {
	plain, err := svc.Decrypt(name)
	if err != nil {
		return err
	}
	target := config.CFG.DB.Path
	if sqlDB, err := database.DB.DB(); err == nil {
		_ = sqlDB.Close()
	}
	if err := os.Rename(target, target+".pre-restore"); err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		_ = os.Remove(target + suffix)
	}
	if err := os.WriteFile(target, plain, 0o600); err != nil {
		return err
	}
	fmt.Printf("restored %s to %s (previous file kept as %s.pre-restore)\n", name, target, target)
	return nil
}

// anonymize writes a copy with personal data replaced by stable pseudonyms.
func anonymize(ctx context.Context, out string) error {
	if err := database.DB.WithContext(ctx).Exec("VACUUM INTO ?", out).Error; err != nil {
		return err
	}
	db, err := database.OpenSQLite(out)
	if err != nil {
		return err
	}
	statements := []string{
		`UPDATE users SET email = 'user' || rowid || '@example.test', full_name = 'User ' || rowid,
		 photo_url = '', last_login_ip = '', mfa_secret_enc = '', mfa_pending_secret_enc = '', mfa_enabled = 0`,
		`UPDATE sessions SET ip = '', user_agent = ''`,
		`DELETE FROM verification_tokens`,
		`DELETE FROM mfa_backup_codes`,
		`UPDATE excuse_requests SET reason = 'Redacted for non-production use'`,
	}
	for _, stmt := range statements {
		if err := db.Exec(stmt).Error; err != nil {
			return err
		}
	}
	fmt.Printf("pseudonymized copy written to %s (audit_logs kept encrypted)\n", out)
	return nil
}

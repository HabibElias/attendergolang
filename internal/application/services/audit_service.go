package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/HabibElias/attendergolang/internal/application/reqctx"
	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	"github.com/HabibElias/attendergolang/internal/infrastructure/security"
	"github.com/google/uuid"
)

// Audit categories and outcomes.
const (
	CatAuth   = "auth"
	CatAuthz  = "authz"
	CatData   = "data"
	CatAdmin  = "admin"
	CatSystem = "system"
	OutcomeOK = "success"
	OutcomeNo = "failure"
	OutcomeDn = "denied"
)

// AuditEvent is the input to AuditService.Record.
type AuditEvent struct {
	Category   string
	Action     string
	Outcome    string
	Resource   string
	ActorID    uuid.UUID
	ActorEmail string
	Details    map[string]interface{}
}

// AlertEvaluator inspects recorded events and raises alerts.
type AlertEvaluator interface {
	Evaluate(ctx context.Context, entry *entities.AuditLog)
}

// AuditService writes tamper-evident, encrypted audit entries.
type AuditService struct {
	repo   repositories.AuditRepository
	cipher *security.Cipher
	alerts AlertEvaluator
	file   string
	fileMu sync.Mutex
}

func NewAuditService(repo repositories.AuditRepository, cipher *security.Cipher, file string) *AuditService {
	return &AuditService{repo: repo, cipher: cipher, file: file}
}

// SetAlertEvaluator wires the alert engine after construction (breaks the cycle).
func (s *AuditService) SetAlertEvaluator(a AlertEvaluator) { s.alerts = a }

// Record never fails the caller: audit errors are logged loudly instead.
func (s *AuditService) Record(ctx context.Context, ev AuditEvent) {
	meta := reqctx.Resolve(ctx)
	if ev.ActorID == uuid.Nil {
		ev.ActorID = meta.UserID
	}
	if ev.ActorEmail == "" {
		ev.ActorEmail = meta.ActorEmail
	}
	entry, err := s.repo.Append(context.WithoutCancel(ctx), func(prev string) (*entities.AuditLog, error) {
		return s.build(ev, meta, prev)
	})
	if err != nil {
		log.Printf("AUDIT WRITE FAILED action=%s err=%v", ev.Action, err)
		return
	}
	s.ship(entry)
	if s.alerts != nil {
		s.alerts.Evaluate(context.WithoutCancel(ctx), entry)
	}
}

func (s *AuditService) build(ev AuditEvent, meta reqctx.Meta, prev string) (*entities.AuditLog, error) {
	details := ""
	if len(ev.Details) > 0 {
		raw, err := json.Marshal(ev.Details)
		if err != nil {
			return nil, err
		}
		if details, err = s.cipher.EncryptString(string(raw)); err != nil {
			return nil, err
		}
	}
	actorID := ""
	if ev.ActorID != uuid.Nil {
		actorID = ev.ActorID.String()
	}
	e := &entities.AuditLog{
		OccurredAt: time.Now().UTC().Truncate(time.Microsecond),
		ActorID:    actorID, ActorEmail: ev.ActorEmail,
		IP: meta.IP, UserAgent: truncate(meta.UserAgent, 200),
		Category: ev.Category, Action: ev.Action, Outcome: ev.Outcome,
		Resource: ev.Resource, DetailsEnc: details, PrevHash: prev,
	}
	e.Hash = s.hashEntry(e)
	return e, nil
}

func (s *AuditService) hashEntry(e *entities.AuditLog) string {
	canonical := fmt.Sprintf("%s|%d|%s|%s|%s|%s|%s|%s|%s|%s|%s",
		e.PrevHash, e.OccurredAt.UTC().UnixMicro(), e.ActorID, e.ActorEmail, e.IP, e.UserAgent,
		e.Category, e.Action, e.Outcome, e.Resource, e.DetailsEnc)
	return s.cipher.MAC([]byte(canonical))
}

// ship appends a SIEM-ready JSON line (details stay encrypted).
func (s *AuditService) ship(e *entities.AuditLog) {
	line, _ := json.Marshal(map[string]interface{}{
		"ts": e.OccurredAt, "id": e.ID, "category": e.Category, "action": e.Action,
		"outcome": e.Outcome, "actor": e.ActorEmail, "ip": e.IP, "resource": e.Resource, "hash": e.Hash,
	})
	log.Printf("audit %s", line)
	if s.file == "" {
		return
	}
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.file), 0o700); err != nil {
		return
	}
	f, err := os.OpenFile(s.file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(line, '\n'))
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

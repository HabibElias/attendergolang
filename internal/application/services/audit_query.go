package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/HabibElias/attendergolang/internal/domain/entities"
	"github.com/HabibElias/attendergolang/internal/domain/repositories"
	gormRepo "github.com/HabibElias/attendergolang/internal/infrastructure/persistence/gorm"
)

// AuditView is an audit entry with decrypted details for authorized viewers.
type AuditView struct {
	entities.AuditLog
	Details map[string]interface{} `json:"details,omitempty"`
}

// IntegrityReport summarizes a full hash-chain verification.
type IntegrityReport struct {
	Valid      bool      `json:"valid"`
	Entries    int       `json:"entries"`
	BrokenAtID uint      `json:"brokenAtId,omitempty"`
	Reason     string    `json:"reason,omitempty"`
	CheckedAt  time.Time `json:"checkedAt"`
}

// List returns entries newest-first with details decrypted.
func (s *AuditService) List(ctx context.Context, f repositories.AuditFilter) ([]AuditView, error) {
	rows, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, err
	}
	out := make([]AuditView, 0, len(rows))
	for _, r := range rows {
		v := AuditView{AuditLog: r}
		if plain, err := s.cipher.DecryptString(r.DetailsEnc); err == nil && plain != "" {
			_ = json.Unmarshal([]byte(plain), &v.Details)
		}
		out = append(out, v)
	}
	return out, nil
}

// VerifyChain recomputes every hash and checks the links between entries.
func (s *AuditService) VerifyChain(ctx context.Context) (IntegrityReport, error) {
	report := IntegrityReport{Valid: true, CheckedAt: time.Now().UTC()}
	prev := gormRepo.GenesisHash
	err := s.repo.Walk(ctx, func(e entities.AuditLog) error {
		report.Entries++
		if !report.Valid {
			return nil
		}
		switch {
		case e.PrevHash != prev:
			report.Valid, report.BrokenAtID, report.Reason = false, e.ID, "chain link mismatch (entry removed or reordered)"
		case s.hashEntry(&e) != e.Hash:
			report.Valid, report.BrokenAtID, report.Reason = false, e.ID, "content hash mismatch (entry modified)"
		}
		prev = e.Hash
		return nil
	})
	if err == nil && !report.Valid {
		s.Record(ctx, AuditEvent{Category: CatSystem, Action: "audit.integrity_failed", Outcome: OutcomeNo,
			Details: map[string]interface{}{"brokenAtId": report.BrokenAtID, "reason": report.Reason}})
	}
	return report, err
}

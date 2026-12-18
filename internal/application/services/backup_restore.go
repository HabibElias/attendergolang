package services

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/HabibElias/attendergolang/internal/database"
)

// TestRestore decrypts a backup into a temp database and checks its integrity.
func (s *BackupService) TestRestore(ctx context.Context, name string) (*RestoreReport, error) {
	report := &RestoreReport{Name: name, TestedAt: time.Now().UTC()}
	err := s.testRestore(name, report)
	outcome := OutcomeOK
	action := "backup.restore_tested"
	if err != nil || !report.OK {
		outcome, action = OutcomeNo, "backup.failed"
	}
	s.audit.Record(ctx, AuditEvent{Category: CatSystem, Action: action, Outcome: outcome, Resource: "backup:" + name,
		Details: map[string]interface{}{"integrity": report.Integrity, "users": report.Users}})
	return report, err
}

func (s *BackupService) testRestore(name string, report *RestoreReport) error {
	plain, err := s.Decrypt(name)
	if err != nil {
		report.Integrity = "decrypt failed"
		return err
	}
	tmp := filepath.Join(os.TempDir(), "attender-restore-test-"+time.Now().Format("150405.000")+".db")
	defer secureDelete(tmp)
	if err := os.WriteFile(tmp, plain, 0o600); err != nil {
		return err
	}
	db, err := database.OpenSQLite(tmp)
	if err != nil {
		return err
	}
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}
	if err := db.Raw("PRAGMA integrity_check").Scan(&report.Integrity).Error; err != nil {
		return err
	}
	if err := db.Table("users").Count(&report.Users).Error; err != nil {
		return err
	}
	report.OK = report.Integrity == "ok"
	return nil
}

// RunScheduler creates a backup every interval and restore-tests it.
func (s *BackupService) RunScheduler(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			info, err := s.Create(ctx, "schedule")
			if err != nil {
				log.Printf("scheduled backup failed: %v", err)
				continue
			}
			_, _ = s.TestRestore(ctx, info.Name)
		}
	}
}

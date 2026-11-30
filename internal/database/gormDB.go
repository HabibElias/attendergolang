package database

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/HabibElias/attendergolang/internal/config"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// OpenSQLite initializes a GORM SQLite connection with foreign keys and safe pooling.
func OpenSQLite(dbPath string) (*gorm.DB, error) {
	isMemory := dbPath == ":memory:" || strings.HasPrefix(dbPath, "file::memory:")
	if !isMemory {
		dir := filepath.Dir(dbPath)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, err
			}
		}
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}

	if err := db.Exec("PRAGMA foreign_keys = ON;").Error; err != nil {
		return nil, err
	}
	if !isMemory {
		_ = db.Exec("PRAGMA journal_mode = WAL;").Error
		_ = db.Exec("PRAGMA busy_timeout = 5000;").Error
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	if isMemory {
		sqlDB.SetMaxOpenConns(1)
	} else {
		sqlDB.SetMaxOpenConns(10)
		sqlDB.SetMaxIdleConns(5)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
	}

	return db, nil
}

func Connect(cfg *config.Config) {
	db, err := OpenSQLite(cfg.DB.Path)
	if err != nil {
		log.Fatalf("failed to connect sqlite database at %q: %v", cfg.DB.Path, err)
	}
	DB = db
}

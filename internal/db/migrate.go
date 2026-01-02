package db

import (
	"database/sql"
	"fmt"
	"os"
)

type MigrationFile struct {
	Filepath  string
	Statement []byte
}

func NewMigrationFile(filepath string) (*MigrationFile, error) {
	statement, err := os.ReadFile(filepath)
	if err != nil {
		return nil, err
	}
	return &MigrationFile{Statement: statement, Filepath: filepath}, nil
}

func EnsureMigrationTableExist(db *sql.DB) error {
	_, err := db.Exec(`
	CREATE TABLE IF NOT EXISTS migration (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		filename TEXT UNIQUE,
		migrated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`)
	return err
}

func RunMigrationsFullyBlind(db *sql.DB, files []*MigrationFile) ([]string, error) {
	if len(files) == 0 {
		return nil, nil
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	executed := []string{}

	for _, f := range files {
		res, err := tx.Exec(`
			INSERT OR IGNORE INTO migration(filename) VALUES(?)
		`, f.Filepath)
		if err != nil {
			return executed, fmt.Errorf("failed to insert migration %s: %w", f.Filepath, err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return executed, fmt.Errorf("failed to check rows affected for %s: %w", f.Filepath, err)
		}
		if affected == 0 {
			continue
		}
		if _, err := tx.Exec(string(f.Statement)); err != nil {
			return executed, fmt.Errorf("failed to execute migration %s: %w", f.Filepath, err)
		}

		executed = append(executed, f.Filepath)
	}

	if err := tx.Commit(); err != nil {
		return executed, err
	}

	return executed, nil
}

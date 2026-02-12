package database

import (
	"database/sql"
	"fmt"
	"time"

	"codeexec-worker/config"
	"codeexec-worker/models"

	_ "github.com/lib/pq"
)

type Database struct {
	db *sql.DB
}

func NewDatabase(cfg *config.Config) (*Database, error) {
	connStr := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Database,
	)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return &Database{db: db}, nil
}

func (d *Database) UpdateStatus(submissionID, status, errorMessage string) error {
	query := `
		UPDATE submissions
		SET status = $1, error_message = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $3
	`

	_, err := d.db.Exec(query, status, errorMessage, submissionID)
	return err
}

func (d *Database) UpdateResults(submissionID string, result *models.ExecutionResult) error {
	query := `
		UPDATE submissions
		SET status = $1, stdout = $2, stderr = $3, compile_output = $4,
			exit_code = $5, execution_time_ms = $6, memory_kb = $7,
			error_message = $8, updated_at = CURRENT_TIMESTAMP
		WHERE id = $9
	`

	_, err := d.db.Exec(
		query,
		result.Status,
		result.Stdout,
		result.Stderr,
		result.CompileOutput,
		result.ExitCode,
		result.ExecutionTimeMs,
		result.MemoryKB,
		result.ErrorMessage,
		submissionID,
	)

	return err
}

func (d *Database) Close() error {
	return d.db.Close()
}

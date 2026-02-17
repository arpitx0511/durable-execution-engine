package engine

import (
	"database/sql"
)

func InitDB(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS steps (
		workflow_id TEXT,
		step_key TEXT,
		status TEXT,
		output TEXT,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (workflow_id, step_key)
	);
	`
	_, err := db.Exec(query)
	return err
}

package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

const schema = `CREATE TABLE IF NOT EXISTS scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT '',
	title VARCHAR(255) NOT NULL DEFAULT '',
	comment TEXT NOT NULL DEFAULT '',
	repeat VARCHAR(128) NOT NULL DEFAULT ''
); CREATE INDEX IF NOT EXISTS idx_scheduler_date ON scheduler (date)
`

func (s *Store) Ping(ctx context.Context) error {
	if s.db == nil {
		return fmt.Errorf("no database connection")
	}

	ctx, cancel := context.WithTimeout(ctx, 1*time.Second)
	defer cancel()

	return s.db.PingContext(ctx)
}

func (s *Store) Close() error {
	if s.db == nil {
		return fmt.Errorf("no database to close.")
	}
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("failed to close DB connection: %w", err)
	}
	return nil
}

func Init(dbFile string) (*Store, error) {
	var install bool

	_, err := os.Stat(dbFile)
	if err != nil && errors.Is(err, fs.ErrNotExist) {
		install = true
	}
	ctx := context.Background()

	conn, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	store := &Store{db: conn}

	if err := store.Ping(ctx); err != nil {
		_ = store.Close()
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	if install {
		tx, err := conn.BeginTx(ctx, nil)
		if err != nil {
			store.Close()
			return nil, fmt.Errorf("transaction error: %w", err)
		}
		defer tx.Rollback()
		_, err = tx.Exec(schema)
		if err != nil {
			store.Close()
			return nil, err
		}
		if err := tx.Commit(); err != nil {
			store.Close()
			return nil, fmt.Errorf("failed to commit changes: %w", err)
		}
	}

	return store, nil
}

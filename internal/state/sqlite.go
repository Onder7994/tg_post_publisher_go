package state

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type Store interface {
	EnsureSchema() error
	Has(url string) (bool, error)
	Insert(url string) error
}

type SQLiteStore struct {
	DB     *sqlx.DB
	Table  string
	Column string
}

func NewSQLite(path, table, column string) (*SQLiteStore, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("mkdir %s: %w", filepath.Dir(path), err)
	}

	db, err := sqlx.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	db.Exec("PRAGMA journal_mode=WAL;")
	db.Exec("PRAGMA synchronous=NORMAL;")
	return &SQLiteStore{
		DB:     db,
		Table:  table,
		Column: column,
	}, nil
}

func (s *SQLiteStore) EnsureSchema() error {
	schema := fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		%s TEXT UNIQUE
	);`, s.Table, s.Column)
	_, err := s.DB.Exec(schema)
	return err
}

func (s *SQLiteStore) Has(url string) (bool, error) {
	q := fmt.Sprintf(`SELECT %s FROM %s WHERE %s = ? LIMIT 1;`, s.Column, s.Table, s.Column)
	var v string
	err := s.DB.Get(&v, q, url)
	if err != nil {
	}
	return v == url, nil
}

func (s *SQLiteStore) Insert(url string) error {
	q := fmt.Sprintf(`INSERT OR IGNORE INTO %s (%s) VALUES (?);`, s.Table, s.Column)
	_, err := s.DB.Exec(q, url)
	return err
}

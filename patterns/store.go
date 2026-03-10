package patterns

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	_ "modernc.org/sqlite"
)

type Pattern struct {
	Name        string `json:"name"`
	Strengths   string `json:"strengths"`    // comma-separated ints, e.g. "0,5,10,15,20,15,10,5"
	IntervalMS  int    `json:"interval_ms"`  // ms between steps
	Description string `json:"description"`
}

type PatternStore struct {
	db *sql.DB
}

// DefaultPath returns the platform-appropriate DB path.
func DefaultPath() string {
	var dir string
	switch runtime.GOOS {
	case "windows":
		dir = os.Getenv("APPDATA")
		if dir == "" {
			dir = filepath.Join(os.Getenv("USERPROFILE"), "AppData", "Roaming")
		}
	default:
		dir = os.Getenv("XDG_CONFIG_HOME")
		if dir == "" {
			dir = filepath.Join(os.Getenv("HOME"), ".config")
		}
	}
	return filepath.Join(dir, "lovense-mcp", "patterns.db")
}

// Open opens (or creates) the pattern database and seeds defaults on first creation.
func Open(path string) (*PatternStore, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create config dir: %w", err)
	}

	// Check if the DB file already exists before opening.
	_, statErr := os.Stat(path)
	isNew := os.IsNotExist(statErr)

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS patterns (
			name TEXT PRIMARY KEY,
			strengths TEXT NOT NULL,
			interval_ms INTEGER NOT NULL DEFAULT 300,
			description TEXT DEFAULT '',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("create table: %w", err)
	}

	s := &PatternStore{db: db}
	if isNew {
		s.seedDefaults()
	}
	return s, nil
}

func (s *PatternStore) seedDefaults() {
	defaults := []Pattern{
		{
			Name:        "pulse",
			Strengths:   "0,5,10,15,20,15,10,5",
			IntervalMS:  250,
			Description: "Smooth pulse that rises and falls",
		},
		{
			Name:        "wave",
			Strengths:   "0,2,4,6,8,10,12,14,16,18,20,18,16,14,12,10,8,6,4,2",
			IntervalMS:  200,
			Description: "Slow wave that gradually builds and recedes",
		},
		{
			Name:        "fireworks",
			Strengths:   "0,0,20,0,0,15,0,20,0,0,0,20,15,0",
			IntervalMS:  200,
			Description: "Sharp random bursts with pauses",
		},
		{
			Name:        "earthquake",
			Strengths:   "20,15,20,10,20,5,20,15,20,10,15,20",
			IntervalMS:  150,
			Description: "Intense rumbling with variation",
		},
	}

	for _, p := range defaults {
		// Only insert if not exists — don't overwrite user edits.
		s.db.Exec(
			`INSERT OR IGNORE INTO patterns (name, strengths, interval_ms, description) VALUES (?, ?, ?, ?)`,
			p.Name, p.Strengths, p.IntervalMS, p.Description,
		)
	}
}

func (s *PatternStore) Get(name string) (*Pattern, error) {
	var p Pattern
	err := s.db.QueryRow(
		`SELECT name, strengths, interval_ms, description FROM patterns WHERE name = ?`, name,
	).Scan(&p.Name, &p.Strengths, &p.IntervalMS, &p.Description)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("pattern %q not found", name)
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *PatternStore) List() ([]Pattern, error) {
	rows, err := s.db.Query(`SELECT name, strengths, interval_ms, description FROM patterns ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var patterns []Pattern
	for rows.Next() {
		var p Pattern
		if err := rows.Scan(&p.Name, &p.Strengths, &p.IntervalMS, &p.Description); err != nil {
			return nil, err
		}
		patterns = append(patterns, p)
	}
	return patterns, rows.Err()
}

// Save upserts a pattern.
func (s *PatternStore) Save(p Pattern) error {
	_, err := s.db.Exec(
		`INSERT INTO patterns (name, strengths, interval_ms, description, updated_at)
		 VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP)
		 ON CONFLICT(name) DO UPDATE SET
		   strengths = excluded.strengths,
		   interval_ms = excluded.interval_ms,
		   description = excluded.description,
		   updated_at = CURRENT_TIMESTAMP`,
		p.Name, p.Strengths, p.IntervalMS, p.Description,
	)
	return err
}

func (s *PatternStore) Delete(name string) error {
	result, err := s.db.Exec(`DELETE FROM patterns WHERE name = ?`, name)
	if err != nil {
		return err
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return fmt.Errorf("pattern %q not found", name)
	}
	return nil
}

func (s *PatternStore) Close() error {
	return s.db.Close()
}

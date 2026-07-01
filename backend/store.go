package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// Paste is the core domain entity.
type Paste struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

// ListResult wraps a paginated response.
type ListResult struct {
	Pastes     []Paste `json:"pastes"`
	Page       int     `json:"page"`
	PerPage    int     `json:"per_page"`
	Total      int     `json:"total"`
	TotalPages int     `json:"total_pages"`
}

const dbFilename = "pastes.db"

var db *sql.DB

func openDB() (*sql.DB, error) {
	conn, err := sql.Open("sqlite", dbFilename+"?_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}
	return conn, nil
}

func initDB() error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS pastes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT DEFAULT '',
			body TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			expires_at TEXT
		)
	`)
	return err
}

func createPaste(title, body string, expiresAt *string) (int64, error) {
	res, err := db.Exec(
		"INSERT INTO pastes (title, body, expires_at) VALUES (?, ?, ?)",
		title, body, expiresAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// scanPaste scans a row into a Paste, handling NULL expires_at.
func scanPaste(scanner interface {
	Scan(dest ...any) error
}) (Paste, error) {
	var p Paste
	var expiresAt sql.NullString
	err := scanner.Scan(&p.ID, &p.Title, &p.Body, &p.CreatedAt, &expiresAt)
	if err != nil {
		return p, err
	}
	if expiresAt.Valid {
		p.ExpiresAt = expiresAt.String
	}
	return p, nil
}

func getPaste(id int64) (*Paste, error) {
	row := db.QueryRow(
		"SELECT id, title, body, created_at, expires_at FROM pastes WHERE id = ?", id,
	)
	p, err := scanPaste(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	// Check expiration
	if p.ExpiresAt != "" {
		expires, err := time.Parse(time.RFC3339, p.ExpiresAt)
		if err != nil {
			expires, err = time.Parse("2006-01-02T15:04:05", p.ExpiresAt)
			if err != nil {
				return nil, fmt.Errorf("parse expires_at: %w", err)
			}
		}
		if time.Now().UTC().After(expires) {
			return nil, nil
		}
	}
	return &p, nil
}

func listPastes(page, perPage int, search string) (*ListResult, error) {
	now := time.Now().UTC().Format("2006-01-02T15:04:05")

	where := "WHERE (expires_at IS NULL OR expires_at > ?)"
	args := []any{now}

	if search != "" {
		like := "%" + search + "%"
		where += " AND (title LIKE ? OR body LIKE ?)"
		args = append(args, like, like)
	}

	var total int
	countQuery := "SELECT COUNT(*) FROM pastes " + where
	if err := db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, err
	}

	offset := (page - 1) * perPage
	query := "SELECT id, title, body, created_at, expires_at FROM pastes " +
		where + " ORDER BY created_at DESC LIMIT ? OFFSET ?"
	fetchArgs := append(args, perPage, offset)
	rows, err := db.Query(query, fetchArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pastes := make([]Paste, 0)
	for rows.Next() {
		p, err := scanPaste(rows)
		if err != nil {
			return nil, err
		}
		pastes = append(pastes, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	totalPages := (total + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}

	return &ListResult{
		Pastes:     pastes,
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func deletePaste(id int64) error {
	res, err := db.Exec("DELETE FROM pastes WHERE id = ?", id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("not found")
	}
	return nil
}

func cleanExpiredPastes() error {
	now := time.Now().UTC().Format("2006-01-02T15:04:05")
	_, err := db.Exec("DELETE FROM pastes WHERE expires_at IS NOT NULL AND expires_at <= ?", now)
	return err
}

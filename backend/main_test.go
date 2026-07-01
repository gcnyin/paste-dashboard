package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// --- Test setup ---

func setupTestDB(t *testing.T) {
	// Use in-memory database for tests
	var err error
	db, err = sql.Open("sqlite", ":memory:?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := initDB(); err != nil {
		t.Fatalf("init test db: %v", err)
	}
}

func setupTestServer(t *testing.T) *httptest.Server {
	setupTestDB(t)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/pastes", handleCreatePaste)
	mux.HandleFunc("GET /api/pastes/{id}", handleGetPaste)
	mux.HandleFunc("DELETE /api/pastes/{id}", handleDeletePaste)
	mux.HandleFunc("GET /api/pastes", handleListPastes)
	return httptest.NewServer(mux)
}

func request(t *testing.T, s *httptest.Server, method, path string, body any) *http.Response {
	t.Helper()
	var buf io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		buf = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, s.URL+path, buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return res
}

func readJSON(t *testing.T, res *http.Response, v any) {
	t.Helper()
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(v); err != nil {
		t.Fatalf("decode: %v", err)
	}
}

// --- Tests ---

func TestCreateAndGetPaste(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	// Create
	res := request(t, s, "POST", "/api/pastes", map[string]string{
		"title":      "Test Paste",
		"body":       "Hello, World!",
		"expires_in": "never",
	})
	if res.StatusCode != 201 {
		t.Fatalf("expected 201, got %d", res.StatusCode)
	}
	var created struct{ ID int64 }
	readJSON(t, res, &created)
	if created.ID != 1 {
		t.Fatalf("expected id=1, got %d", created.ID)
	}

	// Get
	res = request(t, s, "GET", fmt.Sprintf("/api/pastes/%d", created.ID), nil)
	if res.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	var paste Paste
	readJSON(t, res, &paste)
	if paste.Title != "Test Paste" {
		t.Fatalf("expected title 'Test Paste', got %q", paste.Title)
	}
	if paste.Body != "Hello, World!" {
		t.Fatalf("expected body 'Hello, World!', got %q", paste.Body)
	}
}

func TestCreatePasteEmptyBody(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	res := request(t, s, "POST", "/api/pastes", map[string]string{
		"title": "no body",
		"body":  "",
	})
	if res.StatusCode != 400 {
		t.Fatalf("expected 400, got %d", res.StatusCode)
	}
}

func TestGetPasteNotFound(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	res := request(t, s, "GET", "/api/pastes/999", nil)
	if res.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", res.StatusCode)
	}
}

func TestDeletePaste(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	// Create
	res := request(t, s, "POST", "/api/pastes", map[string]string{
		"title": "to delete",
		"body":  "bye",
	})
	var created struct{ ID int64 }
	readJSON(t, res, &created)

	// Delete
	res = request(t, s, "DELETE", fmt.Sprintf("/api/pastes/%d", created.ID), nil)
	if res.StatusCode != 200 {
		t.Fatalf("expected 200 on delete, got %d", res.StatusCode)
	}

	// Verify deleted
	res = request(t, s, "GET", fmt.Sprintf("/api/pastes/%d", created.ID), nil)
	if res.StatusCode != 404 {
		t.Fatalf("expected 404 after delete, got %d", res.StatusCode)
	}
}

func TestDeletePasteNotFound(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	res := request(t, s, "DELETE", "/api/pastes/999", nil)
	if res.StatusCode != 404 {
		t.Fatalf("expected 404, got %d", res.StatusCode)
	}
}

func TestListPastesWithPagination(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	// Create 3 pastes
	for i := range 3 {
		request(t, s, "POST", "/api/pastes", map[string]string{
			"title":      fmt.Sprintf("Paste %d", i+1),
			"body":       fmt.Sprintf("Body %d", i+1),
			"expires_in": "never",
		})
	}

	// List page 1 (per_page=20, all in one page)
	res := request(t, s, "GET", "/api/pastes?page=1", nil)
	var list ListResult
	readJSON(t, res, &list)
	if list.Total != 3 {
		t.Fatalf("expected total=3, got %d", list.Total)
	}
	if len(list.Pastes) != 3 {
		t.Fatalf("expected 3 pastes, got %d", len(list.Pastes))
	}
	if list.TotalPages != 1 {
		t.Fatalf("expected total_pages=1, got %d", list.TotalPages)
	}
}

func TestSearchPastes(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	request(t, s, "POST", "/api/pastes", map[string]string{
		"title": "Alpha", "body": "one two three", "expires_in": "never",
	})
	request(t, s, "POST", "/api/pastes", map[string]string{
		"title": "Beta", "body": "four five six", "expires_in": "never",
	})

	// Search by title
	res := request(t, s, "GET", "/api/pastes?search=Alpha", nil)
	var list ListResult
	readJSON(t, res, &list)
	if list.Total != 1 {
		t.Fatalf("expected 1 result, got %d", list.Total)
	}

	// Search by body (substring, case-insensitive via SQLite LIKE)
	res = request(t, s, "GET", "/api/pastes?search=FIVE", nil)
	readJSON(t, res, &list)
	if list.Total != 1 {
		t.Fatalf("expected 1 result for 'FIVE', got %d", list.Total)
	}

	// No match
	res = request(t, s, "GET", "/api/pastes?search=zzzz", nil)
	readJSON(t, res, &list)
	if list.Total != 0 {
		t.Fatalf("expected 0 results, got %d", list.Total)
	}
}

func TestExpiredPasteHidden(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	// Create paste with very short expiration (1 second)
	res := request(t, s, "POST", "/api/pastes", map[string]string{
		"body": "will expire soon",
	})
	var created struct{ ID int64 }
	readJSON(t, res, &created)
	// Manually set expires_at to 1 second ago
	_, err := db.Exec("UPDATE pastes SET expires_at = ? WHERE id = ?",
		time.Now().UTC().Add(-time.Second).Format(time.RFC3339), created.ID)
	if err != nil {
		t.Fatalf("update expires: %v", err)
	}

	// Get should return 404 (expired)
	res = request(t, s, "GET", fmt.Sprintf("/api/pastes/%d", created.ID), nil)
	if res.StatusCode != 404 {
		t.Fatalf("expected 404 for expired paste, got %d", res.StatusCode)
	}

	// List should not include it
	res = request(t, s, "GET", "/api/pastes?page=1", nil)
	var list ListResult
	readJSON(t, res, &list)
	if list.Total != 0 {
		t.Fatalf("expected 0 pastes (expired hidden), got %d", list.Total)
	}
}

func TestExpirationOptionNever(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	res := request(t, s, "POST", "/api/pastes", map[string]string{
		"body":       "permanent",
		"expires_in": "never",
	})
	var created struct{ ID int64 }
	readJSON(t, res, &created)

	var paste Paste
	res = request(t, s, "GET", fmt.Sprintf("/api/pastes/%d", created.ID), nil)
	readJSON(t, res, &paste)

	if paste.ExpiresAt != "" {
		t.Fatalf("expected empty expires_at for 'never', got %q", paste.ExpiresAt)
	}
}

func TestExpirationOptionOneHour(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	res := request(t, s, "POST", "/api/pastes", map[string]string{
		"body":       "hourly",
		"expires_in": "1h",
	})
	var created struct{ ID int64 }
	readJSON(t, res, &created)

	var paste Paste
	res = request(t, s, "GET", fmt.Sprintf("/api/pastes/%d", created.ID), nil)
	readJSON(t, res, &paste)

	if paste.ExpiresAt == "" {
		t.Fatal("expected non-empty expires_at for '1h'")
	}
	if !strings.HasSuffix(paste.ExpiresAt, "Z") && !strings.Contains(paste.ExpiresAt, "+") {
		t.Fatalf("expected ISO time format, got %q", paste.ExpiresAt)
	}
}

func TestInvalidPageParam(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	// page=0 should default to 1
	res := request(t, s, "GET", "/api/pastes?page=0", nil)
	var list ListResult
	readJSON(t, res, &list)
	if list.Page != 1 {
		t.Fatalf("expected page=1 (default), got %d", list.Page)
	}

	// page=abc should default to 1
	res = request(t, s, "GET", "/api/pastes?page=abc", nil)
	readJSON(t, res, &list)
	if list.Page != 1 {
		t.Fatalf("expected page=1 (default), got %d", list.Page)
	}
}

func TestEmptyList(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	res := request(t, s, "GET", "/api/pastes?page=1", nil)
	var list ListResult
	readJSON(t, res, &list)
	if list.Total != 0 {
		t.Fatalf("expected 0 pastes, got %d", list.Total)
	}
	if len(list.Pastes) != 0 {
		t.Fatalf("expected empty pastes slice, got %d", len(list.Pastes))
	}
}

func TestListDefaultPagination(t *testing.T) {
	s := setupTestServer(t)
	defer s.Close()

	// Create 25 pastes
	for i := range 25 {
		request(t, s, "POST", "/api/pastes", map[string]string{
			"body": fmt.Sprintf("paste %d", i+1),
		})
	}

	// Page 1 should have 20 (per_page default)
	res := request(t, s, "GET", "/api/pastes?page=1", nil)
	var list ListResult
	readJSON(t, res, &list)
	if len(list.Pastes) != 20 {
		t.Fatalf("expected 20 on page 1, got %d", len(list.Pastes))
	}
	if list.TotalPages != 2 {
		t.Fatalf("expected 2 total_pages, got %d", list.TotalPages)
	}

	// Page 2 should have 5
	res = request(t, s, "GET", "/api/pastes?page=2", nil)
	readJSON(t, res, &list)
	if len(list.Pastes) != 5 {
		t.Fatalf("expected 5 on page 2, got %d", len(list.Pastes))
	}
}

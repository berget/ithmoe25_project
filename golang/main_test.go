package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func setupTestStore(t *testing.T) func() {
	t.Helper()
	tmpDir := t.TempDir()
	file := filepath.Join(tmpDir, "todos.json")
	var err error
	store, err = NewStore(file)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}
	return func() {
		_ = os.Remove(file)
	}
}

func TestCRUD(t *testing.T) {
	teardown := setupTestStore(t)
	defer teardown()

	// Create
	body := bytes.NewBufferString(`{"title":"Buy milk"}`)
	req := httptest.NewRequest(http.MethodPost, "/todos", body)
	w := httptest.NewRecorder()
	todosHandler(w, req)
	res := w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 created, got %d", res.StatusCode)
	}
	var created Todo
	if err := json.NewDecoder(res.Body).Decode(&created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.ID == 0 || created.Title != "Buy milk" {
		t.Fatalf("unexpected created todo: %#v", created)
	}

	// Get list
	req = httptest.NewRequest(http.MethodGet, "/todos", nil)
	w = httptest.NewRecorder()
	todosHandler(w, req)
	res = w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 ok, got %d", res.StatusCode)
	}
	var list []Todo
	if err := json.NewDecoder(res.Body).Decode(&list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 todo, got %d", len(list))
	}

	// Get single
	req = httptest.NewRequest(http.MethodGet, "/todos/1", nil)
	w = httptest.NewRecorder()
	todoHandler(w, req)
	res = w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 ok, got %d", res.StatusCode)
	}
	var got Todo
	if err := json.NewDecoder(res.Body).Decode(&got); err != nil {
		t.Fatalf("decode got: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("expected id %d, got %d", created.ID, got.ID)
	}

	// Update
	upd := map[string]interface{}{"completed": true}
	b, _ := json.Marshal(upd)
	req = httptest.NewRequest(http.MethodPatch, "/todos/1", bytes.NewReader(b))
	w = httptest.NewRecorder()
	todoHandler(w, req)
	res = w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 ok, got %d", res.StatusCode)
	}
	var updated Todo
	if err := json.NewDecoder(res.Body).Decode(&updated); err != nil {
		t.Fatalf("decode updated: %v", err)
	}
	if !updated.Completed {
		t.Fatalf("expected completed true")
	}

	// Delete
	req = httptest.NewRequest(http.MethodDelete, "/todos/1", nil)
	w = httptest.NewRecorder()
	todoHandler(w, req)
	res = w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("expected 204 no content, got %d - %s", res.StatusCode, string(body))
	}

	// Ensure deleted
	req = httptest.NewRequest(http.MethodGet, "/todos/1", nil)
	w = httptest.NewRecorder()
	todoHandler(w, req)
	res = w.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 not found, got %d", res.StatusCode)
	}
}

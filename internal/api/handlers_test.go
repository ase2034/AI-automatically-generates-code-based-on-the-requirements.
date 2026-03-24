package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goforge/goforge/internal/store"
)

func newTestAPI(t *testing.T) (*API, *store.Store) {
	t.Helper()

	s, err := store.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Fatalf("failed to close store: %v", err)
		}
	})

	api := &API{Store: s}
	return api, s
}

func TestHandleGenerate(t *testing.T) {
	api, _ := newTestAPI(t)

	body := map[string]string{"requirement": "构建用户管理系统"}
	b, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/generate", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	api.HandleGenerate(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["project_id"] == "" {
		t.Error("expected project_id in response")
	}
}

func TestHandleGetProject(t *testing.T) {
	api, s := newTestAPI(t)
	id, _ := s.CreateProject("test requirement")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/"+id, nil)
	w := httptest.NewRecorder()

	api.HandleGetProject(w, req, id)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestHandleGetProjectNotFound(t *testing.T) {
	api, _ := newTestAPI(t)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/nonexistent", nil)
	w := httptest.NewRecorder()

	api.HandleGetProject(w, req, "nonexistent")

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

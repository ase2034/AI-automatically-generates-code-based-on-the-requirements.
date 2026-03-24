package store

import "testing"

func newTestStore(t *testing.T) *Store {
	t.Helper()

	s, err := New(":memory:")
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Fatalf("failed to close store: %v", err)
		}
	})

	return s
}

func TestCreateProject(t *testing.T) {
	s := newTestStore(t)

	id, err := s.CreateProject("build a todo app")
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	if id == "" {
		t.Fatal("expected non-empty project ID")
	}
}

func TestGetProject(t *testing.T) {
	s := newTestStore(t)
	id, _ := s.CreateProject("build a todo app")

	project, err := s.GetProject(id)
	if err != nil {
		t.Fatalf("GetProject failed: %v", err)
	}
	if project.Requirement != "build a todo app" {
		t.Errorf("expected requirement text, got %s", project.Requirement)
	}
	if project.Status != "pending" {
		t.Errorf("expected pending status, got %s", project.Status)
	}
}

func TestUpdateProjectStatus(t *testing.T) {
	s := newTestStore(t)
	id, _ := s.CreateProject("test")

	if err := s.UpdateProjectStatus(id, "generating"); err != nil {
		t.Fatalf("UpdateProjectStatus failed: %v", err)
	}

	project, err := s.GetProject(id)
	if err != nil {
		t.Fatalf("GetProject failed: %v", err)
	}
	if project.Status != "generating" {
		t.Errorf("expected generating, got %s", project.Status)
	}
}

func TestSaveAndGetFiles(t *testing.T) {
	s := newTestStore(t)
	id, _ := s.CreateProject("test")

	if err := s.SaveFile(id, "main.go", "package main", "go"); err != nil {
		t.Fatalf("SaveFile failed: %v", err)
	}

	files, err := s.GetFiles(id)
	if err != nil {
		t.Fatalf("GetFiles failed: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Filepath != "main.go" {
		t.Errorf("expected main.go, got %s", files[0].Filepath)
	}
}

func TestSaveAndGetEvents(t *testing.T) {
	s := newTestStore(t)
	id, _ := s.CreateProject("test")

	if err := s.SaveEvent(id, "analyze", "start", `{"msg":"starting"}`); err != nil {
		t.Fatalf("SaveEvent failed: %v", err)
	}

	events, err := s.GetEvents(id, 0)
	if err != nil {
		t.Fatalf("GetEvents failed: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].StepName != "analyze" {
		t.Errorf("expected analyze, got %s", events[0].StepName)
	}
}

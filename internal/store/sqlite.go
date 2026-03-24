package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	_ "modernc.org/sqlite"
)

type Project struct {
	ID          string    `json:"id"`
	Requirement string    `json:"requirement"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProjectFile struct {
	ID        int64  `json:"id"`
	ProjectID string `json:"project_id"`
	Filepath  string `json:"filepath"`
	Content   string `json:"content"`
	FileType  string `json:"file_type"`
}

type StepEvent struct {
	ID        int64     `json:"id"`
	ProjectID string    `json:"project_id"`
	StepName  string    `json:"step_name"`
	EventType string    `json:"event_type"`
	Payload   string    `json:"payload"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	db *sql.DB
}

func New(dbPath string) (*Store, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS projects (
			id TEXT PRIMARY KEY,
			requirement TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'pending',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS project_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id TEXT NOT NULL REFERENCES projects(id),
			filepath TEXT NOT NULL,
			content TEXT NOT NULL,
			file_type TEXT NOT NULL
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_project_files_project_path
			ON project_files(project_id, filepath)`,
		`CREATE TABLE IF NOT EXISTS step_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id TEXT NOT NULL REFERENCES projects(id),
			step_name TEXT NOT NULL,
			event_type TEXT NOT NULL,
			payload TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
	}

	for _, query := range queries {
		if _, err := s.db.Exec(query); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) CreateProject(requirement string) (string, error) {
	id := uuid.NewString()
	_, err := s.db.Exec(
		`INSERT INTO projects (id, requirement, status) VALUES (?, ?, 'pending')`,
		id, requirement,
	)
	if err != nil {
		return "", fmt.Errorf("create project: %w", err)
	}
	return id, nil
}

func (s *Store) GetProject(id string) (*Project, error) {
	project := &Project{}
	err := s.db.QueryRow(
		`SELECT id, requirement, status, created_at, updated_at
		 FROM projects
		 WHERE id = ?`,
		id,
	).Scan(
		&project.ID,
		&project.Requirement,
		&project.Status,
		&project.CreatedAt,
		&project.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("get project: %w", err)
		}
		return nil, fmt.Errorf("scan project: %w", err)
	}
	return project, nil
}

func (s *Store) UpdateProjectStatus(id, status string) error {
	_, err := s.db.Exec(
		`UPDATE projects
		 SET status = ?, updated_at = CURRENT_TIMESTAMP
		 WHERE id = ?`,
		status,
		id,
	)
	if err != nil {
		return fmt.Errorf("update project status: %w", err)
	}
	return nil
}

func (s *Store) SaveFile(projectID, filepath, content, fileType string) error {
	_, err := s.db.Exec(
		`INSERT INTO project_files (project_id, filepath, content, file_type)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(project_id, filepath) DO UPDATE SET
		 	content = excluded.content,
		 	file_type = excluded.file_type`,
		projectID,
		filepath,
		content,
		fileType,
	)
	if err != nil {
		return fmt.Errorf("save file: %w", err)
	}
	return nil
}

func (s *Store) GetFiles(projectID string) ([]ProjectFile, error) {
	rows, err := s.db.Query(
		`SELECT id, project_id, filepath, content, file_type
		 FROM project_files
		 WHERE project_id = ?
		 ORDER BY filepath`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("query files: %w", err)
	}
	defer rows.Close()

	var files []ProjectFile
	for rows.Next() {
		var file ProjectFile
		if err := rows.Scan(&file.ID, &file.ProjectID, &file.Filepath, &file.Content, &file.FileType); err != nil {
			return nil, fmt.Errorf("scan file: %w", err)
		}
		files = append(files, file)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate files: %w", err)
	}
	return files, nil
}

func (s *Store) SaveEvent(projectID, stepName, eventType, payload string) error {
	_, err := s.db.Exec(
		`INSERT INTO step_events (project_id, step_name, event_type, payload)
		 VALUES (?, ?, ?, ?)`,
		projectID,
		stepName,
		eventType,
		payload,
	)
	if err != nil {
		return fmt.Errorf("save event: %w", err)
	}
	return nil
}

func (s *Store) GetEvents(projectID string, afterID int64) ([]StepEvent, error) {
	rows, err := s.db.Query(
		`SELECT id, project_id, step_name, event_type, payload, created_at
		 FROM step_events
		 WHERE project_id = ? AND id > ?
		 ORDER BY id`,
		projectID,
		afterID,
	)
	if err != nil {
		return nil, fmt.Errorf("query events: %w", err)
	}
	defer rows.Close()

	var events []StepEvent
	for rows.Next() {
		var event StepEvent
		if err := rows.Scan(
			&event.ID,
			&event.ProjectID,
			&event.StepName,
			&event.EventType,
			&event.Payload,
			&event.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan event: %w", err)
		}
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate events: %w", err)
	}
	return events, nil
}

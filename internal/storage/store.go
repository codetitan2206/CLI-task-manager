package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/yourusername/gotask/internal/models"
)

// Store handles reading and writing tasks to a JSON file
type Store struct {
	filePath string
}

// db is the in-memory representation of the JSON file
type db struct {
	NextID int           `json:"next_id"`
	Tasks  []models.Task `json:"tasks"`
}

// NewStore creates a new Store, creating the file if it doesn't exist
func NewStore(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}
	s := &Store{filePath: filepath.Join(dataDir, "tasks.json")}

	// Create the file with a blank database if it doesn't exist
	if _, err := os.Stat(s.filePath); errors.Is(err, os.ErrNotExist) {
		if err := s.write(db{NextID: 1, Tasks: []models.Task{}}); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// ── Private helpers ──────────────────────────────────────────

func (s *Store) read() (db, error) {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return db{}, err
	}
	var d db
	return d, json.Unmarshal(data, &d)
}

func (s *Store) write(d db) error {
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0644)
}

// ── Public CRUD methods ──────────────────────────────────────

// Add saves a new task and returns it with its assigned ID
func (s *Store) Add(task models.Task) (models.Task, error) {
	d, err := s.read()
	if err != nil {
		return models.Task{}, err
	}
	task.ID = d.NextID
	task.CreatedAt = time.Now()
	task.UpdatedAt = time.Now()
	if task.Status == "" {
		task.Status = models.StatusPending
	}
	d.Tasks = append(d.Tasks, task)
	d.NextID++
	return task, s.write(d)
}

// GetAll returns every task
func (s *Store) GetAll() ([]models.Task, error) {
	d, err := s.read()
	return d.Tasks, err
}

// GetByID returns a single task or an error if not found
func (s *Store) GetByID(id int) (models.Task, error) {
	d, err := s.read()
	if err != nil {
		return models.Task{}, err
	}
	for _, t := range d.Tasks {
		if t.ID == id {
			return t, nil
		}
	}
	return models.Task{}, errors.New("task not found")
}

// Update replaces a task by ID with the provided task
func (s *Store) Update(updated models.Task) error {
	d, err := s.read()
	if err != nil {
		return err
	}
	for i, t := range d.Tasks {
		if t.ID == updated.ID {
			updated.CreatedAt = t.CreatedAt // preserve original creation time
			updated.UpdatedAt = time.Now()
			d.Tasks[i] = updated
			return s.write(d)
		}
	}
	return errors.New("task not found")
}

// Delete removes a task by ID
func (s *Store) Delete(id int) error {
	d, err := s.read()
	if err != nil {
		return err
	}
	for i, t := range d.Tasks {
		if t.ID == id {
			d.Tasks = append(d.Tasks[:i], d.Tasks[i+1:]...)
			return s.write(d)
		}
	}
	return errors.New("task not found")
}

// GetByStatus returns tasks filtered by status
func (s *Store) GetByStatus(status models.Status) ([]models.Task, error) {
	all, err := s.GetAll()
	if err != nil {
		return nil, err
	}
	var result []models.Task
	for _, t := range all {
		if t.Status == status {
			result = append(result, t)
		}
	}
	return result, nil
}

// GetByTag returns tasks that have the given tag
func (s *Store) GetByTag(tag string) ([]models.Task, error) {
	all, err := s.GetAll()
	if err != nil {
		return nil, err
	}
	var result []models.Task
	for _, t := range all {
		for _, tg := range t.Tags {
			if tg == tag {
				result = append(result, t)
				break
			}
		}
	}
	return result, nil
}

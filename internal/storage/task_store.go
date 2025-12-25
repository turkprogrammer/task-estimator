package storage

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"sync"
	"time"
)

// Task represents a task with its properties
type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Tags        []string  `json:"tags"`
	ActualHours float64   `json:"actual_hours"`
	CreatedAt   time.Time `json:"created_at"`
}

// TaskStore handles storage operations for tasks
type TaskStore struct {
	mu       sync.RWMutex
	fileMu   sync.Mutex // Separate mutex for file operations
	tasks    []Task
	filePath string
}

// generateUUID generates a random UUID string
func generateUUID() string {
	bytes := make([]byte, 16)
	_, err := rand.Read(bytes)
	if err != nil {
		panic(err) // This should not happen in practice
	}

	// Set version (4) and variant (8) bits
	bytes[6] = (bytes[6] & 0x0f) | 0x40 // Version 4
	bytes[8] = (bytes[8] & 0x3f) | 0x80 // Variant 10

	return hex.EncodeToString(bytes)
}

// NewTaskStore creates a new instance of TaskStore
func NewTaskStore(filePath string) (*TaskStore, error) {
	store := &TaskStore{
		filePath: filePath,
	}

	// Load existing tasks from file if it exists
	if err := store.loadFromFile(); err != nil {
		// If file doesn't exist, create an empty task list
		if os.IsNotExist(err) {
			store.tasks = []Task{}
			return store, nil
		}
		return nil, err
	}

	return store, nil
}

// Add adds a new task to the store
func (s *TaskStore) Add(task Task) error {
	s.mu.Lock()

	// Generate ID if not provided
	if task.ID == "" {
		task.ID = generateUUID()
	}

	// Set creation time if not provided
	if task.CreatedAt.IsZero() {
		task.CreatedAt = time.Now()
	}

	s.tasks = append(s.tasks, task)

	// Create a copy of tasks to avoid holding the main lock while writing to file
	tasksCopy := make([]Task, len(s.tasks))
	copy(tasksCopy, s.tasks)
	s.mu.Unlock() // Release main lock before file I/O

	// Use separate mutex for file operations to avoid blocking other operations
	s.fileMu.Lock()
	defer s.fileMu.Unlock()

	file, err := os.Create(s.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(tasksCopy)
}

// List returns all tasks in the store
func (s *TaskStore) List() ([]Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	// Create a copy to prevent race conditions
	tasksCopy := make([]Task, len(s.tasks))
	copy(tasksCopy, s.tasks)

	return tasksCopy, nil
}

// GetByID returns a task by its ID
func (s *TaskStore) GetByID(id string) (*Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, task := range s.tasks {
		if task.ID == id {
			return &task, true
		}
	}

	return nil, false
}

// saveToFile saves tasks to the JSON file
func (s *TaskStore) saveToFile() error {
	// Create a copy of tasks to avoid holding the lock while writing to file
	s.mu.RLock()
	tasksCopy := make([]Task, len(s.tasks))
	copy(tasksCopy, s.tasks)
	s.mu.RUnlock()

	file, err := os.Create(s.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(tasksCopy)
}

// loadFromFile loads tasks from the JSON file
func (s *TaskStore) loadFromFile() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open(s.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)

	return decoder.Decode(&s.tasks)
}

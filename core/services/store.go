package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Task struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Notes    string `json:"notes"`
	Category string `json:"category"`
	Priority string `json:"priority"`
	Due      string `json:"due"`
	Done     bool   `json:"done"`
}

type storeData struct {
	NextID int    `json:"nextId"`
	Tasks  []Task `json:"tasks"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data storeData
}

var (
	defaultOnce  sync.Once
	defaultStore *Store
)

func DefaultStore() *Store {
	defaultOnce.Do(func() {
		path := os.Getenv("GOX_TODO_DATA")
		if path == "" {
			path = "todo-tasks.json"
		}
		if absolute, err := filepath.Abs(path); err == nil {
			path = absolute
		}
		defaultStore = NewStore(path)
	})
	return defaultStore
}

func NewStore(path string) *Store {
	store := &Store{path: path}
	if content, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(content, &store.data) == nil && store.data.NextID > 0 {
			maxID := 0
			for _, task := range store.data.Tasks {
				if task.ID > maxID {
					maxID = task.ID
				}
			}
			if store.data.NextID <= maxID {
				store.data.NextID = maxID + 1
			}
			return store
		}
	}
	store.data = demoData()
	_ = store.saveLocked()
	return store
}

func demoData() storeData {
	return storeData{
		NextID: 7,
		Tasks: []Task{
			{ID: 1, Title: "Plan the weekend picnic", Notes: "Check the weather and invite everyone", Category: "personal", Priority: "normal", Due: "", Done: false},
			{ID: 2, Title: "Send the project update", Notes: "Keep it short: wins, blockers, next steps", Category: "work", Priority: "high", Due: "", Done: false},
			{ID: 3, Title: "Book a dentist appointment", Notes: "Ask for an early morning slot", Category: "health", Priority: "low", Due: "", Done: false},
			{ID: 4, Title: "Pick up a few groceries", Notes: "Oranges, good bread, oat milk", Category: "home", Priority: "normal", Due: "", Done: false},
			{ID: 5, Title: "Water the balcony plants", Notes: "The basil is looking dramatic again", Category: "home", Priority: "low", Due: "", Done: true},
			{ID: 6, Title: "Make a playlist for the train", Notes: "Something upbeat, nothing too loud", Category: "personal", Priority: "low", Due: "", Done: true},
		},
	}
}

func (s *Store) List() []Task {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return append([]Task(nil), s.data.Tasks...)
}

func (s *Store) Counts() (total, open, completed int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	total = len(s.data.Tasks)
	for _, task := range s.data.Tasks {
		if task.Done {
			completed++
		} else {
			open++
		}
	}
	return
}

func (s *Store) Create(title, notes, category, priority, due string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	task := normalizeTask(Task{
		ID:       s.data.NextID,
		Title:    title,
		Notes:    notes,
		Category: category,
		Priority: priority,
		Due:      due,
	})
	s.data.NextID++
	s.data.Tasks = append(s.data.Tasks, task)
	_ = s.saveLocked()
	return task
}

func (s *Store) Update(id int, title, notes, category, priority, due string) {
	if strings.TrimSpace(title) == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ID == id {
			done := s.data.Tasks[i].Done
			s.data.Tasks[i] = normalizeTask(Task{
				ID:       id,
				Title:    title,
				Notes:    notes,
				Category: category,
				Priority: priority,
				Due:      due,
				Done:     done,
			})
			_ = s.saveLocked()
			return
		}
	}
}

func (s *Store) Toggle(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ID == id {
			s.data.Tasks[i].Done = !s.data.Tasks[i].Done
			_ = s.saveLocked()
			return
		}
	}
}

func (s *Store) Delete(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Tasks {
		if s.data.Tasks[i].ID == id {
			s.data.Tasks = append(s.data.Tasks[:i], s.data.Tasks[i+1:]...)
			_ = s.saveLocked()
			return
		}
	}
}

func normalizeTask(task Task) Task {
	task.Title = strings.TrimSpace(task.Title)
	task.Notes = strings.TrimSpace(task.Notes)
	task.Category = strings.ToLower(strings.TrimSpace(task.Category))
	if task.Category != "work" && task.Category != "home" && task.Category != "health" {
		task.Category = "personal"
	}
	if task.Priority != "low" && task.Priority != "high" {
		task.Priority = "normal"
	}
	return task
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	content, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	temporary := s.path + ".tmp"
	if err := os.WriteFile(temporary, content, 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, s.path)
}

package services

import "sync"

// Task is the entity managed by the CRUD application.
type Task struct {
	ID       int
	Title    string
	Notes    string
	Category string
	Priority string
	Due      string
	Done     bool
}

// Store is a concurrency-safe in-memory repository.
type Store struct {
	mu    sync.Mutex
	tasks []Task
	next  int
}

var defaultStore = newStore()

// DefaultStore returns the application's shared store.
func DefaultStore() *Store { return defaultStore }

func newStore() *Store {
	s := &Store{next: 1}
	s.Create("Prepare Monday's presentation", "Slides and demo", "work", "high", "")
	s.Create("Buy whole-bean coffee", "", "home", "normal", "")
	s.Create("Go for a 30-minute run", "Park near home", "health", "low", "")
	return s
}

// List returns a copy of the tasks, newest first.
func (s *Store) List() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Task, 0, len(s.tasks))
	for i := len(s.tasks) - 1; i >= 0; i-- {
		out = append(out, s.tasks[i])
	}
	return out
}

// Counts returns total, open, and completed tasks.
func (s *Store) Counts() (int, int, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	done := 0
	for _, t := range s.tasks {
		if t.Done {
			done++
		}
	}
	return len(s.tasks), len(s.tasks) - done, done
}

func (s *Store) Create(title, notes, category, priority, due string) Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := Task{ID: s.next, Title: title, Notes: notes, Category: category, Priority: priority, Due: due}
	s.next++
	s.tasks = append(s.tasks, t)
	return t
}

func (s *Store) Update(id int, title, notes, category, priority, due string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Title = title
			s.tasks[i].Notes = notes
			s.tasks[i].Category = category
			s.tasks[i].Priority = priority
			s.tasks[i].Due = due
			return
		}
	}
}

func (s *Store) Toggle(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks[i].Done = !s.tasks[i].Done
			return
		}
	}
}

func (s *Store) Delete(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.tasks {
		if s.tasks[i].ID == id {
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return
		}
	}
}

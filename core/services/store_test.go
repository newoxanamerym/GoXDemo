package services

import (
	"path/filepath"
	"testing"
)

func TestTaskCRUDPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tasks.json")
	store := NewStore(path)
	created := store.Create("  Test the new flow  ", "Keep it focused", "work", "high", "2026-12-10")
	store.Update(created.ID, "Test the Todo flow", "Check create and edit", "personal", "normal", "")
	store.Toggle(created.ID)

	reloaded := NewStore(path)
	var found Task
	for _, task := range reloaded.List() {
		if task.ID == created.ID {
			found = task
			break
		}
	}
	if found.Title != "Test the Todo flow" || found.Category != "personal" || !found.Done {
		t.Fatalf("reloaded task = %#v, want updated and completed task", found)
	}

	reloaded.Delete(created.ID)
	for _, task := range reloaded.List() {
		if task.ID == created.ID {
			t.Fatal("deleted task is still present")
		}
	}
}

func TestCountsAndInvalidTaskValues(t *testing.T) {
	store := NewStore("")
	created := store.Create("A test task", "", "unknown", "urgent", "")
	if created.Category != "personal" || created.Priority != "normal" {
		t.Fatalf("created task defaults = %#v", created)
	}
	total, open, completed := store.Counts()
	if total != open+completed || total != len(store.List()) {
		t.Fatalf("counts = (%d, %d, %d), inconsistent with task list", total, open, completed)
	}
}

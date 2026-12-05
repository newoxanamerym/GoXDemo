package services

import (
	"path/filepath"
	"testing"
)

func TestStoreLifecycle(t *testing.T) {
	p := filepath.Join(t.TempDir(), "cards.json")
	s := NewStore(p)
	if n := len(s.List()); n != 8 {
		t.Fatalf("seed: %d cartes, attendu 8", n)
	}
	c := s.Create("test", "bogus")
	if c.Priority != "med" || c.Status != Todo || c.ID != 9 {
		t.Fatalf("create: %+v", c)
	}
	s.Move(c.ID, Doing)
	s.Move(c.ID, "nimporte-quoi") // ignoré
	if got := s.List()[8].Status; got != Doing {
		t.Fatalf("move: %s", got)
	}
	// rechargement depuis le disque
	s2 := NewStore(p)
	if len(s2.List()) != 9 || s2.nextID != 10 {
		t.Fatalf("reload: %d cartes, nextID %d", len(s2.List()), s2.nextID)
	}
	s2.Delete(c.ID)
	if len(s2.List()) != 8 {
		t.Fatal("delete")
	}
	todo, doing, done := Count(s2.List())
	if todo != 4 || doing != 2 || done != 2 {
		t.Fatalf("count: %d %d %d", todo, doing, done)
	}
	if Next(Todo) != Doing || Next(Done) != "" || Prev(Todo) != "" || Prev(Done) != Doing {
		t.Fatal("next/prev")
	}
}

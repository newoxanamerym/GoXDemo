package services

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Statuts d'une carte, dans l'ordre du tableau.
const (
	Todo  = "todo"
	Doing = "doing"
	Done  = "done"
)

// Column décrit une colonne du tableau.
type Column struct {
	Key   string
	Label string
	Hint  string
}

// Columns est l'ordre d'affichage du tableau.
var Columns = []Column{
	{Todo, "À faire", "Prêt à démarrer"},
	{Doing, "En cours", "Quelqu'un y travaille"},
	{Done, "Livré", "Terminé et vérifié"},
}

// Card est une tâche du tableau.
type Card struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Owner    string `json:"owner"`
	Priority string `json:"priority"` // high | med | low
	Status   string `json:"status"`   // todo | doing | done
}

var owners = []string{"Awa", "Koffi", "Mariam", "Yao"}

// Next renvoie le statut suivant, ou "" si la carte est déjà au bout.
func Next(status string) string {
	for i, c := range Columns {
		if c.Key == status && i+1 < len(Columns) {
			return Columns[i+1].Key
		}
	}
	return ""
}

// Prev renvoie le statut précédent, ou "" si la carte est au début.
func Prev(status string) string {
	for i, c := range Columns {
		if c.Key == status && i > 0 {
			return Columns[i-1].Key
		}
	}
	return ""
}

// Count compte les cartes par statut.
func Count(cards []Card) (todo, doing, done int) {
	for _, c := range cards {
		switch c.Status {
		case Todo:
			todo++
		case Doing:
			doing++
		case Done:
			done++
		}
	}
	return
}

// Store est un dépôt de cartes thread-safe, sauvegardé sur disque (zéro dépendance).
type Store struct {
	mu     sync.RWMutex
	path   string
	nextID int
	cards  []Card
}

var (
	defaultOnce  sync.Once
	defaultStore *Store
)

// DefaultStore renvoie le dépôt unique du processus.
// Le fichier est GOX_DATA s'il est défini, sinon cards.json dans le dossier courant (résolu en chemin absolu).
func DefaultStore() *Store {
	defaultOnce.Do(func() {
		path := os.Getenv("GOX_DATA")
		if path == "" {
			path = "cards.json"
		}
		if abs, err := filepath.Abs(path); err == nil {
			path = abs
		}
		defaultStore = NewStore(path)
	})
	return defaultStore
}

// NewStore charge path, ou crée le jeu de démonstration si le fichier n'existe pas.
func NewStore(path string) *Store {
	s := &Store{path: path, nextID: 1}
	if data, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(data, &s.cards) == nil && len(s.cards) > 0 {
			for _, c := range s.cards {
				if c.ID >= s.nextID {
					s.nextID = c.ID + 1
				}
			}
			return s
		}
	}
	s.cards = []Card{
		{1, "Corriger l'espace avalé autour des {expr} dans le texte", "Awa", "high", Doing},
		{2, "Écrire les 13 fixtures de validation de _mod.gox", "Koffi", "med", Doing},
		{3, "Implémenter les erreurs E010 à E032 dans Vex", "Awa", "high", Todo},
		{4, "Pousser les mises à jour entre onglets par WebSocket", "Mariam", "med", Todo},
		{5, "Expliquer from/use et import dans le README", "Yao", "low", Todo},
		{6, "Enregistrer la vidéo démo de 60 s pour r/golang", "Mariam", "med", Todo},
		{7, "Concevoir le compilateur Vex (.gox vers .go)", "Awa", "high", Done},
		{8, "Brancher le pont @js[T] vers le navigateur", "Koffi", "med", Done},
	}
	s.nextID = 9
	_ = s.saveLocked()
	return s
}

// List renvoie une copie des cartes.
func (s *Store) List() []Card {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cp := make([]Card, len(s.cards))
	copy(cp, s.cards)
	return cp
}

// Create ajoute une carte "À faire". La responsable est choisie à tour de rôle.
func (s *Store) Create(title, priority string) Card {
	s.mu.Lock()
	defer s.mu.Unlock()
	if priority != "high" && priority != "low" {
		priority = "med"
	}
	c := Card{
		ID:       s.nextID,
		Title:    title,
		Owner:    owners[s.nextID%len(owners)],
		Priority: priority,
		Status:   Todo,
	}
	s.nextID++
	s.cards = append(s.cards, c)
	_ = s.saveLocked()
	return c
}

// Move change le statut d'une carte. Un statut inconnu est ignoré.
func (s *Store) Move(id int, status string) {
	if status != Todo && status != Doing && status != Done {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.cards {
		if s.cards[i].ID == id {
			s.cards[i].Status = status
			_ = s.saveLocked()
			return
		}
	}
}

// Delete supprime une carte.
func (s *Store) Delete(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.cards {
		if s.cards[i].ID == id {
			s.cards = append(s.cards[:i], s.cards[i+1:]...)
			_ = s.saveLocked()
			return
		}
	}
}

// saveLocked écrit le fichier de façon atomique : fichier temporaire puis renommage.
func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	data, err := json.MarshalIndent(s.cards, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

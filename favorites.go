package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// FavoriteItem représente une ressource enregistrée dans la liste commune des favoris
type FavoriteItem struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// FavoriteStore gère la lecture et l'écriture persistante dans un fichier JSON
type FavoriteStore struct {
	mu       sync.Mutex
	filePath string
}

// NewFavoriteStore initialise le magasin et crée le fichier s'il n'existe pas encore
func NewFavoriteStore(filePath string) (*FavoriteStore, error) {
	store := &FavoriteStore{filePath: filePath}

	// Crée le dossier parent si nécessaire (ex: data/)
	if dir := filepath.Dir(filePath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("création dossier favoris impossible : %w", err)
		}
	}

	// Initialise un tableau JSON vide [] si le fichier n'existe pas encore
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		if err := os.WriteFile(filePath, []byte("[]\n"), 0o644); err != nil {
			return nil, fmt.Errorf("initialisation fichier favoris impossible : %w", err)
		}
	}

	return store, nil
}

// GetAll retourne tous les favoris enregistrés
func (s *FavoriteStore) GetAll() ([]FavoriteItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return nil, fmt.Errorf("lecture favoris impossible : %w", err)
	}

	if len(data) == 0 {
		return []FavoriteItem{}, nil
	}

	var items []FavoriteItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("décodage JSON favoris impossible : %w", err)
	}

	return items, nil
}

// Add ajoute une ressource si elle n'est pas déjà présente (évite les doublons)
func (s *FavoriteStore) Add(item FavoriteItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.readUnlocked()
	if err != nil {
		return err
	}

	for _, existing := range items {
		if existing.ID == item.ID {
			return nil // Déjà en favori
		}
	}

	items = append(items, item)
	return s.writeUnlocked(items)
}

// Remove supprime une ressource de la liste des favoris selon son ID
func (s *FavoriteStore) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	items, err := s.readUnlocked()
	if err != nil {
		return err
	}

	updated := make([]FavoriteItem, 0, len(items))
	for _, existing := range items {
		if existing.ID != id {
			updated = append(updated, existing)
		}
	}

	return s.writeUnlocked(updated)
}

func (s *FavoriteStore) readUnlocked() ([]FavoriteItem, error) {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return []FavoriteItem{}, nil
	}
	var items []FavoriteItem
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *FavoriteStore) writeUnlocked(items []FavoriteItem) error {
	encoded, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	encoded = append(encoded, '\n')
	return os.WriteFile(s.filePath, encoded, 0o644)
}

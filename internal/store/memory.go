package store

import (
	"errors"
	"strings"
	"sync"

	"cinema/internal/model"
)

var ErrNotFound = errors.New("not found")

type MemoryStore struct {
	mu         sync.RWMutex
	nextID     model.ID
	movies     map[model.ID]model.Movie
	characters map[model.ID]model.Character
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID:     1,
		movies:     make(map[model.ID]model.Movie),
		characters: make(map[model.ID]model.Character),
	}
}

func (s *MemoryStore) newID() model.ID { id := s.nextID; s.nextID++; return id }


func (s *MemoryStore) CreateMovie(m model.Movie) (model.Movie, error) {
	s.mu.Lock(); defer s.mu.Unlock()
	m.ID = s.newID()
	s.movies[m.ID] = m
	return m, nil
}

func (s *MemoryStore) GetMovie(id model.ID) (model.Movie, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	m, ok := s.movies[id]
	if !ok { return model.Movie{}, ErrNotFound }
	return m, nil
}

func (s *MemoryStore) UpdateMovie(m model.Movie) (model.Movie, error) {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, ok := s.movies[m.ID]; !ok { return model.Movie{}, ErrNotFound }
	s.movies[m.ID] = m
	return m, nil
}

func (s *MemoryStore) DeleteMovie(id model.ID) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, ok := s.movies[id]; !ok { return ErrNotFound }
	for cid, c := range s.characters {
		if c.MovieID == id {
			delete(s.characters, cid)
		}
	}
	delete(s.movies, id)
	return nil
}

func (s *MemoryStore) ListMovies() ([]model.Movie, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	out := make([]model.Movie, 0, len(s.movies))
	for _, m := range s.movies { out = append(out, m) }
	return out, nil
}

func (s *MemoryStore) FindMovieByTitleYear(title string, year int) (model.Movie, bool, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	title = strings.ToLower(strings.TrimSpace(title))
	for _, m := range s.movies {
		if strings.ToLower(m.Title) == title && m.Year == year {
			return m, true, nil
		}
	}
	return model.Movie{}, false, nil
}


func (s *MemoryStore) CreateCharacter(c model.Character) (model.Character, error) {
	s.mu.Lock(); defer s.mu.Unlock()
	c.ID = s.newID()
	s.characters[c.ID] = c
	return c, nil
}

func (s *MemoryStore) GetCharacter(id model.ID) (model.Character, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	c, ok := s.characters[id]
	if !ok { return model.Character{}, ErrNotFound }
	return c, nil
}

func (s *MemoryStore) UpdateCharacter(c model.Character) (model.Character, error) {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, ok := s.characters[c.ID]; !ok { return model.Character{}, ErrNotFound }
	s.characters[c.ID] = c
	return c, nil
}

func (s *MemoryStore) DeleteCharacter(id model.ID) error {
	s.mu.Lock(); defer s.mu.Unlock()
	if _, ok := s.characters[id]; !ok { return ErrNotFound }
	delete(s.characters, id)
	return nil
}

func (s *MemoryStore) ListCharactersByMovie(movieID model.ID) ([]model.Character, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	var out []model.Character
	for _, c := range s.characters {
		if c.MovieID == movieID { out = append(out, c) }
	}
	return out, nil
}

func (s *MemoryStore) FindCharacterByMovieAndName(movieID model.ID, name string) (model.Character, bool, error) {
	s.mu.RLock(); defer s.mu.RUnlock()
	name = strings.ToLower(strings.TrimSpace(name))
	for _, c := range s.characters {
		if c.MovieID == movieID && strings.ToLower(c.Name) == name {
			return c, true, nil
		}
	}
	return model.Character{}, false, nil
}
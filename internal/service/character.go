package service

import (
	"strings"

	"cinema/internal/model"
	"cinema/internal/store"
)

type CharacterService struct {
	movies     store.MovieStore
	characters store.CharacterStore
}

func NewCharacterService(movies store.MovieStore, characters store.CharacterStore) *CharacterService {
	return &CharacterService{movies: movies, characters: characters}
}

func (s *CharacterService) Create(movieID model.ID, name string) (model.Character, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Character{}, ErrValidation
	}
	if _, err := s.movies.GetMovie(movieID); err != nil {
		return model.Character{}, err
	}
	if ex, ok, _ := s.characters.FindCharacterByMovieAndName(movieID, name); ok {
		_ = ex
		return model.Character{}, ErrConflict
	}
	return s.characters.CreateCharacter(model.Character{MovieID: movieID, Name: name})
}

func (s *CharacterService) Get(id model.ID) (model.Character, error) { return s.characters.GetCharacter(id) }

func (s *CharacterService) Update(id model.ID, name string) (model.Character, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Character{}, ErrValidation
	}
	curr, err := s.characters.GetCharacter(id)
	if err != nil { return model.Character{}, err }
	if other, ok, _ := s.characters.FindCharacterByMovieAndName(curr.MovieID, name); ok && other.ID != id {
		return model.Character{}, ErrConflict
	}
	curr.Name = name
	return s.characters.UpdateCharacter(curr)
}

func (s *CharacterService) Delete(id model.ID) error { return s.characters.DeleteCharacter(id) }

func (s *CharacterService) ListByMovie(movieID model.ID) ([]model.Character, error) {
	if _, err := s.movies.GetMovie(movieID); err != nil {
		return nil, err
	}
	return s.characters.ListCharactersByMovie(movieID)
}
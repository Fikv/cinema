package service

import (
	"errors"
	"strings"

	"cinema/internal/model"
	"cinema/internal/store"
)

var (
	ErrValidation = errors.New("validation error")
	ErrConflict   = errors.New("conflict")
)

type MovieService struct{ m store.MovieStore }

func NewMovieService(m store.MovieStore) *MovieService { return &MovieService{m: m} }

func (s *MovieService) Create(title string, year int) (model.Movie, error) {
	title = strings.TrimSpace(title)
	if title == "" || year <= 1800 {
		return model.Movie{}, ErrValidation
	}
	if ex, ok, _ := s.m.FindMovieByTitleYear(title, year); ok {
		_ = ex
		return model.Movie{}, ErrConflict
	}
	return s.m.CreateMovie(model.Movie{Title: title, Year: year})
}

func (s *MovieService) Get(id model.ID) (model.Movie, error)   { return s.m.GetMovie(id) }
func (s *MovieService) List() ([]model.Movie, error)           { return s.m.ListMovies() }
func (s *MovieService) Delete(id model.ID) error               { return s.m.DeleteMovie(id) }
func (s *MovieService) Update(id model.ID, title string, year int) (model.Movie, error) {
	title = strings.TrimSpace(title)
	if title == "" || year <= 1800 {
		return model.Movie{}, ErrValidation
	}
	if found, ok, _ := s.m.FindMovieByTitleYear(title, year); ok && found.ID != id {
		return model.Movie{}, ErrConflict
	}
	return s.m.UpdateMovie(model.Movie{ID: id, Title: title, Year: year})
}
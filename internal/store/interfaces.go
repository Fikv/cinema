package store

import "cinema/internal/model"

type MovieStore interface {
	CreateMovie(m model.Movie) (model.Movie, error)
	GetMovie(id model.ID) (model.Movie, error)
	UpdateMovie(m model.Movie) (model.Movie, error)
	DeleteMovie(id model.ID) error
	ListMovies() ([]model.Movie, error)

	FindMovieByTitleYear(title string, year int) (model.Movie, bool, error)
}

type CharacterStore interface {
	CreateCharacter(c model.Character) (model.Character, error)
	GetCharacter(id model.ID) (model.Character, error)
	UpdateCharacter(c model.Character) (model.Character, error)
	DeleteCharacter(id model.ID) error
	ListCharactersByMovie(movieID model.ID) ([]model.Character, error)

	FindCharacterByMovieAndName(movieID model.ID, name string) (model.Character, bool, error)
}
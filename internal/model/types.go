package model

type ID = int64

type Movie struct {
	ID    ID
	Title string
	Year  int
}

type Character struct {
	ID      ID
	MovieID ID
	Name    string
}
package service

import (
	"testing"

	"github.com/stretchr/testify/require"
	"cinema/internal/store"
)

func TestMovieCRUD(t *testing.T) {
	mem := store.NewMemoryStore()
	svc := NewMovieService(mem)

	m, err := svc.Create("The Matrix", 1999)
	require.NoError(t, err)
	require.NotZero(t, m.ID)

	_, err = svc.Create("The Matrix", 1999)
	require.ErrorIs(t, err, ErrConflict)

	all, err := svc.List()
	require.NoError(t, err)
	require.Len(t, all, 1)

	upd, err := svc.Update(m.ID, "Matrix", 1999)
	require.NoError(t, err)
	require.Equal(t, "Matrix", upd.Title)

	require.NoError(t, svc.Delete(m.ID))
	_, err = svc.Get(m.ID)
	require.Error(t, err)
}
package service

import (
	"testing"

	"cinema/internal/store"
	"github.com/stretchr/testify/require"
)

func TestCharacterCRUD(t *testing.T) {
	mem := store.NewMemoryStore()
	movieSvc := NewMovieService(mem)
	charSvc := NewCharacterService(mem, mem)

	m, _ := movieSvc.Create("Inception", 2010)

	c1, err := charSvc.Create(m.ID, "Cobb")
	require.NoError(t, err)
	require.NotZero(t, c1.ID)

	_, err = charSvc.Create(m.ID, "Cobb")
	require.ErrorIs(t, err, ErrConflict)

	list, err := charSvc.ListByMovie(m.ID)
	require.NoError(t, err)
	require.Len(t, list, 1)

	upd, err := charSvc.Update(c1.ID, "Dominick Cobb")
	require.NoError(t, err)
	require.Equal(t, "Dominick Cobb", upd.Name)

	require.NoError(t, charSvc.Delete(c1.ID))
	list, _ = charSvc.ListByMovie(m.ID)
	require.Len(t, list, 0)
}

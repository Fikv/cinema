package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/labstack/echo/v4"

	"cinema/internal/model"
	"cinema/internal/service"
	"cinema/internal/store"
)

type Handler struct {
	Movies *service.MovieService
	Chars  *service.CharacterService
	HTTP   *http.Client 
}

func RegisterEcho(e *echo.Echo, movies *service.MovieService, chars *service.CharacterService) {
	h := &Handler{
		Movies: movies,
		Chars:  chars,
		HTTP:   &http.Client{},
	}
	RegisterHandlers(e, h)
}


func (h *Handler) ListMovies(c echo.Context) error {
	items, err := h.Movies.List()
	if err != nil {
		return httpErr(c, err)
	}
	return c.JSON(http.StatusOK, items)
}

func (h *Handler) CreateMovie(c echo.Context) error {
	var req CreateMovieRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, errorObj("invalid json"))
	}
	m, err := h.Movies.Create(strings.TrimSpace(req.Title), int(req.Year))
	if err != nil {
		return httpErr(c, err)
	}
	return c.JSON(http.StatusCreated, m)
}

func (h *Handler) GetMovie(c echo.Context, id int64) error {
	m, err := h.Movies.Get(model.ID(id))
	if err != nil {
		return httpErr(c, err)
	}
	return c.JSON(http.StatusOK, m)
}

func (h *Handler) UpdateMovie(c echo.Context, id int64) error {
	var req UpdateMovieRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, errorObj("invalid json"))
	}
	m, err := h.Movies.Update(model.ID(id), strings.TrimSpace(req.Title), int(req.Year))
	if err != nil {
		return httpErr(c, err)
	}
	return c.JSON(http.StatusOK, m)
}

func (h *Handler) DeleteMovie(c echo.Context, id int64) error {
	if err := h.Movies.Delete(model.ID(id)); err != nil {
		return httpErr(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}


func (h *Handler) ListCharactersByMovie(c echo.Context, id int64) error {
	cs, err := h.Chars.ListByMovie(model.ID(id))
	if err != nil {
		return httpErr(c, err)
	}
	return c.JSON(http.StatusOK, cs)
}

func (h *Handler) CreateCharacter(c echo.Context, id int64) error {
	var req CreateCharacterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, errorObj("invalid json"))
	}
	name := strings.TrimSpace(req.Name)

	movie, err := h.Movies.Get(model.ID(id))
	if err != nil {
		return httpErr(c, err)
	}
	if isStarWars(movie.Title) {
		ok, swerr := h.checkSWAPICharacter(c.Request().Context(), name)
		if swerr != nil {
			return c.JSON(http.StatusBadRequest, errorObj(fmt.Sprintf("swapi check failed: %v", swerr)))
		}
		if !ok {
			return c.JSON(http.StatusBadRequest, errorObj("character not found in SWAPI"))
		}
	}

	ch, err := h.Chars.Create(model.ID(id), name)
	if err != nil {
		return httpErr(c, err)
	}
	return c.JSON(http.StatusCreated, ch)
}

func (h *Handler) GetCharacter(c echo.Context, id int64) error {
	ch, err := h.Chars.Get(model.ID(id))
	if err != nil {
		return httpErr(c, err)
	}
	return c.JSON(http.StatusOK, ch)
}

func (h *Handler) UpdateCharacter(c echo.Context, id int64) error {
	var req UpdateCharacterRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, errorObj("invalid json"))
	}
	ch, err := h.Chars.Update(model.ID(id), strings.TrimSpace(req.Name))
	if err != nil {
		return httpErr(c, err)
	}
	return c.JSON(http.StatusOK, ch)
}

func (h *Handler) DeleteCharacter(c echo.Context, id int64) error {
	if err := h.Chars.Delete(model.ID(id)); err != nil {
		return httpErr(c, err)
	}
	return c.NoContent(http.StatusNoContent)
}


func isStarWars(title string) bool {
	t := strings.TrimSpace(strings.ToLower(title))
	return t == "star wars" || strings.HasPrefix(t, "star wars:")
}

func (h *Handler) checkSWAPICharacter(ctx context.Context, name string) (bool, error) {
	if name == "" {
		return false, nil
	}
	u := "https://swapi.dev/api/people/?search=" + url.QueryEscape(name)
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)

	resp, err := h.HTTP.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return false, fmt.Errorf("swapi status %d: %s", resp.StatusCode, string(b))
	}

	var payload struct {
		Count   int `json:"count"`
		Results []struct {
			Name string `json:"name"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false, err
	}

	nameLower := strings.ToLower(strings.TrimSpace(name))
	for _, r := range payload.Results {
		if strings.ToLower(strings.TrimSpace(r.Name)) == nameLower {
			return true, nil
		}
	}
	return false, nil
}

func httpErr(c echo.Context, err error) error {
	switch {
	case errors.Is(err, store.ErrNotFound):
		return c.JSON(http.StatusNotFound, errorObj("not found"))
	case errors.Is(err, service.ErrConflict):
		return c.JSON(http.StatusConflict, errorObj("conflict"))
	case errors.Is(err, service.ErrValidation):
		return c.JSON(http.StatusBadRequest, errorObj("validation error"))
	default:
		return c.JSON(http.StatusInternalServerError, errorObj("internal error"))
	}
}

func errorObj(msg string) map[string]string { return map[string]string{"error": msg} }
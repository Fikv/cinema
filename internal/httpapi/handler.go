package httpapi

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	api "cinema/internal/httpgenapi"
	"cinema/internal/model"
	"cinema/internal/service"
	"cinema/internal/store"
	"net/http"
    "cinema/internal/pki"

	"github.com/go-resty/resty/v2"
)


type Handler struct {
	Movies *service.MovieService
	Chars  *service.CharacterService
	HTTP   *resty.Client
	PKI    *pki.Manager 
}


func (h *Handler) ListMovies(ctx context.Context, _ api.ListMoviesRequestObject) (api.ListMoviesResponseObject, error) {
	ms, err := h.Movies.List()
	if err != nil {
		return api.ListMovies200JSONResponse([]api.Movie{}), nil
	}
	return api.ListMovies200JSONResponse(toAPIMovies(ms)), nil
}

func (h *Handler) CreateMovie(ctx context.Context, req api.CreateMovieRequestObject) (api.CreateMovieResponseObject, error) {
	if req.Body == nil {
		return api.CreateMovie400JSONResponse{
			BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "invalid json"}),
		}, nil
	}
	title := strings.TrimSpace(req.Body.Title)
	year := int(req.Body.Year)

	m, err := h.Movies.Create(title, year)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrConflict):
			return api.CreateMovie409JSONResponse{
				ConflictJSONResponse: api.ConflictJSONResponse(api.Error{Error: "conflict"}),
			}, nil
		case errors.Is(err, service.ErrValidation):
			return api.CreateMovie400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "validation error"}),
			}, nil
		default:
			return api.CreateMovie400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "bad request"}),
			}, nil
		}
	}
	return api.CreateMovie201JSONResponse(toAPIMovie(m)), nil
}

func (h *Handler) GetMovie(ctx context.Context, req api.GetMovieRequestObject) (api.GetMovieResponseObject, error) {
	m, err := h.Movies.Get(model.ID(req.Id))
	if err != nil {
		return api.GetMovie404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
		}, nil
	}
	return api.GetMovie200JSONResponse(toAPIMovie(m)), nil
}

func (h *Handler) UpdateMovie(ctx context.Context, req api.UpdateMovieRequestObject) (api.UpdateMovieResponseObject, error) {
	if req.Body == nil {
		return api.UpdateMovie400JSONResponse{
			BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "invalid json"}),
		}, nil
	}
	title := strings.TrimSpace(req.Body.Title)
	year := int(req.Body.Year)

	m, err := h.Movies.Update(model.ID(req.Id), title, year)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return api.UpdateMovie404JSONResponse{
				NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
			}, nil
		case errors.Is(err, service.ErrConflict):
			return api.UpdateMovie409JSONResponse{
				ConflictJSONResponse: api.ConflictJSONResponse(api.Error{Error: "conflict"}),
			}, nil
		case errors.Is(err, service.ErrValidation):
			return api.UpdateMovie400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "validation error"}),
			}, nil
		default:
			return api.UpdateMovie400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "bad request"}),
			}, nil
		}
	}
	return api.UpdateMovie200JSONResponse(toAPIMovie(m)), nil
}

func (h *Handler) DeleteMovie(ctx context.Context, req api.DeleteMovieRequestObject) (api.DeleteMovieResponseObject, error) {
	if err := h.Movies.Delete(model.ID(req.Id)); err != nil {
		return api.DeleteMovie404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
		}, nil
	}
	return api.DeleteMovie204Response{}, nil
}

func (h *Handler) ListCharactersByMovie(ctx context.Context, req api.ListCharactersByMovieRequestObject) (api.ListCharactersByMovieResponseObject, error) {
	cs, err := h.Chars.ListByMovie(model.ID(req.Id))
	if err != nil {
		return api.ListCharactersByMovie404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
		}, nil
	}
	return api.ListCharactersByMovie200JSONResponse(toAPICharacters(cs)), nil
}

func (h *Handler) CreateCharacter(ctx context.Context, req api.CreateCharacterRequestObject) (api.CreateCharacterResponseObject, error) {
	if req.Body == nil {
		return api.CreateCharacter400JSONResponse{
			BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "invalid json"}),
		}, nil
	}
	name := strings.TrimSpace(req.Body.Name)
	movieID := model.ID(req.Id)

	swapiCh := h.checkSWAPICharacterAsync(ctx, name)

	mv, err := h.Movies.Get(movieID)
	if err != nil {
		return api.CreateCharacter404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
		}, nil
	}

	if isStarWars(mv.Title) {
		select {
		case r := <-swapiCh:
			if r.err != nil {
				return api.CreateCharacter400JSONResponse{
					BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: fmt.Sprintf("swapi check failed: %v", r.err)}),
				}, nil
			}
			if !r.ok {
				return api.CreateCharacter400JSONResponse{
					BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "character not found in SWAPI"}),
				}, nil
			}
		case <-ctx.Done():
			return api.CreateCharacter400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "request canceled"}),
			}, nil
		case <-time.After(3 * time.Second):
			return api.CreateCharacter400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "swapi timeout"}),
			}, nil
		}
	}

	ch, err := h.Chars.Create(movieID, name)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return api.CreateCharacter404JSONResponse{
				NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
			}, nil
		case errors.Is(err, service.ErrConflict):
			return api.CreateCharacter409JSONResponse{
				ConflictJSONResponse: api.ConflictJSONResponse(api.Error{Error: "conflict"}),
			}, nil
		case errors.Is(err, service.ErrValidation):
			return api.CreateCharacter400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "validation error"}),
			}, nil
		default:
			return api.CreateCharacter400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "bad request"}),
			}, nil
		}
	}

	return api.CreateCharacter201JSONResponse(toAPICharacter(ch)), nil
}

func (h *Handler) GetCharacter(ctx context.Context, req api.GetCharacterRequestObject) (api.GetCharacterResponseObject, error) {
	ch, err := h.Chars.Get(model.ID(req.Id))
	if err != nil {
		return api.GetCharacter404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
		}, nil
	}
	return api.GetCharacter200JSONResponse(toAPICharacter(ch)), nil
}

func (h *Handler) UpdateCharacter(ctx context.Context, req api.UpdateCharacterRequestObject) (api.UpdateCharacterResponseObject, error) {
	if req.Body == nil {
		return api.UpdateCharacter400JSONResponse{
			BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "invalid json"}),
		}, nil
	}
	ch, err := h.Chars.Update(model.ID(req.Id), strings.TrimSpace(req.Body.Name))
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			return api.UpdateCharacter404JSONResponse{
				NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
			}, nil
		case errors.Is(err, service.ErrConflict):
			return api.UpdateCharacter409JSONResponse{
				ConflictJSONResponse: api.ConflictJSONResponse(api.Error{Error: "conflict"}),
			}, nil
		case errors.Is(err, service.ErrValidation):
			return api.UpdateCharacter400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "validation error"}),
			}, nil
		default:
			return api.UpdateCharacter400JSONResponse{
				BadRequestJSONResponse: api.BadRequestJSONResponse(api.Error{Error: "bad request"}),
			}, nil
		}
	}
	return api.UpdateCharacter200JSONResponse(toAPICharacter(ch)), nil
}

func (h *Handler) DeleteCharacter(ctx context.Context, req api.DeleteCharacterRequestObject) (api.DeleteCharacterResponseObject, error) {
	if err := h.Chars.Delete(model.ID(req.Id)); err != nil {
		return api.DeleteCharacter404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
		}, nil
	}
	return api.DeleteCharacter204Response{}, nil
}


type swapiResult struct {
	ok  bool
	err error
}

func (h *Handler) checkSWAPICharacterAsync(ctx context.Context, name string) <-chan swapiResult {
	out := make(chan swapiResult, 1) 
	go func() {
		defer close(out)
		if strings.TrimSpace(name) == "" {
			out <- swapiResult{ok: false, err: nil}
			return
		}
		var payload struct {
			Count   int `json:"count"`
			Results []struct{ Name string `json:"name"` } `json:"results"`
		}
		resp, err := h.HTTP.R().
			SetContext(ctx).
			SetQueryParam("search", name).
			SetResult(&payload).
			Get("/api/people/")
		if err != nil {
			out <- swapiResult{ok: false, err: err}
			return
		}
		if resp.IsError() {
			out <- swapiResult{ok: false, err: fmt.Errorf("swapi status %d: %s", resp.StatusCode(), resp.String())}
			return
		}
		target := strings.ToLower(strings.TrimSpace(name))
		for _, r := range payload.Results {
			if strings.ToLower(strings.TrimSpace(r.Name)) == target {
				out <- swapiResult{ok: true, err: nil}
				return
			}
		}
		out <- swapiResult{ok: false, err: nil}
	}()
	return out
}

func (h *Handler) GetMovieCert(ctx context.Context, req api.GetMovieCertRequestObject) (api.GetMovieCertResponseObject, error) {
	m, err := h.Movies.Get(model.ID(req.Id))
	if err != nil {
		return api.GetMovieCert404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
		}, nil
	}
	pemBytes, err := h.PKI.EnsureMovieCert(int64(m.ID), m.Title)
	if err != nil {
		return api.GetMovieCert404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "cannot issue cert"}),
		}, nil
	}
	return api.GetMovieCert200ApplicationXPemFileResponse(string(pemBytes)), nil
}

func (h *Handler) GetCharacterCert(ctx context.Context, req api.GetCharacterCertRequestObject) (api.GetCharacterCertResponseObject, error) {
	ch, err := h.Chars.Get(model.ID(req.Id))
	if err != nil {
		return api.GetCharacterCert404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "not found"}),
		}, nil
	}
	mv, err := h.Movies.Get(ch.MovieID)
	if err != nil {
		return api.GetCharacterCert404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "movie not found"}),
		}, nil
	}
	pemBytes, err := h.PKI.EnsureCharacterCert(int64(ch.ID), int64(mv.ID), ch.Name)
	if err != nil {
		return api.GetCharacterCert404JSONResponse{
			NotFoundJSONResponse: api.NotFoundJSONResponse(api.Error{Error: "cannot issue cert"}),
		}, nil
	}
	return api.GetCharacterCert200ApplicationXPemFileResponse(string(pemBytes)), nil
}



func toAPIMovie(m model.Movie) api.Movie {
	return api.Movie{
		Id:    int64(m.ID),
		Title: m.Title,
		Year:  int32(m.Year),
	}
}

func toAPIMovies(ms []model.Movie) []api.Movie {
	out := make([]api.Movie, 0, len(ms))
	for _, m := range ms {
		out = append(out, toAPIMovie(m))
	}
	return out
}

func toAPICharacter(c model.Character) api.Character {
	return api.Character{
		Id:      int64(c.ID),
		MovieId: int64(c.MovieID),
		Name:    c.Name,
	}
}

func toAPICharacters(cs []model.Character) []api.Character {
	out := make([]api.Character, 0, len(cs))
	for _, c := range cs {
		out = append(out, toAPICharacter(c))
	}
	return out
}

func isStarWars(title string) bool {
	t := strings.TrimSpace(strings.ToLower(title))
	return t == "star wars" || strings.HasPrefix(t, "star wars:")
}

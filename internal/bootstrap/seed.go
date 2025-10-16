package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"cinema/internal/model"
	"cinema/internal/service"
	"cinema/internal/store"
)

type SeedMovie struct {
	Title      string
	Year       int
	Characters []string
}

func DefaultData() []SeedMovie {
	return []SeedMovie{
		{Title: "Star Wars", Year: 1977, Characters: []string{
			"Luke Skywalker", "Han Solo", "Leia Organa",
		}},
		{Title: "The Matrix", Year: 1999, Characters: []string{
			"Neo", "Trinity", "Morpheus",
		}},
		{Title: "Inception", Year: 2010, Characters: []string{
			"Cobb", "Ariadne", "Arthur",
		}},
	}
}


func Seed(ctx context.Context, movies *service.MovieService, chars *service.CharacterService, data []SeedMovie, concurrency int) error {
	if concurrency < 1 {
		concurrency = 1
	}
	sem := make(chan struct{}, concurrency) 
	errs := make(chan error, len(data)*4)   
	var wg sync.WaitGroup

	for _, sm := range data {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case sem <- struct{}{}:
		}

		wg.Add(1)
		sm := sm 
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			m, err := movies.Create(strings.TrimSpace(sm.Title), sm.Year)
			if err != nil {
				if !errors.Is(err, service.ErrConflict) {
					errs <- fmt.Errorf("seed movie %q: %w", sm.Title, err)
					return
				}
				
				list, lerr := movies.List()
				if lerr != nil {
					errs <- fmt.Errorf("list after conflict %q: %w", sm.Title, lerr)
					return
				}
				found := false
				for _, it := range list {
					if strings.EqualFold(it.Title, sm.Title) && it.Year == sm.Year {
						m = it
						found = true
						break
					}
				}
				if !found {
					errs <- fmt.Errorf("movie conflict but not found later: %q", sm.Title)
					return
				}
			}

			var wc sync.WaitGroup
			for _, name := range sm.Characters {
				select {
				case <-ctx.Done():
					errs <- ctx.Err()
					return
				case sem <- struct{}{}:
				}

				wc.Add(1)
				name := name
				go func(mid model.ID, nm string) {
					defer wc.Done()
					defer func() { <-sem }()

					if _, err := chars.Create(mid, strings.TrimSpace(nm)); err != nil && !errors.Is(err, service.ErrConflict) {
						if !errors.Is(err, store.ErrNotFound) {
							errs <- fmt.Errorf("seed character %q in %d: %w", nm, mid, err)
						}
					}
				}(m.ID, name)
			}
			wc.Wait()
		}()
	}

	wg.Wait()
	close(errs)

	var combined []string
	for e := range errs {
		if e != nil {
			combined = append(combined, e.Error())
		}
	}
	if len(combined) > 0 {
		return fmt.Errorf("seed errors (%d): %s", len(combined), strings.Join(combined, "; "))
	}
	return nil
}

func SeedWithTimeout(parent context.Context, movies *service.MovieService, chars *service.CharacterService, data []SeedMovie, concurrency int, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	return Seed(ctx, movies, chars, data, concurrency)
}
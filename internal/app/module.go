package di

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/fx"

	api "cinema/internal/httpgenapi"
	"cinema/internal/httpapi"
	"cinema/internal/service"
	"cinema/internal/store"
	"cinema/internal/bootstrap"
	"cinema/internal/pki"
)


type Config struct {
	Port      string
	SwapiBase string
	Seed      bool
	SeedTimeout time.Duration
	SeedConc    int
	CAKeyPath  string
    CACertPath string
}

func NewConfig() *Config {
	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	sw := os.Getenv("SWAPI_BASE")
	if sw == "" { sw = "https://swapi.dev" }

	seed := os.Getenv("SEED") != "0" 
	return &Config{
		Port:        port,
		SwapiBase:   sw,
		Seed:        seed,
		SeedTimeout: 5 * time.Second,
		SeedConc:    4,
		CACertPath: os.Getenv("CA_CERT_PATH"),
        CAKeyPath:  os.Getenv("CA_KEY_PATH"),
	}
}


func NewEcho() *echo.Echo {
	e := echo.New()
	e.Pre(middleware.RemoveTrailingSlash())
	e.Use(
		middleware.Recover(),
		middleware.Logger(),
		middleware.Secure(),
		middleware.RequestID(),
	)
	return e
}


func NewMemoryStore() *store.MemoryStore { return store.NewMemoryStore() }

func NewMovieService(mem *store.MemoryStore) *service.MovieService {
	return service.NewMovieService(mem)
}

func NewCharacterService(mem *store.MemoryStore) *service.CharacterService {
	return service.NewCharacterService(mem, mem)
}


func NewResty(cfg *Config) *resty.Client {
	return resty.New().
		SetBaseURL(cfg.SwapiBase).
		SetTimeout(3 * time.Second).
		SetRetryCount(1)
}


func NewHandler(
    ms *service.MovieService,
    cs *service.CharacterService,
    rc *resty.Client,
    pk *pki.Manager,
) *httpapi.Handler {
    return &httpapi.Handler{
        Movies: ms,
        Chars:  cs,
        HTTP:   rc,
        PKI:    pk,
    }
}

func RegisterRoutes(e *echo.Echo, h *httpapi.Handler) {
	strict := api.NewStrictHandler(h, nil)
	api.RegisterHandlers(e, strict)
}

func RunServer(lc fx.Lifecycle, e *echo.Echo, cfg *Config) {
	addr := ":" + cfg.Port
	srv := &http.Server{
		Addr:         addr,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := e.StartServer(srv); err != nil && err != http.ErrServerClosed {
					e.Logger.Fatalf("server error: %v", err)
				}
			}()
			e.Logger.Printf("Cinema API listening on %s", addr)
			return nil
		},
		OnStop: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
			defer cancel()
			return e.Shutdown(ctx)
		},
	})
}

func NewPKI(cfg *Config) (*pki.Manager, error) {
    certPEM, err := os.ReadFile(cfg.CACertPath)
    if err != nil { return nil, fmt.Errorf("read CA cert: %w", err) }
    keyPEM, err := os.ReadFile(cfg.CAKeyPath)
    if err != nil { return nil, fmt.Errorf("read CA key: %w", err) }
    return pki.NewManager(certPEM, keyPEM)
}

func RunSeed(lc fx.Lifecycle, cfg *Config, ms *service.MovieService, cs *service.CharacterService) {
	if !cfg.Seed {
		return
	}
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			seedCtx, cancel := context.WithTimeout(ctx, cfg.SeedTimeout)
			defer cancel()
			if err := bootstrap.Seed(seedCtx, ms, cs, bootstrap.DefaultData(), cfg.SeedConc); err != nil {
				fmt.Fprintf(os.Stderr, "seed warning: %v\n", err)
			}
			return nil
		},
	})
}

var Module = fx.Options(
	fx.Provide(
		NewConfig,
		NewEcho,
		NewMemoryStore,
		NewMovieService,
		NewCharacterService,
		NewResty,
		NewHandler,
		 NewPKI,
	),
	fx.Invoke(
		RegisterRoutes,
		RunServer,
		RunSeed,
	),
)

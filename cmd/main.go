package main

import (
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"cinema/internal/service"
	"cinema/internal/store"
	httpapi "cinema/internal/transport/http"
)

func main() {
	mem := store.NewMemoryStore()
	movieSvc := service.NewMovieService(mem)
	charSvc := service.NewCharacterService(mem, mem)

	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())

	httpapi.RegisterEcho(e, movieSvc, charSvc)

	addr := ":8080"
	log.Printf("listening on %s", addr)
	e.Logger.Fatal(e.Start(addr))
}
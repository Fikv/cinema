package main

import (
	"context"
	"log"
	"os"
	"time"

	"go.uber.org/fx"

	"cinema/internal/app"
)

/**
TODO 
CERTIFICATION 
K6 TEST 
MAKEFILE 
**/

func main() {
	app := fx.New(
		di.Module,
	)

	if err := app.Start(context.Background()); err != nil {
		log.Fatalf("start failed: %v", err)
	}
	<-app.Done()

	stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := app.Stop(stopCtx); err != nil {
		log.Printf("stop failed: %v", err)
	}
	_ = os.Stdout 
}

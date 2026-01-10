package main

import (
	"log"
	"os"

	"vault-service/internal/app"
)

func main() {
	a, err := app.NewApp(os.Getenv("CONFIG"))
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}
	a.Server.Start(a.Config.Server.Host, a.Config.Server.Port)
}

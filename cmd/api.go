package main

import (
	"log"

	application "github.com/kamil-koziol/goaturl/internal/app"
)

func main() {
	config := application.Config{
		Port: 3000,
	}

	app := application.Application{
		Config: config,
	}

	err := app.Run()
	if err != nil {
		log.Fatalf("failure during run: %v", err)
	}
}

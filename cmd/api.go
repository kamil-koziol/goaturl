package main

import (
	"fmt"
	"log"
	"net"

	application "github.com/kamil-koziol/goaturl/internal/app"
)

func main() {
	config := application.Config{
		Port: 3000,
	}

	app := application.Application{
		Config: config,
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", config.Port))
	if err != nil {
		log.Fatalf("failed to start listener: %v", err)
	}

	err = app.Run(listener)
	if err != nil {
		log.Fatalf("failure during run: %v", err)
	}
}

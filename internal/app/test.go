package application

import (
	"fmt"
	"net"
	"testing"
)

func createTestApplication(t *testing.T) (*Application, string) {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		panic(err)
	}

	config := Config{
		Port: listener.Addr().(*net.TCPAddr).Port,
	}

	app := Application{
		Config: config,
	}

	go app.Run(listener) // TODO: fix leaky goroutine
	return &app, fmt.Sprintf("http://localhost:%d", config.Port)
}

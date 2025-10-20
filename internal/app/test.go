package application

import (
	"fmt"
	"net"
	"strconv"
	"testing"
	"time"
)

func createTestApplication(t *testing.T) (*Application, string) {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		panic(err)
	}

	randomId := strconv.Itoa(int(time.Now().UnixNano()))

	config := Config{
		Port:     listener.Addr().(*net.TCPAddr).Port,
		MongoURI: randomId,
	}

	app := Application{
		Config: config,
	}

	go app.Run(listener)
	return &app, fmt.Sprintf("http://localhost:%d", config.Port)
}

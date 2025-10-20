package application

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/kamil-koziol/goaturl/internal/services"
	"github.com/kamil-koziol/goaturl/internal/store"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func createTestApplication(t *testing.T) (*Application, string) {
	listener, err := net.Listen("tcp", ":0")
	if err != nil {
		panic(err)
	}

	randomId := strconv.Itoa(int(time.Now().UnixNano()))

	config := Config{
		Port:     listener.Addr().(*net.TCPAddr).Port,
		MongoURI: "mongodb://localhost:27017/test" + randomId,
	}

	mongoClient, err := mongo.Connect(options.Client().ApplyURI(config.MongoURI))
	if err != nil {
		panic(err)
	}

	mongoURI, err := url.Parse(config.MongoURI)
	if err != nil {
		panic(err)
	}

	if mongoURI.Path == "" {
		log.Fatalf("please provide database")
	}

	db := mongoClient.Database(mongoURI.Path[1:])
	storage := store.NewStorage(db)

	app := Application{
		Config: config,
		Services: services.Services{
			URL: &services.DefaultUrlService{
				Storage: storage,
			},
		},
	}

	go app.Run(listener)
	return &app, fmt.Sprintf("http://localhost:%d", config.Port)
}

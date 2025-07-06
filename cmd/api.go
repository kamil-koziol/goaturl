package main

import (
	"context"
	"fmt"
	"log"
	"net"

	application "github.com/kamil-koziol/goaturl/internal/app"
	"github.com/kamil-koziol/goaturl/internal/services"
	"github.com/kamil-koziol/goaturl/internal/store"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	// TODO read this from env
	config := application.Config{
		Port:     3000,
		MongoURI: "mongodb://localhost/goaturl",
	}

	// Connect to DB
	mongoClient, err := mongo.Connect(options.Client().ApplyURI(config.MongoURI))
	if err != nil {
		panic(err)
	}
	defer func() {
		if err := mongoClient.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	db := mongoClient.Database("goaturl")
	storage := store.NewStorage(db)

	app := application.Application{
		Config: config,
		Services: services.Services{
			URL: &services.DefaultUrlService{
				Storage: storage,
			},
		},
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

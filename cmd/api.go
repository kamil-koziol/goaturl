package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"

	application "github.com/kamil-koziol/goaturl/internal/app"
	"github.com/kamil-koziol/goaturl/internal/services"
	"github.com/kamil-koziol/goaturl/internal/store"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func Env(name string, fallback string) string {
	val := os.Getenv(name)
	if val == "" {
		return fallback
	}

	return val
}

func EnvInt(name string, fallback int) int {
	val := os.Getenv(name)
	if val == "" {
		return fallback
	}

	intVal, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}

	return intVal
}

func main() {
	// TODO read this from env
	config := application.Config{
		Port:     EnvInt("PORT", 3000),
		MongoURI: Env("MONGO_URI", "mongodb://localhost:27017/goaturl"),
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

	mongoURI, err := url.Parse(config.MongoURI)
	if err != nil {
		panic(err)
	}

	if mongoURI.Path == "" {
		log.Fatalf("please provide database")
	}

	db := mongoClient.Database(mongoURI.Path[1:])
	storage := store.NewStorage(db)

	app := application.Application{
		Config: config,
		Services: services.Services{
			URL: &services.DefaultUrlService{
				Storage: storage,
			},
		},
	}

	address := fmt.Sprintf(":%d", config.Port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("failed to start listener: %v", err)
	}

	log.Printf("Starting at: %s", address)

	err = app.Run(listener)
	if err != nil {
		log.Fatalf("failure during run: %v", err)
	}
}

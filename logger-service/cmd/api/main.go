package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const webPort = "80"

type Config struct {
	Client *mongo.Client
}

func main() {
	log.Println("Starting logger service")

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://admin:password@mongo:27017"
	}

	client, err := mongo.Connect(context.Background(), options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatal("Cannot connect to MongoDB:", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("Cannot ping MongoDB:", err)
	}

	log.Println("Connected to MongoDB!")

	if err := startRPC(client); err != nil {
		log.Fatal(err)
	}
	if err := startGRPC(client); err != nil {
		log.Fatal(err)
	}

	app := Config{Client: client}

	log.Printf("Starting logger service on port %s", webPort)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", webPort),
		Handler: app.routes(),
	}

	err = srv.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}
}

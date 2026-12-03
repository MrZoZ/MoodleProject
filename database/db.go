package database

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

var Collection *mongo.Collection

// Default connection (running with `go run .` on your machine)
const defaultConnectionString = "mongodb://localhost:27017"

// Function made to connect to the mongodb (Modern One form online)
func Connect() {

	// In Docker, MONGO_URI points to the mongo container
	connectionString := os.Getenv("MONGO_URI")
	if connectionString == "" {
		connectionString = defaultConnectionString
	}

	// Make Context + Deadline
	databasectx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Create a client + Coonect To db
	client, err := mongo.Connect(options.Client().ApplyURI(connectionString))

	if err != nil {
		log.Fatal(err)
	}

	// Check if db is reacheable + Read Primary mongdb setz
	if err := client.Ping(databasectx, readpref.Primary()); err != nil {
		log.Fatalf("cannot reach MongoDB at %s: %v", connectionString, err)
	}

	// Select dbname + Table
	Collection = client.Database("coursedb").Collection("Courses")
}

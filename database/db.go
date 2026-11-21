package database

import (
	"log"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var Collection *mongo.Collection

const connectionString = "mongodb://localhost:27017"

func Connect() {

	client, err := mongo.Connect(options.Client().ApplyURI(connectionString)) // connect on this port

	if err != nil {
		log.Fatal(err)
	}
	Collection = client.Database("coursedb").Collection("Courses")
}

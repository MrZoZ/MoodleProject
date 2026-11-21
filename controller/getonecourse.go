package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func GetOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get on course")
	w.Header().Set("Content-Type", "application/json")

	// grab id from request
	params := mux.Vars(r)

	// loop all over courses
	id, err := bson.ObjectIDFromHex(params["id"])

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Database Error")
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Invalid Course id")
	}

	var course model.Course

	err = database.Collection.FindOne(context.TODO(), bson.M{"_id": id}).Decode(&course)

	if err == mongo.ErrNoDocuments {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode("No Course with ")
		return
	}
	json.NewEncoder(w).Encode(course)
}

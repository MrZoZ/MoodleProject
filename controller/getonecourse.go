package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func GetOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// grab id from request
	params := mux.Vars(r)

	// loop all over courses
	id, err := bson.ObjectIDFromHex(params["id"])

	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode("Invalid course id")
		return
	}

	var course model.Course

	err = database.Collection.FindOne(r.Context(), bson.M{"_id": id}).Decode(&course)

	if errors.Is(err, mongo.ErrNoDocuments) {
		w.WriteHeader(http.StatusNotFound) // 404
		json.NewEncoder(w).Encode("no course")
		return
	}

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError) // 500
		json.NewEncoder(w).Encode("Database Error")
		return
	}

	json.NewEncoder(w).Encode(course)
}

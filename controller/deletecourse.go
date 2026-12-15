package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func DeleteOneCourse(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	id, err := bson.ObjectIDFromHex(params["id"])

	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode("Invalid course id")
		return

	}

	// Check if user have access or Missing
	if _, ok := getCourseIfAllowed(w, r, id); !ok {
		return
	}

	result, err := database.Collection.DeleteOne(context.TODO(), bson.M{"_id": id})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError) // 500
		json.NewEncoder(w).Encode("Database Error")
		return

	}

	if result.DeletedCount == 0 {
		w.WriteHeader(http.StatusNotFound) // 404
		json.NewEncoder(w).Encode("no course")
		return
	}

	json.NewEncoder(w).Encode("Course deleted")

}

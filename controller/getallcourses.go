package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func GetAllCourses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// coursedb -> courses
	cursor, err := database.Collection.Find(context.TODO(), bson.M{})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Database Error")
		return
	}

	courses := make([]model.Course, 0)
	//coruses := []model.course
	// can only rotate 1 time
	if err := cursor.All(context.TODO(), &courses); err != nil {

		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Datbase Error")
		return

	}
	json.NewEncoder(w).Encode(courses)
}

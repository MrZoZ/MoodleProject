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
)

func UpdateOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("update 1 course")
	w.Header().Set("Content-Type", "application/json")

	// grab id from request
	params := mux.Vars(r)

	// loop until we reach the id, remove it, then add the updated one

	id, err := bson.ObjectIDFromHex(params["id"])

	if err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode("Invalid course id")
		return
	}

	// read the new data from the request body
	var course model.Course

	if err := json.NewDecoder(r.Body).Decode(&course); err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode("Invalid body")
		return

	}

	update := bson.M{"$set": bson.M{

		"coursename": course.CourseName,
		"price":      course.CorusePrice,
		"author":     course.Author,
	}}

	result, err := database.Collection.UpdateOne(context.TODO(), bson.M{"_id": id}, update)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError) // 500
		json.NewEncoder(w).Encode("Database Error")
		return
	}

	if result.MatchedCount == 0 {
		w.WriteHeader(http.StatusNotFound) // 404
		json.NewEncoder(w).Encode("no course")
		return
	}

	course.CourseId = id
	json.NewEncoder(w).Encode(course)

}

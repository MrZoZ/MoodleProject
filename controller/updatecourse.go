package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func UpdateOneCourse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// grab id from request
	params := mux.Vars(r)

	// Parse the course ID from the route parameter
	id, err := bson.ObjectIDFromHex(params["id"])

	if err != nil {
		w.WriteHeader(http.StatusBadRequest) 
		json.NewEncoder(w).Encode("Invalid course id")
		return
	}

	// 404 if missing, 403 if it is not the user's course
	existing, ok := getCourseIfAllowed(w, r, id)
	if !ok {
		return
	}

	// read the new data from the request body
	var course model.Course

	if err := json.NewDecoder(r.Body).Decode(&course); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode("Invalid body")
		return

	}

	update := bson.M{"$set": bson.M{

		"coursename": course.CourseName,
		"price":      course.CoursePrice,
		"author":     course.Author,
	}}

	result, err := database.Collection.UpdateOne(context.TODO(), bson.M{"_id": id}, update)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Database Error")
		return
	}

	if result.MatchedCount == 0 {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode("no course")
		return
	}

	course.CourseId = id
	course.OwnerID = existing.OwnerID // the owner never changes
	json.NewEncoder(w).Encode(course)

}

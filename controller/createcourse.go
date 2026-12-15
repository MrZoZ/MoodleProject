package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/middleware"
	"github.com/MrZoz/mymodules/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func CreateOneCourse(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	// what if : Body is empty
	if r.Body == nil {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode("Send Data Please")
		return
	}

	// What if : Body is malformed JSON
	var course model.Course
	if err := json.NewDecoder(r.Body).Decode(&course); err != nil {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode("Invalid body")
		return
	}

	// What if : Body is {}
	if course.IsEmpty() {
		w.WriteHeader(http.StatusBadRequest) // 400
		json.NewEncoder(w).Encode("Send Data Por favor")
		return
	}

	// The owner is always the logged in user, whatever the client sent
	currentUser, ok := middleware.GetClaims(r)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Missing user info")
		return
	}
	course.OwnerID = currentUser.Subject

	count, err := database.Collection.CountDocuments(context.TODO(), bson.M{"coursename": course.CourseName})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Database Error")
		return
	}

	if count > 0 {
		w.WriteHeader(http.StatusConflict)
		json.NewEncoder(w).Encode("Course Already here")
		return

	}

	result, err := database.Collection.InsertOne(context.TODO(), course)

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Could not save course")
		return
	}

	id, ok := result.InsertedID.(bson.ObjectID)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError) // 500
		json.NewEncoder(w).Encode("Could not read new course id")
		return
	}

	course.CourseId = id
	w.WriteHeader(http.StatusCreated) // 201
	json.NewEncoder(w).Encode(course)

}

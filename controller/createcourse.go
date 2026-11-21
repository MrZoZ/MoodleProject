package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func CreateOneCourse(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	// what if : Body is empty
	if r.Body == nil {
		json.NewEncoder(w).Encode("Send Data Please")
		return
	}

	// What if : Body is {}
	var course model.Course
	_ = json.NewDecoder(r.Body).Decode(&course)

	if course.IsEmpty() {
		json.NewEncoder(w).Encode("Send Data polfa pore")
		return
	}

	//todo Check if data is not a duplciate:
	count, err := database.Collection.CountDocuments(context.TODO(), bson.M{"coursename": course.CourseName})

	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Datbase Error")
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

	course.CourseId = result.InsertedID.(bson.ObjectID)
	json.NewEncoder(w).Encode(course)

}

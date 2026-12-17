package controller

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/middleware"
	"github.com/MrZoz/mymodules/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

// Loads the course and checks if user can change it.
func getCourseIfAllowed(w http.ResponseWriter, r *http.Request, id bson.ObjectID) (*model.Course, bool) {

	// The route must use (AllUsers or AdminOnly)
	currentUser, ok := middleware.GetClaims(r)

	// Checks the user claims were not saved in the request
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Missing user info")
		return nil, false
	}

	var course model.Course //object habola from habola class     type M map[string]any
	err := database.Collection.FindOne(r.Context(), bson.M{"_id": id}).Decode(&course)

	// Checks no course was found with this id
	if errors.Is(err, mongo.ErrNoDocuments) {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode("no course")
		return nil, false
	}

	// Checks any other database error
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("Database Error")
		return nil, false
	}

	// Checks course Ownership to user
	if !currentUser.CanModify(&course) {
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode("you can only change your own courses")
		return nil, false
	}

	return &course, true
}

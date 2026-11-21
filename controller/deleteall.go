package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func DeleteAllCourses(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	// bson.M{} is an empty filter = match every document
	result, err := database.Collection.DeleteMany(context.TODO(), bson.M{})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError) // 500
		json.NewEncoder(w).Encode("Database Error")
		return
	}

	// how many courses were deleted
	json.NewEncoder(w).Encode(result.DeletedCount)
}

package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Path File Dynamic
const CoursesavePath = "files/courses.json"

func Savecourse(path string) error {
	//Check for all
	cursor, err := database.Collection.Find(context.TODO(), bson.M{})
	if err != nil {
		return err
	}

	courses := make([]model.Course, 0)
	err = cursor.All(context.TODO(), &courses)
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(courses, "", "  ")
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(CoursesavePath, data, 0644)

}

func SaveCoursesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := Savecourse(CoursesavePath)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("could not save file")
		return
	}
	json.NewEncoder(w).Encode("saved to file")
}

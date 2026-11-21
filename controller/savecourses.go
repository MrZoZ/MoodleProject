package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"os"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func Savecourse(path string) error {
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

	return os.WriteFile(path, data, 0644)
}

func SaveCoursesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	err := Savecourse(`D:\Work\Courses\GoLang\practical\labs\25buildapi\files\courses.json`)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode("could not save file")
		return
	}
	json.NewEncoder(w).Encode("saved to file")
}

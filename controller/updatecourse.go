package controller

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"github.com/gorilla/mux"
)

func UpdateOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("update 1 course")
	w.Header().Set("Content-Type", "application/json")

	// grab id from request
	params := mux.Vars(r)

	// loop until we reach the id, remove it, then add the updated one
	for index, course := range database.Courses {
		if course.CourseId == params["id"] {
			database.Courses = append(database.Courses[:index], database.Courses[index+1:]...)
			var course model.Course

			_ = json.NewDecoder(r.Body).Decode(&course)
			course.CourseId = params["id"]
			database.Courses = append(database.Courses, course)
			json.NewEncoder(w).Encode(course)
			return
		}
	}
}

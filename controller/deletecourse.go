package controller

import (
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/gorilla/mux"
)

func DeleteOneCourse(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)

	for index, course := range database.Courses {
		if course.CourseId == params["id"] {
			database.Courses = append(database.Courses[:index], database.Courses[index+1:]...)
			break

		}
	}

}

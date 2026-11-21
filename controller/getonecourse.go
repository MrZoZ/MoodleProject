package controller

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MrZoz/mymodules/database"
	"github.com/gorilla/mux"
)

func GetOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get on course")
	w.Header().Set("Content-Type", "application/json")

	// grab id from request
	params := mux.Vars(r)

	// loop all over courses
	for _, course := range database.Courses {
		if course.CourseId == params["id"] {
			json.NewEncoder(w).Encode(course)
		}
	}
	json.NewEncoder(w).Encode("no course")

}

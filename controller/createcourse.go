package controller

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
)

func CreateOneCourse(w http.ResponseWriter, r *http.Request) {
	fmt.Println("create 1 course")
	w.Header().Set("Content-Type", "application/json")

	// what if : Body is empty
	if r.Body == nil {
		json.NewEncoder(w).Encode("Send Data polfa pore")
	}

	// What if : Body is {}
	var course model.Course
	_ = json.NewDecoder(r.Body).Decode(&course)

	if course.IsEmpty() {
		json.NewEncoder(w).Encode("Send Data polfa pore")
		return
	}

	//todo Check if data is not a duplciate:

	for _, c := range database.Courses {
		if c.CourseName == course.CourseName {
			w.WriteHeader(http.StatusConflict) //409
			json.NewEncoder(w).Encode("Course Already here")
		}
	}

	rand.Seed(time.Now().UnixNano())
	course.CourseId = strconv.Itoa(rand.Intn(100))
	database.Courses = append(database.Courses, course)

	json.NewEncoder(w).Encode(course)

	defer Savecourse(`D:\Work\Courses\GoLang\practical\labs\25buildapi\files\courses.json`)

}

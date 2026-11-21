package main

import (
	"log"
	"net/http"

	"github.com/MrZoz/mymodules/controller"
	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/model"
	"github.com/gorilla/mux"
)

func main() {

	r := mux.NewRouter()

	database.Courses = append(database.Courses, model.Course{
		CourseId:    "2",
		CourseName:  "React",
		CorusePrice: 200,
		Author: &model.Author{
			Fullname: "zoz",
			Website:  "zoz2.com",
		},
	})

	database.Courses = append(database.Courses, model.Course{
		CourseId:    "3",
		CourseName:  "js",
		CorusePrice: 300,
		Author: &model.Author{
			Fullname: "zoz2",
			Website:  "zoz2.com",
		},
	})

	r.HandleFunc("/", controller.ServeHome).Methods("GET")
	r.HandleFunc("/course", controller.GetAllCourses).Methods("GET")
	r.HandleFunc("/course/{id}", controller.GetOneCourse).Methods("GET")
	r.HandleFunc("/course", controller.CreateOneCourse).Methods("POST")
	r.HandleFunc("/course/{id}", controller.UpdateOneCourse).Methods("PUT")
	r.HandleFunc("/course/{id}", controller.DeleteOneCourse).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":4000", r))

}

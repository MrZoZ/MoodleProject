package main

import (
	"log"
	"net/http"

	"github.com/MrZoz/mymodules/controller"
	"github.com/MrZoz/mymodules/database"
	"github.com/gorilla/mux"
)

func main() {

	database.Connect() // added Mongodb Connect

	r := mux.NewRouter()
	r.HandleFunc("/", controller.ServeHome).Methods("GET")
	r.HandleFunc("/course", controller.GetAllCourses).Methods("GET")
	r.HandleFunc("/course/{id}", controller.GetOneCourse).Methods("GET")
	r.HandleFunc("/course", controller.CreateOneCourse).Methods("POST")
	r.HandleFunc("/course/{id}", controller.UpdateOneCourse).Methods("PUT")
	r.HandleFunc("/course/{id}", controller.DeleteOneCourse).Methods("DELETE")
	r.HandleFunc("/course", controller.DeleteAllCourses).Methods("DELETE")
	r.HandleFunc("/save", controller.SaveCoursesHandler).Methods("GET")

	log.Fatal(http.ListenAndServe(":4000", r))

}

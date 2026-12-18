package main

import (
	"log"
	"net/http"

	"github.com/MrZoz/mymodules/controller"
	"github.com/MrZoz/mymodules/database"
	"github.com/MrZoz/mymodules/middleware"
	"github.com/gorilla/mux"
)

func main() {

	database.Connect() //Added Mongodb Connect

	r := mux.NewRouter() // Add new Router
	r.HandleFunc("/", middleware.AllUsers(controller.ServeHome)).Methods("GET")
	r.HandleFunc("/course", middleware.AllUsers(controller.GetAllCourses)).Methods("GET")
	r.HandleFunc("/course/{id}", middleware.AllUsers(controller.GetOneCourse)).Methods("GET")
	r.HandleFunc("/course", middleware.AllUsers(controller.CreateOneCourse)).Methods("POST")
	r.HandleFunc("/course/{id}", middleware.AllUsers(controller.UpdateOneCourse)).Methods("PUT")
	r.HandleFunc("/course", middleware.AdminOnly(controller.DeleteAllCourses)).Methods("DELETE")
	r.HandleFunc("/course/{id}", middleware.AllUsers(controller.DeleteOneCourse)).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":4000", r))

}

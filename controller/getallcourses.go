package controller

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/MrZoz/mymodules/database"
)

func GetAllCourses(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Get all Courses")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(database.Courses)
}

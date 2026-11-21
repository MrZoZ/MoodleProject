package controller

import "net/http"

func ServeHome(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1>Data with MongoDb</h1>"))
}

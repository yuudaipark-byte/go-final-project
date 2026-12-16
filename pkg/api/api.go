package api

import "net/http"

// Init registers scheduler API handlers.
func Init() {
	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/tasks", tasksHandler)
	http.HandleFunc("/api/task/done", doneHandler)
	http.HandleFunc("/api/task", taskHandler)
}

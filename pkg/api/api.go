package api

import (
	"net/http"
)

// Init регистрирует обработчики web сервера.
func Init() {
	http.HandleFunc("/api/nextdate", NextDateHandler)

	http.HandleFunc("/api/task", taskHandler)

	http.HandleFunc("/api/tasks", tasksHandler)

	http.HandleFunc("/api/task/done", doneTaskHandler)
}

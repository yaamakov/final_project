package api

import (
	"net/http"

	"github.com/yapracticum/final_project/pkg/db"
)

// Init регистрирует обработчики web сервера.
func Init(scheduler *db.Scheduler) {
	http.HandleFunc("/api/nextdate", NextDateHandler)

	http.HandleFunc("/api/task", func(w http.ResponseWriter, r *http.Request) {
		taskHandler(w, r, scheduler)
	})

	http.HandleFunc("/api/tasks", func(w http.ResponseWriter, r *http.Request) {
		tasksHandler(w, r, scheduler)
	})

	http.HandleFunc("/api/task/done", func(w http.ResponseWriter, r *http.Request) {
		doneTaskHandler(w, r, scheduler)
	})
}

package api

import (
	"net/http"

	"github.com/yapracticum/final_project/pkg/db"
)

const searchLimit = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// tasksHandler обработчик для реализации поиска задач.
func tasksHandler(w http.ResponseWriter, r *http.Request, scheduler *db.Scheduler) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	search := r.URL.Query().Get("search")

	tasks, err := scheduler.Tasks(searchLimit, search)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, TasksResp{
		Tasks: tasks,
	}, http.StatusOK)
}

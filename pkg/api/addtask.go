package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/yapracticum/final_project/pkg/db"
)

type Response struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, data any) error {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	return json.NewEncoder(w).Encode(data)
}

func checkDate(task *db.Task) error {
	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(DateFormat)
		return nil
	}

	t, err := time.Parse(DateFormat, task.Date)
	if err != nil {
		return errors.New("дата представлена в формате, отличном от 20060102")
	}

	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return errors.New("правило повторения указано в неправильном формате")
		}

		if afterNow(now, t) {
			task.Date = next
		}
	} else {
		if afterNow(now, t) {
			task.Date = now.Format(DateFormat)
		}
	}

	return nil
}

// afterNow проверяет, является ли дата более ранней, чем текущая.
func afterNow(now, date time.Time) bool {
	y1, m1, d1 := now.Date()
	y2, m2, d2 := date.Date()

	today := time.Date(y1, m1, d1, 0, 0, 0, 0, now.Location())
	checkDate := time.Date(y2, m2, d2, 0, 0, 0, 0, date.Location())

	return today.After(checkDate) || today.Equal(checkDate)
}

// addTaskHandler оработчик для создания задачи
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, Response{Error: "ошибка чтения запроса"})
		return
	}
	defer r.Body.Close()

	var task db.Task
	if err := json.Unmarshal(body, &task); err != nil {
		writeJSON(w, Response{Error: "ошибка десериализации JSON"})
		return
	}

	if task.Title == "" {
		writeJSON(w, Response{Error: "Не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, Response{Error: err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, Response{Error: err.Error()})
		return
	}

	writeJSON(w, Response{ID: fmt.Sprintf("%d", id)})
}

// getTaskHandler для получения задачи по ID
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, Response{Error: "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, Response{Error: "Задача не найдена"})
		return
	}

	writeJSON(w, task)
}

// updateTaskHandler обработчик редактирования задачи
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, Response{Error: "ошибка чтения запроса"})
		return
	}
	defer r.Body.Close()

	var task db.Task
	if err := json.Unmarshal(body, &task); err != nil {
		writeJSON(w, Response{Error: "ошибка десериализации JSON"})
		return
	}

	if task.ID == "" {
		writeJSON(w, Response{Error: "Не указан идентификатор задачи"})
		return
	}

	if task.Title == "" {
		writeJSON(w, Response{Error: "Не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSON(w, Response{Error: err.Error()})
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		writeJSON(w, Response{Error: "Задача не найдена"})
		return
	}

	writeJSON(w, struct{}{})
}

// doneTaskHandler отмечает задачу как выполненную или переносит задачу на следующую дату если это необходимо.
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, Response{Error: "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJSON(w, Response{Error: "Задача не найдена"})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJSON(w, Response{Error: err.Error()})
			return
		}
	} else {
		now := time.Now()
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSON(w, Response{Error: err.Error()})
			return
		}

		if err := db.UpdateDate(next, id); err != nil {
			writeJSON(w, Response{Error: err.Error()})
			return
		}
	}

	writeJSON(w, struct{}{})
}

// deleteTaskHandler обработчик удаления задачи.
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSON(w, Response{Error: "Не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeJSON(w, Response{Error: err.Error()})
		return
	}

	writeJSON(w, struct{}{})
}

// taskHandler позволяет вызывать необходимый обработчик в зависимости от метода HTTP запроса.
func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
	}
}

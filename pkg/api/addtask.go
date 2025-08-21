package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/yapracticum/final_project/pkg/db"
)

type Response struct {
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, data any, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Ошибка кодирования JSON: %v", err)
	}
}

func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	writeJSON(w, Response{Error: message}, statusCode)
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
func addTaskHandler(w http.ResponseWriter, r *http.Request, scheduler *db.Scheduler) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSONError(w, "ошибка чтения запроса", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var task db.Task
	if err := json.Unmarshal(body, &task); err != nil {
		writeJSONError(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJSONError(w, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := scheduler.AddTask(&task)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, Response{ID: fmt.Sprintf("%d", id)}, http.StatusOK)
}

// getTaskHandler для получения задачи по ID
func getTaskHandler(w http.ResponseWriter, r *http.Request, scheduler *db.Scheduler) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	task, err := scheduler.GetTask(id)
	if err != nil {
		writeJSONError(w, "Задача не найдена", http.StatusNotFound)
		return
	}

	writeJSON(w, task, http.StatusOK)
}

// updateTaskHandler обработчик редактирования задачи
func updateTaskHandler(w http.ResponseWriter, r *http.Request, scheduler *db.Scheduler) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSONError(w, "ошибка чтения запроса", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var task db.Task
	if err := json.Unmarshal(body, &task); err != nil {
		writeJSONError(w, "ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	if task.ID == "" {
		writeJSONError(w, "Не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	if task.Title == "" {
		writeJSONError(w, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := scheduler.UpdateTask(&task); err != nil {
		writeJSONError(w, "Задача не найдена", http.StatusNotFound)
		return
	}

	writeJSON(w, struct{}{}, http.StatusOK)
}

// doneTaskHandler отмечает задачу как выполненную или переносит задачу на следующую дату если это необходимо.
func doneTaskHandler(w http.ResponseWriter, r *http.Request, scheduler *db.Scheduler) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	task, err := scheduler.GetTask(id)
	if err != nil {
		writeJSONError(w, "Задача не найдена", http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		if err := scheduler.DeleteTask(id); err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		now := time.Now()
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}

		if err := scheduler.UpdateDate(next, id); err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	writeJSON(w, struct{}{}, http.StatusOK)
}

// deleteTaskHandler обработчик удаления задачи.
func deleteTaskHandler(w http.ResponseWriter, r *http.Request, scheduler *db.Scheduler) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJSONError(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	if err := scheduler.DeleteTask(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, struct{}{}, http.StatusOK)
}

// taskHandler позволяет вызывать необходимый обработчик в зависимости от метода HTTP запроса.
func taskHandler(w http.ResponseWriter, r *http.Request, scheduler *db.Scheduler) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r, scheduler)
	case http.MethodGet:
		getTaskHandler(w, r, scheduler)
	case http.MethodPut:
		updateTaskHandler(w, r, scheduler)
	case http.MethodDelete:
		deleteTaskHandler(w, r, scheduler)
	default:
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
	}
}

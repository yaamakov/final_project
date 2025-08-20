package db

import (
	"fmt"
	"strconv"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask добавляет новую задачу в БД.
func (s *Scheduler) AddTask(task *Task) (int64, error) {
	var id int64

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`

	res, err := s.db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}

	return id, err
}

// Tasks извлекает список задач из БД.
func (s *Scheduler) Tasks(limit int, search string) ([]*Task, error) {
	var query string
	var args []interface{}

	date := ""
	if len(search) == 10 && search[2] == '.' && search[5] == '.' {
		t, err := time.Parse("02.01.2006", search)
		if err == nil {
			date = t.Format("20060102")
		}
	}

	if search == "" {
		query = `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT ?`
		args = []interface{}{limit}
	} else if date != "" {
		query = `SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date ASC LIMIT ?`
		args = []interface{}{date, limit}
	} else {
		searchPattern := "%" + search + "%"
		query = `SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date ASC LIMIT ?`
		args = []interface{}{searchPattern, searchPattern, limit}
	}

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0)

	for rows.Next() {
		var id int64
		task := &Task{}

		if err := rows.Scan(&id, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}

		task.ID = fmt.Sprintf("%d", id)

		tasks = append(tasks, task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if tasks == nil {
		tasks = make([]*Task, 0)
	}

	return tasks, nil
}

// GetTask извлекает задачу из БД по ее идентификатору.
func (s *Scheduler) GetTask(id string) (*Task, error) {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("неверный формат ID задачи")
	}

	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`

	row := s.db.QueryRow(query, taskID)

	var dbID int64
	task := &Task{}

	if err := row.Scan(&dbID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
		return nil, fmt.Errorf("задача не найдена")
	}

	task.ID = fmt.Sprintf("%d", dbID)

	return task, nil
}

// UpdateTask обновляет существующую задачу в БД.
func (s *Scheduler) UpdateTask(task *Task) error {
	taskID, err := strconv.ParseInt(task.ID, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный формат ID задачи")
	}

	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`

	res, err := s.db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, taskID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// DeleteTask удаляет задачу из БД по идентификатору.
func (s *Scheduler) DeleteTask(id string) error {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный формат ID задачи")
	}

	query := `DELETE FROM scheduler WHERE id = ?`

	res, err := s.db.Exec(query, taskID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// UpdateDate обновляет дату задачи.
func (s *Scheduler) UpdateDate(next string, id string) error {
	taskID, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		return fmt.Errorf("неверный формат ID задачи")
	}

	query := `UPDATE scheduler SET date = ? WHERE id = ?`

	res, err := s.db.Exec(query, next, taskID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

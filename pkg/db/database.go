package db

import (
	"database/sql"
	"os"

	_ "modernc.org/sqlite"
)

// Scheduler структура для работы с базой данных
type Scheduler struct {
	db *sql.DB
}

const schema = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL,
    comment TEXT,
    repeat VARCHAR(128) DEFAULT ""
);

CREATE INDEX idx_scheduler_date ON scheduler(date);
`

// NewScheduler создает новый экземпляр Scheduler с подключением к базе данных
func NewScheduler(dbFile string) (*Scheduler, error) {
	_, err := os.Stat(dbFile)

	var install bool
	if err != nil {
		install = true
	}

	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return nil, err
	}

	scheduler := &Scheduler{db: db}

	if install {
		_, err = db.Exec(schema)
		if err != nil {
			return nil, err
		}
	}

	return scheduler, nil
}

// Close закрывает соединение с базой данных.
func (s *Scheduler) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

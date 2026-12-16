package db

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Task describes a scheduler task. API fields are represented as strings.
type Task struct {
	ID      string "json:\"id\""
	Date    string "json:\"date\""
	Title   string "json:\"title\""
	Comment string "json:\"comment\""
	Repeat  string "json:\"repeat\""
}

// AddTask saves a task and returns its identifier.
func AddTask(task *Task) (int64, error) {
	conn, err := getDB()
	if err != nil {
		return 0, err
	}

	result, err := conn.Exec(
		"INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)",
		task.Date, task.Title, task.Comment, task.Repeat,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// GetTask returns a task by its identifier.
func GetTask(id string) (*Task, error) {
	conn, err := getDB()
	if err != nil {
		return nil, err
	}

	var task Task
	err = conn.QueryRow(
		"SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?",
		id,
	).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("задача не найдена")
		}
		return nil, err
	}
	return &task, nil
}

// UpdateTask updates all fields of an existing task.
func UpdateTask(task *Task) error {
	conn, err := getDB()
	if err != nil {
		return err
	}

	result, err := conn.Exec(
		"UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?",
		task.Date, task.Title, task.Comment, task.Repeat, task.ID,
	)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("задача не найдена")
	}
	return nil
}

// UpdateDate changes only the next execution date.
func UpdateDate(date, id string) error {
	conn, err := getDB()
	if err != nil {
		return err
	}

	result, err := conn.Exec("UPDATE scheduler SET date = ? WHERE id = ?", date, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("задача не найдена")
	}
	return nil
}

// DeleteTask removes a task by its identifier.
func DeleteTask(id string) error {
	conn, err := getDB()
	if err != nil {
		return err
	}

	result, err := conn.Exec("DELETE FROM scheduler WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return errors.New("задача не найдена")
	}
	return nil
}

// Tasks returns at most limit tasks, sorted by date.
func Tasks(limit int, search string) ([]*Task, error) {
	conn, err := getDB()
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 50
	}

	var rows *sql.Rows
	if search == "" {
		rows, err = conn.Query(
			"SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date, id LIMIT ?",
			limit,
		)
	} else if date, parseErr := time.Parse("02.01.2006", search); parseErr == nil {
		rows, err = conn.Query(
			"SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date, id LIMIT ?",
			date.Format("20060102"), limit,
		)
	} else {
		pattern := "%" + search + "%"
		rows, err = conn.Query(
			"SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date, id LIMIT ?",
			pattern, pattern, limit,
		)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]*Task, 0)
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

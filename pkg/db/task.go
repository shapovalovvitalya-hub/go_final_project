package db

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// Starred Task: Implement a function to retrieve tasks based on search criteria and limit
func Tasks(search string, limit int) ([]*Task, error) {

	var rows *sql.Rows
	var err error

	search = strings.TrimSpace(search)

	if search == "" {

		rows, err = DB.Query(`
			SELECT id, date, title, comment, repeat
			FROM scheduler
			ORDER BY date
			LIMIT ?
		`, limit)

	} else {

		// Check if the search string is a valid date in the format "02.01.2006"
		dateSearch := ""

		if t, err := time.Parse("02.01.2006", search); err == nil {
			dateSearch = t.Format("20060102")
		}

		if dateSearch != "" {

			rows, err = DB.Query(`
				SELECT id, date, title, comment, repeat
				FROM scheduler
				WHERE date = ?
				ORDER BY date
				LIMIT ?
			`,
				dateSearch,
				limit,
			)

		} else {

			rows, err = DB.Query(`
				SELECT id, date, title, comment, repeat
				FROM scheduler
				WHERE title LIKE ? OR comment LIKE ?
				ORDER BY date
				LIMIT ?
			`,
				"%"+search+"%",
				"%"+search+"%",
				limit,
			)
		}
	}

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	tasks := make([]*Task, 0)

	for rows.Next() {

		task := &Task{}

		err := rows.Scan(
			&task.ID,
			&task.Date,
			&task.Title,
			&task.Comment,
			&task.Repeat,
		)

		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

// GetTask retrieves a task by its ID from the database.
func GetTask(id string) (*Task, error) {

	task := &Task{}

	err := DB.QueryRow(`
		SELECT id, date, title, comment, repeat
		FROM scheduler
		WHERE id = ?
	`, id).Scan(
		&task.ID,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)

	if err != nil {
		return nil, err
	}

	return task, nil
}

// UpdateTask updates an existing task in the database based on its ID.
func UpdateTask(task *Task) error {

	res, err := DB.Exec(`
		UPDATE scheduler
		SET date=?, title=?, comment=?, repeat=?
		WHERE id=?
	`,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
		task.ID,
	)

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

// DeleteTask removes a task from the database based on its ID.
func DeleteTask(id string) error {

	res, err := DB.Exec(`
		DELETE FROM scheduler
		WHERE id = ?
	`, id)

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

// UpdateDate updates the date of a task in the database based on its ID.
func UpdateDate(next, id string) error {

	res, err := DB.Exec(`
		UPDATE scheduler
		SET date = ?
		WHERE id = ?
	`, next, id)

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

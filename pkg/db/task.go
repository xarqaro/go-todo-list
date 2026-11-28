package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

const query = "SELECT id, date, title, comment, repeat FROM scheduler"
const selectWithOrder = query + " ORDER BY date LIMIT ?"
const selectBySearch = query + " WHERE LOWER(title) LIKE ? OR LOWER(comment) LIKE ? ORDER BY date LIMIT ?"
const selectByDate = query + " WHERE date = ? ORDER BY date LIMIT ?"
const selectByID = query + " WHERE id = ?"
const deleteTaskQuery = "DELETE FROM scheduler WHERE id = ?"
const updateTaskQuery = "UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?"

func scanTasks(rows *sql.Rows) ([]*Task, error) {
	tasks := []*Task{}

	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, &t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func Tasks(ctx context.Context, limit int) ([]*Task, error) {
	tasks := []*Task{}

	rows, err := db.QueryContext(ctx, selectWithOrder, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks, err = scanTasks(rows)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func TasksBySearch(ctx context.Context, search string, limit int) ([]*Task, error) {
	tasks := []*Task{}
	pattern := "%" + search + "%"

	rows, err := db.QueryContext(ctx, selectBySearch, pattern, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks, err = scanTasks(rows)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func TasksByDate(ctx context.Context, date string, limit int) ([]*Task, error) {
	fmt.Println("tasksByDate:")
	fmt.Println("date", date)
	tasks := []*Task{}

	rows, err := db.QueryContext(ctx, selectByDate, date, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks, err = scanTasks(rows)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func AddTask(ctx context.Context, task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := db.ExecContext(ctx, query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("insert task: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("last insert id: %w", err)
	}

	return id, nil
}

func GetTask(ctx context.Context, id string) (*Task, error) {
	var task Task

	err := db.QueryRowContext(ctx, selectByID, id).Scan(
		&task.ID,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("task not found")
		}
		return nil, err
	}

	return &task, nil
}

func DeleteTask(ctx context.Context, id string) error {
	res, err := db.ExecContext(ctx, deleteTaskQuery, id)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("task not found")
	}

	return nil
}

func UpdateTask(ctx context.Context, task *Task) error {
	if task.ID == "" {
		return errors.New("ID not identified")
	}
	if task.Title == "" {
		return errors.New("title field must be filled")
	}

	res, err := db.ExecContext(ctx, updateTaskQuery, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("task not found")
	}

	return nil
}

const updateDateQuery = "UPDATE scheduler SET date = ? WHERE id = ?"

func UpdateDate(ctx context.Context, id, next string) error {
	res, err := db.ExecContext(ctx, updateDateQuery, next, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("task not found")
	}
	return nil
}

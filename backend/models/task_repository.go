package models

import (
	"context"
	"errors"
	"task-manager/database"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrTaskNotFound = errors.New("task not found")

func CreateTask(task Task) (int, error) {
	query := `INSERT INTO tasks (title, description, completed, created_at, updated_at) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	var id int
	err := database.Pool.QueryRow(context.Background(), query, task.Title, task.Description, task.Completed, time.Now(), time.Now()).Scan(&id)
	return id, err
}

func GetTasks() ([]Task, error) {
	query := `SELECT id, title, description, completed, created_at, updated_at FROM tasks`
	rows, err := database.Pool.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var t Task
		err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func GetTaskByID(id int) (Task, error) {
    query := `SELECT id, title, description, completed, created_at, updated_at FROM tasks WHERE id = $1`
    var task Task
    err := database.Pool.QueryRow(context.Background(), query, id).Scan(
        &task.ID, &task.Title, &task.Description, &task.Completed, &task.CreatedAt, &task.UpdatedAt,
    )
    if err != nil {
        if err == pgx.ErrNoRows {
            return Task{}, ErrTaskNotFound
        }
        return Task{}, err
    }
    return task, nil
}

func UpdateTask(id int, task Task) error {
	query := `UPDATE tasks SET title = $1, description = $2, completed = $3, updated_at = NOW() WHERE id = $4`
	result, err := database.Pool.Exec(context.Background(), query, task.Title, task.Description, task.Completed, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return nil
}

func DeleteTask(id int) error {
	query := `DELETE FROM tasks WHERE id = $1`
	result, err := database.Pool.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrTaskNotFound
	}
	return nil
}
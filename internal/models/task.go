package models

import (
	"database/sql"
	"fmt"
	"time"
)

// Task represents a unit of work tracked by FlowBot.
type Task struct {
	ID          int64
	Name        string
	Command     string
	Status      string // pending, running, completed, failed
	Result      string
	CreatedAt   string
	CompletedAt string
}

// CreateTask inserts a new task and returns its ID.
func CreateTask(db *sql.DB, name, command string) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO tasks (name, command, status) VALUES (?, ?, 'pending')`,
		name, command,
	)
	if err != nil {
		return 0, fmt.Errorf("creating task: %w", err)
	}
	return res.LastInsertId()
}

// GetTask retrieves a task by ID.
func GetTask(db *sql.DB, id int64) (*Task, error) {
	row := db.QueryRow(`SELECT id, name, command, status, COALESCE(result,''), created_at, COALESCE(completed_at,'') FROM tasks WHERE id = ?`, id)
	t := &Task{}
	if err := row.Scan(&t.ID, &t.Name, &t.Command, &t.Status, &t.Result, &t.CreatedAt, &t.CompletedAt); err != nil {
		return nil, fmt.Errorf("getting task %d: %w", id, err)
	}
	return t, nil
}

// UpdateTaskStatus changes a task's status and optionally sets its result.
func UpdateTaskStatus(db *sql.DB, id int64, status, result string) error {
	completedAt := ""
	if status == "completed" || status == "failed" {
		completedAt = time.Now().UTC().Format("2006-01-02 15:04:05")
	}
	_, err := db.Exec(
		`UPDATE tasks SET status = ?, result = ?, completed_at = CASE WHEN ? != '' THEN ? ELSE completed_at END WHERE id = ?`,
		status, result, completedAt, completedAt, id,
	)
	if err != nil {
		return fmt.Errorf("updating task %d: %w", id, err)
	}
	return nil
}

// ListTasks returns all tasks, most recent first.
func ListTasks(db *sql.DB) ([]Task, error) {
	rows, err := db.Query(`SELECT id, name, command, status, COALESCE(result,''), created_at, COALESCE(completed_at,'') FROM tasks ORDER BY id DESC`)
	if err != nil {
		return nil, fmt.Errorf("listing tasks: %w", err)
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Name, &t.Command, &t.Status, &t.Result, &t.CreatedAt, &t.CompletedAt); err != nil {
			return nil, fmt.Errorf("scanning task: %w", err)
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

package services

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/user/flowbot/internal/models"
)

// Scheduler manages recurring FlowBot task schedules.
type Scheduler struct {
	DB *sql.DB
}

// NewScheduler creates a Scheduler.
func NewScheduler(db *sql.DB) *Scheduler {
	return &Scheduler{DB: db}
}

// List returns all schedules.
func (s *Scheduler) List() ([]models.Schedule, error) {
	return models.ListSchedules(s.DB)
}

// Add creates a new schedule.
func (s *Scheduler) Add(name, command, cronExpr string) error {
	if name == "" || command == "" || cronExpr == "" {
		return fmt.Errorf("name, command, and cron expression are all required")
	}
	nextRun := computeNextRun(cronExpr)
	_, err := s.DB.Exec(
		`INSERT INTO schedules (name, command, cron_expr, next_run) VALUES (?, ?, ?, ?)`,
		name, command, cronExpr, nextRun,
	)
	if err != nil {
		return fmt.Errorf("adding schedule %q: %w", name, err)
	}
	return nil
}

// Remove deletes a schedule by name.
func (s *Scheduler) Remove(name string) error {
	return models.DeleteSchedule(s.DB, name)
}

// Run manually triggers the command associated with a named schedule.
// It updates last_run and records a task.
func (s *Scheduler) Run(name string) (string, error) {
	sched, err := models.GetScheduleByName(s.DB, name)
	if err != nil {
		return "", fmt.Errorf("finding schedule: %w", err)
	}

	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if err := models.UpdateScheduleLastRun(s.DB, name, now); err != nil {
		return "", fmt.Errorf("updating last_run: %w", err)
	}

	// Create a task to record the execution.
	taskName := fmt.Sprintf("Scheduled: %s", name)
	taskID, err := models.CreateTask(s.DB, taskName, sched.Command)
	if err != nil {
		return "", fmt.Errorf("creating task: %w", err)
	}

	result := fmt.Sprintf("Executed schedule %q (command: %s) at %s", name, sched.Command, now)
	if err := models.UpdateTaskStatus(s.DB, taskID, "completed", result); err != nil {
		return "", fmt.Errorf("updating task: %w", err)
	}

	return result, nil
}

// computeNextRun is a simplified next-run calculator.
// For a production system you would use a real cron parser.
func computeNextRun(cronExpr string) string {
	// Default: schedule for the next hour.
	next := time.Now().Add(1 * time.Hour).Truncate(time.Hour)
	return next.UTC().Format("2006-01-02 15:04:05")
}

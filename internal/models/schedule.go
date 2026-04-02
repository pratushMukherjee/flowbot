package models

import (
	"database/sql"
	"fmt"
)

// Schedule represents a recurring task schedule.
type Schedule struct {
	ID        int64
	Name      string
	Command   string
	CronExpr  string
	IsActive  bool
	LastRun   string
	NextRun   string
	CreatedAt string
}

// CreateSchedule inserts a new schedule.
func CreateSchedule(db *sql.DB, name, command, cronExpr string) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO schedules (name, command, cron_expr) VALUES (?, ?, ?)`,
		name, command, cronExpr,
	)
	if err != nil {
		return 0, fmt.Errorf("creating schedule: %w", err)
	}
	return res.LastInsertId()
}

// GetScheduleByName retrieves a schedule by its unique name.
func GetScheduleByName(db *sql.DB, name string) (*Schedule, error) {
	row := db.QueryRow(
		`SELECT id, name, command, cron_expr, is_active, COALESCE(last_run,''), COALESCE(next_run,''), created_at
		 FROM schedules WHERE name = ?`, name,
	)
	s := &Schedule{}
	if err := row.Scan(&s.ID, &s.Name, &s.Command, &s.CronExpr, &s.IsActive, &s.LastRun, &s.NextRun, &s.CreatedAt); err != nil {
		return nil, fmt.Errorf("getting schedule %q: %w", name, err)
	}
	return s, nil
}

// DeleteSchedule removes a schedule by name.
func DeleteSchedule(db *sql.DB, name string) error {
	res, err := db.Exec(`DELETE FROM schedules WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("deleting schedule %q: %w", name, err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("schedule %q not found", name)
	}
	return nil
}

// ListSchedules returns all schedules.
func ListSchedules(db *sql.DB) ([]Schedule, error) {
	rows, err := db.Query(
		`SELECT id, name, command, cron_expr, is_active, COALESCE(last_run,''), COALESCE(next_run,''), created_at
		 FROM schedules ORDER BY id ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing schedules: %w", err)
	}
	defer rows.Close()

	var schedules []Schedule
	for rows.Next() {
		var s Schedule
		if err := rows.Scan(&s.ID, &s.Name, &s.Command, &s.CronExpr, &s.IsActive, &s.LastRun, &s.NextRun, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning schedule: %w", err)
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

// UpdateScheduleLastRun sets the last_run timestamp for a schedule.
func UpdateScheduleLastRun(db *sql.DB, name, lastRun string) error {
	_, err := db.Exec(`UPDATE schedules SET last_run = ? WHERE name = ?`, lastRun, name)
	if err != nil {
		return fmt.Errorf("updating last_run for %q: %w", name, err)
	}
	return nil
}

package models

import (
	"database/sql"
	"fmt"
)

// Report represents a generated research report.
type Report struct {
	ID         int64
	Title      string
	ReportType string
	Content    string
	Tickers    string
	CreatedAt  string
}

// CreateReport inserts a report and returns its ID.
func CreateReport(db *sql.DB, r *Report) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO reports (title, report_type, content, tickers) VALUES (?, ?, ?, ?)`,
		r.Title, r.ReportType, r.Content, r.Tickers,
	)
	if err != nil {
		return 0, fmt.Errorf("creating report: %w", err)
	}
	return res.LastInsertId()
}

// GetReport retrieves a report by ID.
func GetReport(db *sql.DB, id int64) (*Report, error) {
	row := db.QueryRow(
		`SELECT id, title, report_type, content, COALESCE(tickers,''), created_at FROM reports WHERE id = ?`, id,
	)
	r := &Report{}
	if err := row.Scan(&r.ID, &r.Title, &r.ReportType, &r.Content, &r.Tickers, &r.CreatedAt); err != nil {
		return nil, fmt.Errorf("getting report %d: %w", id, err)
	}
	return r, nil
}

// ListReports returns all reports, most recent first.
func ListReports(db *sql.DB) ([]Report, error) {
	rows, err := db.Query(
		`SELECT id, title, report_type, content, COALESCE(tickers,''), created_at FROM reports ORDER BY id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("listing reports: %w", err)
	}
	defer rows.Close()

	var reports []Report
	for rows.Next() {
		var r Report
		if err := rows.Scan(&r.ID, &r.Title, &r.ReportType, &r.Content, &r.Tickers, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning report: %w", err)
		}
		reports = append(reports, r)
	}
	return reports, rows.Err()
}

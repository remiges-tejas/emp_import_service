package repository

import (
	"database/sql"
	"errors"

	"employee-import/internal/model"
)

type BatchStatusRepo struct {
	db *sql.DB
}

func NewBatchStatusRepo(db *sql.DB) *BatchStatusRepo {
	return &BatchStatusRepo{db: db}
}

func (r *BatchStatusRepo) Create(id, filePath, status string) error {
	_, err := r.db.Exec(
		`INSERT INTO import_jobs (id, file_path, status) VALUES (?, ?, ?)`,
		id, filePath, status,
	)
	return err
}

func (r *BatchStatusRepo) Update(id, status string, total, processed, failed int, errMsg string) error {
	_, err := r.db.Exec(
		`UPDATE import_jobs SET status=?, total=?, processed=?, failed=?, error_msg=? WHERE id=?`,
		status, total, processed, failed, errMsg, id,
	)
	return err
}

func (r *BatchStatusRepo) Get(id string) (model.ImportJob, error) {
	var j model.ImportJob
	err := r.db.QueryRow(
		`SELECT id, status, total, processed, failed, COALESCE(error_msg,''), file_path
		 FROM import_jobs WHERE id = ?`,
		id,
	).Scan(&j.ID, &j.Status, &j.Total, &j.Processed, &j.Failed, &j.Error, &j.FilePath)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ImportJob{}, ErrNotFound
	}
	return j, err
}

// ListInterrupted returns jobs that were queued or processing when the server last stopped.
func (r *BatchStatusRepo) ListInterrupted() ([]model.ImportJob, error) {
	rows, err := r.db.Query(
		`SELECT id, file_path, total, processed, failed
		 FROM import_jobs WHERE status IN ('queued', 'processing')`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []model.ImportJob
	for rows.Next() {
		var j model.ImportJob
		if err := rows.Scan(&j.ID, &j.FilePath, &j.Total, &j.Processed, &j.Failed); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"

	sqlcgen "employee-import/db/sqlc-gen"
	"employee-import/internal/database"
	"employee-import/internal/model"
	"employee-import/internal/repository"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/xuri/excelize/v2"
)

var ErrQueueFull = errors.New("import queue is full, try again later")

var requiredHeaders = []string{
	"first_name", "last_name", "company_name", "address",
	"city", "county", "postal", "phone", "email", "web",
}

type importTask struct {
	jobID    string
	filePath string
}

type ImportService struct {
	repo        *repository.EmployeeRepo
	jobRepo     *repository.BatchStatusRepo
	redis       *redis.Client
	queue       chan importTask
	workerCount int
}

func NewImportService(db *sql.DB, redisClient *redis.Client, workerCount, queueCap int) *ImportService {
	return &ImportService{
		repo:        repository.NewEmployeeRepo(db),
		jobRepo:     repository.NewBatchStatusRepo(db),
		redis:       redisClient,
		queue:       make(chan importTask, queueCap),
		workerCount: workerCount,
	}
}

func (s *ImportService) Start() {
	for range s.workerCount {
		go s.run()
	}
}

// Resume requeues any jobs that were queued or processing when the server last stopped.
// Called once at startup, after Start().
func (s *ImportService) Resume() error {
	jobs, err := s.jobRepo.ListInterrupted()
	if err != nil {
		return fmt.Errorf("list interrupted jobs: %w", err)
	}
	for _, job := range jobs {
		if _, err := os.Stat(job.FilePath); os.IsNotExist(err) {
			_ = s.jobRepo.Update(job.ID, "failed", 0, 0, 0, "upload file missing after restart — re-upload required")
			slog.Warn("import file missing on resume", "job_id", job.ID, "path", job.FilePath)
			continue
		}
		_ = s.jobRepo.Update(job.ID, "queued", 0, 0, 0, "")
		select {
		case s.queue <- importTask{jobID: job.ID, filePath: job.FilePath}:
			slog.Info("import job requeued on resume", "job_id", job.ID)
		default:
			_ = s.jobRepo.Update(job.ID, "failed", 0, 0, 0, "queue full on resume")
			slog.Warn("could not requeue job — queue full", "job_id", job.ID)
		}
	}
	return nil
}

func (s *ImportService) Submit(filePath string) (string, error) {
	jobID := uuid.New().String()

	// Persist first so the job is always queryable, even if the server restarts.
	if err := s.jobRepo.Create(jobID, filePath, "queued"); err != nil {
		return "", fmt.Errorf("create job record: %w", err)
	}

	select {
	case s.queue <- importTask{jobID: jobID, filePath: filePath}:
		return jobID, nil
	default:
		_ = s.jobRepo.Update(jobID, "failed", 0, 0, 0, "queue full")
		return "", ErrQueueFull
	}
}

func (s *ImportService) GetJob(jobID string) (model.ImportJob, bool) {
	job, err := s.jobRepo.Get(jobID)
	if err != nil {
		return model.ImportJob{}, false
	}
	return job, true
}

func (s *ImportService) run() {
	for task := range s.queue {
		s.process(task)
	}
}

func (s *ImportService) process(task importTask) {
	defer os.Remove(task.filePath)

	_ = s.jobRepo.Update(task.jobID, "processing", 0, 0, 0, "")
	slog.Info("import started", "job_id", task.jobID)

	rows, err := parseExcel(task.filePath)
	if err != nil {
		_ = s.jobRepo.Update(task.jobID, "failed", 0, 0, 0, err.Error())
		slog.Error("parse failed", "job_id", task.jobID, "error", err)
		return
	}

	total := len(rows)
	_ = s.jobRepo.Update(task.jobID, "processing", total, 0, 0, "")

	const chunkSize = 100
	processed, failed := 0, 0

	for i := 0; i < len(rows); i += chunkSize {
		end := min(i+chunkSize, len(rows))
		chunk := rows[i:end]
		if err := s.repo.BatchInsert(chunk); err != nil {
			slog.Error("batch insert error", "job_id", task.jobID, "offset", i, "error", err)
			failed += len(chunk)
		} else {
			processed += len(chunk)
		}
		_ = s.jobRepo.Update(task.jobID, "processing", total, processed, failed, "")
	}

	// Invalidate the list cache so the next GET /employees re-fetches fresh data.
	// Warming here would race with concurrent imports; let the read path repopulate.
	_ = database.InvalidateList(context.Background(), s.redis)

	finalStatus := "completed"
	if failed > 0 && processed == 0 {
		finalStatus = "failed"
	}
	_ = s.jobRepo.Update(task.jobID, finalStatus, total, processed, failed, "")
	slog.Info("import finished", "job_id", task.jobID, "processed", processed, "failed", failed)
}

func parseExcel(filePath string) ([]sqlcgen.CreateEmployeeParams, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, errors.New("file contains no sheets")
	}

	rawRows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("read rows: %w", err)
	}
	if len(rawRows) < 2 {
		return nil, errors.New("file has no data rows")
	}
	if err := validateHeaders(rawRows[0]); err != nil {
		return nil, err
	}

	params := make([]sqlcgen.CreateEmployeeParams, 0, len(rawRows)-1)
	for i, row := range rawRows[1:] {
		p, err := parseRow(row, i+2)
		if err != nil {
			slog.Warn("skipping row", "row", i+2, "reason", err)
			continue
		}
		params = append(params, p)
	}
	return params, nil
}

func validateHeaders(headers []string) error {
	if len(headers) < len(requiredHeaders) {
		return fmt.Errorf("expected %d columns, got %d", len(requiredHeaders), len(headers))
	}
	for i, want := range requiredHeaders {
		got := strings.TrimSpace(strings.ToLower(headers[i]))
		if got != want {
			return fmt.Errorf("column %d: expected %q, got %q", i+1, want, got)
		}
	}
	return nil
}

// column length limits mirror the employees table DDL exactly.
const (
	maxFirstName   = 100
	maxLastName    = 100
	maxCompanyName = 200
	maxAddress     = 300
	maxCity        = 100
	maxCounty      = 100
	maxPostal      = 20
	maxPhone       = 30
	maxEmail       = 200
	maxWeb         = 300
)

func parseRow(row []string, lineNum int) (sqlcgen.CreateEmployeeParams, error) {
	for len(row) < 10 {
		row = append(row, "")
	}
	firstName := strings.TrimSpace(row[0])
	lastName := strings.TrimSpace(row[1])
	if firstName == "" || lastName == "" {
		return sqlcgen.CreateEmployeeParams{}, fmt.Errorf("line %d: first_name and last_name are required", lineNum)
	}
	if len(firstName) > maxFirstName {
		return sqlcgen.CreateEmployeeParams{}, fmt.Errorf("line %d: first_name exceeds %d characters", lineNum, maxFirstName)
	}
	if len(lastName) > maxLastName {
		return sqlcgen.CreateEmployeeParams{}, fmt.Errorf("line %d: last_name exceeds %d characters", lineNum, maxLastName)
	}
	email := strings.TrimSpace(row[8])
	if len(email) > maxEmail {
		return sqlcgen.CreateEmployeeParams{}, fmt.Errorf("line %d: email exceeds %d characters", lineNum, maxEmail)
	}
	return sqlcgen.CreateEmployeeParams{
		FirstName:   firstName,
		LastName:    lastName,
		CompanyName: truncate(strings.TrimSpace(row[2]), maxCompanyName),
		Address:     truncate(strings.TrimSpace(row[3]), maxAddress),
		City:        truncate(strings.TrimSpace(row[4]), maxCity),
		County:      truncate(strings.TrimSpace(row[5]), maxCounty),
		Postal:      truncate(strings.TrimSpace(row[6]), maxPostal),
		Phone:       truncate(strings.TrimSpace(row[7]), maxPhone),
		Email:       email,
		Web:         truncate(strings.TrimSpace(row[9]), maxWeb),
	}, nil
}

// truncate silently caps a string to max bytes — used for optional fields
// where data loss is preferable to rejecting the whole row.
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}

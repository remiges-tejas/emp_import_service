package service

import (
	"context"
	"fmt"
	"log/slog"

	sqlcgen "employee-import/db/sqlc-gen"
	"employee-import/internal/database"
	"employee-import/internal/dto"
	"employee-import/internal/repository"

	"github.com/redis/go-redis/v9"
)

type ListResult struct {
	Employees []sqlcgen.Employee
	Total     int
	Source    string
}

type EmployeeService struct {
	repo  *repository.EmployeeRepo
	redis *redis.Client
}

func NewEmployeeService(repo *repository.EmployeeRepo, redisClient *redis.Client) *EmployeeService {
	return &EmployeeService{repo: repo, redis: redisClient}
}

func (s *EmployeeService) List(ctx context.Context) (ListResult, error) {
	employees, err := database.GetCachedList(ctx, s.redis)
	source := "cache"
	if err != nil {
		employees, err = s.repo.GetAll(ctx)
		if err != nil {
			return ListResult{}, err
		}
		source = "database"
		if err := database.SetCachedList(ctx, s.redis, employees); err != nil {
			slog.Warn("cache set failed", "key", "employees:list", "error", err)
		}
	}
	return ListResult{Employees: employees, Total: len(employees), Source: source}, nil
}

func (s *EmployeeService) Get(ctx context.Context, id int64) (sqlcgen.Employee, error) {
	if cached, err := database.GetCachedEmployee(ctx, s.redis, id); err == nil {
		return *cached, nil
	}
	e, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return sqlcgen.Employee{}, err
	}
	if err := database.SetCachedEmployee(ctx, s.redis, &e); err != nil {
		slog.Warn("cache set failed", "key", fmt.Sprintf("employee:%d", e.ID), "error", err)
	}
	return e, nil
}

func (s *EmployeeService) Update(ctx context.Context, id int64, req dto.UpdateEmployeeRequest) (sqlcgen.Employee, error) {
	e, err := s.repo.Update(ctx, repository.UpdateParams{
		ID:          id,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		CompanyName: req.CompanyName,
		Address:     req.Address,
		City:        req.City,
		County:      req.County,
		Postal:      req.Postal,
		Phone:       req.Phone,
		Email:       req.Email,
		Web:         req.Web,
	})
	if err != nil {
		return sqlcgen.Employee{}, err
	}
	if err := database.SetCachedEmployee(ctx, s.redis, &e); err != nil {
		slog.Warn("cache set failed", "key", fmt.Sprintf("employee:%d", e.ID), "error", err)
	}
	if err := database.InvalidateList(ctx, s.redis); err != nil {
		slog.Warn("cache invalidation failed", "key", "employees:list", "error", err)
	}
	return e, nil
}

func (s *EmployeeService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	if err := database.InvalidateEmployee(ctx, s.redis, id); err != nil {
		slog.Warn("cache invalidation failed", "key", fmt.Sprintf("employee:%d", id), "error", err)
	}
	if err := database.InvalidateList(ctx, s.redis); err != nil {
		slog.Warn("cache invalidation failed", "key", "employees:list", "error", err)
	}
	return nil
}

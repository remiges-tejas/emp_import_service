package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"employee-import/internal/dto"
	"employee-import/internal/repository"
	"employee-import/internal/service"
	"employee-import/internal/utils"
)

type EmployeeHandler struct {
	svc *service.EmployeeService
}

func NewEmployeeHandler(svc *service.EmployeeService) *EmployeeHandler {
	return &EmployeeHandler{svc: svc}
}

func (h *EmployeeHandler) List(c *gin.Context) {
	page := parseIntQuery(c, "page", 1)
	limit := parseIntQuery(c, "limit", 50)
	if limit > 200 {
		limit = 200
	}

	result, err := h.svc.List(c.Request.Context())
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "failed to fetch employees")
		return
	}

	total := result.Total
	start := min((page-1)*limit, total)
	end := min(start+limit, total)

	utils.Success(c, http.StatusOK, gin.H{
		"employees":   result.Employees[start:end],
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": (total + limit - 1) / limit,
		"source":      result.Source,
	})
}

func (h *EmployeeHandler) Get(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid employee id")
		return
	}
	e, err := h.svc.Get(c.Request.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		utils.Fail(c, http.StatusNotFound, "employee not found")
		return
	}
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "failed to fetch employee")
		return
	}
	utils.Success(c, http.StatusOK, e)
}

func (h *EmployeeHandler) Update(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid employee id")
		return
	}
	var req dto.UpdateEmployeeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}
	e, err := h.svc.Update(c.Request.Context(), id, req)
	if errors.Is(err, repository.ErrNotFound) {
		utils.Fail(c, http.StatusNotFound, "employee not found")
		return
	}
	if errors.Is(err, repository.ErrDuplicateEmail) {
		utils.Fail(c, http.StatusConflict, repository.ErrDuplicateEmail.Error())
		return
	}
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "failed to update employee")
		return
	}
	utils.Success(c, http.StatusOK, e)
}

func (h *EmployeeHandler) Delete(c *gin.Context) {
	id, err := parseID(c)
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "invalid employee id")
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); errors.Is(err, repository.ErrNotFound) {
		utils.Fail(c, http.StatusNotFound, "employee not found")
		return
	} else if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "failed to delete employee")
		return
	}
	utils.Success(c, http.StatusOK, gin.H{"message": "employee deleted successfully"})
}

func parseID(c *gin.Context) (int64, error) {
	return strconv.ParseInt(c.Param("id"), 10, 64)
}

func parseIntQuery(c *gin.Context, key string, defaultVal int) int {
	v, err := strconv.Atoi(c.Query(key))
	if err != nil || v < 1 {
		return defaultVal
	}
	return v
}

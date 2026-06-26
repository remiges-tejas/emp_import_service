package handler

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"employee-import/internal/service"
	"employee-import/internal/utils"

	"github.com/gin-gonic/gin"
)

type ImportHandler struct {
	svc *service.ImportService
}

func NewImportHandler(svc *service.ImportService) *ImportHandler {
	return &ImportHandler{svc: svc}
}

func (h *ImportHandler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		utils.Fail(c, http.StatusBadRequest, "request must include a 'file' field")
		return
	}
	if !strings.HasSuffix(strings.ToLower(fileHeader.Filename), ".xlsx") {
		utils.Fail(c, http.StatusBadRequest, "only .xlsx files are accepted")
		return
	}
	if fileHeader.Size > 50<<20 {
		utils.Fail(c, http.StatusRequestEntityTooLarge, "file must be smaller than 50 MB")
		return
	}

	// filepath.Base strips any directory components the client may have injected
	// (e.g. "../../../etc/cron.d/evil.xlsx" → "evil.xlsx").
	safeFilename := filepath.Base(fileHeader.Filename)
	tmpPath := filepath.Join("uploads", fmt.Sprintf("emp_import_%d_%s", time.Now().UnixNano(), safeFilename))
	if err := c.SaveUploadedFile(fileHeader, tmpPath); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "failed to save uploaded file")
		return
	}

	jobID, err := h.svc.Submit(tmpPath)
	if errors.Is(err, service.ErrQueueFull) {
		os.Remove(tmpPath)
		utils.Fail(c, http.StatusTooManyRequests, service.ErrQueueFull.Error())
		return
	}
	utils.Success(c, http.StatusAccepted, gin.H{
		"job_id":  jobID,
		"message": "file accepted — import is running asynchronously",
	})
}

func (h *ImportHandler) Status(c *gin.Context) {
	job, ok := h.svc.GetJob(c.Param("job_id"))
	if !ok {
		utils.Fail(c, http.StatusNotFound, "job not found")
		return
	}
	utils.Success(c, http.StatusOK, job)
}

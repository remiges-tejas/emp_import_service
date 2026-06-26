package routes

import (
	"github.com/gin-gonic/gin"
	"employee-import/internal/handler"
)

func Register(r *gin.Engine, emp *handler.EmployeeHandler, imp *handler.ImportHandler) {
	api := r.Group("/api/v1")

	employees := api.Group("/employees")
	{
		employees.GET("", emp.List)
		employees.GET("/:id", emp.Get)
		employees.PATCH("/:id", emp.Update)
		employees.DELETE("/:id", emp.Delete)
	}

	imports := api.Group("/import")
	{
		imports.POST("/upload", imp.Upload)
		imports.GET("/status/:job_id", imp.Status)
	}
}

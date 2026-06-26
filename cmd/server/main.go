package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"employee-import/config"
	"employee-import/internal/database"
	"employee-import/internal/handler"
	"employee-import/internal/repository"
	"employee-import/internal/routes"
	"employee-import/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.ConnectMySQL(cfg.MySQLDSN)
	if err != nil {
		slog.Error("mysql connect failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := database.RunMigrations(cfg.MySQLDSN); err != nil {
		slog.Error("migrations failed", "error", err)
		os.Exit(1)
	}

	redisClient, err := database.ConnectRedis(cfg.RedisAddr)
	if err != nil {
		slog.Error("redis connect failed", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	if err := os.MkdirAll("uploads", 0755); err != nil {
		slog.Error("create uploads dir failed", "error", err)
		os.Exit(1)
	}

	repo := repository.NewEmployeeRepo(db)
	empSvc := service.NewEmployeeService(repo, redisClient)
	impSvc := service.NewImportService(db, redisClient, cfg.WorkerCount, cfg.QueueCap)
	impSvc.Start()
	if err := impSvc.Resume(); err != nil {
		slog.Warn("resume interrupted jobs failed", "error", err)
	}

	empHandler := handler.NewEmployeeHandler(empSvc)
	impHandler := handler.NewImportHandler(impSvc)

	r := gin.Default()
	routes.Register(r, empHandler, impHandler)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.Port),
		Handler: r,
	}

	// Start serving in a goroutine so the main goroutine can block on the
	// quit signal below.
	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Block until SIGINT (Ctrl-C) or SIGTERM (podman stop / k8s).
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	slog.Info("shutdown signal received — draining in-flight requests (30s max)")

	// Give in-flight HTTP requests 30 seconds to finish before forcing close.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("forced shutdown after timeout", "error", err)
	}
	slog.Info("server stopped cleanly")
}

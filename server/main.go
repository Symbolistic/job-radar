package main

import (
	"context"
	"job-radar/internal/config"
	"job-radar/internal/handler"
	"job-radar/internal/job"
	"job-radar/internal/sheets"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
	"github.com/lmittmann/tint"
)

func main() {
	godotenv.Load()
	slog.SetDefault(slog.New(
		tint.NewHandler(os.Stderr, &tint.Options{
			Level: slog.LevelInfo,
			TimeFormat: "15:04:05",
		}),
	))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	sheetsClient, err := sheets.NewClient(ctx, cfg.CredentialsPath, cfg.SpreadsheetID)
	if err != nil {
		slog.Error("failed to create sheets client", "error", err)
		os.Exit(1)
	}

	buffer := job.NewBuffer()
	flusher := job.NewFlusher(buffer, sheetsClient)
	jobHandler := handler.NewJobHandler(buffer)
	
	// Starts the flusher in a new goroutine to handle the flushing of jobs incrementally
	flusher.Start(ctx)

	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"https://*.linkedin.com",
			"https://boards.greenhouse.io",
			"https://jobs.lever.co",
			"https://*.greenhouse.io",
		},
		AllowedMethods: []string{"POST"},
		AllowedHeaders: []string{"Content-Type"},
	}))
	r.Post("/new-job/{jobBoard}", jobHandler.HandleNewJob)

	slog.Info("server started", "port", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, r); err != nil {
		slog.Error("failed to start server", "error", err)
		os.Exit(1)
	}
}
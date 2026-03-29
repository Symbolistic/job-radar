package job

import (
	"context"
	"fmt"
	"job-radar/internal/models"
	"job-radar/internal/notify"
	"job-radar/internal/sheets"
	"log/slog"
	"time"
)

const flushInterval = 10 * time.Second

type Flusher struct {
	buffer *Buffer
	sheets *sheets.Client
}

func NewFlusher(buffer *Buffer, sheets *sheets.Client) *Flusher {
	return &Flusher{
		buffer: buffer,
		sheets: sheets,
	}
}

func (f *Flusher) Start(ctx context.Context) {
	ticker := time.NewTicker(flushInterval)
	go func() {
		for {
			select {
			case <-ticker.C:
				if err := f.flush(ctx); err != nil {
					slog.Error("failed to flush jobs", "error", err)
				}
			case <-ctx.Done():
				ticker.Stop()
				return
			}
		}
	}()
}

func (f *Flusher) flush(ctx context.Context) error {
	jobs := f.buffer.Flush()
	if len(jobs) == 0 {
		return nil
	}

	var allowedJobs []models.Job
	for _, j := range jobs {
		if IsAllowed(j) {
			allowedJobs = append(allowedJobs, j)
		}
	}
	if len(allowedJobs) == 0 {
		slog.Info("all jobs were filtered out", "total", len(jobs))
		return nil
	}

	// Group the allowed jobs by job board
	grouped := make(map[string][]models.Job)
	for _, j := range allowedJobs {
		grouped[j.JobBoard] = append(grouped[j.JobBoard], j)
	}

	// Process each board separately to avoid race conditions
	for board, boardJobs := range grouped {
		if err := f.sheets.EnsureSheetExists(ctx, board); err != nil {
			return fmt.Errorf("failed to ensure sheet exists for %s: %w", board, err)
		}

		existingIDs, err := f.sheets.GetExistingIDs(ctx, board)
		if err != nil {
			return fmt.Errorf("failed to get existing IDs for %s: %w", board, err)
		}

		var newJobs []models.Job
		for _, j := range boardJobs {
			if !existingIDs[j.ID] {
				newJobs = append(newJobs, j)
			}
		}
		if len(newJobs) == 0 {
			slog.Info("all jobs were duplicates", "total", len(boardJobs))
			continue
		}

		if err := f.sheets.AppendJobs(ctx, board, newJobs); err != nil {
			return fmt.Errorf("failed to append jobs for %s: %w", board, err)
		}

		msg := fmt.Sprintf("%d new jobs saved to %s", len(newJobs), board)
		slog.Info(msg)
		if err := notify.Send(msg); err != nil {
			slog.Warn("failed to send notification", "error", err)
		}
	}

	return nil
}

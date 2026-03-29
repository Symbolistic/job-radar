package handler

import (
	"encoding/json"
	"job-radar/internal/job"
	"job-radar/internal/models"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type JobHandler struct {
	buffer *job.Buffer
}

func NewJobHandler(buffer *job.Buffer) *JobHandler {
	return &JobHandler{
		buffer: buffer,
	}
}

func (h *JobHandler) HandleNewJob(w http.ResponseWriter, r *http.Request) {
	var j models.Job
	if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	j.JobBoard = chi.URLParam(r, "jobBoard")

	if j.ID == "" || j.Title == "" || j.Company == "" || j.JobBoard == "" {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	h.buffer.Add(j)
	slog.Info("Queued job", "title", j.Title, "company", j.Company, "jobBoard", j.JobBoard)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Queued"))
}
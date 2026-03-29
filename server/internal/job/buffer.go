package job

import (
	"sync"

	"job-radar/internal/models"
)

type Buffer struct {
	mu sync.Mutex
	jobs []models.Job
}

func NewBuffer() *Buffer {
	return &Buffer{}
}

func (b *Buffer) Add(job models.Job) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.jobs = append(b.jobs, job)
}

// This returns all the jobs in the buffer and clears the buffer
// It uses locks to ensure that the buffer is not modified while it is being flushed
func (b *Buffer) Flush() []models.Job {
	b.mu.Lock()
	defer b.mu.Unlock()
	jobs := b.jobs
	b.jobs = nil
	return jobs
}

func (b *Buffer) HasJobs() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.jobs) > 0
}
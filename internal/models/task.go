package models

import (
	"time"
)

type TaskStatus string

const (
	StatusQueued  TaskStatus = "queued"
	StatusRunning TaskStatus = "running"
	StatusDone    TaskStatus = "done"
	StatusFailed  TaskStatus = "failed"
)

type Task struct {
	ID          string
	Payload     string
	MaxRetries  int
	Retries     int
	Status      TaskStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	NextRetryAt time.Time
}

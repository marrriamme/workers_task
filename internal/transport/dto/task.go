package dto

import (
	"queue-worker/internal/models"
	"time"
)

type TaskRequestDTO struct {
	ID         string `json:"id"`
	Payload    string `json:"payload"`
	MaxRetries int    `json:"max_retries"`
}

type TaskResponseDTO struct {
	ID             string    `json:"id"`
	Status         string    `json:"status"`
	Retries        int       `json:"retries"`
	MaxRetries     int       `json:"max_retries"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	ProcessingTime string    `json:"processing_time,omitempty"`
}

type TasksListResponseDTO struct {
	Tasks []TaskResponseDTO `json:"tasks"`
}

type AcceptedResponseDTO struct {
	Status string `json:"status"`
	ID     string `json:"id"`
}

type HealthResponseDTO struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

type ErrorResponseDTO struct {
	Error  string `json:"error"`
	Status string `json:"status"`
}

func ConvertTaskToDTO(task *models.Task) TaskResponseDTO {
	processingTime := task.UpdatedAt.Sub(task.CreatedAt)

	return TaskResponseDTO{
		ID:             task.ID,
		Status:         string(task.Status),
		Retries:        task.Retries,
		MaxRetries:     task.MaxRetries,
		CreatedAt:      task.CreatedAt,
		UpdatedAt:      task.UpdatedAt,
		ProcessingTime: processingTime.String(),
	}
}

func ConvertTasksToDTO(tasks []*models.Task) []TaskResponseDTO {
	result := make([]TaskResponseDTO, len(tasks))
	for i, task := range tasks {
		result[i] = ConvertTaskToDTO(task)
	}
	return result
}

func NewAcceptedResponse(taskID string) AcceptedResponseDTO {
	return AcceptedResponseDTO{
		Status: "accepted",
		ID:     taskID,
	}
}

func NewHealthResponse() HealthResponseDTO {
	return HealthResponseDTO{
		Status:    "healthy",
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

func NewErrorResponse(message string) ErrorResponseDTO {
	return ErrorResponseDTO{
		Error:  message,
		Status: "error",
	}
}

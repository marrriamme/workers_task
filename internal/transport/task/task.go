package task

import (
	"context"
	"net/http"
	"queue-worker/internal/transport/dto"
	"queue-worker/internal/transport/utils/request"
	"queue-worker/internal/transport/utils/response"
	"queue-worker/internal/usecase/task"
	"strings"
	"time"
)

type TaskService struct {
	u task.TaskUsecase
}

func NewHandler(
	u task.TaskUsecase,
) *TaskService {
	return &TaskService{
		u: u,
	}
}

func (h *TaskService) Enqueue(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		response.SendJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req dto.TaskRequestDTO
	if err := request.ParseData(r, &req); err != nil {
		response.HandleDomainError(w, err, "enqueue task")
		return
	}

	if req.ID == "" || req.Payload == "" {
		response.SendJSONError(w, http.StatusBadRequest, "missing required fields: ID and Payload")
		return
	}

	if req.MaxRetries < 0 {
		response.SendJSONError(w, http.StatusBadRequest, "max_retries must be non-negative")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.u.Enqueue(ctx, &req); err != nil {
		response.HandleDomainError(w, err, "enqueue task")
		return
	}

	response.SendAcceptedResponse(w, req.ID)
}

func (h *TaskService) GetTaskStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.SendJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	taskID := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if taskID == "" {
		response.SendJSONError(w, http.StatusBadRequest, "task ID is required")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	task, err := h.u.GetTask(ctx, taskID)
	if err != nil {
		response.HandleDomainError(w, err, "get task status")
		return
	}

	taskDTO := dto.ConvertTaskToDTO(task)
	response.SendJSONResponse(w, http.StatusOK, taskDTO)
}

func (h *TaskService) GetAllTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.SendJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	tasks, err := h.u.GetAllTasks(ctx)
	if err != nil {
		response.HandleDomainError(w, err, "get all tasks")
		return
	}

	tasksDTO := dto.ConvertTasksToDTO(tasks)
	response.SendJSONResponse(w, http.StatusOK, dto.TasksListResponseDTO{
		Tasks: tasksDTO,
	})
}

func (h *TaskService) Healthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		response.SendJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	response.SendHealthResponse(w)
}

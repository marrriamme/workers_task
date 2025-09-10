package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"queue-worker/internal/models/errs"
	"queue-worker/internal/transport/dto"
)

func SendJSONError(w http.ResponseWriter, statusCode int, message string) {
	errorDTO := dto.NewErrorResponse(message)
	SendJSONResponse(w, statusCode, errorDTO)
}

func SendJSONResponse(w http.ResponseWriter, statusCode int, body any) {
	if body == nil {
		w.WriteHeader(statusCode)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

func HandleDomainError(w http.ResponseWriter, err error, description string) {
	switch {
	case errors.Is(err, errs.ErrReadRequestData):
		SendJSONError(w, http.StatusBadRequest, "failed to read request body")
		log.Printf("read request data error: %s - %v", description, err)

	case errors.Is(err, errs.ErrParseRequestData):
		SendJSONError(w, http.StatusBadRequest, "invalid JSON format")
		log.Printf("parse request data error: %s - %v", description, err)

	case errors.Is(err, errs.ErrTaskValidation):
		SendJSONError(w, http.StatusBadRequest, fmt.Sprintf("%s: %v", description, err))
		log.Printf("task validation error: %s - %v", description, err)

	case errors.Is(err, errs.ErrTaskAlreadyExists):
		SendJSONError(w, http.StatusConflict, "task with this ID already exists")
		log.Printf("task already exists: %s - %v", description, err)

	case errors.Is(err, errs.ErrTaskNotFound):
		SendJSONError(w, http.StatusNotFound, "task not found")
		log.Printf("task not found: %s - %v", description, err)

	case errors.Is(err, errs.ErrQueueFull):
		SendJSONError(w, http.StatusServiceUnavailable, "queue is full, try again later")
		log.Printf("queue full: %s - %v", description, err)

	case errors.Is(err, errs.ErrTimeout):
		SendJSONError(w, http.StatusRequestTimeout, "operation timed out")
		log.Printf("timeout error: %s - %v", description, err)

	case errors.Is(err, errs.ErrInternal):
		SendJSONError(w, http.StatusInternalServerError, "internal server error")
		log.Printf("internal error: %s - %v", description, err)

	default:
		SendJSONError(w, http.StatusInternalServerError, "unexpected error occurred")
		log.Printf("unexpected error: %s - %v", description, err)
	}
}

func SendAcceptedResponse(w http.ResponseWriter, taskID string) {
	acceptedDTO := dto.NewAcceptedResponse(taskID)
	SendJSONResponse(w, http.StatusAccepted, acceptedDTO)
}

func SendHealthResponse(w http.ResponseWriter) {
	healthDTO := dto.NewHealthResponse()
	SendJSONResponse(w, http.StatusOK, healthDTO)
}

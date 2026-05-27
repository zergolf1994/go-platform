package response

import (
	"encoding/json"
	"net/http"
)

// APIResponse is the standard response format for all API endpoints
type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Meta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"perPage"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

// ─── Helpers ─────────────────────────────────────────────────────────

func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func OK(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusOK, APIResponse{Success: true, Data: data})
}

func OKWithMessage(w http.ResponseWriter, message string) {
	JSON(w, http.StatusOK, APIResponse{Success: true, Message: message})
}

func OKWithMeta(w http.ResponseWriter, data interface{}, meta *Meta) {
	JSON(w, http.StatusOK, APIResponse{Success: true, Data: data, Meta: meta})
}

func Created(w http.ResponseWriter, data interface{}) {
	JSON(w, http.StatusCreated, APIResponse{Success: true, Data: data})
}

func CreatedWithMessage(w http.ResponseWriter, message string) {
	JSON(w, http.StatusCreated, APIResponse{Success: true, Message: message})
}

func BadRequest(w http.ResponseWriter, message string) {
	JSON(w, http.StatusBadRequest, APIResponse{
		Success: false, Error: &APIError{Code: "BAD_REQUEST", Message: message},
	})
}

func Unauthorized(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Unauthorized"
	}
	JSON(w, http.StatusUnauthorized, APIResponse{
		Success: false, Error: &APIError{Code: "UNAUTHORIZED", Message: message},
	})
}

func Forbidden(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Forbidden"
	}
	JSON(w, http.StatusForbidden, APIResponse{
		Success: false, Error: &APIError{Code: "FORBIDDEN", Message: message},
	})
}

func NotFound(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Not found"
	}
	JSON(w, http.StatusNotFound, APIResponse{
		Success: false, Error: &APIError{Code: "NOT_FOUND", Message: message},
	})
}

func Conflict(w http.ResponseWriter, message string) {
	JSON(w, http.StatusConflict, APIResponse{
		Success: false, Error: &APIError{Code: "CONFLICT", Message: message},
	})
}

func InternalError(w http.ResponseWriter, message string) {
	if message == "" {
		message = "Internal server error"
	}
	JSON(w, http.StatusInternalServerError, APIResponse{
		Success: false, Error: &APIError{Code: "INTERNAL_ERROR", Message: message},
	})
}

func ValidationError(w http.ResponseWriter, message string) {
	JSON(w, http.StatusUnprocessableEntity, APIResponse{
		Success: false, Error: &APIError{Code: "VALIDATION_ERROR", Message: message},
	})
}

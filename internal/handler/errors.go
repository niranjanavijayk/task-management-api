package handler

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"task-management-api/internal/apperr"
)

// ErrorResponse is the single error format used by the whole API.
//
//	{"error": {"code": "TASK_NOT_FOUND", "message": "task not found"}}
type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// ErrorBody carries a machine-readable code and a human-readable message.
type ErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func respondError(c *gin.Context, status int, code, message string) {
	c.JSON(status, ErrorResponse{Error: ErrorBody{Code: code, Message: message}})
}

// writeError is the ONE place where domain errors become HTTP responses.
func writeError(c *gin.Context, err error) {
	var invalid *apperr.InvalidInputError

	switch {
	case errors.Is(err, apperr.ErrNotFound):
		respondError(c, http.StatusNotFound, "TASK_NOT_FOUND", "task not found")
	case errors.Is(err, apperr.ErrDuplicate):
		respondError(c, http.StatusConflict, "DUPLICATE_TITLE", "a task with this title already exists")
	case errors.As(err, &invalid):
		respondError(c, http.StatusBadRequest, "INVALID_INPUT", invalid.Message)
	default:
		// Log the details on the server, but never show them to the client.
		log.Printf("internal error: %v", err)
		respondError(c, http.StatusInternalServerError, "INTERNAL_ERROR", "something went wrong on our side")
	}
}

// writeBindError turns a JSON binding / validation failure into a 400 response.
func writeBindError(c *gin.Context, err error) {
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) && len(verrs) > 0 {
		respondError(c, http.StatusBadRequest, "VALIDATION_FAILED", describe(verrs[0]))
		return
	}
	respondError(c, http.StatusBadRequest, "INVALID_JSON",
		"request body must be valid JSON with the correct field types")
}

// describe converts one failed binding rule into a readable sentence.
func describe(fe validator.FieldError) string {
	field := strings.ToLower(fe.Field())
	switch fe.Tag() {
	case "required":
		return field + " is required"
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, strings.ReplaceAll(fe.Param(), " ", ", "))
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, fe.Param())
	default:
		return field + " is invalid"
	}
}

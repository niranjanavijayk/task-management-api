package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"task-management-api/internal/service"
)

// NewRouter builds the Gin engine with all routes and JSON error fallbacks.
func NewRouter(svc service.TaskService) *gin.Engine {
	r := gin.Default() // logger + panic recovery middleware
	r.HandleMethodNotAllowed = true

	// Unknown routes and wrong methods also use the standard error format.
	r.NoRoute(func(c *gin.Context) {
		respondError(c, http.StatusNotFound, "ROUTE_NOT_FOUND", "the requested route does not exist")
	})
	r.NoMethod(func(c *gin.Context) {
		respondError(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed for this route")
	})

	v1 := r.Group("/api/v1")
	NewTaskHandler(svc).RegisterRoutes(v1)

	return r
}

// Command server starts the Task Management REST API.
package main

import (
	"log"
	"os"

	"task-management-api/internal/handler"
	"task-management-api/internal/repository"
	"task-management-api/internal/service"
)

func main() {
	// Wire the layers together: Repository -> Service -> Handler.
	repo := repository.NewMemoryTaskRepository()
	svc := service.NewTaskService(repo)
	router := handler.NewRouter(svc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Task Management API listening on http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

package main

import (
	"log"
	"task-mangement/database"
	"task-mangement/handlers"
	"task-mangement/middleware"
	"task-mangement/repository"
	"task-mangement/services"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	client := database.Client
	userCollection := database.OpenCollection(client, "users")
	taskCollection := database.OpenCollection(client, "tasks")

	userRepo := repository.NewUserRepository(userCollection)
	taskRepo := repository.NewTaskRepository(taskCollection)
	authService := service.NewAuthService(userRepo)
	taskService := service.NewTaskService(taskRepo)

	authHandler := handlers.NewAuthHandler(authService)
	auth := r.Group("/api/v1/auth")
	{
		auth.POST("/register", authHandler.Signup)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	adminHandler := handlers.NewAdminHandler(authService)
	taskHandler := handlers.NewTaskHandler(taskService)

	admin := r.Group("/api/v1/admin")
	admin.Use(middleware.Authenticate())
	{
		admin.GET("/users", adminHandler.GetUsers)
		admin.GET("/tasks", taskHandler.GetAllTasks)
	}

	task := r.Group("/api/v1/tasks")
	task.Use(middleware.Authenticate())
	{
		task.GET("", taskHandler.GetTasks)
		task.GET("/search", taskHandler.SearchTasks)
		task.GET("/:id", taskHandler.GetTask)
		task.POST("", taskHandler.CreateTask)
		task.PUT("/:id", taskHandler.UpdateTask)
		task.PATCH("/:id/status", taskHandler.UpdateTaskStatus)
		task.DELETE("/:id", taskHandler.DeleteTask)
		task.GET("/tasks/status/:status", taskHandler.GetTask)
		task.GET("/tasks/priority/:priority", taskHandler.GetTask)
	}

	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

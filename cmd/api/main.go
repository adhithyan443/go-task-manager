package main

import (
	"log"

	httpdelivery "github.com/adhithyan443/go-task-manager/internal/delivery/http"
	"github.com/adhithyan443/go-task-manager/internal/repository"
	"github.com/adhithyan443/go-task-manager/internal/usecase"
	"github.com/gin-gonic/gin"
)

func main() {
	taskRepo := repository.NewTaskRepository()
	taskUsecase := usecase.NewTaskUsecase(taskRepo)
	taskHandler := httpdelivery.NewTaskHandler(taskUsecase)

	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	taskHandler.RegisterRoutes(router)

	log.Println("Starting Go Task Manager API on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

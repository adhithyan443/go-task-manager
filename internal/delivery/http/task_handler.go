package http

import (
	"net/http"

	"github.com/adhithyan443/go-task-manager/internal/usecase"
	"github.com/gin-gonic/gin"
)

// TaskHandler handles HTTP requests for tasks.
type TaskHandler struct {
	usecase usecase.TaskUsecase
}

// NewTaskHandler creates a new TaskHandler with the given usecase.
func NewTaskHandler(uc usecase.TaskUsecase) *TaskHandler {
	return &TaskHandler{usecase: uc}
}

// RegisterRoutes registers task HTTP endpoints on the provided Gin router.
func (h *TaskHandler) RegisterRoutes(router gin.IRouter) {
	router.Any("/tasks", h.handleTasks)
}

func (h *TaskHandler) handleTasks(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, gin.H{
		"message": "not implemented",
	})
}

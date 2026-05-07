package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shinozakijo/task-management/internal/domain"
)

type TaskHandler struct {
	taskService domain.TaskService
}

func NewTaskHandler(taskService domain.TaskService) *TaskHandler {
	return &TaskHandler{taskService: taskService}
}

func (h *TaskHandler) Create(c *gin.Context) {
	userID := c.GetString("user_id")
	projectID := c.Param("id")

	var req struct {
		Title       string              `json:"title" binding:"required"`
		Description string              `json:"description"`
		Priority    domain.TaskPriority `json:"priority"`
		AssigneeID  string              `json:"assignee_id"`
		DueDate     time.Time           `json:"due_date"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Priority == "" {
		req.Priority = domain.TaskPriorityMedium
	}

	task, err := h.taskService.Create(projectID, userID, req.Title, req.Description, req.Priority, &req.AssigneeID, &req.DueDate)
	if err != nil {
		handlerServerError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": task})
}

func (h *TaskHandler) ListByProject(c *gin.Context) {
	projectID := c.Param("id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	tasks, err := h.taskService.List(projectID, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tasks})
}

func (h *TaskHandler) GetByID(c *gin.Context) {
	task, err := h.taskService.GetByID(c.Param("id"), c.GetString("user_id"))
	if err != nil {
		handlerServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *TaskHandler) Update(c *gin.Context) {
	userID := c.GetString("user_id")
	var req struct {
		Title       string              `json:"title"`
		Description string              `json:"description"`
		Priority    domain.TaskPriority `json:"priority"`
		AssigneeID  string              `json:"assignee_id"`
		DueDate     time.Time           `json:"due_date"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updates := map[string]interface{}{
		"title":       req.Title,
		"description": req.Description,
		"priority":    req.Priority,
		"assignee_id": req.AssigneeID,
		"due_date":    req.DueDate,
	}
	task, err := h.taskService.Update(c.Param("id"), userID, updates)
	if err != nil {
		handlerServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	var req struct {
		Status domain.TaskStatus `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.taskService.UpdateStatus(c.Param("id"), req.Status)
	if err != nil {
		handlerServerError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": task})
}

func (h *TaskHandler) Delete(c *gin.Context) {
	userID := c.GetString("user_id")
	if err := h.taskService.Delete(c.Param("id"), userID); err != nil {
		handlerServerError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func handlerServerError(c *gin.Context, err error)

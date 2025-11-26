package handler

import (
	"go-server/internal/models"
	"go-server/internal/repository"
	"go-server/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type MaintenanceTaskHandler struct {
	repo repository.MaintenanceTaskRepository
}

func NewMaintenanceTaskHandler(repo repository.MaintenanceTaskRepository) *MaintenanceTaskHandler {
	return &MaintenanceTaskHandler{repo: repo}
}

// CreateTask godoc
// @Summary Create a new maintenance task
// @Description Create a new maintenance task for an asset
// @Tags Maintenance Tasks
// @Accept json
// @Produce json
// @Param task body models.MaintenanceTask true "Task data"
// @Success 201 {object} object{status=string,message=string,data=models.MaintenanceTask}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /tasks [post]
func (h *MaintenanceTaskHandler) CreateTask(c *gin.Context) {
	var task models.MaintenanceTask

	if err := c.ShouldBindJSON(&task); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.repo.Create(c.Request.Context(), &task); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create task", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Maintenance task created successfully", task)
}

// GetTask godoc
// @Summary Get task by ID
// @Description Retrieve a specific maintenance task by its ID
// @Tags Maintenance Tasks
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Success 200 {object} object{status=string,message=string,data=models.MaintenanceTask}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 404 {object} object{status=string,message=string,error=string}
// @Router /tasks/{id} [get]
func (h *MaintenanceTaskHandler) GetTask(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid task ID", err)
		return
	}

	task, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Task not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Task retrieved successfully", task)
}

// GetTasksByAsset godoc
// @Summary Get tasks by asset ID
// @Description Retrieve all maintenance tasks for a specific asset
// @Tags Maintenance Tasks
// @Accept json
// @Produce json
// @Param assetId path int true "Asset ID"
// @Success 200 {object} object{status=string,message=string,data=[]models.MaintenanceTask}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /assets/{assetId}/tasks [get]
func (h *MaintenanceTaskHandler) GetTasksByAsset(c *gin.Context) {
	assetID, err := strconv.ParseInt(c.Param("assetId"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err)
		return
	}

	tasks, err := h.repo.GetByAssetID(c.Request.Context(), assetID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve tasks", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Tasks retrieved successfully", tasks)
}

// GetAllTasks godoc
// @Summary Get all tasks
// @Description Retrieve a list of all maintenance tasks
// @Tags Maintenance Tasks
// @Accept json
// @Produce json
// @Success 200 {object} object{status=string,message=string,data=[]models.MaintenanceTask}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /tasks [get]
func (h *MaintenanceTaskHandler) GetAllTasks(c *gin.Context) {
	tasks, err := h.repo.GetAll(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve tasks", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Tasks retrieved successfully", tasks)
}

// UpdateTask godoc
// @Summary Update task
// @Description Update maintenance task information by ID
// @Tags Maintenance Tasks
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Param task body models.MaintenanceTask true "Task update data"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /tasks/{id} [put]
func (h *MaintenanceTaskHandler) UpdateTask(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid task ID", err)
		return
	}

	var task models.MaintenanceTask
	if err := c.ShouldBindJSON(&task); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	task.TaskID = id
	if err := h.repo.Update(c.Request.Context(), &task); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update task", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "Task updated successfully")
}

// DeleteTask godoc
// @Summary Delete task
// @Description Delete a maintenance task by ID
// @Tags Maintenance Tasks
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /tasks/{id} [delete]
func (h *MaintenanceTaskHandler) DeleteTask(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid task ID", err)
		return
	}

	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete task", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "Task deleted successfully")
}

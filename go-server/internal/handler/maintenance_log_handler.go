package handler

import (
	"go-server/internal/models"
	"go-server/internal/repository"
	"go-server/internal/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type MaintenanceLogHandler struct {
	logRepo  repository.MaintenanceLogRepository
	taskRepo repository.MaintenanceTaskRepository
}

func NewMaintenanceLogHandler(logRepo repository.MaintenanceLogRepository, taskRepo repository.MaintenanceTaskRepository) *MaintenanceLogHandler {
	return &MaintenanceLogHandler{
		logRepo:  logRepo,
		taskRepo: taskRepo,
	}
}

// CreateLog godoc
// @Summary Create a new maintenance log
// @Description Create a new maintenance log entry and update task completion date
// @Tags Maintenance Logs
// @Accept json
// @Produce json
// @Param log body models.MaintenanceLog true "Log data"
// @Success 201 {object} object{status=string,message=string,data=models.MaintenanceLog}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /logs [post]
func (h *MaintenanceLogHandler) CreateLog(c *gin.Context) {
	var log models.MaintenanceLog

	if err := c.ShouldBindJSON(&log); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Create the log
	if err := h.logRepo.Create(c.Request.Context(), &log); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create log", err)
		return
	}

	// Update the last_completed_date on the related task
	dateStr := log.CompletionDate.Format("2006-01-02")
	if err := h.taskRepo.UpdateLastCompletedDate(c.Request.Context(), log.TaskID, dateStr); err != nil {
		// Log error but don't fail the request
		c.Error(err)
	}

	utils.SuccessResponse(c, http.StatusCreated, "Maintenance log created successfully", log)
}

// GetLog godoc
// @Summary Get log by ID
// @Description Retrieve a specific maintenance log by its ID
// @Tags Maintenance Logs
// @Accept json
// @Produce json
// @Param id path int true "Log ID"
// @Success 200 {object} object{status=string,message=string,data=models.MaintenanceLog}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 404 {object} object{status=string,message=string,error=string}
// @Router /logs/{id} [get]
func (h *MaintenanceLogHandler) GetLog(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid log ID", err)
		return
	}

	log, err := h.logRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Log not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Log retrieved successfully", log)
}

// GetLogsByTask godoc
// @Summary Get logs by task ID
// @Description Retrieve all maintenance logs for a specific task
// @Tags Maintenance Logs
// @Accept json
// @Produce json
// @Param taskId path int true "Task ID"
// @Success 200 {object} object{status=string,message=string,data=[]models.MaintenanceLog}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /tasks/{taskId}/logs [get]
func (h *MaintenanceLogHandler) GetLogsByTask(c *gin.Context) {
	taskID, err := strconv.ParseInt(c.Param("taskId"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid task ID", err)
		return
	}

	logs, err := h.logRepo.GetByTaskID(c.Request.Context(), taskID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve logs", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Logs retrieved successfully", logs)
}

// GetAllLogs godoc
// @Summary Get all logs
// @Description Retrieve a list of all maintenance logs
// @Tags Maintenance Logs
// @Accept json
// @Produce json
// @Success 200 {object} object{status=string,message=string,data=[]models.MaintenanceLog}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /logs [get]
func (h *MaintenanceLogHandler) GetAllLogs(c *gin.Context) {
	logs, err := h.logRepo.GetAll(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve logs", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Logs retrieved successfully", logs)
}

// UpdateLog godoc
// @Summary Update log
// @Description Update maintenance log information by ID
// @Tags Maintenance Logs
// @Accept json
// @Produce json
// @Param id path int true "Log ID"
// @Param log body models.MaintenanceLog true "Log update data"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /logs/{id} [put]
func (h *MaintenanceLogHandler) UpdateLog(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid log ID", err)
		return
	}

	var log models.MaintenanceLog
	if err := c.ShouldBindJSON(&log); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	log.LogID = id
	if err := h.logRepo.Update(c.Request.Context(), &log); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update log", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "Log updated successfully")
}

// DeleteLog godoc
// @Summary Delete log
// @Description Delete a maintenance log by ID
// @Tags Maintenance Logs
// @Accept json
// @Produce json
// @Param id path int true "Log ID"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /logs/{id} [delete]
func (h *MaintenanceLogHandler) DeleteLog(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid log ID", err)
		return
	}

	if err := h.logRepo.Delete(c.Request.Context(), id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete log", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "Log deleted successfully")
}

// GetUpcomingMaintenanceTasks godoc
// @Summary Get upcoming maintenance tasks
// @Description Returns tasks that are due for maintenance based on frequency and last completed date
// @Tags Maintenance
// @Accept json
// @Produce json
// @Param days query int false "Number of days to look ahead (default: 30)"
// @Success 200 {object} object{status=string,message=string,data=[]object}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /maintenance/upcoming [get]
func (h *MaintenanceLogHandler) GetUpcomingMaintenanceTasks(c *gin.Context) {
	// Get days parameter (default to 30 days)
	daysStr := c.DefaultQuery("days", "30")
	days, err := strconv.Atoi(daysStr)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid days parameter", err)
		return
	}

	// Get all tasks
	tasks, err := h.taskRepo.GetAll(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve tasks", err)
		return
	}

	// Filter tasks that are due within the specified days
	var upcomingTasks []map[string]interface{}
	now := time.Now()

	for _, task := range tasks {
		if task.LastCompletedDate == nil {
			// Never completed, so it's overdue
			upcomingTasks = append(upcomingTasks, map[string]interface{}{
				"task":       task,
				"status":     "never_completed",
				"days_until": 0,
				"is_overdue": true,
			})
			continue
		}

		// Calculate next due date
		nextDue := task.LastCompletedDate.AddDate(0, 0, task.FrequencyDays)
		daysUntil := int(nextDue.Sub(now).Hours() / 24)

		if daysUntil <= days {
			status := "upcoming"
			isOverdue := false
			if daysUntil < 0 {
				status = "overdue"
				isOverdue = true
			}

			upcomingTasks = append(upcomingTasks, map[string]interface{}{
				"task":       task,
				"status":     status,
				"days_until": daysUntil,
				"next_due":   nextDue.Format("2006-01-02"),
				"is_overdue": isOverdue,
			})
		}
	}

	utils.SuccessResponse(c, http.StatusOK, "Upcoming maintenance tasks retrieved", upcomingTasks)
}

package handler

import (
	"go-server/internal/models"
	"go-server/internal/repository"
	"go-server/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	repo repository.UserRepository
}

func NewUserHandler(repo repository.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user account with email and password
// @Tags Users
// @Accept json
// @Produce json
// @Param user body object{full_name=string,email=string,password=string,reminder_preference_days=int} true "User creation data"
// @Success 201 {object} object{status=string,message=string,data=models.User}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req struct {
		FullName               string `json:"full_name" binding:"required"`
		Email                  string `json:"email" binding:"required,email"`
		Password               string `json:"password" binding:"required,min=6"`
		ReminderPreferenceDays int    `json:"reminder_preference_days"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to hash password", err)
		return
	}

	// Set default reminder preference if not provided
	if req.ReminderPreferenceDays == 0 {
		req.ReminderPreferenceDays = 7
	}

	user := &models.User{
		FullName:               req.FullName,
		Email:                  req.Email,
		PasswordHash:           string(hashedPassword),
		ReminderPreferenceDays: req.ReminderPreferenceDays,
	}

	if err := h.repo.Create(c.Request.Context(), user); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create user", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "User created successfully", user)
}

// GetUser godoc
// @Summary Get user by ID
// @Description Retrieve a specific user by their ID
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} object{status=string,message=string,data=models.User}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 404 {object} object{status=string,message=string,error=string}
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	user, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "User not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "User retrieved successfully", user)
}

// GetAllUsers godoc
// @Summary Get all users
// @Description Retrieve a list of all users
// @Tags Users
// @Accept json
// @Produce json
// @Success 200 {object} object{status=string,message=string,data=[]models.User}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /users [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.repo.GetAll(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve users", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Users retrieved successfully", users)
}

// UpdateUser godoc
// @Summary Update user
// @Description Update user information by ID
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Param user body object{full_name=string,email=string,reminder_preference_days=int} true "User update data"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	var req struct {
		FullName               string `json:"full_name" binding:"required"`
		Email                  string `json:"email" binding:"required,email"`
		ReminderPreferenceDays int    `json:"reminder_preference_days"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	user := &models.User{
		UserID:                 id,
		FullName:               req.FullName,
		Email:                  req.Email,
		ReminderPreferenceDays: req.ReminderPreferenceDays,
	}

	if err := h.repo.Update(c.Request.Context(), user); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update user", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "User updated successfully")
}

// DeleteUser godoc
// @Summary Delete user
// @Description Delete a user by ID
// @Tags Users
// @Accept json
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete user", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "User deleted successfully")
}

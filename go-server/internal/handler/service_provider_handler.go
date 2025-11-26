package handler

import (
	"go-server/internal/models"
	"go-server/internal/repository"
	"go-server/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ServiceProviderHandler struct {
	repo repository.ServiceProviderRepository
}

func NewServiceProviderHandler(repo repository.ServiceProviderRepository) *ServiceProviderHandler {
	return &ServiceProviderHandler{repo: repo}
}

// CreateProvider godoc
// @Summary Create a new service provider
// @Description Create a new service provider for a user
// @Tags Service Providers
// @Accept json
// @Produce json
// @Param provider body models.ServiceProvider true "Provider data"
// @Success 201 {object} object{status=string,message=string,data=models.ServiceProvider}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /providers [post]
func (h *ServiceProviderHandler) CreateProvider(c *gin.Context) {
	var provider models.ServiceProvider

	if err := c.ShouldBindJSON(&provider); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.repo.Create(c.Request.Context(), &provider); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create provider", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Service provider created successfully", provider)
}

// GetProvider godoc
// @Summary Get provider by ID
// @Description Retrieve a specific service provider by its ID
// @Tags Service Providers
// @Accept json
// @Produce json
// @Param id path int true "Provider ID"
// @Success 200 {object} object{status=string,message=string,data=models.ServiceProvider}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 404 {object} object{status=string,message=string,error=string}
// @Router /providers/{id} [get]
func (h *ServiceProviderHandler) GetProvider(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid provider ID", err)
		return
	}

	provider, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Provider not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Provider retrieved successfully", provider)
}

// GetProvidersByUser godoc
// @Summary Get providers by user ID
// @Description Retrieve all service providers for a specific user
// @Tags Service Providers
// @Accept json
// @Produce json
// @Param userId path int true "User ID"
// @Success 200 {object} object{status=string,message=string,data=[]models.ServiceProvider}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /users/{userId}/providers [get]
func (h *ServiceProviderHandler) GetProvidersByUser(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	providers, err := h.repo.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve providers", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Providers retrieved successfully", providers)
}

// GetAllProviders godoc
// @Summary Get all providers
// @Description Retrieve a list of all service providers
// @Tags Service Providers
// @Accept json
// @Produce json
// @Success 200 {object} object{status=string,message=string,data=[]models.ServiceProvider}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /providers [get]
func (h *ServiceProviderHandler) GetAllProviders(c *gin.Context) {
	providers, err := h.repo.GetAll(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve providers", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Providers retrieved successfully", providers)
}

// UpdateProvider godoc
// @Summary Update provider
// @Description Update service provider information by ID
// @Tags Service Providers
// @Accept json
// @Produce json
// @Param id path int true "Provider ID"
// @Param provider body models.ServiceProvider true "Provider update data"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /providers/{id} [put]
func (h *ServiceProviderHandler) UpdateProvider(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid provider ID", err)
		return
	}

	var provider models.ServiceProvider
	if err := c.ShouldBindJSON(&provider); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	provider.ProviderID = id
	if err := h.repo.Update(c.Request.Context(), &provider); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update provider", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "Provider updated successfully")
}

// DeleteProvider godoc
// @Summary Delete provider
// @Description Delete a service provider by ID
// @Tags Service Providers
// @Accept json
// @Produce json
// @Param id path int true "Provider ID"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /providers/{id} [delete]
func (h *ServiceProviderHandler) DeleteProvider(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid provider ID", err)
		return
	}

	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete provider", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "Provider deleted successfully")
}

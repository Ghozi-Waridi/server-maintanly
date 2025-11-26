package handler

import (
	"go-server/internal/models"
	"go-server/internal/repository"
	"go-server/internal/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AssetHandler struct {
	repo repository.AssetRepository
}

func NewAssetHandler(repo repository.AssetRepository) *AssetHandler {
	return &AssetHandler{repo: repo}
}

// CreateAsset godoc
// @Summary Create a new asset
// @Description Create a new asset for a user
// @Tags Assets
// @Accept json
// @Produce json
// @Param asset body models.Asset true "Asset data"
// @Success 201 {object} object{status=string,message=string,data=models.Asset}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /assets [post]
func (h *AssetHandler) CreateAsset(c *gin.Context) {
	var asset models.Asset

	if err := c.ShouldBindJSON(&asset); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if err := h.repo.Create(c.Request.Context(), &asset); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to create asset", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Asset created successfully", asset)
}

// GetAsset godoc
// @Summary Get asset by ID
// @Description Retrieve a specific asset by its ID
// @Tags Assets
// @Accept json
// @Produce json
// @Param id path int true "Asset ID"
// @Success 200 {object} object{status=string,message=string,data=models.Asset}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 404 {object} object{status=string,message=string,error=string}
// @Router /assets/{id} [get]
func (h *AssetHandler) GetAsset(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err)
		return
	}

	asset, err := h.repo.GetByID(c.Request.Context(), id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Asset not found", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Asset retrieved successfully", asset)
}

// GetAssetsByUser godoc
// @Summary Get assets by user ID
// @Description Retrieve all assets belonging to a specific user
// @Tags Assets
// @Accept json
// @Produce json
// @Param userId path int true "User ID"
// @Success 200 {object} object{status=string,message=string,data=[]models.Asset}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /users/{userId}/assets [get]
func (h *AssetHandler) GetAssetsByUser(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	assets, err := h.repo.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve assets", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Assets retrieved successfully", assets)
}

// GetAllAssets godoc
// @Summary Get all assets
// @Description Retrieve a list of all assets
// @Tags Assets
// @Accept json
// @Produce json
// @Success 200 {object} object{status=string,message=string,data=[]models.Asset}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /assets [get]
func (h *AssetHandler) GetAllAssets(c *gin.Context) {
	assets, err := h.repo.GetAll(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve assets", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Assets retrieved successfully", assets)
}

// UpdateAsset godoc
// @Summary Update asset
// @Description Update asset information by ID
// @Tags Assets
// @Accept json
// @Produce json
// @Param id path int true "Asset ID"
// @Param asset body models.Asset true "Asset update data"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /assets/{id} [put]
func (h *AssetHandler) UpdateAsset(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err)
		return
	}

	var asset models.Asset
	if err := c.ShouldBindJSON(&asset); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	asset.AssetID = id
	if err := h.repo.Update(c.Request.Context(), &asset); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to update asset", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "Asset updated successfully")
}

// DeleteAsset godoc
// @Summary Delete asset
// @Description Delete an asset by ID
// @Tags Assets
// @Accept json
// @Produce json
// @Param id path int true "Asset ID"
// @Success 200 {object} object{status=string,message=string}
// @Failure 400 {object} object{status=string,message=string,error=string}
// @Failure 500 {object} object{status=string,message=string,error=string}
// @Router /assets/{id} [delete]
func (h *AssetHandler) DeleteAsset(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid asset ID", err)
		return
	}

	if err := h.repo.Delete(c.Request.Context(), id); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to delete asset", err)
		return
	}

	utils.SimpleSuccessResponse(c, http.StatusOK, "Asset deleted successfully")
}

package handler

import (
	"errors"
	"net/http"

	"XMGolangExercise/internal/model"
	"XMGolangExercise/internal/repository"
	"XMGolangExercise/internal/service"
	"XMGolangExercise/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CompanyHandler struct {
	service service.CompanyService
	logger  logger.Logger
}

func NewCompanyHandler(service service.CompanyService, log logger.Logger) *CompanyHandler {
	return &CompanyHandler{
		service: service,
		logger:  log,
	}
}

type CreateCompanyRequest struct {
	ID              uuid.UUID         `json:"id" binding:"required"`
	Name            string            `json:"name" binding:"required,max=15"`
	Description     *string           `json:"description,omitempty" binding:"omitempty,max=3000"`
	EmployeesAmount int               `json:"employees_amount" binding:"required,min=0"`
	Registered      bool              `json:"registered"`
	Type            model.CompanyType `json:"type" binding:"required,oneof=Corporations NonProfit Cooperative 'Sole Proprietorship'"`
}

func (h *CompanyHandler) Create(c *gin.Context) {
	var req CreateCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("invalid request body", logger.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	company := &model.Company{
		ID:              req.ID,
		Name:            req.Name,
		Description:     req.Description,
		EmployeesAmount: req.EmployeesAmount,
		Registered:      req.Registered,
		Type:            req.Type,
	}

	if err := h.service.Create(c.Request.Context(), company); err != nil {
		if err == repository.ErrCompanyExists {
			c.JSON(http.StatusConflict, gin.H{"error": "company with this name already exists"})
			return
		}
		h.logger.Error("failed to create company", logger.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, company)
}

func (h *CompanyHandler) Get(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid company id"})
		return
	}

	company, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrCompanyNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "company not found"})
			return
		}
		h.logger.Error("failed to get company", logger.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, company)
}

type PatchCompanyRequest struct {
	Name            *string            `json:"name,omitempty" binding:"omitempty,max=15"`
	Description     *string            `json:"description,omitempty" binding:"omitempty,max=3000"`
	EmployeesAmount *int               `json:"employees_amount,omitempty" binding:"omitempty,min=0"`
	Registered      *bool              `json:"registered,omitempty"`
	Type            *model.CompanyType `json:"type,omitempty" binding:"omitempty,oneof=Corporations NonProfit Cooperative 'Sole Proprietorship'"`
}

func (h *CompanyHandler) Patch(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid company id"})
		return
	}

	var req PatchCompanyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("invalid request body", logger.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	patch := &model.CompanyPatch{
		Name:            req.Name,
		Description:     req.Description,
		EmployeesAmount: req.EmployeesAmount,
		Registered:      req.Registered,
		Type:            req.Type,
	}

	company, err := h.service.Patch(c.Request.Context(), id, patch)
	if err != nil {
		if errors.Is(err, repository.ErrCompanyNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "company not found"})
			return
		}
		if err == repository.ErrCompanyExists {
			c.JSON(http.StatusConflict, gin.H{"error": "company with this name already exists"})
			return
		}
		h.logger.Error("failed to patch company", logger.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, company)
}

func (h *CompanyHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid company id"})
		return
	}

	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrCompanyNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "company not found"})
			return
		}
		h.logger.Error("failed to delete company", logger.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.Status(http.StatusNoContent)
}

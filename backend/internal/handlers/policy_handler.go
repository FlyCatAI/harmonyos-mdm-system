package handlers

import (
	"encoding/json"
	"net/http"

	"harmonyos-mdm/internal/models"
	"harmonyos-mdm/internal/repositories"
	"harmonyos-mdm/internal/services"

	"github.com/gin-gonic/gin"
)

type PolicyHandler struct {
	policyService services.PolicyService
}

func NewPolicyHandler(policyService services.PolicyService) *PolicyHandler {
	return &PolicyHandler{
		policyService: policyService,
	}
}

func (h *PolicyHandler) RegisterRoutes(router *gin.RouterGroup) {
	policies := router.Group("/policies")
	{
		policies.POST("/", h.CreatePolicy)
		policies.GET("/", h.ListPolicies)
		policies.GET("/:id", h.GetPolicy)
		policies.PUT("/:id", h.UpdatePolicy)
		policies.DELETE("/:id", h.DeletePolicy)
		policies.POST("/:id/devices/:device_id", h.ApplyPolicyToDevice)
		policies.DELETE("/:id/devices/:device_id", h.RemovePolicyFromDevice)
		policies.GET("/devices/:device_id", h.GetDevicePolicies)
	}
}

type CreatePolicyRequest struct {
	Name        string            `json:"name" binding:"required"`
	Description string            `json:"description"`
	Type        models.PolicyType `json:"type" binding:"required"`
	Config      json.RawMessage   `json:"config" binding:"required"`
	IsActive    bool              `json:"is_active"`
}

type UpdatePolicyRequest struct {
	Name        string            `json:"name" binding:"required"`
	Description string            `json:"description"`
	Type        models.PolicyType `json:"type" binding:"required"`
	Config      json.RawMessage   `json:"config" binding:"required"`
	IsActive    bool              `json:"is_active"`
}

func (h *PolicyHandler) CreatePolicy(c *gin.Context) {
	var req CreatePolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	policy := &models.Policy{
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Config:      req.Config,
		IsActive:    req.IsActive,
	}

	if err := h.policyService.CreatePolicy(c.Request.Context(), policy); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, policy)
}

func (h *PolicyHandler) GetPolicy(c *gin.Context) {
	id := c.Param("id")
	policy, err := h.policyService.GetPolicy(c.Request.Context(), id)
	if err != nil {
		if err == repositories.ErrPolicyNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "策略未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, policy)
}

func (h *PolicyHandler) UpdatePolicy(c *gin.Context) {
	id := c.Param("id")

	existingPolicy, err := h.policyService.GetPolicy(c.Request.Context(), id)
	if err != nil {
		if err == repositories.ErrPolicyNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "策略未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var req UpdatePolicyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existingPolicy.Name = req.Name
	existingPolicy.Description = req.Description
	existingPolicy.Type = req.Type
	existingPolicy.Config = req.Config
	existingPolicy.IsActive = req.IsActive

	if err := h.policyService.UpdatePolicy(c.Request.Context(), existingPolicy); err != nil {
		if err == repositories.ErrPolicyNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "策略未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, existingPolicy)
}

func (h *PolicyHandler) DeletePolicy(c *gin.Context) {
	id := c.Param("id")
	if err := h.policyService.DeletePolicy(c.Request.Context(), id); err != nil {
		if err == repositories.ErrPolicyNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "策略未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "策略删除成功"})
}

func (h *PolicyHandler) ListPolicies(c *gin.Context) {
	policies, err := h.policyService.ListPolicies(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"policies": policies,
	})
}

func (h *PolicyHandler) ApplyPolicyToDevice(c *gin.Context) {
	policyID := c.Param("id")
	deviceID := c.Param("device_id")

	if err := h.policyService.ApplyPolicyToDevice(c.Request.Context(), deviceID, policyID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "策略已应用到设备"})
}

func (h *PolicyHandler) RemovePolicyFromDevice(c *gin.Context) {
	policyID := c.Param("id")
	deviceID := c.Param("device_id")

	if err := h.policyService.RemovePolicyFromDevice(c.Request.Context(), deviceID, policyID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "策略已从设备移除"})
}

func (h *PolicyHandler) GetDevicePolicies(c *gin.Context) {
	deviceID := c.Param("device_id")

	policies, err := h.policyService.GetDevicePolicies(c.Request.Context(), deviceID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"device_id": deviceID,
		"policies":  policies,
	})
}

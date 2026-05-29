package handlers

import (
	"net/http"
	"strconv"

	"harmonyos-mdm/internal/models"
	"harmonyos-mdm/internal/repositories"
	"harmonyos-mdm/internal/services"

	"github.com/gin-gonic/gin"
)

type DeviceHandler struct {
	deviceService services.DeviceService
}

func NewDeviceHandler(deviceService services.DeviceService) *DeviceHandler {
	return &DeviceHandler{
		deviceService: deviceService,
	}
}

func (h *DeviceHandler) RegisterRoutes(router *gin.RouterGroup) {
	devices := router.Group("/devices")
	{
		devices.POST("/", h.RegisterDevice)
		devices.GET("/", h.ListDevices)
		devices.GET("/:id", h.GetDevice)
		devices.PUT("/:id", h.UpdateDevice)
		devices.DELETE("/:id", h.DeleteDevice)
		devices.POST("/:id/status", h.UpdateDeviceStatus)
		devices.POST("/heartbeat", h.Heartbeat)
		devices.GET("/group/:group_id", h.GetDevicesByGroup)
	}
}

func (h *DeviceHandler) RegisterDevice(c *gin.Context) {
	var req CreateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	device := models.Device{
		DeviceSN:     req.DeviceSN,
		DeviceModel:  req.DeviceModel,
		OSVersion:    req.OSVersion,
		Manufacturer: req.Manufacturer,
		IMEI:         req.IMEI,
		MacAddress:   req.MacAddress,
	}

	if err := h.deviceService.RegisterDevice(c.Request.Context(), &device); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, device)
}

func (h *DeviceHandler) GetDevice(c *gin.Context) {
	id := c.Param("id")
	device, err := h.deviceService.GetDevice(c.Request.Context(), id)
	if err != nil {
		if err == repositories.ErrDeviceNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "设备未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, device)
}

func (h *DeviceHandler) UpdateDevice(c *gin.Context) {
	id := c.Param("id")

	existingDevice, err := h.deviceService.GetDevice(c.Request.Context(), id)
	if err != nil {
		if err == repositories.ErrDeviceNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "设备未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var req UpdateDeviceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	existingDevice.DeviceModel = req.DeviceModel
	existingDevice.OSVersion = req.OSVersion
	existingDevice.Manufacturer = req.Manufacturer
	existingDevice.IMEI = req.IMEI
	existingDevice.MacAddress = req.MacAddress
	existingDevice.GroupID = req.GroupID

	if err := h.deviceService.UpdateDevice(c.Request.Context(), existingDevice); err != nil {
		if err == repositories.ErrDeviceNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "设备未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, existingDevice)
}

func (h *DeviceHandler) DeleteDevice(c *gin.Context) {
	id := c.Param("id")
	if err := h.deviceService.DeleteDevice(c.Request.Context(), id); err != nil {
		if err == repositories.ErrDeviceNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "设备未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "设备删除成功"})
}

func (h *DeviceHandler) ListDevices(c *gin.Context) {
	offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if err != nil || offset < 0 {
		offset = 0
	}

	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	devices, err := h.deviceService.ListDevices(c.Request.Context(), offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"devices": devices,
		"offset":  offset,
		"limit":   limit,
	})
}

func (h *DeviceHandler) UpdateDeviceStatus(c *gin.Context) {
	id := c.Param("id")
	var request struct {
		Status models.DeviceStatus `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.deviceService.UpdateDeviceStatus(c.Request.Context(), id, request.Status); err != nil {
		if err == repositories.ErrDeviceNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "设备未找到"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "状态更新成功"})
}

func (h *DeviceHandler) Heartbeat(c *gin.Context) {
	var request struct {
		DeviceSN string `json:"device_sn" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.deviceService.Heartbeat(c.Request.Context(), request.DeviceSN); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "心跳接收成功"})
}

func (h *DeviceHandler) GetDevicesByGroup(c *gin.Context) {
	groupID := c.Param("group_id")

	devices, err := h.deviceService.GetDevicesByGroup(c.Request.Context(), groupID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"devices": devices,
		"group_id": groupID,
	})
}

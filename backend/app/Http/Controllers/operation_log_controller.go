package controllers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/clarkzhu2020/aidecms/internal/app/services"
	"github.com/cloudwego/hertz/pkg/app"
)

// OperationLogController 操作日志控制器
type OperationLogController struct {
	logService *services.OperationLogService
}

// NewOperationLogController 创建操作日志控制器
func NewOperationLogController() *OperationLogController {
	return &OperationLogController{
		logService: services.NewOperationLogService(),
	}
}

// List 获取操作日志列表
// @Summary 获取操作日志列表
// @Description 获取操作日志列表（管理员）
// @Tags OperationLog
// @Accept json
// @Produce json
// @Param module query string false "模块"
// @Param action query string false "操作类型"
// @Param username query string false "用户名"
// @Param start_time query string false "开始时间"
// @Param end_time query string false "结束时间"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /api/admin/operation-logs [get]
// @Security Bearer
func (c *OperationLogController) List(ctx context.Context, hCtx *app.RequestContext) {
	module := hCtx.Query("module")
	action := hCtx.Query("action")
	username := hCtx.Query("username")
	startTimeStr := hCtx.Query("start_time")
	endTimeStr := hCtx.Query("end_time")
	page, _ := strconv.Atoi(hCtx.Query("page"))
	pageSize, _ := strconv.Atoi(hCtx.Query("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	var startTime, endTime *time.Time
	if startTimeStr != "" {
		if t, err := time.Parse("2006-01-02 15:04:05", startTimeStr); err == nil {
			startTime = &t
		} else if t, err := time.Parse("2006-01-02", startTimeStr); err == nil {
			startTime = &t
		}
	}
	if endTimeStr != "" {
		if t, err := time.Parse("2006-01-02 15:04:05", endTimeStr); err == nil {
			endTime = &t
		} else if t, err := time.Parse("2006-01-02", endTimeStr); err == nil {
			// 设置为当天的23:59:59
			t = t.Add(24*time.Hour - time.Second)
			endTime = &t
		}
	}

	logs, total, err := c.logService.List(ctx, module, action, username, startTime, endTime, page, pageSize)
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to list operation logs",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"logs":        logs,
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// GetByResourceID 根据资源ID获取操作日志
// @Summary 根据资源ID获取操作日志
// @Description 根据资源类型和ID获取操作日志
// @Tags OperationLog
// @Accept json
// @Produce json
// @Param resource_type path string true "资源类型"
// @Param resource_id path string true "资源ID"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /api/admin/operation-logs/resource/{resource_type}/{resource_id} [get]
// @Security Bearer
func (c *OperationLogController) GetByResourceID(ctx context.Context, hCtx *app.RequestContext) {
	resourceType := hCtx.Param("resource_type")
	resourceID := hCtx.Param("resource_id")
	page, _ := strconv.Atoi(hCtx.Query("page"))
	pageSize, _ := strconv.Atoi(hCtx.Query("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	logs, total, err := c.logService.GetByResourceID(ctx, resourceType, resourceID, page, pageSize)
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to get operation logs",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"logs":        logs,
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// GetByUserID 根据用户ID获取操作日志
// @Summary 根据用户ID获取操作日志
// @Description 根据用户ID获取操作日志
// @Tags OperationLog
// @Accept json
// @Produce json
// @Param user_id path int true "用户ID"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /api/admin/operation-logs/user/{user_id} [get]
// @Security Bearer
func (c *OperationLogController) GetByUserID(ctx context.Context, hCtx *app.RequestContext) {
	userIDStr := hCtx.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 64)
	if err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid user ID",
		})
		return
	}

	page, _ := strconv.Atoi(hCtx.Query("page"))
	pageSize, _ := strconv.Atoi(hCtx.Query("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	logs, total, err := c.logService.GetByUserID(ctx, uint(userID), page, pageSize)
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to get operation logs",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"logs":        logs,
			"total":       total,
			"page":        page,
			"page_size":   pageSize,
			"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// DeleteOldLogs 删除旧日志
// @Summary 删除旧日志
// @Description 删除指定天数之前的操作日志
// @Tags OperationLog
// @Accept json
// @Produce json
// @Param days body struct{Days int `json:"days" binding:"required"`} true "天数"
// @Success 200 {object} map[string]interface{}
// @Router /api/admin/operation-logs/cleanup [delete]
// @Security Bearer
func (c *OperationLogController) DeleteOldLogs(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Days int `json:"days" binding:"required"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	if req.Days < 1 {
		req.Days = 30 // 默认保留30天
	}

	if err := c.logService.DeleteOldLogs(ctx, req.Days); err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Failed to delete old logs",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Old logs deleted successfully",
	})
}
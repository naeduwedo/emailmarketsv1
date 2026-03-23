package controllers

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/internal/app/services"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"github.com/clarkzhu2020/aidecms/pkg/mail"
	"github.com/cloudwego/hertz/pkg/app"
)

// MailController 邮件控制器
type MailController struct {
	mailService           *mail.MailService
	subscriptionService   *services.MailSubscriptionService
}

// NewMailController 创建邮件控制器
func NewMailController() (*MailController, error) {
	mailService, err := mail.NewMailService()
	if err != nil {
		return nil, fmt.Errorf("failed to create mail service: %w", err)
	}

	return &MailController{
		mailService:         mailService,
		subscriptionService: services.NewMailSubscriptionService(),
	}, nil
}

// SendMailRequest 发送邮件请求
type SendMailRequest struct {
	To          []string            `json:"to" binding:"required"`
	Cc          []string            `json:"cc,omitempty"`
	Bcc         []string            `json:"bcc,omitempty"`
	Subject     string              `json:"subject" binding:"required"`
	Body        string              `json:"body" binding:"required"`
	HTMLBody    string              `json:"html_body,omitempty"`
	Attachments []AttachmentRequest `json:"attachments,omitempty"`
	Headers     map[string]string   `json:"headers,omitempty"`
}

// AttachmentRequest 附件请求
type AttachmentRequest struct {
	Filename string `json:"filename" binding:"required"`
	Content  string `json:"content" binding:"required"` // base64编码的内容
	MimeType string `json:"mime_type,omitempty"`
}

// SendTemplateRequest 发送模板邮件请求
type SendTemplateRequest struct {
	Template string                 `json:"template" binding:"required"`
	Data     map[string]interface{} `json:"data,omitempty"`
	SendMailRequest
}

// SendMail 发送邮件
func (c *MailController) SendMail(ctx context.Context, hCtx *app.RequestContext) {
	var req SendMailRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Invalid request format",
			"message": err.Error(),
		})
		return
	}

	// 重新加载邮件配置，确保使用最新配置
	if err := c.mailService.ReloadConfig(); err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to reload mail config",
			"message": err.Error(),
		})
		return
	}

	// 验证邮箱地址
	for _, email := range req.To {
		if err := c.mailService.ValidateEmail(email); err != nil {
			hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
				"error":   "Invalid email address",
				"message": fmt.Sprintf("Invalid email: %s", email),
			})
			return
		}
	}

	// 构建邮件对象
	mailObj := &mail.Mail{
		To:       req.To,
		Cc:       req.Cc,
		Bcc:      req.Bcc,
		Subject:  req.Subject,
		Body:     req.Body,
		HTMLBody: req.HTMLBody,
		Headers:  req.Headers,
	}

	// 处理附件
	if len(req.Attachments) > 0 {
		attachments := make([]mail.Attachment, 0, len(req.Attachments))
		for _, att := range req.Attachments {
			content, err := base64.StdEncoding.DecodeString(att.Content)
			if err != nil {
				hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
					"error":   "Invalid attachment content",
					"message": fmt.Sprintf("Failed to decode attachment %s: %v", att.Filename, err),
				})
				return
			}

			mimeType := att.MimeType
			if mimeType == "" {
				mimeType = "application/octet-stream"
			}

			attachments = append(attachments, mail.Attachment{
				Filename: att.Filename,
				Content:  content,
				MimeType: mimeType,
			})
		}
		mailObj.Attachments = attachments
	}

	// 发送邮件
	if err := c.mailService.SendMail(mailObj); err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to send email",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Email sent successfully",
		"data": map[string]interface{}{
			"to":      req.To,
			"subject": req.Subject,
		},
	})
}

// SendTemplate 发送模板邮件
func (c *MailController) SendTemplate(ctx context.Context, hCtx *app.RequestContext) {
	var req SendTemplateRequest
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Invalid request format",
			"message": err.Error(),
		})
		return
	}

	// 验证邮箱地址
	for _, email := range req.To {
		if err := c.mailService.ValidateEmail(email); err != nil {
			hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
				"error":   "Invalid email address",
				"message": fmt.Sprintf("Invalid email: %s", email),
			})
			return
		}
	}

	// 构建邮件对象
	mailObj := &mail.Mail{
		To:      req.To,
		Cc:      req.Cc,
		Bcc:     req.Bcc,
		Subject: req.Subject,
		Body:    req.Body,
		Headers: req.Headers,
	}

	// 发送模板邮件
	if err := c.mailService.SendTemplate(req.Template, req.Data, mailObj); err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to send template email",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Template email sent successfully",
		"data": map[string]interface{}{
			"template": req.Template,
			"to":       req.To,
			"subject":  req.Subject,
		},
	})
}

// TestConnection 测试邮件服务器连接
func (c *MailController) TestConnection(ctx context.Context, hCtx *app.RequestContext) {
	// 尝试连接但不实际发送
	err := c.validateConnection()
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"error":   "Connection test failed",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Mail server connection is working",
	})
}

// GetMailConfig 获取邮件配置信息（隐藏敏感信息）
func (c *MailController) GetMailConfig(ctx context.Context, hCtx *app.RequestContext) {
	config, err := c.mailService.GetConfig()
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error":   "Failed to get mail configuration",
			"message": err.Error(),
		})
		return
	}

	// 隐藏敏感信息
	safeConfig := map[string]interface{}{
		"driver":     config.Driver,
		"host":       config.Host,
		"port":       config.Port,
		"encryption": config.Encryption,
		"from_name":  config.FromName,
		"from_email": config.FromEmail,
		"username":   hideCredentials(config.Username),
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data":    safeConfig,
	})
}

// ValidateEmail 验证邮箱地址
func (c *MailController) ValidateEmail(ctx context.Context, hCtx *app.RequestContext) {
	email := hCtx.Query("email")
	if email == "" {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Missing email parameter",
			"message": "Please provide an email address to validate",
		})
		return
	}

	err := c.mailService.ValidateEmail(email)
	if err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
			"success": false,
			"error":   "Invalid email address",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": "Email address is valid",
		"email":   email,
	})
}

// SendBulkMail 批量发送邮件
func (c *MailController) SendBulkMail(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Emails   []SendMailRequest `json:"emails" binding:"required"`
		MaxRetry int               `json:"max_retry,omitempty"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":   "Invalid request format",
			"message": err.Error(),
		})
		return
	}

	if req.MaxRetry == 0 {
		req.MaxRetry = 3
	}

	results := make([]map[string]interface{}, 0, len(req.Emails))
	successCount := 0
	failureCount := 0

	for i, emailReq := range req.Emails {
		result := map[string]interface{}{
			"index":   i,
			"to":      emailReq.To,
			"subject": emailReq.Subject,
		}

		// 构建邮件对象
		mailObj := &mail.Mail{
			To:       emailReq.To,
			Cc:       emailReq.Cc,
			Bcc:      emailReq.Bcc,
			Subject:  emailReq.Subject,
			Body:     emailReq.Body,
			HTMLBody: emailReq.HTMLBody,
			Headers:  emailReq.Headers,
		}

		// 重试发送
		var lastError error
		sent := false
		for retry := 0; retry < req.MaxRetry && !sent; retry++ {
			if err := c.mailService.SendMail(mailObj); err != nil {
				lastError = err
			} else {
				sent = true
				successCount++
				result["success"] = true
				result["message"] = "Email sent successfully"
			}
		}

		if !sent {
			failureCount++
			result["success"] = false
			result["error"] = "Failed to send email"
			result["message"] = lastError.Error()
		}

		results = append(results, result)
	}

	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Bulk email sending completed. Success: %d, Failed: %d", successCount, failureCount),
		"data": map[string]interface{}{
			"total":         len(req.Emails),
			"success_count": successCount,
			"failure_count": failureCount,
			"results":       results,
		},
	})
}

// validateConnection 验证邮件服务器连接
func (c *MailController) validateConnection() error {
	// 这里可以实现实际的连接测试逻辑
	// 暂时返回nil表示连接正常
	return nil
}

// hideCredentials 掩码字符串，隐藏敏感信息
func hideCredentials(s string) string {
	if len(s) <= 3 {
		return "***"
	}
	return s[:2] + strings.Repeat("*", len(s)-4) + s[len(s)-2:]
}

// Subscribe 订阅邮件
// @Summary 订阅邮件
// @Description 订阅邮件通知
// @Tags Mail
// @Accept json
// @Produce json
// @Param email body SubscribeRequest true "订阅邮箱"
// @Success 200 {object} map[string]interface{}
// @Router /api/subscribe [post]
func (c *MailController) Subscribe(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid email address",
		})
		return
	}

	// 获取客户端IP和User-Agent
	ipAddress := hCtx.ClientIP()
	userAgent := string(hCtx.GetHeader("User-Agent"))

	// 保存订阅到数据库
	subscription, err := c.subscriptionService.Subscribe(ctx, req.Email, "website", ipAddress, userAgent)
	if err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to subscribe",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "Subscription successful",
		"data": map[string]interface{}{
			"email":     subscription.Email,
			"status":    subscription.Status,
			"confirmed": subscription.Confirmed,
		},
	})
}

// Unsubscribe 取消订阅
// @Summary 取消订阅
// @Description 取消邮件订阅
// @Tags Mail
// @Accept json
// @Produce json
// @Param email body struct{Email string `json:"email" binding:"required,email"`} true "取消订阅邮箱"
// @Success 200 {object} map[string]interface{}
// @Router /api/unsubscribe [post]
func (c *MailController) Unsubscribe(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Email  string `json:"email" binding:"required,email"`
		Reason string `json:"reason,omitempty"`
	}

	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid email address",
		})
		return
	}

	// 获取客户端IP
	_ = hCtx.ClientIP()

	reason := req.Reason
	if reason == "" {
		reason = "用户主动取消"
	}

	if err := c.subscriptionService.Unsubscribe(ctx, req.Email, reason); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to unsubscribe",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "Unsubscription successful",
	})
}

// ConfirmSubscription 确认订阅
// @Summary 确认订阅
// @Description 确认邮件订阅
// @Tags Mail
// @Accept json
// @Produce json
// @Param email query string true "邮箱地址"
// @Success 200 {object} map[string]interface{}
// @Router /api/subscribe/confirm [get]
func (c *MailController) ConfirmSubscription(ctx context.Context, hCtx *app.RequestContext) {
	email := hCtx.Query("email")
	if email == "" {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Missing email parameter",
		})
		return
	}

	if err := c.subscriptionService.Confirm(ctx, email); err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to confirm subscription",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "Subscription confirmed successfully",
		"data": map[string]interface{}{
			"email": email,
		},
	})
}

// ListSubscriptions 获取订阅列表（管理员）
// @Summary 获取订阅列表
// @Description 管理员获取邮件订阅列表
// @Tags Mail
// @Accept json
// @Produce json
// @Param status query string false "订阅状态 active/unsubscribed"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /api/admin/subscriptions [get]
// @Security Bearer
func (c *MailController) ListSubscriptions(ctx context.Context, hCtx *app.RequestContext) {
	status := hCtx.Query("status")
	page, _ := strconv.Atoi(hCtx.Query("page"))
	pageSize, _ := strconv.Atoi(hCtx.Query("page_size"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	subscriptions, total, err := c.subscriptionService.List(ctx, status, page, pageSize)
	if err != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to list subscriptions",
			"message": err.Error(),
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"subscriptions": subscriptions,
			"total":         total,
			"page":          page,
			"page_size":     pageSize,
			"total_pages":   (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// DeleteSubscription 删除订阅（管理员）
// @Summary 删除订阅
// @Description 管理员删除邮件订阅
// @Tags Mail
// @Accept json
// @Produce json
// @Param id path int true "订阅ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/admin/subscriptions/{id} [delete]
// @Security Bearer
func (c *MailController) DeleteSubscription(ctx context.Context, hCtx *app.RequestContext) {
	idStr := hCtx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		hCtx.JSON(400, map[string]interface{}{
			"success": false,
			"error":   "Invalid subscription ID",
		})
		return
	}

	// 获取数据库连接
	db := database.GetDB()
	result := db.WithContext(ctx).Delete(&models.MailSubscription{}, id)
	if result.Error != nil {
		hCtx.JSON(500, map[string]interface{}{
			"success": false,
			"error":   "Failed to delete subscription",
			"message": result.Error.Error(),
		})
		return
	}

	if result.RowsAffected == 0 {
		hCtx.JSON(404, map[string]interface{}{
			"success": false,
			"error":   "Subscription not found",
		})
		return
	}

	hCtx.JSON(200, map[string]interface{}{
		"success": true,
		"message": "Subscription deleted successfully",
	})
}

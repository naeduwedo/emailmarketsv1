package controllers

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/clarkzhu2020/aidecms/internal/app/services"
	"github.com/clarkzhu2020/aidecms/pkg/mail"
	"github.com/cloudwego/hertz/pkg/app"
)

type EmailMarketingController struct {
	service *services.EmailMarketingService
}

func NewEmailMarketingController(mailService *mail.MailService) *EmailMarketingController {
	if mailService == nil {
		mailService, _ = mail.NewMailService()
	}
	return &EmailMarketingController{service: services.NewEmailMarketingService(mailService)}
}

func (c *EmailMarketingController) DiscoverLeads(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		SeedURLs []string `json:"seed_urls"`
		Tags     string   `json:"tags"`
		Limit    int      `json:"limit"`
	}
	if err := hCtx.BindJSON(&req); err != nil || len(req.SeedURLs) == 0 {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "seed_urls is required"})
		return
	}
	leads, err := c.service.DiscoverLeads(ctx, req.SeedURLs, req.Tags, req.Limit)
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": leads})
}

func (c *EmailMarketingController) StartDiscoverLeads(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		SeedURLs []string `json:"seed_urls"`
		Tags     string   `json:"tags"`
		Limit    int      `json:"limit"`
	}
	if err := hCtx.BindJSON(&req); err != nil || len(req.SeedURLs) == 0 {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "seed_urls is required"})
		return
	}
	job, err := c.service.StartDiscoverLeadsJob(req.SeedURLs, req.Tags, req.Limit)
	if err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusAccepted, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"job_id":   job.ID,
			"progress": job.Snapshot(),
		},
	})
}

func (c *EmailMarketingController) DiscoverLeadsStatus(ctx context.Context, hCtx *app.RequestContext) {
	jobID := hCtx.Param("jobId")
	job, ok := c.service.GetDiscoverLeadsJob(jobID)
	if !ok {
		hCtx.JSON(http.StatusNotFound, map[string]interface{}{"success": false, "error": "discovery job not found"})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": job.Snapshot()})
}

func (c *EmailMarketingController) DownloadLeadsCSV(ctx context.Context, hCtx *app.RequestContext) {
	filename := filepath.Base(hCtx.Param("filename"))
	if filename == "." || filename == "/" || !strings.HasPrefix(filename, "email-leads-") || !strings.HasSuffix(filename, ".csv") {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "invalid csv filename"})
		return
	}
	path := filepath.Join("public", "marketing", filename)
	content, err := os.ReadFile(path)
	if err != nil {
		hCtx.JSON(http.StatusNotFound, map[string]interface{}{"success": false, "error": "csv file not found"})
		return
	}
	hCtx.Response.Header.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	hCtx.Data(http.StatusOK, "text/csv; charset=utf-8", content)
}

func (c *EmailMarketingController) ImportLeads(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Leads []services.LeadInput `json:"leads"`
	}
	if err := hCtx.BindJSON(&req); err != nil || len(req.Leads) == 0 {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "leads is required"})
		return
	}
	leads, err := c.service.UpsertLeads(ctx, req.Leads)
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": leads})
}

func (c *EmailMarketingController) ListLeads(ctx context.Context, hCtx *app.RequestContext) {
	page, _ := strconv.Atoi(hCtx.Query("page"))
	pageSize, _ := strconv.Atoi(hCtx.Query("page_size"))
	leads, total, err := c.service.ListLeads(ctx, hCtx.Query("status"), hCtx.Query("q"), page, pageSize)
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"leads": leads, "total": total, "page": page, "page_size": pageSize,
		},
	})
}

func (c *EmailMarketingController) UpdateLeadConsent(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Email  string `json:"email"`
		Status string `json:"status"`
	}
	if err := hCtx.BindJSON(&req); err != nil || req.Email == "" {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "email and status are required"})
		return
	}
	if err := c.service.UpdateConsent(ctx, req.Email, req.Status); err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true})
}

func (c *EmailMarketingController) CreateCampaign(ctx context.Context, hCtx *app.RequestContext) {
	var req services.CampaignInput
	if err := hCtx.BindJSON(&req); err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	campaign, err := c.service.CreateCampaign(ctx, req)
	if err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": campaign})
}

func (c *EmailMarketingController) ListCampaigns(ctx context.Context, hCtx *app.RequestContext) {
	campaigns, err := c.service.ListCampaigns(ctx)
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": campaigns})
}

func (c *EmailMarketingController) SendCampaign(ctx context.Context, hCtx *app.RequestContext) {
	id, err := strconv.ParseUint(hCtx.Param("id"), 10, 64)
	if err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "invalid campaign id"})
		return
	}
	var req struct {
		BaseURL string `json:"base_url"`
		Limit   int    `json:"limit"`
	}
	_ = hCtx.BindJSON(&req)
	if req.BaseURL == "" {
		req.BaseURL = "http://localhost:8888"
	}
	result, err := c.service.SendCampaign(ctx, uint(id), strings.TrimRight(req.BaseURL, "/"), req.Limit)
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": result})
}

func (c *EmailMarketingController) CampaignStats(ctx context.Context, hCtx *app.RequestContext) {
	id, err := strconv.ParseUint(hCtx.Param("id"), 10, 64)
	if err != nil {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "invalid campaign id"})
		return
	}
	stats, err := c.service.CampaignStats(ctx, uint(id))
	if err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true, "data": stats})
}

func (c *EmailMarketingController) TrackOpen(ctx context.Context, hCtx *app.RequestContext) {
	token := strings.TrimSuffix(hCtx.Param("token"), ".gif")
	_ = c.service.RecordEvent(ctx, token, "opened", "", "")
	pixel, _ := base64.StdEncoding.DecodeString("R0lGODlhAQABAPAAAP///wAAACH5BAAAAAAALAAAAAABAAEAAAICRAEAOw==")
	hCtx.Data(http.StatusOK, "image/gif", pixel)
}

func (c *EmailMarketingController) TrackClick(ctx context.Context, hCtx *app.RequestContext) {
	token := hCtx.Param("token")
	target := hCtx.Query("url")
	_ = c.service.RecordEvent(ctx, token, "clicked", target, "")
	if target == "" {
		hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true})
		return
	}
	hCtx.Redirect(http.StatusFound, []byte(target))
}

func (c *EmailMarketingController) UnsubscribeByToken(ctx context.Context, hCtx *app.RequestContext) {
	token := hCtx.Param("token")
	_ = c.service.RecordEvent(ctx, token, "unsubscribed", "", "recipient clicked unsubscribe")
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true, "message": "已退订"})
}

func (c *EmailMarketingController) Feedback(ctx context.Context, hCtx *app.RequestContext) {
	var req struct {
		Token   string `json:"token"`
		Type    string `json:"type"`
		Message string `json:"message"`
	}
	if err := hCtx.BindJSON(&req); err != nil || req.Token == "" {
		hCtx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "token is required"})
		return
	}
	eventType := req.Type
	if eventType == "" {
		eventType = "replied"
	}
	if err := c.service.RecordEvent(ctx, req.Token, eventType, "", req.Message); err != nil {
		hCtx.JSON(http.StatusInternalServerError, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	hCtx.JSON(http.StatusOK, map[string]interface{}{"success": true})
}

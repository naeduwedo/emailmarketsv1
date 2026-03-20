package controllers

import (
	"context"
	"time"

	"github.com/clarkzhu2020/aidecms/internal/app/models"
	"github.com/clarkzhu2020/aidecms/pkg/database"
	"github.com/clarkzhu2020/aidecms/pkg/response"
	"github.com/cloudwego/hertz/pkg/app"
)

type DashboardController struct{}

func NewDashboardController() *DashboardController {
	return &DashboardController{}
}

type DashboardStats struct {
	TotalUsers       int64 `json:"total_users"`
	TotalPosts       int64 `json:"total_posts"`
	PublishedPosts   int64 `json:"published_posts"`
	DraftPosts       int64 `json:"draft_posts"`
	TotalComments    int64 `json:"total_comments"`
	ApprovedComments int64 `json:"approved_comments"`
	PendingComments  int64 `json:"pending_comments"`
	TotalCategories  int64 `json:"total_categories"`
	TotalMedia       int64 `json:"total_media"`
	TotalViews       int64 `json:"total_views"`
	TotalLikes       int64 `json:"total_likes"`
}

type RecentActivity struct {
	ID          uint      `json:"id"`
	Type        string    `json:"type"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Time        time.Time `json:"time"`
	Color       string    `json:"color"`
}

type DashboardResponse struct {
	Stats            DashboardStats   `json:"stats"`
	RecentActivities []RecentActivity `json:"recent_activities"`
}

func (c *DashboardController) GetDashboard(ctx context.Context, hCtx *app.RequestContext) {
	db := database.GetDB()

	var stats DashboardStats

	db.Model(&models.User{}).Count(&stats.TotalUsers)
	db.Model(&models.Post{}).Count(&stats.TotalPosts)
	db.Model(&models.Post{}).Where("status = ?", "published").Count(&stats.PublishedPosts)
	db.Model(&models.Post{}).Where("status = ?", "draft").Count(&stats.DraftPosts)
	db.Model(&models.Comment{}).Count(&stats.TotalComments)
	db.Model(&models.Comment{}).Where("status = ?", "approved").Count(&stats.ApprovedComments)
	db.Model(&models.Comment{}).Where("status = ?", "pending").Count(&stats.PendingComments)
	db.Model(&models.Category{}).Count(&stats.TotalCategories)
	db.Model(&models.Media{}).Count(&stats.TotalMedia)

	var viewSum, likeSum struct {
		Sum int64
	}
	db.Model(&models.Post{}).Select("COALESCE(SUM(view_count), 0) as sum").Row().Scan(&viewSum.Sum)
	db.Model(&models.Post{}).Select("COALESCE(SUM(like_count), 0) as sum").Row().Scan(&likeSum.Sum)
	stats.TotalViews = viewSum.Sum
	stats.TotalLikes = likeSum.Sum

	var activities []RecentActivity

	var recentPosts []models.Post
	db.Preload("Author").Order("created_at DESC").Limit(5).Find(&recentPosts)
	for _, post := range recentPosts {
		activities = append(activities, RecentActivity{
			ID:          post.ID,
			Type:        "post",
			Title:       "New post created",
			Description: "\"" + post.Title + "\" was created",
			Time:        post.CreatedAt,
			Color:       "#409eff",
		})
	}

	var recentComments []models.Comment
	db.Preload("User").Order("created_at DESC").Limit(5).Find(&recentComments)
	for _, comment := range recentComments {
		authorName := "Anonymous"
		if comment.User != nil {
			authorName = comment.User.Username
		}
		activities = append(activities, RecentActivity{
			ID:          comment.ID,
			Type:        "comment",
			Title:       "New comment",
			Description: authorName + " commented",
			Time:        comment.CreatedAt,
			Color:       "#67c23a",
		})
	}

	var recentUsers []models.User
	db.Order("created_at DESC").Limit(5).Find(&recentUsers)
	for _, user := range recentUsers {
		activities = append(activities, RecentActivity{
			ID:          user.ID,
			Type:        "user",
			Title:       "New user registered",
			Description: user.Username + " joined the platform",
			Time:        user.CreatedAt,
			Color:       "#e6a23c",
		})
	}

	for i := len(activities) - 1; i > 0; i-- {
		for j := 0; j < i; j++ {
			if activities[j].Time.Before(activities[j+1].Time) {
				activities[j], activities[j+1] = activities[j+1], activities[j]
			}
		}
	}
	if len(activities) > 10 {
		activities = activities[:10]
	}

	response.Success(hCtx, DashboardResponse{
		Stats:            stats,
		RecentActivities: activities,
	}, "")
}

package routes

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	controllers "github.com/clarkzhu2020/aidecms/app/Http/Controllers"
	middleware "github.com/clarkzhu2020/aidecms/app/Http/Middleware"
	"github.com/clarkzhu2020/aidecms/config"
	"github.com/clarkzhu2020/aidecms/database/migrations"
	"github.com/clarkzhu2020/aidecms/internal/app/adapters"
	"github.com/clarkzhu2020/aidecms/internal/app/services"
	"github.com/clarkzhu2020/aidecms/pkg/css"
	"github.com/clarkzhu2020/aidecms/pkg/framework"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

func APIRoutes(app *framework.Application) {
	userController := controllers.NewUserController(app)

	// AI
	manager, err := config.LoadAIManager()
	if err != nil {
		fmt.Printf("Warning: Failed to load AI manager: %v\n", err)
	}
	var aiController *controllers.AIController
	if manager != nil {
		aiController = controllers.NewAIController(manager)
	}

	// Mail
	mailController, _ := controllers.NewMailController()
	multiMailController, _ := controllers.NewMultiMailController()
	emailMarketingController := controllers.NewEmailMarketingController(nil)

	// Operation Log
	operationLogController := controllers.NewOperationLogController()

	// CMS
	mediaController := controllers.NewMediaController()
	postController := controllers.NewPostController()
	categoryController := controllers.NewCategoryController()
	tagController := controllers.NewTagController()
	menuController := controllers.NewMenuController()
	commentController := controllers.NewCommentController()
	dashboardController := controllers.NewDashboardController()

	// Payments
	paymentController := controllers.NewPaymentController()
	stripePaymentController := controllers.NewStripePaymentController()
	moonPayController := controllers.NewMoonPayController()
	coinbaseController := controllers.NewCoinbaseController()
	kucoinController := &controllers.KuCoinController{}

	// SEO
	seoController := controllers.NewSEOController("http://localhost:8888")

	// Web3 & Exchange
	web3Controller := &controllers.Web3Controller{}

	// Customer Service (智能客服系统)
	var csController *controllers.CustomerServiceController
	cssEnabled := getConfigBool("CSS_ENABLED", false)
	hlog.Infof("[Init] CSS_ENABLED check: %t (env: '%s', config file: checked)", cssEnabled, os.Getenv("CSS_ENABLED"))
	if cssEnabled {
		engine, wsManager := css.InitCustomerServiceSystem(app.DB.DB, manager)
		csController = controllers.NewCustomerServiceController()
		csController.Init(engine, wsManager)
	} else {
		hlog.Warnf("[Init] CSS is disabled, customer service system will not be initialized")
	}

	// 初始化邮件订阅表
	hlog.Infof("[Init] Migrating mail subscription tables...")
	if err := migrations.MigrateMailSubscriptionTables(); err != nil {
		hlog.Errorf("[Init] Failed to migrate mail subscription tables: %v", err)
	} else {
		hlog.Infof("[Init] Mail subscription tables migrated successfully")
	}

	mdService := services.NewMarketDataService(app.ClickHouse)
	exController := controllers.NewExchangeController(mdService)

	app.RegisterRoutes(func(r *framework.Router) {
		// Health Check
		r.GET("/health", func(ctx context.Context, c *framework.RequestContext) {
			c.JSON(200, map[string]interface{}{
				"status":  "healthy",
				"service": "aidecms",
				"version": "1.0.0",
			})
		})

		// SEO
		r.GET("/sitemap.xml", adapters.HertzToFramework(seoController.Sitemap))
		r.GET("/sitemap-posts.xml", adapters.HertzToFramework(seoController.PostsSitemap))
		r.GET("/robots.txt", adapters.HertzToFramework(seoController.Robots))

		// Auth
		r.POST("/api/register", userController.Register)
		r.POST("/api/login", userController.Login)

		// AI
		if aiController != nil {
			r.POST("/api/ai/chat", adapters.HertzToFramework(aiController.Chat))
			r.POST("/api/ai/completion", adapters.HertzToFramework(aiController.Completion))
			r.POST("/api/ai/embedding", adapters.HertzToFramework(aiController.Embedding))
			r.GET("/api/admin/ai/config", adapters.HertzToFramework(aiController.GetAIConfig))
			r.POST("/api/admin/ai/config", adapters.HertzToFramework(aiController.SaveAIConfig))
			r.GET("/api/admin/css/config", adapters.HertzToFramework(aiController.GetCSSConfig))
			r.POST("/api/admin/css/config", adapters.HertzToFramework(aiController.SaveCSSConfig))
			r.GET("/api/admin/mail/config", adapters.HertzToFramework(aiController.GetMailConfig))
			r.POST("/api/admin/mail/config", adapters.HertzToFramework(aiController.SaveMailConfig))
			r.GET("/api/admin/security/config", adapters.HertzToFramework(aiController.GetSecurityConfig))
			r.POST("/api/admin/security/config", adapters.HertzToFramework(aiController.SaveSecurityConfig))
		}

		// Mail
		if mailController != nil {
			r.POST("/api/mail/send", adapters.HertzToFramework(mailController.SendMail))
			r.POST("/api/mail/send-template", adapters.HertzToFramework(mailController.SendTemplate))
			r.POST("/api/mail/send-bulk", adapters.HertzToFramework(mailController.SendBulkMail))
			r.GET("/api/mail/test", adapters.HertzToFramework(mailController.TestConnection))
			r.GET("/api/mail/config", adapters.HertzToFramework(mailController.GetMailConfig))
			r.GET("/api/mail/validate", adapters.HertzToFramework(mailController.ValidateEmail))
			r.POST("/api/subscribe", adapters.HertzToFramework(mailController.Subscribe))
			r.POST("/api/unsubscribe", adapters.HertzToFramework(mailController.Unsubscribe))
			r.GET("/api/subscribe/confirm", adapters.HertzToFramework(mailController.ConfirmSubscription))
		}

		// Public email marketing feedback endpoints.
		r.GET("/api/marketing/open/:token", adapters.HertzToFramework(emailMarketingController.TrackOpen))
		r.GET("/api/marketing/click/:token", adapters.HertzToFramework(emailMarketingController.TrackClick))
		r.GET("/api/marketing/unsubscribe/:token", adapters.HertzToFramework(emailMarketingController.UnsubscribeByToken))
		r.GET("/api/marketing/download/:filename", adapters.HertzToFramework(emailMarketingController.DownloadLeadsCSV))
		r.POST("/api/marketing/feedback", adapters.HertzToFramework(emailMarketingController.Feedback))

		// Mail Admin (需要认证)
		mailAdminGroup := r.Group("/api/admin/mail", middleware.JWTMiddleware(), middleware.AdminRequired())
		{
			mailAdminGroup.GET("/subscriptions", adapters.HertzToFramework(mailController.ListSubscriptions))
			mailAdminGroup.DELETE("/subscriptions/:id", adapters.HertzToFramework(mailController.DeleteSubscription))
		}

		marketingGroup := r.Group("/api/admin/marketing", middleware.JWTMiddleware(), middleware.AdminRequired())
		{
			marketingGroup.GET("/leads", adapters.HertzToFramework(emailMarketingController.ListLeads))
			marketingGroup.POST("/leads/discover", adapters.HertzToFramework(emailMarketingController.DiscoverLeads))
			marketingGroup.POST("/leads/discover/start", adapters.HertzToFramework(emailMarketingController.StartDiscoverLeads))
			marketingGroup.GET("/leads/discover/:jobId", adapters.HertzToFramework(emailMarketingController.DiscoverLeadsStatus))
			marketingGroup.POST("/leads/import", adapters.HertzToFramework(emailMarketingController.ImportLeads))
			marketingGroup.POST("/leads/consent", adapters.HertzToFramework(emailMarketingController.UpdateLeadConsent))
			marketingGroup.GET("/campaigns", adapters.HertzToFramework(emailMarketingController.ListCampaigns))
			marketingGroup.POST("/campaigns", adapters.HertzToFramework(emailMarketingController.CreateCampaign))
			marketingGroup.POST("/campaigns/:id/send", adapters.HertzToFramework(emailMarketingController.SendCampaign))
			marketingGroup.GET("/campaigns/:id/stats", adapters.HertzToFramework(emailMarketingController.CampaignStats))
		}

		// Multi Mail (多服务器支持，推荐用于群发）
		if multiMailController != nil {
			r.POST("/api/multi-mail/send", adapters.HertzToFramework(multiMailController.SendMail))
			r.POST("/api/multi-mail/send-bulk", adapters.HertzToFramework(multiMailController.SendBulkMail))
			r.GET("/api/multi-mail/servers", adapters.HertzToFramework(multiMailController.GetServerStatus))
			r.GET("/api/multi-mail/server/health", adapters.HertzToFramework(multiMailController.CheckServerHealth))
			r.POST("/api/multi-mail/server/ban", adapters.HertzToFramework(multiMailController.BanServer))
			r.POST("/api/multi-mail/server/unban", adapters.HertzToFramework(multiMailController.UnbanServer))
			r.GET("/api/multi-mail/config", adapters.HertzToFramework(multiMailController.GetMailConfig))
			r.GET("/api/multi-mail/test", adapters.HertzToFramework(multiMailController.TestConnection))
		}

		// CMS Public
		r.GET("/api/posts", adapters.HertzToFramework(postController.List))
		r.GET("/api/posts/:id", adapters.HertzToFramework(postController.Get))
		r.POST("/api/posts/:id/like", adapters.HertzToFramework(postController.Like))
		r.POST("/api/posts/:id/view", adapters.HertzToFramework(postController.View))
		r.GET("/api/search", adapters.HertzToFramework(postController.Search))
		r.GET("/api/categories", adapters.HertzToFramework(categoryController.List))

		// Customer Service (智能客服系统)
		if csController != nil {
			r.GET("/api/css/ws", adapters.HertzToFramework(csController.WebSocket))
			r.POST("/api/css/question", adapters.HertzToFramework(csController.SendQuestion))
			r.GET("/api/css/history/:session_id", adapters.HertzToFramework(csController.GetHistory))
			r.POST("/api/css/session/:session_id/close", adapters.HertzToFramework(csController.CloseSession))
			r.GET("/api/css/status", adapters.HertzToFramework(csController.GetStatus))
			r.GET("/api/css/kb/documents", adapters.HertzToFramework(csController.ListDocuments))
			r.GET("/api/css/kb/documents/:id", adapters.HertzToFramework(csController.GetDocument))
			r.POST("/api/css/kb/documents", adapters.HertzToFramework(csController.CreateDocument))
			r.PUT("/api/css/kb/documents/:id", adapters.HertzToFramework(csController.UpdateDocument))
			r.DELETE("/api/css/kb/documents/:id", adapters.HertzToFramework(csController.DeleteDocument))
			r.POST("/api/css/kb/documents/:id/index", adapters.HertzToFramework(csController.IndexDocument))
			r.POST("/api/css/kb/index-all", adapters.HertzToFramework(csController.IndexAllDocuments))
			r.POST("/api/css/kb/upload", adapters.HertzToFramework(csController.UploadKBFiles))
			r.POST("/api/css/kb/create", adapters.HertzToFramework(csController.CreateDocumentWithContent))
			r.GET("/api/css/kb/search", adapters.HertzToFramework(csController.KBSearch))
			r.POST("/api/css/kb/ask", adapters.HertzToFramework(csController.AskKB))

			// Agent Management
			r.GET("/api/css/agents", adapters.HertzToFramework(csController.ListAgents))
			r.POST("/api/css/agents", adapters.HertzToFramework(csController.CreateAgent))
			r.PUT("/api/css/agents/:id", adapters.HertzToFramework(csController.UpdateAgent))
			r.DELETE("/api/css/agents/:id", adapters.HertzToFramework(csController.DeleteAgent))

			// Session Management
			r.GET("/api/css/sessions", adapters.HertzToFramework(csController.ListSessions))
			r.GET("/api/css/sessions/:session_id", adapters.HertzToFramework(csController.GetSession))
			r.POST("/api/css/sessions/:session_id/assign", adapters.HertzToFramework(csController.AssignSession))
		}
		r.GET("/api/categories/:id", adapters.HertzToFramework(categoryController.Get))
		r.GET("/api/tags", adapters.HertzToFramework(tagController.List))
		r.GET("/api/tags/:id", adapters.HertzToFramework(tagController.Get))
		r.GET("/api/media", adapters.HertzToFramework(mediaController.List))
		r.GET("/api/media/:id", adapters.HertzToFramework(mediaController.Get))
		r.GET("/api/menus", adapters.HertzToFramework(menuController.List))
		r.GET("/api/menus/:id", adapters.HertzToFramework(menuController.Get))
		r.GET("/api/comments", adapters.HertzToFramework(commentController.List))
		r.GET("/api/comments/:id", adapters.HertzToFramework(commentController.Get))
		r.POST("/api/comments", adapters.HertzToFramework(commentController.Create))

		// Payments
		r.GET("/api/payments", adapters.HertzToFramework(paymentController.ListPayments))
		r.GET("/api/payments/:id", adapters.HertzToFramework(paymentController.GetPayment))
		r.POST("/api/payments", adapters.HertzToFramework(paymentController.CreatePayment))
		r.POST("/api/payments/capture/:orderID", adapters.HertzToFramework(paymentController.CapturePayment))
		r.POST("/api/payments/:id/refund", adapters.HertzToFramework(paymentController.RefundPayment))
		r.POST("/api/payments/webhook", adapters.HertzToFramework(paymentController.HandleWebhook))

		// Stripe Payments
		r.GET("/api/stripe/payments", adapters.HertzToFramework(stripePaymentController.ListPayments))
		r.GET("/api/stripe/payments/:id", adapters.HertzToFramework(stripePaymentController.GetPayment))
		r.POST("/api/stripe/payments/intent", adapters.HertzToFramework(stripePaymentController.CreatePaymentIntent))
		r.POST("/api/stripe/payments/:paymentIntentID/confirm", adapters.HertzToFramework(stripePaymentController.ConfirmPayment))
		r.POST("/api/stripe/payments/:id/refund", adapters.HertzToFramework(stripePaymentController.RefundPayment))
		r.POST("/api/stripe/webhook", adapters.HertzToFramework(stripePaymentController.HandleWebhook))

		// MoonPay Payments
		r.GET("/api/moonpay/transactions", adapters.HertzToFramework(moonPayController.ListTransactions))
		r.GET("/api/moonpay/transactions/:id", adapters.HertzToFramework(moonPayController.GetTransaction))
		r.POST("/api/moonpay/transactions", adapters.HertzToFramework(moonPayController.CreateTransaction))
		r.POST("/api/moonpay/quote", adapters.HertzToFramework(moonPayController.GetQuote))
		r.POST("/api/moonpay/widget-url", adapters.HertzToFramework(moonPayController.GenerateWidgetURL))
		r.POST("/api/moonpay/webhook", adapters.HertzToFramework(moonPayController.HandleWebhook))

		// Coinbase Payments (Payment Links)
		r.GET("/api/coinbase/payment-links", adapters.HertzToFramework(coinbaseController.ListPaymentLinks))
		r.GET("/api/coinbase/payment-links/:id", adapters.HertzToFramework(coinbaseController.GetPaymentLink))
		r.POST("/api/coinbase/payment-links", adapters.HertzToFramework(coinbaseController.CreatePaymentLink))
		r.DELETE("/api/coinbase/payment-links/:id", adapters.HertzToFramework(coinbaseController.DeletePaymentLink))

		// Coinbase Trading
		r.GET("/api/coinbase/orders", adapters.HertzToFramework(coinbaseController.ListOrders))
		r.GET("/api/coinbase/orders/:id", adapters.HertzToFramework(coinbaseController.GetOrder))
		r.POST("/api/coinbase/orders", adapters.HertzToFramework(coinbaseController.CreateOrder))
		r.POST("/api/coinbase/orders/:id/cancel", adapters.HertzToFramework(coinbaseController.CancelOrder))
		r.GET("/api/coinbase/products", adapters.HertzToFramework(coinbaseController.GetProducts))
		r.GET("/api/coinbase/products/:productId", adapters.HertzToFramework(coinbaseController.GetProduct))
		r.GET("/api/coinbase/products/:productId/ticker", adapters.HertzToFramework(coinbaseController.GetTicker))
		r.POST("/api/coinbase/webhook", adapters.HertzToFramework(coinbaseController.HandleWebhook))

		// KuCoin Trading
		r.GET("/api/kucoin/server-time", adapters.HertzToFramework(kucoinController.GetServerTime))
		r.GET("/api/kucoin/symbols", adapters.HertzToFramework(kucoinController.GetSymbols))
		r.GET("/api/kucoin/ticker", adapters.HertzToFramework(kucoinController.GetTicker))
		r.GET("/api/kucoin/orderbook", adapters.HertzToFramework(kucoinController.GetOrderBook))
		r.GET("/api/kucoin/trades", adapters.HertzToFramework(kucoinController.GetMarketTrades))
		r.GET("/api/kucoin/klines", adapters.HertzToFramework(kucoinController.GetKlines))
		r.GET("/api/kucoin/24h-stats", adapters.HertzToFramework(kucoinController.Get24HStats))
		r.GET("/api/kucoin/accounts", adapters.HertzToFramework(kucoinController.GetAccounts))
		r.GET("/api/kucoin/accounts/:accountId", adapters.HertzToFramework(kucoinController.GetAccountDetail))
		r.POST("/api/kucoin/orders", adapters.HertzToFramework(kucoinController.CreateOrder))
		r.DELETE("/api/kucoin/orders/:orderId", adapters.HertzToFramework(kucoinController.CancelOrder))
		r.GET("/api/kucoin/orders/:orderId", adapters.HertzToFramework(kucoinController.GetOrder))
		r.GET("/api/kucoin/orders", adapters.HertzToFramework(kucoinController.GetOpenOrders))
		r.GET("/api/kucoin/orders/closed", adapters.HertzToFramework(kucoinController.GetClosedOrders))
		r.POST("/api/kucoin/accounts/sync", adapters.HertzToFramework(kucoinController.SyncAccounts))
		r.POST("/api/kucoin/balance/snapshot", adapters.HertzToFramework(kucoinController.CreateBalanceSnapshot))

		// User
		authGroup := r.Group("/api/user")
		authGroup.Use(middleware.JWTMiddleware())
		{
			authGroup.GET("/profile", userController.Profile)
			authGroup.PUT("/profile", userController.UpdateProfile)
			authGroup.POST("/change-password", userController.ChangePassword)
			authGroup.POST("/refresh-token", userController.RefreshToken)
		}

		// CMS Admin - 需要JWT认证和Admin角色
		cmsGroup := r.Group("/api/cms", middleware.JWTMiddleware(), middleware.AdminRequired())
		{
			cmsGroup.GET("/dashboard", adapters.HertzToFramework(dashboardController.GetDashboard))
			cmsGroup.GET("/users", adapters.ControllerToFramework(userController.List))
			cmsGroup.GET("/users/:id", adapters.ControllerToFramework(userController.Get))
			cmsGroup.POST("/users", adapters.ControllerToFramework(userController.Create))
			cmsGroup.PUT("/users/:id", adapters.ControllerToFramework(userController.Update))
			cmsGroup.DELETE("/users/:id", adapters.ControllerToFramework(userController.Delete))
			cmsGroup.POST("/posts", adapters.HertzToFramework(postController.Create))
			cmsGroup.PUT("/posts/:id", adapters.HertzToFramework(postController.Update))
			cmsGroup.DELETE("/posts/:id", adapters.HertzToFramework(postController.Delete))
			cmsGroup.POST("/posts/:id/publish", adapters.HertzToFramework(postController.Publish))
			cmsGroup.POST("/categories", adapters.HertzToFramework(categoryController.Create))
			cmsGroup.PUT("/categories/:id", adapters.HertzToFramework(categoryController.Update))
			cmsGroup.DELETE("/categories/:id", adapters.HertzToFramework(categoryController.Delete))
			cmsGroup.POST("/tags", adapters.HertzToFramework(tagController.Create))
			cmsGroup.PUT("/tags/:id", adapters.HertzToFramework(tagController.Update))
			cmsGroup.DELETE("/tags/:id", adapters.HertzToFramework(tagController.Delete))
			cmsGroup.POST("/media/upload", adapters.HertzToFramework(mediaController.Upload))
			cmsGroup.PUT("/media/:id", adapters.HertzToFramework(mediaController.Update))
			cmsGroup.DELETE("/media/:id", adapters.HertzToFramework(mediaController.Delete))
			cmsGroup.POST("/menus", adapters.HertzToFramework(menuController.Create))
			cmsGroup.PUT("/menus/:id", adapters.HertzToFramework(menuController.Update))
			cmsGroup.DELETE("/menus/:id", adapters.HertzToFramework(menuController.Delete))
			cmsGroup.POST("/menus/reorder", adapters.HertzToFramework(menuController.Reorder))
			cmsGroup.PUT("/comments/:id", adapters.HertzToFramework(commentController.Update))
			cmsGroup.DELETE("/comments/:id", adapters.HertzToFramework(commentController.Delete))
			cmsGroup.POST("/comments/:id/approve", adapters.HertzToFramework(commentController.Approve))
			cmsGroup.POST("/comments/:id/spam", adapters.HertzToFramework(commentController.MarkAsSpam))

			// Operation Logs
			cmsGroup.GET("/operation-logs", adapters.HertzToFramework(operationLogController.List))
			cmsGroup.GET("/operation-logs/resource/:resource_type/:resource_id", adapters.HertzToFramework(operationLogController.GetByResourceID))
			cmsGroup.GET("/operation-logs/user/:user_id", adapters.HertzToFramework(operationLogController.GetByUserID))
			cmsGroup.DELETE("/operation-logs/cleanup", adapters.HertzToFramework(operationLogController.DeleteOldLogs))
		}

		// Web3
		web3Group := r.Group("/api/web3")
		{
			web3Group.GET("/:chain/balance/:address", adapters.HertzToFramework(web3Controller.GetBalance))
			web3Group.GET("/:chain/transaction/:hash", adapters.HertzToFramework(web3Controller.GetTransaction))
			web3Group.GET("/:chain/block-number", adapters.HertzToFramework(web3Controller.GetBlockNumber))
			web3Group.GET("/:chain/wallet/:address", adapters.HertzToFramework(web3Controller.GetWalletInfo))
			web3Group.GET("/:chain/validate/:address", adapters.HertzToFramework(web3Controller.ValidateAddress))
			web3Group.GET("/chains", adapters.HertzToFramework(web3Controller.GetSupportedChains))
			web3Group.POST("/multi-balance", adapters.HertzToFramework(web3Controller.GetMultiChainBalances))
		}

		// Exchange
		exGroup := r.Group("/api/exchange")
		{
			exGroup.GET("/:exchange/balance/:currency", adapters.HertzToFramework(exController.GetBalance))
			exGroup.GET("/:exchange/balances", adapters.HertzToFramework(exController.GetBalances))
			exGroup.GET("/:exchange/price/:pair", adapters.HertzToFramework(exController.GetPrice))
			exGroup.GET("/supported", adapters.HertzToFramework(exController.GetSupportedExchanges))
			exGroup.GET("/all/balance/:currency", adapters.HertzToFramework(exController.GetAllBalances))
			exGroup.GET("/all/price/:pair", adapters.HertzToFramework(exController.GetAllPrices))
		}
	})
}

// 配置辅助函数
func getConfig(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getConfigInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getConfigFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
			return floatVal
		}
	}
	return defaultValue
}

func getConfigBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	cssEnvPath := filepath.Join("cfg", "css.env")
	if data, err := os.ReadFile(cssEnvPath); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			parts := strings.SplitN(line, "=", 2)
			if len(parts) == 2 && strings.TrimSpace(parts[0]) == key {
				value := strings.TrimSpace(parts[1])
				if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
					value = value[1 : len(value)-1]
				}
				if boolVal, err := strconv.ParseBool(value); err == nil {
					return boolVal
				}
			}
		}
	}
	return defaultValue
}

func getConfigList(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}

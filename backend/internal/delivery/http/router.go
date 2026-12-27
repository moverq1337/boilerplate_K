package httpdelivery

import (
	"log/slog"

	"github.com/crm-boilerplate/backend/internal/delivery/http/handler"
	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

type RouterDeps struct {
	Env                string
	SwaggerEnabled     bool
	CORSAllowedOrigins []string
	Logger             *slog.Logger
	Tokens             domain.TokenManager
	Health             *handler.HealthHandler
	Auth               *handler.AuthHandler
	Companies          *handler.CompanyHandler
	Contacts           *handler.ContactHandler
	Deals              *handler.DealHandler
	Tasks              *handler.TaskHandler
	Activities         *handler.ActivityHandler
	Analytics          *handler.AnalyticsHandler
	Payments           *handler.PaymentHandler
	Notifications      *handler.NotificationHandler
}

func NewRouter(deps RouterDeps) *gin.Engine {
	if deps.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else if deps.Env == "test" {
		gin.SetMode(gin.TestMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.RequestLogger(deps.Logger))
	r.Use(middleware.CORS(deps.CORSAllowedOrigins))

	// Infrastructure probes
	r.GET("/healthz", deps.Health.Liveness)
	r.GET("/readyz", deps.Health.Readiness)

	// OpenAPI / Swagger UI
	if deps.SwaggerEnabled {
		swaggerHandler := handler.NewSwaggerHandler()
		r.GET("/swagger", swaggerHandler.Redirect)
		r.GET("/swagger/", swaggerHandler.UI)
		r.GET("/swagger/openapi.yaml", swaggerHandler.SpecYAML)
		r.GET("/docs", swaggerHandler.Redirect)
	}

	api := r.Group("/api/v1")

	// Public auth routes
	auth := api.Group("/auth")
	{
		auth.POST("/register", deps.Auth.Register)
		auth.POST("/login", deps.Auth.Login)
		auth.POST("/refresh", deps.Auth.Refresh)
		auth.POST("/logout", deps.Auth.Logout)
	}

	// External webhooks
	if deps.Payments != nil {
		api.POST("/webhooks/yookassa", deps.Payments.YooKassaWebhook)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.Auth(deps.Tokens))
	{
		protected.GET("/auth/me", deps.Auth.Me)

		// Users & RBAC management
		users := protected.Group("/users")
		{
			users.GET("", middleware.RequirePermission(domain.PermUsersRead), deps.Auth.ListUsers)
			users.PATCH("/:id", middleware.RequirePermission(domain.PermUsersWrite), deps.Auth.UpdateUser)
		}

		// Companies
		companies := protected.Group("/companies")
		{
			companies.GET("", middleware.RequirePermission(domain.PermCompaniesRead), deps.Companies.List)
			companies.GET("/:id", middleware.RequirePermission(domain.PermCompaniesRead), deps.Companies.GetByID)
			companies.POST("", middleware.RequirePermission(domain.PermCompaniesWrite), deps.Companies.Create)
			companies.PUT("/:id", middleware.RequirePermission(domain.PermCompaniesWrite), deps.Companies.Update)
			companies.DELETE("/:id", middleware.RequirePermission(domain.PermCompaniesWrite), deps.Companies.Delete)
		}

		// Contacts
		contacts := protected.Group("/contacts")
		{
			contacts.GET("", middleware.RequirePermission(domain.PermContactsRead), deps.Contacts.List)
			contacts.GET("/:id", middleware.RequirePermission(domain.PermContactsRead), deps.Contacts.GetByID)
			contacts.POST("", middleware.RequirePermission(domain.PermContactsWrite), deps.Contacts.Create)
			contacts.PUT("/:id", middleware.RequirePermission(domain.PermContactsWrite), deps.Contacts.Update)
			contacts.DELETE("/:id", middleware.RequirePermission(domain.PermContactsWrite), deps.Contacts.Delete)
		}

		// Deals & Pipeline
		deals := protected.Group("/deals")
		{
			deals.GET("/stages", middleware.RequirePermission(domain.PermDealsRead), deps.Deals.ListStages)
			deals.GET("", middleware.RequirePermission(domain.PermDealsRead), deps.Deals.List)
			deals.GET("/:id", middleware.RequirePermission(domain.PermDealsRead), deps.Deals.GetByID)
			deals.POST("", middleware.RequirePermission(domain.PermDealsWrite), deps.Deals.Create)
			deals.PUT("/:id", middleware.RequirePermission(domain.PermDealsWrite), deps.Deals.Update)
			deals.PATCH("/:id/stage", middleware.RequirePermission(domain.PermDealsWrite), deps.Deals.MoveStage)
			deals.DELETE("/:id", middleware.RequirePermission(domain.PermDealsWrite), deps.Deals.Delete)
		}

		// Tasks & Reminders
		tasks := protected.Group("/tasks")
		{
			tasks.GET("", middleware.RequirePermission(domain.PermTasksRead), deps.Tasks.List)
			tasks.GET("/:id", middleware.RequirePermission(domain.PermTasksRead), deps.Tasks.GetByID)
			tasks.POST("", middleware.RequirePermission(domain.PermTasksWrite), deps.Tasks.Create)
			tasks.PUT("/:id", middleware.RequirePermission(domain.PermTasksWrite), deps.Tasks.Update)
			tasks.PATCH("/:id/status", middleware.RequirePermission(domain.PermTasksWrite), deps.Tasks.UpdateStatus)
			tasks.DELETE("/:id", middleware.RequirePermission(domain.PermTasksWrite), deps.Tasks.Delete)
		}

		// Activity Timeline
		activities := protected.Group("/activities")
		{
			activities.GET("", middleware.RequirePermission(domain.PermActivitiesRead), deps.Activities.List)
			activities.POST("", middleware.RequirePermission(domain.PermActivitiesWrite), deps.Activities.Create)
		}

		// Dashboard Analytics
		analytics := protected.Group("/analytics")
		{
			analytics.GET("/dashboard", middleware.RequirePermission(domain.PermAnalyticsRead), deps.Analytics.Dashboard)
		}

		// Payments (YooKassa)
		if deps.Payments != nil {
			payments := protected.Group("/payments")
			{
				payments.GET("", middleware.RequirePermission(domain.PermPaymentsRead), deps.Payments.List)
				payments.GET("/:id", middleware.RequirePermission(domain.PermPaymentsRead), deps.Payments.GetByID)
				payments.POST("", middleware.RequirePermission(domain.PermPaymentsWrite), deps.Payments.Create)
				payments.POST("/:id/sync", middleware.RequirePermission(domain.PermPaymentsWrite), deps.Payments.Sync)
			}
		}

		// Outgoing Notifications (SMTP)
		if deps.Notifications != nil {
			notifications := protected.Group("/notifications")
			{
				notifications.POST("/email", middleware.RequirePermission(domain.PermActivitiesWrite), deps.Notifications.SendEmail)
			}
		}
	}

	return r
}

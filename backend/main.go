package main

import (
	"log-alert/config"
	"log-alert/handlers"
	"log-alert/services"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	config.InitDB()
	services.InitCleanupScheduler()
	defer services.StopCleanupScheduler()

	e := echo.New()

	e.Use(middleware.CORS())
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.RateLimiter(middleware.NewRateLimiterMemoryStore(1000)))

	api := e.Group("/api")

	api.POST("/logs/push", handlers.PushLogs)
	api.GET("/logs/search", handlers.SearchLogs)

	api.GET("/applications", handlers.ListApplications)
	api.POST("/applications", handlers.CreateApplication)
	api.GET("/applications/:id", handlers.GetApplication)
	api.PUT("/applications/:id", handlers.UpdateApplication)
	api.DELETE("/applications/:id", handlers.DeleteApplication)

	api.GET("/applications/:id/parse-rule", handlers.GetParseRule)
	api.POST("/applications/:id/parse-rule", handlers.CreateParseRule)
	api.PUT("/applications/:id/parse-rule", handlers.UpdateParseRule)

	api.GET("/applications/:id/retention-policy", handlers.GetRetentionPolicy)
	api.POST("/applications/:id/retention-policy", handlers.CreateRetentionPolicy)

	api.GET("/cleanup-stats", handlers.GetCleanupStats)

	api.GET("/alert-rules", handlers.ListAlertRules)
	api.POST("/alert-rules", handlers.CreateAlertRule)
	api.GET("/alert-rules/:id", handlers.GetAlertRule)
	api.PUT("/alert-rules/:id", handlers.UpdateAlertRule)
	api.DELETE("/alert-rules/:id", handlers.DeleteAlertRule)

	api.GET("/alert-history", handlers.ListAlertHistory)
	api.PUT("/alert-history/:id/acknowledge", handlers.AcknowledgeAlert)

	api.GET("/dashboard/stats", handlers.GetDashboardStats)

	e.GET("/ws/log-stream", handlers.LogStreamWebSocket)
	e.GET("/ws/alerts", handlers.AlertWebSocket)

	e.Logger.Fatal(e.Start(":8080"))
}

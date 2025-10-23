package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"copy-trading-bot/internal/config"
	"copy-trading-bot/internal/database"
	"copy-trading-bot/internal/handlers"
	"copy-trading-bot/internal/middleware"
	"copy-trading-bot/internal/services"
	"copy-trading-bot/internal/websocket"
	"copy-trading-bot/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	logger := logger.New(cfg.LogLevel)

	// Initialize database
	db, err := database.Initialize(cfg.Database)
	if err != nil {
		logger.Fatal("Failed to initialize database", err)
	}

	// Initialize Redis
	redisClient := database.InitializeRedis(cfg.Redis)

	// Initialize services
	blockchainService := services.NewBlockchainService(cfg.BSC, logger)
	tradingService := services.NewTradingService(blockchainService, db, redisClient, cfg.Trading, logger)
	userService := services.NewUserService(db, logger)
	positionService := services.NewPositionService(db, redisClient, logger)

	// Initialize WebSocket hub
	hub := websocket.NewHub()
	go hub.Run()

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(userService, cfg.Security, logger)
	tradingHandler := handlers.NewTradingHandler(tradingService, positionService, logger)
	websocketHandler := handlers.NewWebSocketHandler(hub, logger)

	// Setup Gin router
	router := setupRouter(authHandler, tradingHandler, websocketHandler, cfg.Security, logger)

	// Setup cron jobs
	cronScheduler := cron.New()
	cronScheduler.AddFunc("@every 30s", func() {
		tradingService.ProcessPendingTrades()
	})
	cronScheduler.AddFunc("@every 1m", func() {
		positionService.UpdatePositions()
	})
	cronScheduler.Start()

	// Start server
	server := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: router,
	}

	go func() {
		logger.Info("Starting server on port " + cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", err)
	}

	cronScheduler.Stop()
	logger.Info("Server exited")
}

func setupRouter(authHandler *handlers.AuthHandler, tradingHandler *handlers.TradingHandler, wsHandler *handlers.WebSocketHandler, security *config.Security, logger *logger.Logger) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API routes
	api := router.Group("/api/v1")
	{
		// Auth routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(security.JWTSecret))
		{
			// Trading routes
			trading := protected.Group("/trading")
			{
				trading.POST("/start", tradingHandler.StartTrading)
				trading.POST("/stop", tradingHandler.StopTrading)
				trading.GET("/status", tradingHandler.GetTradingStatus)
				trading.POST("/positions", tradingHandler.CreatePosition)
				trading.GET("/positions", tradingHandler.GetPositions)
				trading.DELETE("/positions/:id", tradingHandler.ClosePosition)
			}

			// User routes
			user := protected.Group("/user")
			{
				user.GET("/profile", authHandler.GetProfile)
				user.PUT("/profile", authHandler.UpdateProfile)
				user.POST("/wallet", authHandler.ConnectWallet)
			}
		}

		// WebSocket
		router.GET("/ws", wsHandler.HandleWebSocket)
	}

	return router
}

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Olzzhas/baimir-go/internal/config"
	"github.com/Olzzhas/baimir-go/internal/handlers"
	"github.com/Olzzhas/baimir-go/internal/middleware"
	"github.com/Olzzhas/baimir-go/internal/repositories/postgres"
	"github.com/Olzzhas/baimir-go/internal/storage"
	"github.com/Olzzhas/baimir-go/internal/usecases"
	"github.com/Olzzhas/baimir-go/internal/websocket"
	"github.com/Olzzhas/baimir-go/pkg/auth"
	"github.com/Olzzhas/baimir-go/pkg/database"
	"github.com/Olzzhas/baimir-go/pkg/logger"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize logger
	appLogger := logger.New(cfg.LogLevel)

	appLogger.Info("Starting Baimir server...")
	appLogger.Infof("Server will run on %s:%s", cfg.Server.Host, cfg.Server.Port)

	// Initialize PostgreSQL connection
	pgDB, err := database.NewPostgresConnection(&cfg.Database, appLogger)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer pgDB.Close()

	// Initialize MongoDB connection
	mongoDB, err := database.NewMongoConnection(&cfg.MongoDB, appLogger)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer mongoDB.Close(context.Background())

	// Initialize JWT manager
	jwtManager := auth.NewJWTManager(
		cfg.JWT.SecretKey,
		cfg.JWT.AccessTokenDuration,
		cfg.JWT.RefreshTokenDuration,
	)

	// Initialize repositories
	userRepository := postgres.NewUserRepository(pgDB.DB, appLogger)
	engineerAvailabilityRepository := postgres.NewEngineerAvailabilityRepository(pgDB.DB, appLogger)
	machineRepository := postgres.NewMachineRepository(pgDB.DB, appLogger)
	requestRepository := postgres.NewRequestRepository(pgDB.DB, appLogger)
	offerRepository := postgres.NewOfferRepository(pgDB.DB, appLogger)
	messageRepository := postgres.NewMessageRepository(pgDB.DB, appLogger)
	repairHistoryRepository := postgres.NewRepairHistoryRepository(pgDB.DB, appLogger)
	notificationRepository := postgres.NewNotificationRepository(pgDB.DB, appLogger)

	// Initialize notification components before business workflows that depend on them
	notificationUseCase := usecases.NewNotificationUseCase(notificationRepository, userRepository, requestRepository, appLogger)

	// Initialize use cases
	userUseCase := usecases.NewUserUseCase(userRepository, appLogger)
	engineerAvailabilityUseCase := usecases.NewEngineerAvailabilityUseCase(engineerAvailabilityRepository, userRepository, machineRepository, appLogger)
	machineUseCase := usecases.NewMachineUseCase(machineRepository, userRepository, appLogger)
	requestUseCase := usecases.NewRequestUseCase(requestRepository, userRepository, engineerAvailabilityRepository, machineRepository, repairHistoryRepository, offerRepository, notificationUseCase, appLogger)
	messageUseCase := usecases.NewMessageUseCase(messageRepository, requestRepository, userRepository, offerRepository, notificationUseCase, appLogger)
	offerUseCase := usecases.NewOfferUseCase(offerRepository, requestRepository, userRepository, messageUseCase, notificationUseCase, appLogger)
	repairHistoryUseCase := usecases.NewRepairHistoryUseCase(repairHistoryRepository, requestRepository, machineRepository, userRepository, appLogger)

	// Initialize WebSocket hub
	wsHub := websocket.NewHub(appLogger)
	go wsHub.Run() // Start hub in background

	// Set WebSocket hub in MessageUseCase for real-time messaging
	if messageUseCaseImpl, ok := messageUseCase.(*usecases.MessageUseCaseImpl); ok {
		messageUseCaseImpl.SetWebSocketHub(wsHub)
	}

	// Initialize handlers (without file support first)
	authHandler := handlers.NewAuthHandler(userRepository, jwtManager, appLogger)
	userHandler := handlers.NewUserHandler(userUseCase, appLogger)
	engineerAvailabilityHandler := handlers.NewEngineerAvailabilityHandler(engineerAvailabilityUseCase, appLogger)
	repairHistoryHandler := handlers.NewRepairHistoryHandler(repairHistoryUseCase, appLogger)
	wsHandler := handlers.NewWebSocketHandler(wsHub, messageUseCase, requestUseCase, appLogger)

	// Initialize file storage
	minioStorage, err := storage.NewMinioStorage(
		cfg.Minio.Endpoint,        // Minio endpoint
		cfg.Minio.AccessKeyID,     // Access key
		cfg.Minio.SecretAccessKey, // Secret key
		cfg.Minio.BucketName,      // Bucket name
		cfg.Minio.UseSSL,          // Use SSL
		appLogger,
	)
	if err != nil {
		appLogger.Errorf("Failed to initialize Minio storage: %v", err)
		os.Exit(1)
	}

	// Initialize file components
	fileRepository := postgres.NewFileRepository(pgDB.DB, appLogger)
	fileUseCase := usecases.NewFileUseCase(fileRepository, userRepository, machineRepository, requestRepository, offerRepository, repairHistoryRepository, messageRepository, minioStorage, appLogger)
	fileHandler := handlers.NewFileHandler(fileUseCase, appLogger)

	// Initialize handlers with file support
	requestHandler := handlers.NewRequestHandlerWithFiles(requestUseCase, machineUseCase, fileUseCase, appLogger)
	offerHandler := handlers.NewOfferHandler(offerUseCase, fileUseCase, appLogger)
	machineHandler := handlers.NewMachineHandler(machineUseCase, fileUseCase, appLogger)
	messageHandler := handlers.NewMessageHandler(messageUseCase, fileUseCase, appLogger)

	notificationHandler := handlers.NewNotificationHandler(notificationUseCase, appLogger)

	// Initialize report components
	reportRepository := postgres.NewReportRepository(pgDB.DB, appLogger)
	reportUseCase := usecases.NewReportUseCase(reportRepository, userRepository, pgDB.DB, appLogger)
	reportHandler := handlers.NewReportHandler(reportUseCase, appLogger)

	// Set Gin mode
	if cfg.LogLevel == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize Gin router
	router := gin.New()

	// Add middleware
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())
	router.Use(middleware.Logger(appLogger))

	// Root endpoint for quick browser checks
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "baimir-api",
			"status":  "running",
			"message": "Baimir backend is running. Use /health for health checks and /api/v1/ for the API root.",
			"links": gin.H{
				"health":   "/health",
				"api_root": "/api/v1/",
			},
		})
	})

	// Browser-based local QA client
	router.StaticFile("/test-websocket-client", "./test_websocket_client.html")
	router.StaticFile("/test_websocket_client.html", "./test_websocket_client.html")

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
		defer cancel()

		health := gin.H{
			"status":    "ok",
			"timestamp": time.Now().UTC(),
			"service":   "baimir-api",
			"database":  gin.H{},
		}

		// Check PostgreSQL
		if err := pgDB.HealthCheck(ctx); err != nil {
			health["status"] = "degraded"
			health["database"].(gin.H)["postgres"] = gin.H{
				"status": "error",
				"error":  err.Error(),
			}
		} else {
			health["database"].(gin.H)["postgres"] = gin.H{
				"status": "ok",
				"stats":  pgDB.GetStats(),
			}
		}

		// Check MongoDB
		if err := mongoDB.HealthCheck(ctx); err != nil {
			health["status"] = "degraded"
			health["database"].(gin.H)["mongodb"] = gin.H{
				"status": "error",
				"error":  err.Error(),
			}
		} else {
			health["database"].(gin.H)["mongodb"] = gin.H{
				"status": "ok",
			}
		}

		statusCode := http.StatusOK
		if health["status"] == "degraded" {
			statusCode = http.StatusServiceUnavailable
		}

		c.JSON(statusCode, health)
	})

	// API routes group
	v1 := router.Group("/api/v1")
	{
		// Authentication routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/logout", authHandler.Logout)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(jwtManager, appLogger))
		{
			// User profile routes
			protected.GET("/profile", authHandler.GetProfile)

			// User management routes
			users := protected.Group("/users")
			{
				users.POST("", middleware.RequireRole("admin"), userHandler.CreateUser)
				users.GET("", middleware.RequireRole("admin"), userHandler.ListUsers)
				users.GET("/engineers", userHandler.ListPublicEngineers)
				users.GET("/:id", userHandler.GetUser)
				users.PUT("/:id", userHandler.UpdateUser)
				users.DELETE("/:id", middleware.RequireRole("admin"), userHandler.DeleteUser)
				users.POST("/:id/change-password", userHandler.ChangePassword)
			}

			// Machine management routes
			machines := protected.Group("/machines")
			{
				machines.POST("", machineHandler.CreateMachine)
				machines.POST("/with-files", machineHandler.CreateMachineWithFiles)
				machines.GET("", machineHandler.ListMachines)
				machines.GET("/search", machineHandler.SearchMachines)
				machines.GET("/:id", machineHandler.GetMachine)
				machines.PUT("/:id", machineHandler.UpdateMachine)
				machines.DELETE("/:id", middleware.RequireRole("admin"), machineHandler.DeleteMachine)
				machines.POST("/:id/archive", machineHandler.ArchiveMachine)
				machines.POST("/:id/restore", machineHandler.RestoreMachine)
				machines.POST("/:id/approve", middleware.RequireRole("admin"), machineHandler.ApproveMachine)
			}

			// Request management routes
			requests := protected.Group("/requests")
			{
				requests.POST("", requestHandler.CreateRequest)
				requests.POST("/with-files", requestHandler.CreateRequestWithFiles) // New endpoint for file uploads
				requests.GET("", requestHandler.ListRequests)
				requests.GET("/status/:status", requestHandler.GetRequestsByStatus)
				requests.GET("/:id", requestHandler.GetRequest)
				requests.PUT("/:id", requestHandler.UpdateRequest)
				requests.PUT("/:id/status", requestHandler.UpdateRequestStatus)
				requests.POST("/:id/availability-response", requestHandler.RespondToAvailabilityRequest)
				requests.POST("/:id/complete-work", requestHandler.CompleteWork) // New endpoint for completing work
				requests.DELETE("/:id", requestHandler.DeleteRequest)
				// Request-specific offer routes
				requests.GET("/:id/offers", offerHandler.GetOffersByRequest)
				// Request-specific message routes
				requests.GET("/:id/messages", messageHandler.GetRequestMessages)
				requests.POST("/:id/messages/read-all", messageHandler.MarkAllMessagesAsRead)
			}

			// Offer management routes
			offers := protected.Group("/offers")
			{
				offers.POST("", offerHandler.CreateOffer)
				offers.POST("/with-files", offerHandler.CreateOfferWithFiles)
				offers.GET("", offerHandler.ListOffers)
				offers.GET("/my", offerHandler.GetMyOffers) // Get current engineer's offers
				offers.GET("/stats", offerHandler.GetOfferStats)
				offers.GET("/:id", offerHandler.GetOffer)
				offers.PUT("/:id", offerHandler.UpdateOffer)
				offers.DELETE("/:id", offerHandler.DeleteOffer)
				offers.POST("/:id/accept", offerHandler.AcceptOffer)
				offers.POST("/:id/reject", offerHandler.RejectOffer)
				offers.POST("/:id/withdraw", offerHandler.WithdrawOffer)
				offers.PATCH("/:id/withdraw", offerHandler.WithdrawOffer)
			}

			// Engineer-specific offer routes
			engineers := protected.Group("/engineers")
			{
				engineers.GET("", userHandler.ListPublicEngineers)
				engineers.GET("/me/availability", middleware.RequireRole("engineer"), engineerAvailabilityHandler.ListMyAvailability)
				engineers.POST("/me/availability", middleware.RequireRole("engineer"), engineerAvailabilityHandler.CreateMyAvailability)
				engineers.PUT("/me/availability/:id", middleware.RequireRole("engineer"), engineerAvailabilityHandler.UpdateMyAvailability)
				engineers.DELETE("/me/availability/:id", middleware.RequireRole("engineer"), engineerAvailabilityHandler.DeleteMyAvailability)
				engineers.GET("/:id/profile", userHandler.GetPublicEngineerProfile)
				engineers.GET("/:id/availability", engineerAvailabilityHandler.ListEngineerAvailability)
				engineers.GET("/:id/offers", offerHandler.GetOffersByEngineer)
			}

			// Message routes
			messages := protected.Group("/messages")
			{
				messages.POST("", messageHandler.CreateMessage)
				messages.POST("/with-files", messageHandler.CreateMessageWithFiles)
				messages.GET("", messageHandler.ListMessages)
				messages.GET("/unread", messageHandler.GetUnreadMessages)
				messages.GET("/stats", messageHandler.GetMessageStats)
				messages.GET("/my-conversations", messageHandler.GetMyConversations)
				messages.GET("/conversation/:request_id/:interlocutor_id", messageHandler.GetConversationWithUser)
				messages.GET("/:id", messageHandler.GetMessage)
				messages.PUT("/:id", messageHandler.UpdateMessage)
				messages.DELETE("/:id", messageHandler.DeleteMessage)
				messages.POST("/:id/read", messageHandler.MarkMessageAsRead)
			}

			// WebSocket routes for real-time chat
			ws := protected.Group("/ws")
			{
				ws.GET("/chat/:request_id", wsHandler.HandleWebSocket)
				ws.GET("/stats", wsHandler.GetChatStats)
			}

			// Repair History routes
			repairHistories := protected.Group("/repair-histories")
			{
				repairHistories.POST("", repairHistoryHandler.CreateRepairHistory)
				repairHistories.GET("", repairHistoryHandler.ListRepairHistories)
				repairHistories.GET("/stats", repairHistoryHandler.GetRepairStats)
				repairHistories.GET("/cost-summary", repairHistoryHandler.GetCostSummary)
				repairHistories.GET("/:id", repairHistoryHandler.GetRepairHistory)
				repairHistories.PUT("/:id", repairHistoryHandler.UpdateRepairHistory)
				repairHistories.DELETE("/:id", repairHistoryHandler.DeleteRepairHistory)
				repairHistories.PUT("/:id/status", repairHistoryHandler.UpdateRepairStatus)
				repairHistories.POST("/:id/complete", repairHistoryHandler.CompleteRepair)
			}

			// Request-specific repair history routes (moved to avoid conflicts)
			requests.GET("/:id/repair-histories", repairHistoryHandler.GetRepairHistoriesByRequest)

		}

		// File routes
		files := protected.Group("/files")
		{
			files.POST("", fileHandler.UploadFile)
			files.POST("/by-paths", fileHandler.GetFilesByPaths)
			files.GET("", fileHandler.ListFiles)
			files.GET("/stats", fileHandler.GetFileStats)
			files.GET("/usage", fileHandler.GetStorageUsage)
			files.GET("/:id", fileHandler.GetFile)
			files.PUT("/:id", fileHandler.UpdateFile)
			files.DELETE("/:id", fileHandler.DeleteFile)
			files.GET("/:id/download", fileHandler.DownloadFile)
			files.GET("/:id/url", fileHandler.GetFileURL)
			files.PUT("/:id/status", fileHandler.UpdateFileStatus)
		}

		// Direct file serving route (separate to avoid conflicts)
		protected.GET("/files/serve/*path", fileHandler.ServeFileByPath)

		// Entity-specific file routes
		entities := protected.Group("/entities")
		{
			entities.GET("/:entity_type/:entity_id/files", fileHandler.GetFilesByEntity)
		}

		// Notification routes
		notifications := protected.Group("/notifications")
		{
			notifications.POST("", notificationHandler.CreateNotification)
			notifications.GET("", notificationHandler.ListNotifications)
			notifications.GET("/stats", notificationHandler.GetNotificationStats)
			notifications.DELETE("/cleanup", notificationHandler.CleanupExpiredNotifications)
			notifications.GET("/:id", notificationHandler.GetNotification)
			notifications.PUT("/:id", notificationHandler.UpdateNotification)
			notifications.DELETE("/:id", notificationHandler.DeleteNotification)
			notifications.PUT("/:id/read", notificationHandler.MarkAsRead)
			notifications.PUT("/:id/unread", notificationHandler.MarkAsUnread)
			notifications.PUT("/:id/hide", notificationHandler.HideNotification)
		}

		// User notification routes (using different path to avoid conflicts)
		userNotifications := protected.Group("/user-notifications")
		{
			userNotifications.GET("/:user_id", notificationHandler.GetUserNotifications)
			userNotifications.GET("/:user_id/unread", notificationHandler.GetUnreadNotifications)
			userNotifications.GET("/:user_id/unread/count", notificationHandler.GetUnreadCount)
			userNotifications.PUT("/:user_id/read-all", notificationHandler.MarkAllAsRead)
		}

		// Report routes
		reports := protected.Group("/reports")
		{
			reports.POST("", reportHandler.CreateReport)
			reports.GET("", reportHandler.ListReports)
			reports.GET("/stats", reportHandler.GetReportStats)
			reports.DELETE("/cleanup/expired", reportHandler.CleanupExpiredReports)
			reports.DELETE("/cleanup/old", reportHandler.CleanupOldReports)
			reports.GET("/:id", reportHandler.GetReport)
			reports.PUT("/:id", reportHandler.UpdateReport)
			reports.DELETE("/:id", reportHandler.DeleteReport)
			reports.POST("/:id/generate", reportHandler.GenerateReport)
			reports.POST("/:id/cancel", reportHandler.CancelReport)
			reports.GET("/:id/download", reportHandler.DownloadReport)
			reports.PUT("/:id/status", reportHandler.UpdateReportStatus)
		}

		// User report routes
		userReports := protected.Group("/user-reports")
		{
			userReports.GET("/:user_id", reportHandler.GetUserReports)
		}

		// Predefined report routes
		predefinedReports := protected.Group("/predefined-reports")
		{
			predefinedReports.POST("/requests", reportHandler.CreateRequestsReport)
			predefinedReports.POST("/offers", reportHandler.CreateOffersReport)
			predefinedReports.POST("/repairs", reportHandler.CreateRepairsReport)
			predefinedReports.POST("/revenue", reportHandler.CreateRevenueReport)
			predefinedReports.POST("/performance", reportHandler.CreatePerformanceReport)
		}

		// Placeholder route
		v1.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"message": "Baimir API v1",
				"status":  "ready",
			})
		})
	}

	// Create HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		appLogger.Infof("Server starting on %s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Errorf("Failed to start server: %v", err)
			os.Exit(1)
		}
	}()

	appLogger.Info("Server started successfully")

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		appLogger.Errorf("Server forced to shutdown: %v", err)
		os.Exit(1)
	}

	appLogger.Info("Server exited")
}

package main

import (
	"reservetransit-backend/internal/config"
	"reservetransit-backend/internal/handlers"
	"reservetransit-backend/internal/middleware"
	"reservetransit-backend/internal/repositories"
	"reservetransit-backend/internal/services"

	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	godotenv.Load()

	// Initialize MongoDB
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		log.Fatal("MONGODB_URI environment variable is required")
	}

	err := config.InitMongoDB(mongoURI)
	if err != nil {
		log.Fatalf("Failed to initialize MongoDB: %v", err)
	}
	defer config.CloseDatabase()

	// Create indexes
	err = config.CreateIndexes()
	if err != nil {
		log.Fatalf("Failed to create indexes: %v", err)
	}

	// Construct repositories
	userRepo := repositories.NewUserRepository(config.MongoDB.Collection("users"))
	shipmentRepo := repositories.NewShipmentRepository(config.MongoDB.Collection("shipments"))
	trackingRepo := repositories.NewTrackingRepository(
		config.MongoDB.Collection("tracking_events"),
		config.MongoDB.Collection("status_history"),
	)
	feedbackRepo := repositories.NewFeedbackRepository(config.MongoDB.Collection("feedback"))

	// Construct services
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "your-super-secret-key-min-32-chars"
	}
	authService := services.NewAuthService(userRepo, jwtSecret, 24)
	// Email service (Resend)
	emailService := services.NewEmailService(os.Getenv("RESEND_API_KEY"), os.Getenv("RESEND_FROM_EMAIL"))
	shipmentService := services.NewShipmentService(shipmentRepo, trackingRepo, emailService)
	trackingService := services.NewTrackingService(trackingRepo, shipmentRepo, emailService)
	feedbackService := services.NewFeedbackService(feedbackRepo)

	// Construct handlers
	authHandler := handlers.NewAuthHandler(authService)
	adminHandler := handlers.NewAdminHandler(shipmentService, trackingService)
	adminUsersHandler := handlers.NewAdminUsersHandler(authService)
	publicHandler := handlers.NewPublicHandler(shipmentService, feedbackService)
	adminFeedbackHandler := handlers.NewAdminFeedbackHandler(feedbackService)

	// Initialize Gin router
	router := gin.Default()

	// Apply middleware
	frontendURL := os.Getenv("FRONTEND_URL")
	if frontendURL == "" {
		frontendURL = "*"
	}
	router.Use(middleware.CORSMiddleware(frontendURL))
	router.Use(middleware.ErrorHandler())

	// Public routes (no auth required, rate limited)
	public := router.Group("/api/public")
	limiter := middleware.NewRateLimiter(100, 60*time.Second)
	public.Use(middleware.RateLimitMiddleware(limiter))
	{
		public.GET("/track/:trackingNumber", publicHandler.TrackShipment)
		public.POST("/feedback", publicHandler.SubmitFeedback)
	}

	// Auth routes (public) and protected sub-routes
	auth := router.Group("/api/auth")
	{
		auth.POST("/login", authHandler.Login)
		auth.POST("/register", authHandler.Register)
	}
	authProtected := router.Group("/api/auth")
	authProtected.Use(middleware.AuthMiddleware(authService))
	{
		authProtected.PUT("/me/password", authHandler.ChangeMyPassword)
	}

	// Admin routes (JWT required)
	admin := router.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(authService))
	{
		admin.POST("/shipments", adminHandler.CreateShipment)
		admin.GET("/shipments", adminHandler.ListShipments)
		admin.GET("/shipments/:id", adminHandler.GetShipment)
		admin.PUT("/shipments/:id", adminHandler.UpdateShipment)
		admin.DELETE("/shipments/:id", adminHandler.DeleteShipment)
		admin.POST("/shipments/:id/events", adminHandler.AddTrackingEvent)
	}

	// Admin user management (super_admin only)
	adminSuper := admin.Group("/")
	adminSuper.Use(middleware.RequireRole("super_admin"))
	{
		adminSuper.GET("/users", adminUsersHandler.ListAdmins)
		adminSuper.POST("/users", adminUsersHandler.CreateAdmin)
		adminSuper.PUT("/users/:id/role", adminUsersHandler.UpdateRole)
		adminSuper.PUT("/users/:id/password", adminUsersHandler.SetPassword)
	}

	// Admin feedback (admins can view/manage)
	adminFeedback := admin.Group("/feedback")
	{
		adminFeedback.GET("/", adminFeedbackHandler.List)
		adminFeedback.GET("/:id", adminFeedbackHandler.Get)
		adminFeedback.PUT("/:id/status", adminFeedbackHandler.UpdateStatus)
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("✓ Server starting on 0.0.0.0:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

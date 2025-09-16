package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"login/internal/config"
	"login/internal/delivery/http/handlers"
	"login/internal/delivery/http/middleware"
	"login/internal/infrastructure"
	"login/internal/infrastructure/database"
	"login/internal/infrastructure/jwt"
	"login/internal/usecases"
	"login/pkg/validator"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	postgresDB, err := database.NewPostgresDB(
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.Name,
		cfg.Database.SSLMode,
	)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer postgresDB.Close()

	userRepo := database.NewUserRepository(postgresDB.GetDB())
	refreshTokenRepo := database.NewRefreshTokenRepository(postgresDB.GetDB())

	passwordService := infrastructure.NewPasswordService()
	tokenService := jwt.NewTokenService(
		cfg.JWT.AccessTokenSecret,
		cfg.JWT.RefreshTokenSecret,
		cfg.JWT.AccessTokenTTL,
		cfg.JWT.RefreshTokenTTL,
	)

	passwordValidator := validator.NewPasswordValidator()

	authUseCase := usecases.NewAuthUseCase(
		userRepo,
		refreshTokenRepo,
		passwordService,
		tokenService,
		passwordValidator,
	)

	authHandler := handlers.NewAuthHandler(authUseCase, cfg)
	authMiddleware := middleware.NewAuthMiddleware(authUseCase, userRepo)

	router := setupRouter(authHandler, authMiddleware)

	address := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	log.Printf("Server starting on %s", address)

	if err := router.Run(address); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func setupRouter(authHandler *handlers.AuthHandler, authMiddleware *middleware.AuthMiddleware) *gin.Engine {
	router := gin.New()

	router.Use(middleware.Logger())
	router.Use(gin.Recovery())
	router.Use(middleware.CORS())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "healthy",
			"service": "authentication-service",
		})
	})

	api := router.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			
			auth.Use(authMiddleware.RequireAuth())
			auth.POST("/logout", authHandler.Logout)
			auth.GET("/profile", authHandler.GetProfile)
		}

		protected := api.Group("/protected")
		protected.Use(authMiddleware.RequireAuth())
		{
			protected.GET("/user", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"message": "This is a protected user endpoint",
				})
			})

			admin := protected.Group("/admin")
			admin.Use(authMiddleware.RequireRole("admin"))
			{
				admin.GET("/dashboard", func(c *gin.Context) {
					c.JSON(http.StatusOK, gin.H{
						"message": "This is an admin-only endpoint",
					})
				})
			}
		}
	}

	return router
}
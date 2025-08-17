package main

import (
    "log"

    _ "otp-service/docs"

    "otp-service/internal/config"
    "otp-service/internal/db"
    "otp-service/internal/handlers"
    "otp-service/internal/middleware"

    "github.com/gin-gonic/gin"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
)

// @title OTP Auth Service API
// @version 1.0
// @description OTP-based login/registration with user management. Choose in-memory or Postgres via env.
// @BasePath /
// @schemes http
// @host localhost:8080

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter the JWT token as: Bearer <your_token>
func main() {
    cfg := config.Load()

    database, err := db.Connect(cfg)
    if err != nil {
        log.Fatalf("DB connect error: %v", err)
    }
    if err := db.Migrate(database); err != nil {
        log.Fatalf("DB migrate error: %v", err)
    }

    r := gin.Default()

    auth := handlers.NewAuthHandlers(database, cfg)
    users := handlers.NewUserHandlers(database)

    // Auth endpoints
    r.POST("/auth/request-otp", auth.RequestOTP)
    r.POST("/auth/verify-otp", auth.VerifyOTP)

    // User endpoints (protected)
    ug := r.Group("/users")
    ug.Use(middleware.JWTAuth(cfg))
    ug.GET("", users.ListUsers)
    ug.GET("/:id", users.GetUser)

    // Swagger UI
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    log.Printf("Running on :%s (DB=%s)", cfg.HTTPPort, cfg.DBType)
    if err := r.Run(":" + cfg.HTTPPort); err != nil {
        log.Fatalf("server error: %v", err)
    }
}

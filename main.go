package main

import (
	"go-preference/adapters"
	"go-preference/constants"
	"go-preference/controllers"
	"go-preference/db"
	"go-preference/middlewares"
	"go-preference/repositories"
	"go-preference/routes"
	"go-preference/services"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found or failed to load")
	}

	db.InitPostgres()
	// adapters
	telegramAdapter := adapters.NewTelegramAdapter()
	// repositories
	userRepo := repositories.NewUserRepository(db.DB)
	preferenceRepo := repositories.NewPreferenceRepository(db.DB)

	// services
	authService := services.NewAuthService(userRepo)
	preferenceService := services.NewPreferenceService(preferenceRepo, telegramAdapter)

	// controllers
	authController := controllers.NewAuthController(authService)
	preferenceController := controllers.NewPreferenceController(preferenceService)

	e := echo.New()

	// middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins:     []string{"http://localhost:5173"},
		AllowMethods:     []string{http.MethodGet, http.MethodPost},
		AllowCredentials: true,
	}))

	// routes
	preferenceGroup := e.Group("/api",
		middlewares.JWTMiddleware(),
		middlewares.TokenRefreshMiddleware(authController.GoogleOAuthConfig, userRepo),
	)
	routes.SetupPreferenceRoutes(preferenceGroup, preferenceController)

	port := os.Getenv(constants.PORT)
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(e.Start(":" + port))
}

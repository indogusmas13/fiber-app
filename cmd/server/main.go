package main

import (
	"fiber-app/config"
	"fiber-app/internal/database"
	"fiber-app/internal/logger"
	"fiber-app/internal/router"
	"fiber-app/internal/user"

	"github.com/gofiber/fiber/v2"
)

func main(){
	//init logger
	logger.InitLogger()
	// Load config
	cfg, err := config.LoadConfig("config")
	if err != nil {
		logger.Log.Fatalf("cannot load config: %v", err)
	}

	// Connect DB
	database.ConnectDatabase(cfg)

	// Auto migrate user
	database.DB.AutoMigrate(&user.User{})

	// Init Fiber
	app := fiber.New()

	// Routes
	router.SetupRoutes(app)

	logger.Log.Infof("Server running on port %s", cfg.AppPort)
	logger.Log.Fatal(app.Listen(":" + cfg.AppPort))
}
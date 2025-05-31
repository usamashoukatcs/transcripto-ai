package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/usama1031/transcripto-ai/config"
	"github.com/usama1031/transcripto-ai/models"
	"github.com/usama1031/transcripto-ai/routes"
)

func main() {

	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	config.Connect()

	db := config.GetDB()
	db.AutoMigrate(&models.User{})

	router := gin.New()
	router.Use(gin.Logger())

	routes.UserRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8282"
	}

	router.Run(":" + port)

}

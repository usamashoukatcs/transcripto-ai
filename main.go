package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/usama1031/transcripto-ai/config"
	"github.com/usama1031/transcripto-ai/middleware"
	"github.com/usama1031/transcripto-ai/models"
	"github.com/usama1031/transcripto-ai/routes"
)

func main() {

	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// args := cli.ParseArgs()

	// if args.FilePath != "" && args.UserEmail != "" {
	// 	config.Connect()

	// 	result, err := services.ProcessFile(args.FilePath, args.UserEmail)

	// 	if err != nil {
	// 		log.Fatal("Error: %v", err)
	// 	}

	// 	log.Printf("Transcript saved to: %s\n", result.TranscriptPath)
	// 	log.Printf("Summary saved to: %s\n", result.SummaryPath)
	// 	return

	// }

	config.Connect()

	db := config.GetDB()
	err = db.AutoMigrate(&models.User{}, &models.Transcriptions{})

	if err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	router := gin.New()
	router.Use(gin.Logger())

	routes.UserRoutes(router)

	router.Use(middleware.Authentication())

	routes.TranscribeRoutes(router)
	routes.TTSRoutes(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	router.Run(":" + port)

}

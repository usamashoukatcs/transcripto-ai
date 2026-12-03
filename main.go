package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/usama1031/transcripto-ai/config"
	"github.com/usama1031/transcripto-ai/models"
	"github.com/usama1031/transcripto-ai/routes"
)

func main() {

	if err := godotenv.Load(".env"); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	if len(os.Getenv("SECRET_KEY")) < 32 {
		log.Fatal("SECRET_KEY must be set and at least 32 characters long")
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
	err := db.AutoMigrate(&models.User{}, &models.Transcriptions{})

	if err != nil {
		log.Fatal("Failed to migrate database: ", err)
	}

	router := routes.NewRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "5000"
	}

	log.Fatal(router.Run(":" + port))

}

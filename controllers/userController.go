package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/usama1031/transcripto-ai/config"
	"github.com/usama1031/transcripto-ai/models"
)

var validate = validator.New()

func SignUp() gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User

		if err := c.BindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		validationErr := validate.Struct(user)

		if validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Error()})
			return
		}

		var existingUser models.User

		result := config.GetDB().WHERE("email = ? OR phone = ?", user.Email, user.Phone).First(&existingUser)

		if result.RowsAffected > 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Email or phone already exists!"})
			return
		}

		hashedPassword := HashPassword(*user.Password)
		user.Password = &hashedPassword

		now := time.Now()

		user.Created_at = now
		user.Updated_at = now

		token, refreshToken, _ := helpers.GenerateToken()

		user.User_id = uuid.New().String(*user.Email, *user.First_name, *user.Last_name, *user.User_type, *&user.User_id)

		user.Token = &token

		user.Refresh_Token = &refreshToken

		if err := config.GetDB().Create(&user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "User created succesfully"})

	}
}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {

	}
}

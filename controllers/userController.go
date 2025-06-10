package controllers

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/usama1031/transcripto-ai/config"
	"github.com/usama1031/transcripto-ai/helpers"
	"github.com/usama1031/transcripto-ai/models"
	"golang.org/x/crypto/bcrypt"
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

		result := config.GetDB().Where("email = ? OR phone = ?", user.Email, user.Phone).First(&existingUser)

		if result.RowsAffected > 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Email or phone already exists!"})
			return
		}

		hashedPassword := HashPassword(*user.Password)
		user.Password = &hashedPassword

		user.Created_at = time.Now()
		user.Updated_at = time.Now()

		token, refreshToken, _ := helpers.GenerateToken(*user.Email, *user.First_name, *user.Last_name, *user.User_type, user.User_id)

		user.User_id = uuid.New().String()

		user.Token = &token

		user.Refresh_Token = &refreshToken

		if err := config.GetDB().Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "User created succesfully"})

	}
}

func Login() gin.HandlerFunc {
	return func(c *gin.Context) {

		var user models.User
		var foundUser models.User

		if err := c.BindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result := config.GetDB().Where("email = ?", user.Email).First(&foundUser)

		if result.RowsAffected == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "User was not found. Please signup!"})
			return
		}

		isValid, msg := VerifyPassword(*user.Password, *foundUser.Password)

		if !isValid {
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			return
		}

		token, refreshToken, _ := helpers.GenerateToken(*foundUser.Email, *foundUser.First_name, *foundUser.Last_name, *foundUser.User_type, foundUser.User_id)

		foundUser.Token = &token

		foundUser.Refresh_Token = &refreshToken

		foundUser.Updated_at = time.Now()

		config.GetDB().Save(&foundUser)

		c.SetCookie("token", token, 3600, "/", "", false, true)

		helpers.UpdateAllTokens(token, refreshToken, foundUser.User_id)

		c.JSON(http.StatusOK, foundUser)
	}
}

func HashPassword(password string) string {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		log.Panic(err)
	}

	return string(hashedBytes)
}

func VerifyPassword(userPassword, providedPassword string) (bool, string) {
	err := bcrypt.CompareHashAndPassword([]byte(providedPassword), []byte(userPassword))

	check := true

	msg := ""

	if err != nil {
		msg = fmt.Sprintf("Email or password is incorrect!")
		check = false
	}

	return check, msg
}

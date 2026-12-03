package controllers

import (
	"log"
	"net/http"
	"os"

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
		var input models.User

		if err := c.BindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		user := models.User{
			First_name: input.First_name,
			Last_name:  input.Last_name,
			Email:      input.Email,
			Phone:      input.Phone,
			Password:   input.Password,
		}

		validationErr := validate.Struct(user)

		if validationErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Error()})
			return
		}

		var existingUser models.User

		result := config.GetDB().Where("email = ? OR phone = ?", user.Email, user.Phone).First(&existingUser)

		if result.RowsAffected > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "Email or phone already exists"})
			return
		}

		hashedPassword := HashPassword(*user.Password)
		user.Password = &hashedPassword

		userType := "USER"
		user.User_type = &userType
		user.User_id = uuid.New().String()

		token, refreshToken, err := helpers.GenerateToken(*user.Email, *user.First_name, *user.Last_name, *user.User_type, user.User_id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
			return
		}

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

		if err := c.BindJSON(&user); err != nil || user.Email == nil || user.Password == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Email and password are required"})
			return
		}

		result := config.GetDB().Where("email = ?", user.Email).First(&foundUser)

		if result.RowsAffected == 0 || foundUser.Password == nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Email or password is incorrect"})
			return
		}

		isValid, msg := VerifyPassword(*user.Password, *foundUser.Password)

		if !isValid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": msg})
			return
		}

		userType := "USER"
		if foundUser.User_type != nil {
			userType = *foundUser.User_type
		}

		token, refreshToken, err := helpers.GenerateToken(*foundUser.Email, *foundUser.First_name, *foundUser.Last_name, userType, foundUser.User_id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Login failed"})
			return
		}

		foundUser.Token = &token

		foundUser.Refresh_Token = &refreshToken

		config.GetDB().Save(&foundUser)

		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie("token", token, 3600, "/", "", os.Getenv("COOKIE_SECURE") != "false", true)

		if err := helpers.UpdateAllTokens(token, refreshToken, foundUser.User_id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Login failed"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"user_id":    foundUser.User_id,
			"email":      foundUser.Email,
			"first_name": foundUser.First_name,
			"last_name":  foundUser.Last_name,
		})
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
		msg = "Email or password is incorrect"
		check = false
	}

	return check, msg
}

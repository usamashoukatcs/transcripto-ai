package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/helpers"
)

func Authentication() gin.HandlerFunc {
	return func(c *gin.Context) {

		clientToken, err := c.Cookie("token")

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Authorization Required!"})
			c.Abort()
			return
		}

		claims, msg := helpers.ValidateToken(clientToken)

		if msg != "" {
			c.JSON(http.StatusInternalServerError, gin.H{"error": msg})
			c.Abort()
			return
		}

		c.Set("Email", claims.Email)
		c.Set("First_name", claims.First_name)
		c.Set("Last_name", claims.Last_name)
		c.Set("User_type", claims.User_type)
		c.Set("Uid", claims.Uid)

		c.Next()
	}
}

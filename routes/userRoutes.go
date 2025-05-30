package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/controllers"
)

func UserRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.POST("/users/signup", controllers.SignUp())
	incomingRoutes.POST("/users/login", controllers.Login())
}

package router

import (
	"github.com/ariboss89/koda-b5-backend/internal/controller"
	"github.com/gin-gonic/gin"
)

func Init(app *gin.Engine) {

	loginController := controller.NewLoginController()

	app.POST("/auth/login", loginController.Login)

	app.POST("/auth/register", loginController.Register)
}

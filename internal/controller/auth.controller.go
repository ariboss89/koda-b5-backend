package controller

import (
	"log"
	"net/http"

	"github.com/ariboss89/koda-b5-backend/internal/dto"
	"github.com/ariboss89/koda-b5-backend/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

var userData = make(map[string]*dto.User)

type LoginController struct{}

func NewLoginController() *LoginController {
	return &LoginController{}
}

func (l *LoginController) Login(ctx *gin.Context) {
	var user dto.User

	ctx.ShouldBindWith(&user, binding.JSON)

	value, exist := userData[user.Email]

	if !exist {
		ctx.JSON(http.StatusForbidden, gin.H{"msg": "User not found"})
		return
	}

	if value.Password != user.Password {
		ctx.JSON(http.StatusForbidden, gin.H{"msg": "User not found"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"msg": "Welcome user " + value.Email,
	})

}

func (l *LoginController) Register(ctx *gin.Context) {
	var register dto.User

	if err := ctx.ShouldBindWith(&register, binding.JSON); err != nil {
		log.Print(err.Error())
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg:": "Internal server error"})
		return
	}

	isValid := service.IsEmailValid(register.Email)

	if isValid {
		userData[register.Email] = &dto.User{register.Email, register.Password}

		ctx.JSON(http.StatusOK, gin.H{
			"msg":   "Data di tambahkan",
			"email": register.Email,
		})

	} else {
		ctx.JSON(http.StatusInternalServerError, gin.H{"msg:": "Format email tidak sesuai"})
	}
}

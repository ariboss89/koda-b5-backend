package main

import (
	"log"
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

var userData (map[string]User)

func main() {
	//userData := make(map[string]User)

	app := gin.Default()

	//var login User
	// if err:= ctx.ShouldBindWith()

	app.POST("/auth/login", func(ctx *gin.Context) {
		//var user User
		ctx.JSON(http.StatusOK, gin.H{
			"msg": "Welcome",
		})
	})

	app.POST("/auth/register", func(ctx *gin.Context) {
		// read body
		var register User
		if err := ctx.ShouldBindWith(&register, binding.JSON); err != nil {
			log.Print(err.Error())
			ctx.JSON(http.StatusInternalServerError, gin.H{"msg:": "Internal server error"})
			return
		}

		isValid := isEmailValid(register.Email)

		if isValid {
			userData[register.Email] = User{register.Email, register.Password}

			ctx.JSON(http.StatusOK, gin.H{
				"msg":   "Data di tambahkan",
				"email": register.Email,
			})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{"msg:": "Format email tidak sesuai"})
		}
	})
	//starting and serving
	app.Run(":8001")
}

func isEmailValid(e string) bool {
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)
	return emailRegex.MatchString(e)
}

type User struct {
	Email    string
	Password string
}

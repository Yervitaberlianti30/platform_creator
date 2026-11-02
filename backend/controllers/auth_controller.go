package controllers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"platform-creator/backend/models"
)

func ShowLogin(c *gin.Context) {

	c.HTML(http.StatusOK, "login.html", gin.H{
		"title": "Login",
	})

}

func ShowRegister(c *gin.Context) {

	c.HTML(http.StatusOK, "register.html", gin.H{
		"title": "Register Creator",
	})

}

func Login(db *gorm.DB) gin.HandlerFunc {

	return func(c *gin.Context) {

		email := c.PostForm("email")

		password := c.PostForm("password")

		var user models.User

		result := db.Where(
			"email = ? AND password = ?",
			email,
			password,
		).First(&user)

		if result.Error != nil {

			c.HTML(http.StatusUnauthorized, "login.html", gin.H{

				"title": "Login",

				"error": "Email atau password salah",
			})

			return

		}


		role := strings.ToLower(
			strings.TrimSpace(user.Role),
		)

		if role == "creative" {

			c.SetCookie(
				"user_role",
				role,
				86400,
				"/",
				"",
				false,
				true,
			)

			c.SetCookie(
				"user_nama",
				user.Nama,
				86400,
				"/",
				"",
				false,
				true,
			)

			c.SetCookie(
				"user_id",
				strconv.FormatUint(uint64(user.ID), 10),
				86400,
				"/",
				"",
				false,
				true,
			)

			c.Redirect(
				http.StatusSeeOther,
				"/creative/dashboard",
			)

			return

		}

		if role == "creator" {

			c.SetCookie(
				"user_role",
				role,
				86400,
				"/",
				"",
				false,
				true,
			)

			c.SetCookie(
				"user_nama",
				user.Nama,
				86400,
				"/",
				"",
				false,
				true,
			)

			c.SetCookie(
				"user_id",
				strconv.FormatUint(uint64(user.ID), 10),
				86400,
				"/",
				"",
				false,
				true,
			)

			c.Redirect(
				http.StatusSeeOther,
				"/creator/dashboard",
			)

			return

		}

		c.HTML(http.StatusUnauthorized, "login.html", gin.H{

			"title": "Login",

			"error": "Role tidak dikenali",
		})

	}

}

func Logout(c *gin.Context) {

	c.SetCookie(
		"user_role",
		"",
		-1,
		"/",
		"",
		false,
		true,
	)
	c.SetCookie(
		"user_nama",
		"",
		-1,
		"/",
		"",
		false,
		true,
	)

	c.SetCookie(
		"user_id",
		"",
		-1,
		"/",
		"",
		false,
		true,
	)

	c.Redirect(
		http.StatusSeeOther,
		"/login",
	)

}

func RegisterCreator(db *gorm.DB) gin.HandlerFunc {

	return func(c *gin.Context) {

		nama := c.PostForm("nama")

		email := c.PostForm("email")

		password := c.PostForm("password")

		var existingUser models.User

		result := db.Where(
			"email = ?",
			email,
		).First(&existingUser)


		if result.Error == nil {

			c.HTML(http.StatusBadRequest, "register.html", gin.H{

				"title": "Register Creator",

				"error": "Email sudah digunakan",
			})

			return

		}

		user := models.User{

			Nama: nama,

			Email: email,

			Password: password,

			Role: "creator",
		}

		if err := db.Create(&user).Error; err != nil {

			c.HTML(http.StatusInternalServerError, "register.html", gin.H{

				"title": "Register Creator",

				"error": "Registrasi gagal",
			})

			return

		}

		c.Redirect(
			http.StatusSeeOther,
			"/login",
		)
	}
}

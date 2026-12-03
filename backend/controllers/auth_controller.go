package controllers

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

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

		if role != "creative" && role != "creator" {
			c.HTML(http.StatusUnauthorized, "login.html", gin.H{
				"title": "Login",
				"error": "Role tidak dikenali",
			})
			return
		}
		sessionToken, expiresAt, err := createAuthSession(db, user.ID)
		if err != nil {
			log.Printf("Gagal membuat sesi login: %v", err)
			c.HTML(http.StatusInternalServerError, "login.html", gin.H{
				"title": "Login",
				"error": "Login gagal. Silakan coba kembali.",
			})
			return
		}
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie("auth_session", sessionToken, int(time.Until(expiresAt).Seconds()), "/", "", c.Request.TLS != nil, true)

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

func Logout(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if token, err := c.Cookie("auth_session"); err == nil && token != "" {
			if err := db.Where("token_hash = ?", HashSessionToken(token)).
				Delete(&models.AuthSession{}).Error; err != nil {
				log.Printf("Gagal menghapus sesi login: %v", err)
			}
		}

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
		c.SetCookie(
			"auth_session",
			"",
			-1,
			"/",
			"",
			c.Request.TLS != nil,
			true,
		)

		c.Redirect(
			http.StatusSeeOther,
			"/login",
		)
	}
}

func createAuthSession(db *gorm.DB, userID uint) (string, time.Time, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(24 * time.Hour)
	session := models.AuthSession{
		UserID:    userID,
		TokenHash: HashSessionToken(token),
		ExpiresAt: expiresAt,
	}
	if err := db.Create(&session).Error; err != nil {
		return "", time.Time{}, err
	}
	return token, expiresAt, nil
}

func HashSessionToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func RegisterCreator(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {

		nama := strings.TrimSpace(c.PostForm("nama"))
		email := strings.TrimSpace(c.PostForm("email"))
		password := c.PostForm("password")
		if nama == "" || email == "" || len(password) < 8 {
			c.HTML(http.StatusBadRequest, "register.html", gin.H{
				"title": "Daftar Akun",
				"error": "Nama dan email wajib diisi; password minimal 8 karakter.",
			})
			return
		}

		var existingUser models.User

		result := db.Where("email = ?", email).First(&existingUser)
		if result.Error == nil {
			c.HTML(http.StatusBadRequest, "register.html", gin.H{
				"title": "Daftar Akun",
				"error": "Email sudah digunakan",
			})
			return
		}
		if result.Error != gorm.ErrRecordNotFound {
			c.HTML(http.StatusInternalServerError, "register.html", gin.H{
				"title": "Daftar Akun",
				"error": "Registrasi gagal. Silakan coba kembali.",
			})
			return
		}

		user := models.User{
			Nama:     nama,
			Email:    email,
			Password: password,
			Role:     "creator",
		}

		if err := db.Create(&user).Error; err != nil {
			c.HTML(http.StatusInternalServerError, "register.html", gin.H{
				"title": "Daftar Akun",
				"error": "Registrasi gagal. Silakan coba kembali.",
			})
			return
		}

		c.Redirect(
			http.StatusSeeOther,
			"/login",
		)
	}
}

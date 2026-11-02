package controllers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type SubmissionController struct {
	DB *sql.DB
}

func NewSubmissionController(db *sql.DB) *SubmissionController {
	return &SubmissionController{
		DB: db,
	}
}

type KirimKontenRequest struct {
	IDJoin        int    `json:"id_join" binding:"required"`
	Platform      string `json:"platform" binding:"required"`
	ContentURL    string `json:"content_url" binding:"required"`
	JudulKonten   string `json:"judul_konten" binding:"required"`
	TanggalUpload string `json:"tanggal_upload" binding:"required"`
}

func (sc *SubmissionController) KirimKonten(c *gin.Context) {


	userIDCookie, err := c.Cookie("user_id")

	if err != nil || userIDCookie == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"message": "Silakan login terlebih dahulu",
		})
		return
	}

	userID, err := strconv.Atoi(userIDCookie)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "User ID tidak valid",
		})
		return
	}

	var request KirimKontenRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data konten belum lengkap",
			"error":   err.Error(),
		})
		return
	}

	if request.Platform != "tiktok" &&
		request.Platform != "instagram" &&
		request.Platform != "youtube" &&
		request.Platform != "facebook" {

		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Platform tidak valid",
		})
		return
	}

	var idJoin int

	err = sc.DB.QueryRow(`
		SELECT id_join
		FROM campaign_join
		WHERE id_join = ?
		AND id_user = ?
	`,
		request.IDJoin,
		userID,
	).Scan(&idJoin)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "Anda belum mengikuti campaign ini",
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengecek campaign",
		})
		return
	}

	tanggalUpload, err := time.Parse(
		"2006-01-02",
		request.TanggalUpload,
	)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Format tanggal tidak valid",
		})
		return
	}


	result, err := sc.DB.Exec(`
		INSERT INTO submissions (
			id_join,
			platform,
			content_url,
			judul_konten,
			tanggal_upload,
			status
		)
		VALUES (?, ?, ?, ?, ?, 'menunggu')
	`,
		idJoin,
		request.Platform,
		request.ContentURL,
		request.JudulKonten,
		tanggalUpload,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal menyimpan link konten",
			"error":   err.Error(),
		})
		return
	}

	submissionID, err := result.LastInsertId()

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Konten tersimpan tetapi ID tidak dapat diambil",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Konten berhasil dikirim dan menunggu verifikasi",
		"data": gin.H{
			"id_submission": submissionID,
			"id_join":       idJoin,
			"platform":      request.Platform,
			"content_url":   request.ContentURL,
			"judul_konten":  request.JudulKonten,
			"status":        "menunggu",
		},
	})
}
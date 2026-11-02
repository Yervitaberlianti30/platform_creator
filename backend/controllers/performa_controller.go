package controllers

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PerformaController struct {
	DB *sql.DB
}

func NewPerformaController(db *sql.DB) *PerformaController {
	return &PerformaController{
		DB: db,
	}
}

func (pc *PerformaController) GetMyPerforma(c *gin.Context) {

	userID, err := strconv.Atoi(c.GetString("user_id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "User ID tidak valid",
		})
		return
	}

	rows, err := pc.DB.Query(`
		SELECT
			s.id_submission,
			s.judul_konten,
			c.nama_campaign,
			COALESCE(p.views, 0),
			COALESCE(p.likes, 0),
			COALESCE(p.comments, 0),
			COALESCE(p.shares, 0)
		FROM submissions s
		JOIN campaign_join cj
			ON s.id_join = cj.id_join
		JOIN campaign c
			ON cj.id_campaign = c.id_campaign
		LEFT JOIN performa p
			ON s.id_submission = p.id_submission
		WHERE cj.id_user = ?
		AND s.status = 'disetujui'
		ORDER BY s.created_at DESC
	`, userID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal mengambil data performa",
		})
		return
	}

	defer rows.Close()

	var data []gin.H

	totalViews := 0
	totalLikes := 0
	totalComments := 0
	totalShares := 0

	for rows.Next() {

		var (
			idSubmission int
			judulKonten  string
			campaign     string
			views        int
			likes        int
			comments     int
			shares       int
		)

		err := rows.Scan(
			&idSubmission,
			&judulKonten,
			&campaign,
			&views,
			&likes,
			&comments,
			&shares,
		)

		if err != nil {
			continue
		}

		totalViews += views
		totalLikes += likes
		totalComments += comments
		totalShares += shares

		data = append(data, gin.H{
			"id_submission": idSubmission,
			"konten":        judulKonten,
			"campaign":      campaign,
			"views":         views,
			"likes":         likes,
			"comments":      comments,
			"shares":        shares,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"summary": gin.H{
			"views":    totalViews,
			"likes":    totalLikes,
			"comments": totalComments,
			"shares":   totalShares,
		},
		"data": data,
	})
}
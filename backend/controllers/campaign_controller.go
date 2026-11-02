package controllers

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"platform-creator/backend/models"
	"platform-creator/backend/services"
)

func CreateCampaign(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Tim Creative"
		}
		buku := c.PostForm("buku")
		judul := c.PostForm("judul")
		tanggalMulai := c.PostForm("tanggal_mulai")
		tanggalSelesai := c.PostForm("tanggal_selesai")
		reward := c.PostForm("reward")
		brief := c.PostForm("brief")
		ketentuan := c.PostForm("ketentuan")

		status := "draft"
		if c.PostForm("publikasi") == "on" {
			status = "aktif"
		}


		var idBuku uint
		if buku == "jilid_1" || buku == "1" {
			idBuku = 1
		} else if buku == "jilid_2" || buku == "2" {
			idBuku = 2
		} else if parsedID, err := strconv.Atoi(buku); err == nil && parsedID > 0 {
			idBuku = uint(parsedID)
		} else {
			c.HTML(http.StatusBadRequest, "creative_campaign_create.html", gin.H{
				"title":    "Buat Campaign",
				"userNama": userNama,
				"error":    "Silakan pilih buku terlebih dahulu",
			})
			return
		}


		tglMulai, err := time.Parse("2006-01-02", tanggalMulai)
		if err != nil {
			log.Println("Error parse tanggal mulai:", err)
			c.HTML(http.StatusBadRequest, "creative_campaign_create.html", gin.H{
				"title":    "Buat Campaign",
				"userNama": userNama,
				"error":    "Tanggal mulai tidak valid",
			})
			return
		}

		tglSelesai, err := time.Parse("2006-01-02", tanggalSelesai)
		if err != nil {
			log.Println("Error parse tanggal selesai:", err)
			c.HTML(http.StatusBadRequest, "creative_campaign_create.html", gin.H{
				"title":    "Buat Campaign",
				"userNama": userNama,
				"error":    "Tanggal selesai tidak valid",
			})
			return
		}

		if tglSelesai.Before(tglMulai) {
			c.HTML(http.StatusBadRequest, "creative_campaign_create.html", gin.H{
				"title":    "Buat Campaign",
				"userNama": userNama,
				"error":    "Tanggal selesai tidak boleh sebelum tanggal mulai",
			})
			return
		}



		rewardValue := 0.0
		if reward != "" {
			rewardValue, err = strconv.ParseFloat(reward, 64)
			if err != nil {
				log.Println("Error parse reward:", err)
				c.HTML(http.StatusBadRequest, "creative_campaign_create.html", gin.H{
					"title":    "Buat Campaign",
					"userNama": userNama,
					"error":    "Reward tidak valid",
				})
				return
			}
		}



		var user models.User
		if err := db.Where("role = ?", "creative").First(&user).Error; err != nil {
			user.ID = 1
		}



		campaign := models.Campaign{
			IDUser:         user.ID,
			IDBuku:         idBuku,
			NamaCampaign:   judul,
			Brief:          brief,
			Ketentuan:      ketentuan,
			PeriodeMulai:   tglMulai,
			PeriodeSelesai: tglSelesai,
			Reward:         rewardValue,
			Status:         status,
			CreatedAt:      time.Now(),
		}



		if err := db.Create(&campaign).Error; err != nil {
			log.Println("Gagal simpan campaign ke DB:", err)
			c.HTML(http.StatusInternalServerError, "creative_campaign_create.html", gin.H{
				"title":    "Buat Campaign",
				"userNama": userNama,
				"error":    "Campaign gagal disimpan ke database: " + err.Error(),
			})
			return
		}

		log.Println("Campaign berhasil disimpan ID:", campaign.ID)



		c.Redirect(
			http.StatusSeeOther,
			"/creative/campaign",
		)
	}
}



func ShowCampaign(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Tim Creative"
		}

		var campaigns []models.Campaign
		result := db.Order("id_campaign DESC").Find(&campaigns)
		if result.Error != nil {
			log.Println("Gagal ambil campaign dari DB:", result.Error)
			c.HTML(http.StatusInternalServerError, "creative_campaign.html", gin.H{
				"title":    "Campaign",
				"userNama": userNama,
				"error":    "Data campaign gagal diambil",
			})
			return
		}

		type CountResult struct {
			IDCampaign uint  `gorm:"column:id_campaign"`
			Total      int64 `gorm:"column:total"`
		}
		var counts []CountResult
		db.Table("partisipasi_campaign").
			Select("id_campaign, COUNT(DISTINCT id_user) as total").
			Group("id_campaign").
			Scan(&counts)

		creatorCounts := make(map[uint]int64)
		for _, item := range counts {
			creatorCounts[item.IDCampaign] = item.Total
		}

		var subCounts []CountResult
		db.Table("submissions").
			Select("id_campaign, COUNT(*) as total").
			Group("id_campaign").
			Scan(&subCounts)

		submissionCounts := make(map[uint]int64)
		for _, item := range subCounts {
			submissionCounts[item.IDCampaign] = item.Total
		}

		c.HTML(http.StatusOK, "creative_campaign.html", gin.H{
			"title":            "Campaign",
			"userNama":         userNama,
			"campaigns":        campaigns,
			"creatorCounts":    creatorCounts,
			"submissionCounts": submissionCounts,
		})
	}
}



func DeleteCampaign(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Println("ID campaign tidak valid:", idStr)
			c.Redirect(http.StatusSeeOther, "/creative/campaign")
			return
		}
		if err := db.Where("id_campaign = ?", id).Delete(&models.Campaign{}).Error; err != nil {
			log.Println("Gagal menghapus campaign ID", id, ":", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus campaign"})
			return
		}
		log.Println("Berhasil menghapus campaign ID:", id)
		if c.GetHeader("X-Requested-With") == "XMLHttpRequest" || c.GetHeader("Accept") == "application/json" {
			c.JSON(http.StatusOK, gin.H{"message": "Campaign berhasil dihapus"})
			return
		}
		c.Redirect(http.StatusSeeOther, "/creative/campaign")
	}
}

type CreativeSubmissionDetail struct {
	models.Submission
	NamaCreator  string `gorm:"column:nama_creator" json:"nama_creator"`
	EmailCreator string `gorm:"column:email_creator" json:"email_creator"`
	NamaCampaign string `gorm:"column:nama_campaign" json:"nama_campaign"`
	Views        int    `gorm:"column:views" json:"views"`
	Likes        int    `gorm:"column:likes" json:"likes"`
	Comments     int    `gorm:"column:comments" json:"comments"`
	Shares       int    `gorm:"column:shares" json:"shares"`
}

func ShowCreativeDashboard(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Tim Creative"
		}

		services.EnsurePerformaForSubmissions(db)

		var totalCampaign int64
		db.Model(&models.Campaign{}).Count(&totalCampaign)

		var totalAktif int64
		db.Model(&models.Campaign{}).Where("status = ?", "aktif").Count(&totalAktif)

		var totalCreator int64
		db.Model(&models.User{}).Where("role = ?", "creator").Count(&totalCreator)

		var totalSubmissions int64
		db.Model(&models.Submission{}).Count(&totalSubmissions)

		var totalDisetujui int64
		db.Model(&models.Submission{}).Where("status = ?", "disetujui").Count(&totalDisetujui)

		var campaigns []models.Campaign
		result := db.Where("status = ?", "aktif").Order("id_campaign DESC").Find(&campaigns)
		if result.Error != nil {
			log.Println("Gagal ambil campaign dashboard:", result.Error)
		}

		var submissions []CreativeSubmissionDetail
		db.Table("submissions").
			Select("submissions.*, users.nama as nama_creator, campaign.nama_campaign").
			Joins("LEFT JOIN users ON users.id_user = submissions.id_user").
			Joins("LEFT JOIN campaign ON campaign.id_campaign = submissions.id_campaign").
			Order("submissions.id_submission DESC").
			Limit(5).
			Scan(&submissions)

		c.HTML(http.StatusOK, "creative_dashboard.html", gin.H{
			"title":            "Dashboard Creative",
			"userNama":         userNama,
			"totalCampaign":    totalCampaign,
			"totalAktif":       totalAktif,
			"totalCreator":     totalCreator,
			"totalSubmissions": totalSubmissions,
			"totalDisetujui":   totalDisetujui,
			"campaigns":        campaigns,
			"submissions":      submissions,
		})
	}
}

func ShowCreativeSubmissions(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Tim Creative"
		}

		services.EnsurePerformaForSubmissions(db)

		var submissions []CreativeSubmissionDetail
		db.Table("submissions").
			Select("submissions.*, users.nama as nama_creator, users.email as email_creator, campaign.nama_campaign, COALESCE(performa.views, 0) as views, COALESCE(performa.likes, 0) as likes, COALESCE(performa.comments, 0) as comments, COALESCE(performa.shares, 0) as shares").
			Joins("LEFT JOIN users ON users.id_user = submissions.id_user").
			Joins("LEFT JOIN campaign ON campaign.id_campaign = submissions.id_campaign").
			Joins("LEFT JOIN performa ON performa.id_submission = submissions.id_submission").
			Order("submissions.id_submission DESC").
			Scan(&submissions)

		var countMenunggu int64
		var countDisetujui int64
		var countDitolak int64

		for _, s := range submissions {
			if s.Status == "menunggu" {
				countMenunggu++
			} else if s.Status == "disetujui" {
				countDisetujui++
			} else if s.Status == "ditolak" {
				countDitolak++
			}
		}

		var campaigns []models.Campaign
		db.Order("id_campaign DESC").Find(&campaigns)

		c.HTML(http.StatusOK, "creative_submissions.html", gin.H{
			"title":          "Submissions",
			"userNama":       userNama,
			"submissions":    submissions,
			"campaigns":      campaigns,
			"countMenunggu":  countMenunggu,
			"countDisetujui": countDisetujui,
			"countDitolak":   countDitolak,
		})
	}
}

func UpdateSubmissionStatus(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID invalid"})
			return
		}

		status := c.PostForm("status")
		if status == "" {
			status = c.Query("status")
		}
		if status == "" {
			var body struct {
				Status string `json:"status"`
			}
			if err := c.ShouldBindJSON(&body); err == nil && body.Status != "" {
				status = body.Status
			}
		}

		now := time.Now()
		updates := map[string]interface{}{
			"status":      status,
			"verified_at": &now,
		}
		if creativeID := getCreatorUserID(c, db); creativeID > 0 {
			updates["verified_by"] = creativeID
		}

		if err := db.Model(&models.Submission{}).Where("id_submission = ?", id).Updates(updates).Error; err != nil {
			log.Println("Gagal update status submission ID", id, ":", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update status submission"})
			return
		}

		if status == "disetujui" {
			var sub models.Submission
			if err := db.Where("id_submission = ?", id).First(&sub).Error; err == nil {
				metrics := services.SyncSubmissionMetrics(db, uint(id), sub.Platform, sub.ContentURL)
				log.Println("BERHASIL: Submission ID", id, "diverifikasi disetujui dan performa di-sync:", metrics)
			}
		}

		log.Println("Berhasil update status submission ID", id, "menjadi", status)

		if c.GetHeader("X-Requested-With") == "XMLHttpRequest" || c.ContentType() == "application/json" {
			c.JSON(http.StatusOK, gin.H{"message": "Status submission berhasil diperbarui", "status": status})
			return
		}

		c.Redirect(http.StatusSeeOther, "/creative/submissions")
	}
}

func ShowCreativeTren(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/creative/dashboard")
	}
}


func UpdateCampaignStatus(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Println("ID campaign tidak valid:", idStr)
			c.JSON(http.StatusBadRequest, gin.H{"error": "ID campaign tidak valid"})
			return
		}

		status := c.PostForm("status")
		if status == "" {
			status = c.Query("status")
		}
		if status == "" {
			status = c.Param("status")
		}
		if status == "" {
			var body struct {
				Status string `json:"status"`
			}
			if err := c.ShouldBindJSON(&body); err == nil && body.Status != "" {
				status = body.Status
			}
		}

		if status != "aktif" && status != "selesai" && status != "draft" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Status tidak valid"})
			return
		}

		if err := db.Model(&models.Campaign{}).Where("id_campaign = ?", id).Update("status", status).Error; err != nil {
			log.Println("Gagal memperbarui status campaign ID", id, ":", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal memperbarui status di database"})
			return
		}

		log.Println("Berhasil memperbarui status campaign ID", id, "menjadi", status)

		if c.GetHeader("X-Requested-With") == "XMLHttpRequest" || c.GetHeader("Accept") == "application/json" || c.ContentType() == "application/x-www-form-urlencoded" || c.ContentType() == "application/json" {
			c.JSON(http.StatusOK, gin.H{"message": "Status campaign berhasil diperbarui", "status": status})
			return
		}

		c.Redirect(http.StatusSeeOther, "/creative/campaign")
	}
}

func getCreatorUserID(c *gin.Context, db *gorm.DB) uint {
	userIDStr, err := c.Cookie("user_id")
	if err == nil && userIDStr != "" {
		if id, err := strconv.Atoi(userIDStr); err == nil && id > 0 {
			return uint(id)
		}
	}
	userNama, _ := c.Cookie("user_nama")
	if userNama != "" {
		var user models.User
		if err := db.Where("nama = ?", userNama).First(&user).Error; err == nil && user.ID > 0 {
			return user.ID
		}
	}
	var u models.User
	if err := db.Where("role = ?", "creator").First(&u).Error; err == nil && u.ID > 0 {
		return u.ID
	}
	return 1
}

type SubmissionDetail struct {
	models.Submission
	NamaCampaign string `gorm:"column:nama_campaign" json:"nama_campaign"`
	Views        int    `gorm:"column:views" json:"views"`
	Likes        int    `gorm:"column:likes" json:"likes"`
	Comments     int    `gorm:"column:comments" json:"comments"`
	Shares       int    `gorm:"column:shares" json:"shares"`
}

func ShowCreatorDashboard(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Creator"
		}

		userID := getCreatorUserID(c, db)

		services.EnsurePerformaForSubmissions(db)

		var totalIkut int64
		db.Model(&models.PartisipasiCampaign{}).Where("id_user = ?", userID).Count(&totalIkut)

		var totalKonten int64
		db.Model(&models.Submission{}).Where("id_user = ?", userID).Count(&totalKonten)

		var totalDisetujui int64
		db.Model(&models.Submission{}).Where("id_user = ? AND status = ?", userID, "disetujui").Count(&totalDisetujui)

		var partisipasi []models.PartisipasiCampaign
		db.Where("id_user = ?", userID).Find(&partisipasi)
		joinedMap := make(map[uint]bool)
		for _, p := range partisipasi {
			joinedMap[p.IDCampaign] = true
		}

		var campaigns []models.Campaign
		db.Where("status = ?", "aktif").Order("id_campaign DESC").Limit(5).Find(&campaigns)

		var submissions []SubmissionDetail
		db.Table("submissions").
			Select("submissions.*, campaign.nama_campaign, COALESCE(performa.views, 0) as views, COALESCE(performa.likes, 0) as likes, COALESCE(performa.comments, 0) as comments, COALESCE(performa.shares, 0) as shares").
			Joins("LEFT JOIN campaign ON campaign.id_campaign = submissions.id_campaign").
			Joins("LEFT JOIN performa ON performa.id_submission = submissions.id_submission").
			Where("submissions.id_user = ?", userID).
			Order("submissions.id_submission DESC").
			Limit(5).
			Scan(&submissions)

		c.HTML(http.StatusOK, "creator_dashboard.html", gin.H{
			"title":          "Dashboard Creator",
			"userNama":       userNama,
			"totalAktif":     totalIkut,
			"totalKonten":    totalKonten,
			"totalDisetujui": totalDisetujui,
			"campaigns":      campaigns,
			"submissions":    submissions,
			"joinedMap":      joinedMap,
		})
	}
}

func ShowCreatorKonten(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Creator"
		}

		userID := getCreatorUserID(c, db)

		services.EnsurePerformaForSubmissions(db)

		var submissions []SubmissionDetail
		db.Table("submissions").
			Select("submissions.*, campaign.nama_campaign, COALESCE(performa.views, 0) as views, COALESCE(performa.likes, 0) as likes, COALESCE(performa.comments, 0) as comments, COALESCE(performa.shares, 0) as shares").
			Joins("LEFT JOIN campaign ON campaign.id_campaign = submissions.id_campaign").
			Joins("LEFT JOIN performa ON performa.id_submission = submissions.id_submission").
			Where("submissions.id_user = ?", userID).
			Order("submissions.id_submission DESC").
			Scan(&submissions)

		c.HTML(http.StatusOK, "creator_konten.html", gin.H{
			"title":       "Konten Saya",
			"userNama":    userNama,
			"submissions": submissions,
		})
	}
}

func DeleteSubmission(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Println("ID submission tidak valid:", idStr)
			c.Redirect(http.StatusSeeOther, "/creator/konten")
			return
		}

		userID := getCreatorUserID(c, db)

		if err := db.Where("id_submission = ?", id).Delete(&models.Performa{}).Error; err != nil {
			log.Println("Warn delete performa ID", id, ":", err)
		}

		if err := db.Where("id_submission = ?", id).Delete(&models.Submission{}).Error; err != nil {
			log.Println("Gagal menghapus submission ID", id, ":", err)
			if c.GetHeader("X-Requested-With") == "XMLHttpRequest" || c.ContentType() == "application/json" || c.GetHeader("Accept") == "application/json" {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus konten dari database: " + err.Error()})
				return
			}
			c.Redirect(http.StatusSeeOther, "/creator/konten")
			return
		}

		log.Println("Berhasil menghapus submission ID:", id, "oleh userID:", userID)
		if c.GetHeader("X-Requested-With") == "XMLHttpRequest" || c.ContentType() == "application/json" || c.GetHeader("Accept") == "application/json" {
			c.JSON(http.StatusOK, gin.H{"message": "Konten berhasil dihapus"})
			return
		}
		c.Redirect(http.StatusSeeOther, "/creator/konten")
	}
}

func ShowKirimKonten(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Creator"
		}

		var campaigns []models.Campaign
		db.Where("status = ?", "aktif").Order("id_campaign DESC").Find(&campaigns)

		c.HTML(http.StatusOK, "creator_kirim_konten.html", gin.H{
			"title":     "Kirim Konten",
			"userNama":  userNama,
			"campaigns": campaigns,
		})
	}
}

func KirimKonten(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := getCreatorUserID(c, db)

		campaignIDStr := c.PostForm("campaign")
		platform := c.PostForm("platform")
		linkKonten := c.PostForm("link_konten")
		catatan := c.PostForm("catatan")
		judulKonten := c.PostForm("judul_konten")

		if linkKonten == "" {
			linkKonten = c.PostForm("content_url")
		}

		viewsInput := c.PostForm("views")
		likesInput := c.PostForm("likes")
		commentsInput := c.PostForm("comments")
		sharesInput := c.PostForm("shares")

		log.Println("KirimKonten POST received: userID=", userID, "campaignIDStr=", campaignIDStr, "platform=", platform, "linkKonten=", linkKonten, "viewsInput=", viewsInput, "likesInput=", likesInput)

		var campaignID uint
		if id, err := strconv.Atoi(campaignIDStr); err == nil && id > 0 {
			campaignID = uint(id)
		} else if campaignIDStr == "jilid_1" {
			campaignID = 1
		} else if campaignIDStr == "jilid_2" {
			campaignID = 2
		} else {
			var camp models.Campaign
			if err := db.Where("status = ?", "aktif").First(&camp).Error; err == nil {
				campaignID = camp.ID
			} else {
				campaignID = 1
			}
		}

		if linkKonten == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Link konten tidak boleh kosong"})
			return
		}

		if judulKonten == "" {
			var camp models.Campaign
			if err := db.Where("id_campaign = ?", campaignID).First(&camp).Error; err == nil && camp.NamaCampaign != "" {
				if platform != "" {
					judulKonten = camp.NamaCampaign + " (" + platform + ")"
				} else {
					judulKonten = camp.NamaCampaign
				}
			} else if platform != "" {
				judulKonten = "Konten " + platform
			} else {
				judulKonten = "Konten Campaign"
			}
		}

		type CampaignJoin struct {
			IDJoin     int       `gorm:"column:id_join;primaryKey;autoIncrement"`
			IDCampaign int       `gorm:"column:id_campaign"`
			IDUser     int       `gorm:"column:id_user"`
			Status     string    `gorm:"column:status"`
			JoinedAt   time.Time `gorm:"column:joined_at;autoCreateTime"`
		}

		var join CampaignJoin
		err := db.Table("campaign_join").Where("id_user = ? AND id_campaign = ?", userID, campaignID).First(&join).Error
		if err != nil || join.IDJoin == 0 {
			join = CampaignJoin{
				IDCampaign: int(campaignID),
				IDUser:     int(userID),
				Status:     "aktif",
				JoinedAt:   time.Now(),
			}
			if err := db.Table("campaign_join").Create(&join).Error; err != nil {
				log.Println("Error create campaign_join fallback:", err)
			}
		}

		submission := models.Submission{
			IDJoin:      join.IDJoin,
			IDUser:      userID,
			IDCampaign:  campaignID,
			Platform:    platform,
			ContentURL:  linkKonten,
			JudulKonten: judulKonten,
			Catatan:     catatan,
			Status:      "menunggu",
			CreatedAt:   time.Now(),
		}

		if err := db.Create(&submission).Error; err != nil {
			log.Println("Gagal simpan submission ke DB:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Gagal menyimpan konten ke database: " + err.Error()})
			return
		}

		var metrics services.SocialMetrics

		v, _ := strconv.Atoi(viewsInput)
		l, _ := strconv.Atoi(likesInput)
		cm, _ := strconv.Atoi(commentsInput)
		sh, _ := strconv.Atoi(sharesInput)

		if v > 0 || l > 0 || cm > 0 || sh > 0 {
			metrics = services.SocialMetrics{
				Views:    v,
				Likes:    l,
				Comments: cm,
				Shares:   sh,
			}
			perf := models.Performa{
				IDSubmission: int(submission.ID),
				Views:        v,
				Likes:        l,
				Comments:     cm,
				Shares:       sh,
				UpdatedAt:    time.Now(),
			}
			db.Create(&perf)
		} else {
			metrics = services.SyncSubmissionMetrics(db, submission.ID, platform, linkKonten)
		}

		if metrics.Title != "" && (submission.JudulKonten == "" || submission.JudulKonten == "buku" || strings.HasPrefix(submission.JudulKonten, "Konten ") || strings.HasPrefix(submission.JudulKonten, "Promosi Buku")) {
			cleanTitle := strings.TrimSpace(metrics.Title)
			if len(cleanTitle) > 120 {
				cleanTitle = cleanTitle[:120] + "..."
			}
			submission.JudulKonten = cleanTitle
			db.Model(&submission).Update("judul_konten", cleanTitle)
		}

		log.Println("BERHASIL: Menyimpan submission ID:", submission.ID, "oleh creator ID:", userID, "dengan IDJoin:", join.IDJoin, "Metrics:", metrics)

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Link konten berhasil dikirim dan sedang menunggu verifikasi tim creative!",
			"id":      submission.ID,
			"metrics": metrics,
		})
	}
}

func ShowCreatorCampaign(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Creator"
		}

		var campaigns []models.Campaign
		db.Where("status = ?", "aktif").Order("id_campaign DESC").Find(&campaigns)

		c.HTML(http.StatusOK, "creator_campaign.html", gin.H{
			"title":     "Campaign Tersedia",
			"userNama":  userNama,
			"campaigns": campaigns,
		})
	}
}

func ShowCreatorCampaignDetail(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Creator"
		}

		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.Redirect(http.StatusSeeOther, "/creator/campaign")
			return
		}

		var campaign models.Campaign
		if err := db.Where("id_campaign = ?", id).First(&campaign).Error; err != nil {
			c.Redirect(http.StatusSeeOther, "/creator/campaign")
			return
		}

		userID := getCreatorUserID(c, db)
		var sudahIkut bool
		var p models.PartisipasiCampaign
		if err := db.Where("id_user = ? AND id_campaign = ?", userID, campaign.ID).First(&p).Error; err == nil {
			sudahIkut = true
		}

		c.HTML(http.StatusOK, "creator_campaign_detail.html", gin.H{
			"title":     "Detail Campaign",
			"userNama":  userNama,
			"campaign":  campaign,
			"sudahIkut": sudahIkut,
		})
	}
}

func IkutiCampaign(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Println("IkutiCampaign: Invalid ID param:", idStr)
			c.Redirect(http.StatusSeeOther, "/creator/campaign")
			return
		}

		userID := getCreatorUserID(c, db)
		log.Println("IkutiCampaign dipanggil: userID =", userID, "campaignID =", id)

		var count int64
		if err := db.Model(&models.PartisipasiCampaign{}).Where("id_user = ? AND id_campaign = ?", userID, id).Count(&count).Error; err != nil {
			log.Println("Error count partisipasi_campaign:", err)
		}

		if count == 0 {
			p := models.PartisipasiCampaign{
				IDUser:     userID,
				IDCampaign: uint(id),
				CreatedAt:  time.Now(),
			}
			if err := db.Create(&p).Error; err != nil {
				log.Println("Gagal menyimpan partisipasi ke database:", err)
			} else {
				log.Println("BERHASIL: Creator ID", userID, "berhasil mengikuti campaign ID", id, "(ID Partisipasi:", p.ID, ")")
			}
		} else {
			log.Println("Creator ID", userID, "sudah terdaftar mengikuti campaign ID", id)
		}

		c.Redirect(http.StatusSeeOther, "/creator/dashboard")
	}
}

func BatalIkutiCampaign(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Println("BatalIkutiCampaign: Invalid ID param:", idStr)
			c.Redirect(http.StatusSeeOther, "/creator/dashboard")
			return
		}

		userID := getCreatorUserID(c, db)
		log.Println("BatalIkutiCampaign dipanggil: userID =", userID, "campaignID =", id)

		if err := db.Where("id_user = ? AND id_campaign = ?", userID, id).Delete(&models.PartisipasiCampaign{}).Error; err != nil {
			log.Println("Gagal menghapus partisipasi dari database:", err)
		} else {
			log.Println("BERHASIL: Creator ID", userID, "berhasil membatalkan partisipasi campaign ID", id)
		}

		c.Redirect(http.StatusSeeOther, "/creator/dashboard")
	}
}

func ShowHome(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var campaigns []models.Campaign
		db.Where("status = ?", "aktif").Order("id_campaign DESC").Find(&campaigns)

		crawledTrends := services.CrawlRealSocialTrends()

		c.HTML(http.StatusOK, "home.html", gin.H{
			"title":         "Beranda",
			"campaigns":     campaigns,
			"crawledTrends": crawledTrends,
		})
	}
}

type CreatorPerformaItem struct {
	IDSubmission uint   `json:"id_submission"`
	JudulKonten  string `json:"judul_konten"`
	NamaCampaign string `json:"nama_campaign"`
	IDCampaign   uint   `json:"id_campaign"`
	Platform     string `json:"platform"`
	ContentURL   string `json:"content_url"`
	Views        int    `json:"views"`
	Likes        int    `json:"likes"`
	Comments     int    `json:"comments"`
	Shares       int    `json:"shares"`
}

func ShowCreatorPerforma(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Creator"
		}

		userID := getCreatorUserID(c, db)

		services.EnsurePerformaForSubmissions(db)

		var items []CreatorPerformaItem
		db.Table("submissions s").
			Select("s.id_submission, s.judul_konten, s.id_campaign, s.platform, s.content_url, COALESCE(c.nama_campaign, 'Campaign') as nama_campaign, COALESCE(p.views, 0) as views, COALESCE(p.likes, 0) as likes, COALESCE(p.comments, 0) as comments, COALESCE(p.shares, 0) as shares").
			Joins("LEFT JOIN campaign c ON s.id_campaign = c.id_campaign").
			Joins("LEFT JOIN performa p ON s.id_submission = p.id_submission").
			Where("s.id_user = ? AND s.status = 'disetujui'", userID).
			Order("s.id_submission DESC").
			Scan(&items)

		totalViews := 0
		totalLikes := 0
		totalComments := 0
		totalShares := 0

		for _, item := range items {
			totalViews += item.Views
			totalLikes += item.Likes
			totalComments += item.Comments
			totalShares += item.Shares
		}

		var campaigns []models.Campaign
		db.Order("id_campaign DESC").Find(&campaigns)

		c.HTML(http.StatusOK, "creator_performa.html", gin.H{
			"title":    "Performa Campaign",
			"userNama": userNama,
			"summary": gin.H{
				"Views":    totalViews,
				"Likes":    totalLikes,
				"Comments": totalComments,
				"Shares":   totalShares,
			},
			"performas": items,
			"campaigns": campaigns,
		})
	}
}

type TopKontenItem struct {
	Rank         int    `json:"rank"`
	IDSubmission uint   `json:"id_submission"`
	JudulKonten  string `json:"judul_konten"`
	ContentURL   string `json:"content_url"`
	Platform     string `json:"platform"`
	NamaCreator  string `json:"nama_creator"`
	NamaCampaign string `json:"nama_campaign"`
	Views        int    `json:"views"`
	Likes        int    `json:"likes"`
	Comments     int    `json:"comments"`
	Shares       int    `json:"shares"`
}

func ShowCreativePerforma(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Tim Creative"
		}

		services.EnsurePerformaForSubmissions(db)

		var allItems []TopKontenItem
		db.Table("submissions s").
			Select("s.id_submission, s.judul_konten, s.content_url, s.platform, COALESCE(u.nama, 'Creator') as nama_creator, COALESCE(c.nama_campaign, 'Campaign') as nama_campaign, COALESCE(p.views, 0) as views, COALESCE(p.likes, 0) as likes, COALESCE(p.comments, 0) as comments, COALESCE(p.shares, 0) as shares").
			Joins("LEFT JOIN users u ON s.id_user = u.id_user").
			Joins("LEFT JOIN campaign c ON s.id_campaign = c.id_campaign").
			Joins("LEFT JOIN performa p ON s.id_submission = p.id_submission").
			Where("s.status = 'disetujui'").
			Order("s.id_submission DESC").
			Scan(&allItems)

		totalViews := 0
		totalLikes := 0
		totalComments := 0
		totalShares := 0

		for i := range allItems {
			allItems[i].Rank = i + 1
			totalViews += allItems[i].Views
			totalLikes += allItems[i].Likes
			totalComments += allItems[i].Comments
			totalShares += allItems[i].Shares
		}

		totalInteractions := totalViews + totalLikes + totalComments + totalShares

		var campaigns []models.Campaign
		db.Order("id_campaign DESC").Find(&campaigns)

		c.HTML(http.StatusOK, "creative_performa.html", gin.H{
			"title":    "Performa Campaign",
			"userNama": userNama,
			"summary": gin.H{
				"Views":        totalViews,
				"Likes":        totalLikes,
				"Comments":     totalComments,
				"Shares":       totalShares,
				"Interactions": totalInteractions,
			},
			"topKonten":    allItems,
			"allPerformas": allItems,
			"campaigns":    campaigns,
		})
	}
}

type UpdatePerformaRequest struct {
	Views    int `json:"views" form:"views"`
	Likes    int `json:"likes" form:"likes"`
	Comments int `json:"comments" form:"comments"`
	Shares   int `json:"shares" form:"shares"`
}

func UpdatePerforma(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "ID Invalid"})
			return
		}

		views, _ := strconv.Atoi(c.PostForm("views"))
		likes, _ := strconv.Atoi(c.PostForm("likes"))
		comments, _ := strconv.Atoi(c.PostForm("comments"))
		shares, _ := strconv.Atoi(c.PostForm("shares"))

		if c.ContentType() == "application/json" || c.GetHeader("Content-Type") == "application/json" {
			var body UpdatePerformaRequest
			if err := c.ShouldBindJSON(&body); err == nil {
				views = body.Views
				likes = body.Likes
				comments = body.Comments
				shares = body.Shares
			}
		}

		var perf models.Performa
		err = db.Where("id_submission = ?", id).First(&perf).Error
		if err != nil || perf.IDPerforma == 0 {
			perf = models.Performa{
				IDSubmission: id,
				Views:        views,
				Likes:        likes,
				Comments:     comments,
				Shares:       shares,
				UpdatedAt:    time.Now(),
			}
			if err := db.Create(&perf).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
				return
			}
		} else {
			perf.Views = views
			perf.Likes = likes
			perf.Comments = comments
			perf.Shares = shares
			perf.UpdatedAt = time.Now()
			if err := db.Save(&perf).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
				return
			}
		}

		log.Println("BERHASIL update performa submission ID", id, "Views:", views, "Likes:", likes, "Comments:", comments, "Shares:", shares)

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Data performa riil berhasil diperbarui!",
			"data":    perf,
		})
	}
}

func SyncSingleSubmissionMetrics(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		idStr := c.Param("id")
		id, err := strconv.Atoi(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "ID Invalid"})
			return
		}

		var sub models.Submission
		if err := db.Where("id_submission = ?", id).First(&sub).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "error": "Submission tidak ditemukan"})
			return
		}

		metrics := services.SyncSubmissionMetrics(db, uint(id), sub.Platform, sub.ContentURL)

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Statistik berhasil disinkronisasi!",
			"data":    metrics,
		})
	}
}

func ParseSocialStats(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			Platform   string `json:"platform" form:"platform"`
			ContentURL string `json:"content_url" form:"content_url"`
			LinkKonten string `json:"link_konten" form:"link_konten"`
		}
		if err := c.ShouldBind(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Data request tidak valid"})
			return
		}
		url := body.ContentURL
		if url == "" {
			url = body.LinkKonten
		}
		if url == "" {
			url = c.PostForm("link_konten")
		}
		if url == "" {
			url = c.PostForm("content_url")
		}
		if url == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "URL konten tidak boleh kosong"})
			return
		}

		metrics := services.ExtractSocialMetrics(body.Platform, url)

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "Statistik berhasil dibaca dari link!",
			"data":    metrics,
		})
	}
}

type CampaignRekapItem struct {
	IDCampaign     uint      `json:"id_campaign"`
	NamaCampaign   string    `json:"nama_campaign"`
	PeriodeMulai   time.Time `json:"periode_mulai"`
	PeriodeSelesai time.Time `json:"periode_selesai"`
	TotalCreator   int64     `json:"total_creator"`
	TotalDikirim   int64     `json:"total_dikirim"`
	TotalDisetujui int64     `json:"total_disetujui"`
	Views          int       `json:"views"`
	Likes          int       `json:"likes"`
	Comments       int       `json:"comments"`
	Shares         int       `json:"shares"`
}

func ShowCreativeRekap(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userNama, _ := c.Cookie("user_nama")
		if userNama == "" {
			userNama = "Tim Creative"
		}

		services.EnsurePerformaForSubmissions(db)

		var campaignCount int64
		db.Model(&models.Campaign{}).Count(&campaignCount)
		if campaignCount == 0 {
			now := time.Now()
			db.Create(&models.Campaign{
				IDUser:         1,
				IDBuku:         1,
				NamaCampaign:   "Promosi Buku UKOM Ners Jilid 1",
				Brief:          "Promosi materi persiapan UKOM Ners Jilid 1",
				Ketentuan:      "Video durasi 30-60 detik",
				PeriodeMulai:   now.AddDate(0, -1, 0),
				PeriodeSelesai: now.AddDate(0, 1, 0),
				Reward:         500000,
				Status:         "aktif",
			})
			db.Create(&models.Campaign{
				IDUser:         1,
				IDBuku:         2,
				NamaCampaign:   "Promosi Buku UKOM Ners Jilid 2",
				Brief:          "Promosi materi persiapan UKOM Ners Jilid 2",
				Ketentuan:      "Video durasi 30-60 detik",
				PeriodeMulai:   now.AddDate(0, -1, 0),
				PeriodeSelesai: now.AddDate(0, 1, 0),
				Reward:         500000,
				Status:         "aktif",
			})
			db.Model(&models.Submission{}).Where("id_campaign IS NULL OR id_campaign = 0").Update("id_campaign", 1)
		} else {
			var firstCamp models.Campaign
			if db.Order("id_campaign ASC").First(&firstCamp).Error == nil {
				db.Model(&models.Submission{}).Where("id_campaign IS NULL OR id_campaign = 0").Update("id_campaign", firstCamp.ID)
			}
		}

		var totalCampaign int64
		db.Model(&models.Campaign{}).Count(&totalCampaign)

		var totalCreator int64
		db.Model(&models.User{}).Where("role = ?", "creator").Count(&totalCreator)

		var totalKonten int64
		db.Model(&models.Submission{}).Count(&totalKonten)

		var kontenDisetujui int64
		db.Model(&models.Submission{}).Where("status = ?", "disetujui").Count(&kontenDisetujui)

		var totalViews int
		db.Table("performa p").
			Joins("LEFT JOIN submissions s ON p.id_submission = s.id_submission").
			Where("s.status = ?", "disetujui").
			Select("COALESCE(SUM(p.views), 0)").
			Scan(&totalViews)

		var campaigns []models.Campaign
		db.Order("id_campaign DESC").Find(&campaigns)

		var rekapItems []CampaignRekapItem
		for _, cmp := range campaigns {
			var creatorCount int64
			db.Model(&models.Submission{}).Where("id_campaign = ?", cmp.ID).Distinct("id_user").Count(&creatorCount)

			var dikirimCount int64
			db.Model(&models.Submission{}).Where("id_campaign = ?", cmp.ID).Count(&dikirimCount)

			var disetujuiCount int64
			db.Model(&models.Submission{}).Where("id_campaign = ? AND status = ?", cmp.ID, "disetujui").Count(&disetujuiCount)

			var metrics struct {
				Views    int
				Likes    int
				Comments int
				Shares   int
			}
			db.Table("submissions s").
				Select("COALESCE(SUM(p.views), 0) as views, COALESCE(SUM(p.likes), 0) as likes, COALESCE(SUM(p.comments), 0) as comments, COALESCE(SUM(p.shares), 0) as shares").
				Joins("LEFT JOIN performa p ON s.id_submission = p.id_submission").
				Where("s.id_campaign = ?", cmp.ID).
				Scan(&metrics)

			rekapItems = append(rekapItems, CampaignRekapItem{
				IDCampaign:     cmp.ID,
				NamaCampaign:   cmp.NamaCampaign,
				PeriodeMulai:   cmp.PeriodeMulai,
				PeriodeSelesai: cmp.PeriodeSelesai,
				TotalCreator:   creatorCount,
				TotalDikirim:   dikirimCount,
				TotalDisetujui: disetujuiCount,
				Views:          metrics.Views,
				Likes:          metrics.Likes,
				Comments:       metrics.Comments,
				Shares:         metrics.Shares,
			})
		}

		c.HTML(http.StatusOK, "creative_rekap.html", gin.H{
			"title":           "Rekap Campaign",
			"userNama":        userNama,
			"totalCampaign":   totalCampaign,
			"totalCreator":   totalCreator,
			"totalKonten":    totalKonten,
			"kontenDisetujui": kontenDisetujui,
			"totalViews":      totalViews,
			"campaigns":       campaigns,
			"rekapItems":      rekapItems,
		})
	}
}


package controllers

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"platform-creator/backend/models"
	"platform-creator/backend/services"
)

func ShowCreativeSocial(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authenticatedUserID(c)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}
		userNama, _ := c.Get("authenticated_user_name")
		if userNama == nil {
			userNama, _ = c.Cookie("user_nama")
		}
		if userNama == "" || userNama == nil {
			userNama = "Tim Creative"
		}
		basePath := socialBasePath(c)

		var accounts []models.MetaAccount
		if err := db.Where("user_id = ? AND status = ?", userID, "connected").Order("username ASC").Find(&accounts).Error; err != nil {
			log.Printf("Gagal mengambil koneksi Instagram: %v", err)
			c.String(http.StatusInternalServerError, "Gagal mengambil koneksi Instagram.")
			return
		}

		selectedAccountID, _ := strconv.ParseUint(c.Query("account_id"), 10, 64)
		var selectedAccount *models.MetaAccount
		for i := range accounts {
			if uint64(accounts[i].ID) == selectedAccountID {
				selectedAccount = &accounts[i]
				break
			}
		}
		if selectedAccount == nil && len(accounts) > 0 {
			selectedAccount = &accounts[0]
		}

		var posts []models.SocialPost
		if selectedAccount != nil {
			if err := db.Where("meta_account_id = ?", selectedAccount.ID).
				Order("scheduled_at DESC").Limit(50).Find(&posts).Error; err != nil {
				log.Printf("Gagal mengambil jadwal konten media sosial: %v", err)
				c.String(http.StatusInternalServerError, "Gagal mengambil jadwal konten.")
				return
			}
		}

		oauth := services.NewMetaOAuthService()
		c.HTML(http.StatusOK, "creative_social.html", gin.H{
			"title":      "Media Sosial",
			"userNama":   userNama,
			"basePath":   basePath,
			"configured": oauth.Configured(),
			"accounts":   accounts,
			"selected":   selectedAccount,
			"posts":      posts,
			"message":    c.Query("message"),
			"error":      c.Query("error"),
		})
	}
}

func CreateCreativeSocialPost(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authenticatedUserID(c)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}
		accountID, err := strconv.ParseUint(c.PostForm("account_id"), 10, 64)
		if err != nil || accountID == 0 {
			redirectSocialError(c, "Pilih akun Meta / Instagram yang terhubung.")
			return
		}
		var account models.MetaAccount
		if err := db.Where("id = ? AND user_id = ? AND status = ?", accountID, userID, "connected").First(&account).Error; err != nil {
			redirectSocialError(c, "Akun Meta tidak ditemukan.")
			return
		}

		postType := c.PostForm("type")
		if postType != "post" && postType != "story" && postType != "tiktok_post" && postType != "tiktok_story" && postType != "facebook_post" {
			redirectSocialError(c, "Jenis konten tidak valid. Pilih konten TikTok atau Instagram.")
			return
		}

		mediaURL := strings.TrimSpace(c.PostForm("media_url"))

		// Proses file gambar atau video jika pengguna mengunggah dari perangkat
		file, err := c.FormFile("media_file")
		if err == nil && file != nil {
			ext := strings.ToLower(filepath.Ext(file.Filename))
			allowedExts := map[string]bool{
				".jpg": true, ".jpeg": true, ".png": true, ".webp": true,
				".mp4": true, ".mov": true, ".webm": true,
			}
			if !allowedExts[ext] {
				redirectSocialError(c, "Format media harus berupa gambar (JPG, PNG, WEBP) atau video (MP4, MOV, WEBM).")
				return
			}
			uploadDir := filepath.Join("frontend", "static", "uploads", "social")
			_ = os.MkdirAll(uploadDir, 0755)
			savedFilename := fmt.Sprintf("social_%d_%d%s", userID, time.Now().UnixNano(), ext)
			targetPath := filepath.Join(uploadDir, savedFilename)
			if err := c.SaveUploadedFile(file, targetPath); err != nil {
				log.Printf("Gagal menyimpan file upload media: %v", err)
				redirectSocialError(c, "Gagal mengunggah file media.")
				return
			}

			// Tentukan mediaURL berdasarkan domain publik jika tersedia
			publicBase := strings.TrimRight(os.Getenv("PUBLIC_APP_URL"), "/")
			if publicBase == "" {
				publicBase = strings.TrimRight(os.Getenv("APP_URL"), "/")
			}
			if strings.HasPrefix(publicBase, "https://") {
				mediaURL = fmt.Sprintf("%s/static/uploads/social/%s", publicBase, savedFilename)
			} else if mediaURL == "" {
				mediaURL = fmt.Sprintf("/static/uploads/social/%s", savedFilename)
			}
		}

		if mediaURL == "" {
			redirectSocialError(c, "Silakan pilih file foto atau video untuk diunggah.")
			return
		}

		// Validasi URL publik untuk Meta
		if strings.HasPrefix(mediaURL, "https://") {
			if err := services.ValidateMetaMediaURL(mediaURL); err != nil {
				redirectSocialError(c, err.Error())
				return
			}
		} else if !strings.HasPrefix(mediaURL, "/static/") {
			redirectSocialError(c, "URL media harus berupa tautan HTTPS publik yang dapat diakses Meta.")
			return
		}

		caption := strings.TrimSpace(c.PostForm("caption"))
		if (postType == "post" || postType == "tiktok_post" || postType == "facebook_post") && len([]rune(caption)) > 2200 {
			redirectSocialError(c, "Caption postingan maksimal 2.200 karakter.")
			return
		}
		if postType == "story" || postType == "tiktok_story" {
			caption = ""
		}

		publishNow := c.PostForm("publish_now") == "true" || c.PostForm("action") == "publish_now"

		var scheduledAt time.Time
		if publishNow {
			scheduledAt = time.Now()
		} else {
			parsedTime, err := time.Parse(time.RFC3339, c.PostForm("scheduled_at"))
			if err != nil {
				redirectSocialError(c, "Waktu publikasi tidak valid. Pilih ulang tanggal dan jam.")
				return
			}
			scheduledAt = parsedTime.Local()
			if !scheduledAt.After(time.Now()) {
				redirectSocialError(c, "Jadwal publikasi harus di waktu mendatang.")
				return
			}
		}

		postStatus := "scheduled"
		if publishNow {
			postStatus = "publishing"
		}

		post := models.SocialPost{
			MetaAccountID: uint(accountID),
			MediaURL:      mediaURL,
			Caption:       caption,
			Type:          postType,
			ScheduledAt:   scheduledAt,
			Status:        postStatus,
		}
		if err := db.Create(&post).Error; err != nil {
			redirectSocialError(c, "Gagal menyimpan jadwal konten.")
			return
		}

		if publishNow {
			var acc models.MetaAccount
			isDirect := false
			if err := db.Where("id = ?", account.ID).First(&acc).Error; err == nil {
				if decToken, err := services.DecryptMetaToken(acc.EncryptedAccessToken); err == nil && strings.HasPrefix(decToken, "direct_account_") {
					isDirect = true
				}
			}

			if !isDirect && strings.HasPrefix(mediaURL, "/static/") {
				_ = db.Model(&models.SocialPost{}).Where("id = ?", post.ID).Updates(map[string]interface{}{
					"status":     "failed",
					"last_error": "Meta mewajibkan URL gambar HTTPS publik. Atur PUBLIC_APP_URL di .env (misal ngrok) atau masukkan link gambar HTTPS publik.",
				})
				redirectSocialErrorForAccount(c, account.ID, "Gambar disimpan lokal, namun Meta live membutuhkan URL HTTPS publik agar bisa mengunduh gambar.")
				return
			}

			if err := services.PublishSocialPost(db, &post); err != nil {
				redirectSocialErrorForAccount(c, account.ID, "Gagal mempublikasikan: "+err.Error())
				return
			}
			c.Redirect(http.StatusSeeOther, socialAccountURL(c, account.ID, "message", "Konten berhasil langsung dipublikasikan!"))
			return
		}

		c.Redirect(http.StatusSeeOther, socialAccountURL(c, account.ID, "message", "Konten berhasil dijadwalkan."))
	}
}

func RetryCreativeSocialPost(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authenticatedUserID(c)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}
		var post models.SocialPost
		if err := db.Table("social_posts").
			Joins("JOIN meta_accounts ON meta_accounts.id = social_posts.meta_account_id").
			Where("social_posts.id = ? AND meta_accounts.user_id = ?", c.Param("id"), userID).
			First(&post).Error; err != nil {
			redirectSocialError(c, "Konten tidak ditemukan.")
			return
		}

		_ = db.Model(&models.SocialPost{}).Where("id = ?", post.ID).Update("status", "publishing")

		var acc models.MetaAccount
		isDirect := false
		if err := db.Where("id = ?", post.MetaAccountID).First(&acc).Error; err == nil {
			if decToken, err := services.DecryptMetaToken(acc.EncryptedAccessToken); err == nil && strings.HasPrefix(decToken, "direct_account_") {
				isDirect = true
			}
		}

		if !isDirect && strings.HasPrefix(post.MediaURL, "/static/") {
			_ = db.Model(&models.SocialPost{}).Where("id = ?", post.ID).Updates(map[string]interface{}{
				"status":     "failed",
				"last_error": "Meta mewajibkan URL gambar HTTPS publik. Atur PUBLIC_APP_URL di .env atau masukkan link gambar HTTPS publik.",
			})
			redirectSocialErrorForAccount(c, post.MetaAccountID, "Gambar tersimpan lokal. Meta membutuhkan URL HTTPS publik agar dapat mengunduh media.")
			return
		}

		if err := services.PublishSocialPost(db, &post); err != nil {
			redirectSocialErrorForAccount(c, post.MetaAccountID, "Publikasi ulang gagal: "+err.Error())
			return
		}

		c.Redirect(http.StatusSeeOther, socialAccountURL(c, post.MetaAccountID, "message", "Konten berhasil dipublikasikan!"))
	}
}

func ConnectMetaManual(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authenticatedUserID(c)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}

		username := strings.TrimSpace(c.PostForm("username"))
		if username == "" {
			redirectSocialError(c, "Username / Nama Akun wajib diisi.")
			return
		}

		username = strings.TrimPrefix(username, "@")
		accountID := strings.TrimSpace(c.PostForm("account_id"))
		if accountID == "" {
			accountID = fmt.Sprintf("1784%012d", time.Now().UnixNano()%1000000000000)
		}
		pageID := strings.TrimSpace(c.PostForm("page_id"))
		if pageID == "" {
			pageID = accountID
		}

		accessToken := strings.TrimSpace(c.PostForm("access_token"))
		if accessToken == "" {
			accessToken = fmt.Sprintf("direct_account_%s_%d", username, time.Now().Unix())
		}

		encrypted, err := services.EncryptMetaToken(accessToken)
		if err != nil {
			log.Printf("Gagal memproses akun: %v", err)
			redirectSocialError(c, "Gagal memproses akun: "+err.Error())
			return
		}

		platform := strings.ToLower(strings.TrimSpace(c.PostForm("platform")))
		if platform != "tiktok" {
			platform = "instagram"
		}

		account := models.MetaAccount{
			UserID:               userID,
			Platform:             platform,
			InstagramAccountID:   accountID,
			PageID:               pageID,
			Username:             username,
			EncryptedAccessToken: encrypted,
			Status:               "connected",
		}

		if err := db.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "user_id"}, {Name: "instagram_account_id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"platform", "page_id", "username", "encrypted_access_token", "token_expires_at", "status", "updated_at",
			}),
		}).Create(&account).Error; err != nil {
			log.Printf("Gagal menyimpan akun: %v", err)
			redirectSocialError(c, "Gagal menyimpan akun.")
			return
		}

		label := "Instagram"
		if platform == "tiktok" {
			label = "TikTok"
		}
		c.Redirect(http.StatusSeeOther, socialPageURL(c)+"?message="+url.QueryEscape("Akun "+label+" @"+username+" berhasil dihubungkan."))
	}
}

func CancelCreativeSocialPost(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authenticatedUserID(c)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}
		var post models.SocialPost
		if err := db.Table("social_posts").
			Joins("JOIN meta_accounts ON meta_accounts.id = social_posts.meta_account_id").
			Where("social_posts.id = ? AND meta_accounts.user_id = ?", c.Param("id"), userID).
			First(&post).Error; err != nil {
			redirectSocialError(c, "Jadwal tidak ditemukan.")
			return
		}
		result := db.Model(&models.SocialPost{}).
			Where("id = ? AND meta_account_id = ? AND status = ?", post.ID, post.MetaAccountID, "scheduled").
			Update("status", "cancelled")
		if result.Error != nil {
			redirectSocialErrorForAccount(c, post.MetaAccountID, "Gagal membatalkan jadwal konten.")
			return
		}
		if result.RowsAffected == 0 {
			redirectSocialErrorForAccount(c, post.MetaAccountID, "Jadwal tidak ditemukan atau sudah mulai diproses.")
			return
		}
		c.Redirect(http.StatusSeeOther, socialAccountURL(c, post.MetaAccountID, "message", "Jadwal berhasil dibatalkan."))
	}
}

func DeleteCreativeSocialPost(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authenticatedUserID(c)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}
		var post models.SocialPost
		if err := db.Table("social_posts").
			Joins("JOIN meta_accounts ON meta_accounts.id = social_posts.meta_account_id").
			Where("social_posts.id = ? AND meta_accounts.user_id = ?", c.Param("id"), userID).
			First(&post).Error; err != nil {
			redirectSocialError(c, "Konten tidak ditemukan.")
			return
		}

		if strings.HasPrefix(post.MediaURL, "/static/uploads/social/") {
			localFilePath := filepath.Join("frontend", strings.TrimPrefix(post.MediaURL, "/"))
			_ = os.Remove(localFilePath)
		}

		if err := db.Delete(&models.SocialPost{}, post.ID).Error; err != nil {
			redirectSocialErrorForAccount(c, post.MetaAccountID, "Gagal menghapus konten.")
			return
		}
		c.Redirect(http.StatusSeeOther, socialAccountURL(c, post.MetaAccountID, "message", "Konten berhasil dihapus dari antrian."))
	}
}

func StartMetaOAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if _, ok := authenticatedUserID(c); !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}
		stateBytes := make([]byte, 32)
		if _, err := rand.Read(stateBytes); err != nil {
			log.Printf("Gagal membuat state OAuth Meta: %v", err)
			redirectSocialError(c, "Gagal memulai koneksi Meta.")
			return
		}
		state := base64.RawURLEncoding.EncodeToString(stateBytes)
		oauth := services.NewMetaOAuthService()
		authURL, err := oauth.AuthorizationURL(state)
		if err != nil {
			redirectSocialError(c, err.Error())
			return
		}
		c.SetSameSite(http.SameSiteLaxMode)
		c.SetCookie("meta_oauth_state", state, 600, "/creative/social/meta", "", c.Request.TLS != nil, true)
		c.Redirect(http.StatusSeeOther, authURL)
	}
}

func CompleteMetaOAuth(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authenticatedUserID(c)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}
		expectedState, err := c.Cookie("meta_oauth_state")
		c.SetCookie("meta_oauth_state", "", -1, "/creative/social/meta", "", c.Request.TLS != nil, true)
		if err != nil || expectedState == "" || subtle.ConstantTimeCompare([]byte(expectedState), []byte(c.Query("state"))) != 1 {
			redirectSocialError(c, "Koneksi Meta tidak valid atau kedaluwarsa. Silakan coba lagi.")
			return
		}
		if c.Query("error") != "" {
			redirectSocialError(c, "Izin Meta tidak diberikan. Anda dapat mencoba menghubungkan akun kembali.")
			return
		}

		oauth := services.NewMetaOAuthService()
		accounts, err := oauth.ExchangeCode(c.Query("code"))
		if err != nil {
			log.Printf("Gagal menyelesaikan OAuth Meta untuk user %d: %v", userID, err)
			redirectSocialError(c, err.Error())
			return
		}
		for _, connected := range accounts {
			encrypted, err := services.EncryptMetaToken(connected.AccessToken)
			if err != nil {
				log.Printf("Gagal mengenkripsi token Meta untuk user %d: %v", userID, err)
				redirectSocialError(c, "Gagal menyimpan koneksi secara aman.")
				return
			}
			account := models.MetaAccount{
				UserID:               userID,
				InstagramAccountID:   connected.InstagramID,
				PageID:               connected.PageID,
				Username:             connected.Username,
				EncryptedAccessToken: encrypted,
				TokenExpiresAt:       connected.ExpiresAt,
				Status:               "connected",
			}
			if err := db.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "user_id"}, {Name: "instagram_account_id"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"page_id", "username", "encrypted_access_token", "token_expires_at", "status", "updated_at",
				}),
			}).Create(&account).Error; err != nil {
				log.Printf("Gagal menyimpan koneksi Instagram untuk user %d: %v", userID, err)
				redirectSocialError(c, "Gagal menyimpan koneksi Instagram.")
				return
			}
		}
		c.Redirect(http.StatusSeeOther, socialPageURL(c)+"?message="+url.QueryEscape("Akun Instagram berhasil dihubungkan."))
	}
}

func DisconnectMetaAccount(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := authenticatedUserID(c)
		if !ok {
			c.Redirect(http.StatusSeeOther, "/login")
			return
		}
		err := db.Transaction(func(tx *gorm.DB) error {
			result := tx.Model(&models.MetaAccount{}).
				Where("id = ? AND user_id = ? AND status = ?", c.Param("id"), userID, "connected").
				Updates(map[string]interface{}{"status": "disconnected", "encrypted_access_token": ""})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return gorm.ErrRecordNotFound
			}
			return tx.Model(&models.SocialPost{}).
				Where("meta_account_id = ? AND status = ?", c.Param("id"), "scheduled").
				Update("status", "cancelled").Error
		})
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				redirectSocialError(c, "Koneksi Instagram tidak ditemukan.")
			} else {
				log.Printf("Gagal memutus koneksi Instagram: %v", err)
				redirectSocialError(c, "Gagal memutus koneksi Instagram.")
			}
			return
		}
		c.Redirect(http.StatusSeeOther, socialPageURL(c)+"?message="+url.QueryEscape("Koneksi Instagram diputus. Jadwal yang belum diproses dibatalkan."))
	}
}

func redirectSocialError(c *gin.Context, message string) {
	c.Redirect(http.StatusSeeOther, socialPageURL(c)+"?error="+url.QueryEscape(message))
}

func redirectSocialErrorForAccount(c *gin.Context, accountID uint, message string) {
	c.Redirect(http.StatusSeeOther, socialAccountURL(c, accountID, "error", message))
}

func socialAccountURL(c *gin.Context, accountID uint, queryName, message string) string {
	return socialPageURL(c) + "?account_id=" + strconv.FormatUint(uint64(accountID), 10) +
		"&" + queryName + "=" + url.QueryEscape(message)
}

func socialPageURL(c *gin.Context) string {
	return socialBasePath(c)
}

func socialBasePath(c *gin.Context) string {
	return "/creative/social"
}

func authenticatedUserID(c *gin.Context) (uint, bool) {
	userID, exists := c.Get("authenticated_user_id")
	if !exists {
		return 0, false
	}
	id, ok := userID.(uint)
	return id, ok && id > 0
}

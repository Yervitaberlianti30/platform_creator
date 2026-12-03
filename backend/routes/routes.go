package routes

import (
	"html/template"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"platform-creator/backend/controllers"
	"platform-creator/backend/models"
)

func SetupRoutes(db *gorm.DB) *gin.Engine {
	r := gin.Default()
	r.MaxMultipartMemory = 100 << 20 // 100 MB untuk upload video & gambar
	r.SetFuncMap(template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
	})
	r.LoadHTMLGlob("frontend/*.html")
	r.Static("/static", "./frontend/static")
	r.GET("/", controllers.ShowHome(db))
	r.GET("/login", controllers.ShowLogin)
	r.POST("/login", controllers.Login(db))
	r.GET("/register", controllers.ShowRegister)
	r.POST("/register", controllers.RegisterCreator(db))
	creative := r.Group("/creative")
	creative.Use(AuthMiddleware(db, "creative"))

	{
		creative.GET("/dashboard", controllers.ShowCreativeDashboard(db))
		creative.GET("/social", controllers.ShowCreativeSocial(db))
		creative.POST("/social", controllers.CreateCreativeSocialPost(db))
		creative.POST("/social/:id/cancel", controllers.CancelCreativeSocialPost(db))
		creative.POST("/social/:id/retry", controllers.RetryCreativeSocialPost(db))
		creative.POST("/social/:id/delete", controllers.DeleteCreativeSocialPost(db))
		creative.GET("/social/:id/delete", controllers.DeleteCreativeSocialPost(db))
		creative.GET("/social/meta/connect", controllers.StartMetaOAuth(db))
		creative.GET("/social/meta/callback", controllers.CompleteMetaOAuth(db))
		creative.POST("/social/accounts/manual", controllers.ConnectMetaManual(db))
		creative.POST("/social/accounts/:id/disconnect", controllers.DisconnectMetaAccount(db))
		creative.GET("/tren", controllers.ShowCreativeTren(db))
		creative.GET("/tren-media-sosial", controllers.ShowCreativeTren(db))

		creative.GET("/campaign", controllers.ShowCampaign(db))

		creative.GET("/campaign/create", func(c *gin.Context) {
			userNama, _ := c.Cookie("user_nama")
			if userNama == "" {
				userNama = "Tim Creative"
			}
			c.HTML(http.StatusOK, "creative_campaign_create.html", gin.H{
				"title":    "Buat Campaign",
				"userNama": userNama,
			})
		})

		creative.POST("/campaign/create", controllers.CreateCampaign(db))
		creative.POST("/campaign/status/:id", controllers.UpdateCampaignStatus(db))
		creative.GET("/campaign/status/:id", controllers.UpdateCampaignStatus(db))
		creative.GET("/campaign/status/:id/:status", controllers.UpdateCampaignStatus(db))
		creative.POST("/campaign/delete/:id", controllers.DeleteCampaign(db))
		creative.GET("/campaign/delete/:id", controllers.DeleteCampaign(db))

		creative.GET("/submissions", controllers.ShowCreativeSubmissions(db))
		creative.POST("/submissions/status/:id", controllers.UpdateSubmissionStatus(db))
		creative.GET("/submissions/status/:id", controllers.UpdateSubmissionStatus(db))

		creative.GET("/performa", controllers.ShowCreativePerforma(db))
		creative.POST("/performa/update/:id", controllers.UpdatePerforma(db))
		creative.POST("/performa/sync/:id", controllers.SyncSingleSubmissionMetrics(db))

		creative.GET("/rekap", controllers.ShowCreativeRekap(db))
	}

	creator := r.Group("/creator")
	creator.Use(AuthMiddleware(db, "creator"))
	{
		creator.GET("/dashboard", controllers.ShowCreatorDashboard(db))
		creator.GET("/campaign", controllers.ShowCreatorCampaign(db))
		creator.GET("/campaign/detail/:id", controllers.ShowCreatorCampaignDetail(db))
		creator.POST("/campaign/ikuti/:id", controllers.IkutiCampaign(db))
		creator.GET("/campaign/ikuti/:id", controllers.IkutiCampaign(db))
		creator.POST("/campaign/batal/:id", controllers.BatalIkutiCampaign(db))
		creator.GET("/campaign/batal/:id", controllers.BatalIkutiCampaign(db))

		creator.GET("/konten", controllers.ShowCreatorKonten(db))
		creator.POST("/konten/delete/:id", controllers.DeleteSubmission(db))
		creator.GET("/konten/delete/:id", controllers.DeleteSubmission(db))
		creator.GET("/kirim/konten", controllers.ShowKirimKonten(db))
		creator.POST("/kirim/konten", controllers.KirimKonten(db))

		creator.GET("/performa", controllers.ShowCreatorPerforma(db))
		creator.POST("/performa/update/:id", controllers.UpdatePerforma(db))
		creator.POST("/performa/sync/:id", controllers.SyncSingleSubmissionMetrics(db))

	}

	tiktokController := controllers.NewTikTokController()
	instagramController := controllers.NewInstagramController()

	r.POST("/api/tiktok/validate", tiktokController.ValidateLink)
	r.POST("/api/instagram/validate", instagramController.ValidateLink)
	r.POST("/api/social/stats", controllers.ParseSocialStats(db))
	r.POST("/api/parse-stats", controllers.ParseSocialStats(db))

	r.GET("/logout", controllers.Logout(db))
	return r
}

func AuthMiddleware(db *gorm.DB, requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("auth_session")
		if err != nil || token == "" {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		hash := controllers.HashSessionToken(token)
		var session models.AuthSession
		err = db.Where("token_hash = ? AND expires_at > ?", hash, time.Now()).
			First(&session).Error
		if err != nil {
			c.SetCookie("auth_session", "", -1, "/", "", c.Request.TLS != nil, true)
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		var user models.User
		if err := db.Where("id_user = ?", session.UserID).First(&user).Error; err != nil {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		if user.Role != requiredRole {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		c.Set("authenticated_user_id", user.ID)
		c.Set("authenticated_user_name", user.Nama)
		c.Set("authenticated_user_role", user.Role)
		c.Next()
	}
}

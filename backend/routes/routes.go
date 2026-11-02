package routes

import (
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"platform-creator/backend/controllers"
)

func SetupRoutes(db *gorm.DB) *gin.Engine {
	r := gin.Default()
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
	creative.Use(AuthMiddleware("creative"))

	{
		creative.GET("/dashboard", controllers.ShowCreativeDashboard(db))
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
	creator.Use(AuthMiddleware("creator"))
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

	r.GET("/logout", controllers.Logout)
	return r
}

func AuthMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, err := c.Cookie("user_role")
		if err != nil || role != requiredRole {
			c.Redirect(http.StatusSeeOther, "/login")
			c.Abort()
			return
		}
		c.Next()
	}
}

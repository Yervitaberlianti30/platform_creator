package main

import (
	"time"
	"platform-creator/backend/config"
	"platform-creator/backend/routes"
	"platform-creator/backend/services"
)

func main() {

	db := config.ConnectDatabase()

	// Jalankan background worker auto-sync performa statistik TikTok & Instagram setiap 5 menit
	services.StartBackgroundStatsSync(db, 5*time.Minute)

	r := routes.SetupRoutes(db)

	r.Run(":8080")
} 
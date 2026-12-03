package main

import (
	"platform-creator/backend/config"
	"platform-creator/backend/routes"
	"platform-creator/backend/services"
	"time"
)

func main() {
	config.LoadEnv()

	db := config.ConnectDatabase()

	services.StartBackgroundStatsSync(db, 5*time.Minute)
	services.StartMetaPublishingWorker(db, time.Minute)

	r := routes.SetupRoutes(db)

	r.Run(":8080")
}

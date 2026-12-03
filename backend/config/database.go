package config

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
	"platform-creator/backend/models"
)

func ConnectDatabase() *gorm.DB {
	serverDSN := "root:@tcp(127.0.0.1:3306)/?charset=utf8mb4&parseTime=True&loc=Local"
	serverDB, err := gorm.Open(mysql.Open(serverDSN), &gorm.Config{})
	if err != nil {
		log.Println("==================================================================")
		log.Println("⚠️ ERROR: Service MySQL belum berjalan di port 3306!")
		log.Println("Detail Error:", err)
		log.Println("------------------------------------------------------------------")
		log.Println("Solusi:")
		log.Println(" 1. Buka XAMPP / Laragon / MySQL Service Anda.")
		log.Println(" 2. Klik tombol 'Start' pada MySQL.")
		log.Println(" 3. Setelah MySQL aktif (hijau/running), jalankan kembali command 'go run .'")
		log.Println("==================================================================")
		log.Fatal("Gagal terhubung ke MySQL: ", err)
	}

	_ = serverDB.Exec("CREATE DATABASE IF NOT EXISTS platform_creator CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;").Error

	dsn := "root:@tcp(127.0.0.1:3306)/platform_creator?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terhubung ke database platform_creator:", err)
	}

	_ = db.AutoMigrate(&models.User{})
	_ = db.AutoMigrate(&models.Buku{})
	_ = db.AutoMigrate(&models.Campaign{})
	_ = db.AutoMigrate(&models.PartisipasiCampaign{})
	_ = db.AutoMigrate(&models.Submission{})
	_ = db.AutoMigrate(&models.Performa{})
	if err := db.AutoMigrate(&models.AuthSession{}); err != nil {
		log.Fatal("Gagal menyiapkan tabel sesi login:", err)
	}
	if err := db.AutoMigrate(&models.MetaAccount{}); err != nil {
		log.Fatal("Gagal menyiapkan tabel koneksi Instagram:", err)
	}
	if err := db.AutoMigrate(&models.SocialPost{}); err != nil {
		log.Fatal("Gagal menyiapkan tabel jadwal media sosial:", err)
	}

	createPartisipasiSQL := `
	CREATE TABLE IF NOT EXISTS partisipasi_campaign (
		id_partisipasi BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		id_user BIGINT UNSIGNED NOT NULL,
		id_campaign BIGINT UNSIGNED NOT NULL,
		created_at DATETIME(3) DEFAULT NULL,
		KEY idx_partisipasi_user (id_user),
		KEY idx_partisipasi_campaign (id_campaign)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`
	_ = db.Exec(createPartisipasiSQL)

	createSubmissionsSQL := `
	CREATE TABLE IF NOT EXISTS submissions (
		id_submission BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		id_user BIGINT UNSIGNED NOT NULL,
		id_campaign BIGINT UNSIGNED DEFAULT NULL,
		platform VARCHAR(50) DEFAULT NULL,
		content_url TEXT DEFAULT NULL,
		judul_konten VARCHAR(255) DEFAULT NULL,
		catatan TEXT DEFAULT NULL,
		status VARCHAR(50) DEFAULT 'menunggu',
		verified_by BIGINT UNSIGNED DEFAULT NULL,
		verified_at DATETIME(3) DEFAULT NULL,
		created_at DATETIME(3) DEFAULT NULL,
		KEY idx_submissions_user (id_user),
		KEY idx_submissions_campaign (id_campaign)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`
	_ = db.Exec(createSubmissionsSQL)

	createPerformaSQL := `
	CREATE TABLE IF NOT EXISTS performa (
		id_performa BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
		id_submission BIGINT UNSIGNED NOT NULL,
		views INT DEFAULT 0,
		likes INT DEFAULT 0,
		comments INT DEFAULT 0,
		shares INT DEFAULT 0,
		updated_at DATETIME(3) DEFAULT NULL,
		KEY idx_performa_submission (id_submission)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
	`
	_ = db.Exec(createPerformaSQL)

	var countBuku int64
	db.Model(&models.Buku{}).Count(&countBuku)
	if countBuku == 0 {
		db.Create(&models.Buku{ID: 1, JudulBuku: "Persiapan UKOM Profesi Ners Jilid 1"})
		db.Create(&models.Buku{ID: 2, JudulBuku: "Persiapan UKOM Profesi Ners Jilid 2"})
		log.Println("Seeding data buku berhasil")
	}

	var countCreative int64
	db.Model(&models.User{}).Where("role = ?", "creative").Count(&countCreative)
	if countCreative == 0 {
		db.Create(&models.User{
			Nama:     "Tim Creative",
			Email:    "creative@platform.com",
			Password: "123",
			Role:     "creative",
		})
		log.Println("Seeding user creative berhasil")
	}

	var countCreator int64
	db.Model(&models.User{}).Where("role = ?", "creator").Count(&countCreator)
	if countCreator == 0 {
		db.Create(&models.User{
			Nama:     "yervita",
			Email:    "creator@platform.com",
			Password: "123",
			Role:     "creator",
		})
		log.Println("Seeding user creator berhasil")
	}

	log.Println("Database berhasil terhubung")
	return db
}

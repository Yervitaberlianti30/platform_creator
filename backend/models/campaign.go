package models

import "time"

type Campaign struct {
	ID             uint      `gorm:"column:id_campaign;primaryKey;autoIncrement"`
	IDUser         uint      `gorm:"column:id_user"`
	IDBuku         uint      `gorm:"column:id_buku"`
	NamaCampaign   string    `gorm:"column:nama_campaign"`
	Brief          string    `gorm:"column:brief"`
	Ketentuan      string    `gorm:"column:ketentuan"`
	PeriodeMulai   time.Time `gorm:"column:periode_mulai"`
	PeriodeSelesai time.Time `gorm:"column:periode_selesai"`
	Reward         float64   `gorm:"column:reward"`
	Status         string    `gorm:"column:status"`
	CreatedAt      time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (Campaign) TableName() string {
	return "campaign"
}
package models

import "time"

type PartisipasiCampaign struct {
	ID         uint      `gorm:"column:id_partisipasi;primaryKey;autoIncrement"`
	IDUser     uint      `gorm:"column:id_user;index;not null"`
	IDCampaign uint      `gorm:"column:id_campaign;index;not null"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (PartisipasiCampaign) TableName() string {
	return "partisipasi_campaign"
}

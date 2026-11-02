package models

import "time"

type Submission struct {
	ID          uint       `gorm:"column:id_submission;primaryKey;autoIncrement" json:"id_submission"`
	IDJoin      int        `gorm:"column:id_join" json:"id_join"`
	IDUser      uint       `gorm:"column:id_user;index;not null" json:"id_user"`
	IDCampaign  uint       `gorm:"column:id_campaign;index" json:"id_campaign"`
	Platform    string     `gorm:"column:platform" json:"platform"`
	ContentURL  string     `gorm:"column:content_url" json:"content_url"`
	JudulKonten string     `gorm:"column:judul_konten" json:"judul_konten"`
	Catatan     string     `gorm:"column:catatan" json:"catatan"`
	Status      string     `gorm:"column:status;default:'menunggu'" json:"status"`
	VerifiedBy  *uint      `gorm:"column:verified_by" json:"verified_by"`
	VerifiedAt  *time.Time `gorm:"column:verified_at" json:"verified_at"`
	CreatedAt   time.Time  `gorm:"column:created_at;autoCreateTime" json:"created_at"`
}

func (Submission) TableName() string {
	return "submissions"
}
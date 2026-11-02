package models

import "time"

type Performa struct {
	IDPerforma   int       `gorm:"column:id_performa;primaryKey;autoIncrement" json:"id_performa"`
	IDSubmission int       `gorm:"column:id_submission;index" json:"id_submission"`
	Views        int       `gorm:"column:views;default:0" json:"views"`
	Likes        int       `gorm:"column:likes;default:0" json:"likes"`
	Comments     int       `gorm:"column:comments;default:0" json:"comments"`
	Shares       int       `gorm:"column:shares;default:0" json:"shares"`
	UpdatedAt    time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (Performa) TableName() string {
	return "performa"
}
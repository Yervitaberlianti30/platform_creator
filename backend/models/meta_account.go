package models

import "time"

type MetaAccount struct {
	ID                   uint       `gorm:"primaryKey;autoIncrement"`
	UserID               uint       `gorm:"not null;uniqueIndex:idx_meta_account_user_instagram"`
	Platform             string     `gorm:"size:30;not null;default:'instagram'"`
	InstagramAccountID   string     `gorm:"size:100;not null;uniqueIndex:idx_meta_account_user_instagram"`
	PageID               string     `gorm:"size:100;not null"`
	Username             string     `gorm:"size:100"`
	EncryptedAccessToken string     `gorm:"type:text;not null"`
	TokenExpiresAt       *time.Time `gorm:"index"`
	Status               string     `gorm:"size:20;not null;default:connected;index"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (MetaAccount) TableName() string {
	return "meta_accounts"
}

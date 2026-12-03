package models

import "time"

type SocialPost struct {
	ID            uint      `gorm:"primaryKey;autoIncrement"`
	MetaAccountID uint      `gorm:"not null;default:0;index"`
	MediaURL      string    `gorm:"type:text;not null"`
	Caption       string    `gorm:"type:text"`
	Type          string    `gorm:"size:20;not null"`
	ScheduledAt   time.Time `gorm:"not null;index"`
	Status        string    `gorm:"size:20;not null;default:scheduled;index"`
	MetaMediaID   string    `gorm:"size:100"`
	LastError     string    `gorm:"type:text"`
	PublishedAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (SocialPost) TableName() string {
	return "social_posts"
}

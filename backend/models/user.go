package models

import "time"

type User struct {
	ID        uint      `gorm:"column:id_user;primaryKey"`
	Nama      string    `gorm:"column:nama"`
	Email     string    `gorm:"column:email"`
	Password  string    `gorm:"column:password"`
	Role      string    `gorm:"column:role"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (User) TableName() string {
	return "users"
}
package Entities

import "time"


type User struct {
    ID        string    `gorm:"column:id;primaryKey"`
    Email     string    `gorm:"column:email;unique;not null"`
    Password  string    `gorm:"column:password;not null"`
    Username  string    `gorm:"column:username;unique;not null"`
    FullName  string    `gorm:"column:fullname"`
    Bio       string    `gorm:"column:bio"`
    Avatar    string    `gorm:"column:avatar"`
    Followers int64     `gorm:"column:followers;default:0"`
    Following int64     `gorm:"column:following;default:0"`
    CreatedAt time.Time `gorm:"column:created_at"`
    UpdatedAt time.Time `gorm:"column:updated_at"`
}



type AccessToken struct {
	ID        string    `gorm:"primaryKey;column:id"`
	UserID    string    `gorm:"column:user_id"`
	Revoked   bool      `gorm:"column:revoked"` 
	ExpiresAt time.Time `gorm:"column:expires_at"` 
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}
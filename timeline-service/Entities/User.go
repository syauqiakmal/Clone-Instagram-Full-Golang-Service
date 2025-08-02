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

type Follow struct {
    ID          string `gorm:"primaryKey"`
    FollowerID  string `gorm:"column:follower_id"`  
    FollowingID string `gorm:"column:following_id"` 
}

type Post struct {
	ID            string    `gorm:"column:id;primaryKey"`        // Format: {user_id}-{post_number}
	UserID        string    `gorm:"column:user_id;not null"`     // Owner of the post
	PostNumber    int64     `gorm:"column:post_number;not null"` // Post ke-berapa dari user ini
	Caption       string    `gorm:"column:caption;type:text"`
	Tags          string    `gorm:"column:tags;type:text"`
	ImageURL      string    `gorm:"column:image_url;not null"`
	ThumbnailURL  string    `gorm:"column:thumbnail_url;not null"`
	LikesCount    int64     `gorm:"column:likes_count;default:0"`
	CommentsCount int64     `gorm:"column:comments_count;default:0"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime"`
}



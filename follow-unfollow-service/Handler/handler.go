package Handler

import (
	// database "assigment_3/Database"
	database "assigment_3/Database"
	rabitma "assigment_3/Database/Rabitmq"

	"assigment_3/Entities"
	"assigment_3/Model/Request"
	"assigment_3/Model/Response"
	"assigment_3/Usecase"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rabbitmq/amqp091-go"
	"golang.org/x/crypto/bcrypt"
)



func DetailHandler(c *gin.Context) {
	var req Request.DetailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Get user from database
	user, err := Usecase.GetUserByEmail(req.Email)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

    user.Password = ""

    c.JSON(http.StatusOK, gin.H{
        "data": user,
    })
}


func UpdateHandler(c *gin.Context) {
    var update Request.UpdateRequest

    // 1. Bind request body ke struct
    if err := c.ShouldBindJSON(&update); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 2. Ambil user dari database berdasarkan email
    user, err := Usecase.GetUserByEmail(update.Email)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }

    // 3. Verifikasi password
    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(update.Password)); err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
        return
    }

    // 4. Update field user
    user.Username = update.Username
    user.FullName = update.FullName
    user.Bio = update.Bio
    user.Avatar = update.Avatar
    user.UpdatedAt = time.Now()

    // 5. Simpan ke database
    if err := Usecase.UpdateUser(user); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
        return
    }

    // 6. Return response tanpa password
    user.Password = ""

    c.JSON(http.StatusOK, gin.H{
        "message": "User updated successfully",
        "data":    user,
    })
}


func Follow(c *gin.Context) {
    // Ambil username target dari URL param
    targetUsername := c.Param("username")
    if targetUsername == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Username target tidak valid"})
        return
    }

    // Ambil user yang sedang login (dari JWT atau context)
    currentUserID := c.GetHeader("X-User-ID")
    if currentUserID == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    // 1. Ambil target user dari DB
    var targetUser Entities.User
    if err := database.Db.Where("username = ?", targetUsername).First(&targetUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User target tidak ditemukan"})
        return
    }

    // 2. Ambil current user dari DB
    var currentUser Entities.User
    if err := database.Db.Where("id = ?", currentUserID).First(&currentUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User saat ini tidak ditemukan"})
        return
    }

	// 3b. Cek apakah sudah follow
	var existingFollow Entities.Follow
	if err := database.Db.Where("follower_id = ? AND following_id = ?", currentUser.ID, targetUser.ID).First(&existingFollow).Error; err == nil {
	    c.JSON(http.StatusBadRequest, gin.H{"error": "Kamu sudah follow user ini"})
	    return
	}
	
	// 3c. Simpan relasi follow ke DB
	newFollow := Entities.Follow{
	    ID:          uuid.New().String(),
	    FollowerID:  currentUser.ID,
	    FollowingID: targetUser.ID,
	}
	if err := database.Db.Create(&newFollow).Error; err != nil {
	    c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan data follow"})
	    return
	}
	// Kirim event ke RabbitMQ
	event := map[string]interface{}{
	    "type": "follow",
	    "data": map[string]interface{}{
	        "follower_id":   currentUser.ID,
	        "follower_name": currentUser.Username,
	        "following_id":  targetUser.ID,
	        "following_name": targetUser.Username,
	        "message":       fmt.Sprintf("%s mulai mengikuti kamu", currentUser.Username),
	    },
	}
	body, _ := json.Marshal(event)
	
	err := rabitma.RabbitMQChannel.Publish(
	    "notification.exchange",            // exchange name
	    fmt.Sprintf("user.%s.notification", targetUser.ID), // routing key
	    false,
	    false,
	    amqp091.Publishing{
	        ContentType: "application/json",
	        Body:        body,
	    },
	)
	if err != nil {
	    log.Printf("❌ Gagal publish ke RabbitMQ: %v", err)
	} else {
	    log.Printf("📨 Event follow dipublish ke RabbitMQ untuk user %s", targetUser.Username)
	}

    // 3. Update followers target user + following current user
    targetUser.Followers += 1
    currentUser.Following += 1

    if err := database.Db.Save(&targetUser).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update followers target"})
        return
    }
    if err := database.Db.Save(&currentUser).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update following user saat ini"})
        return
    }

	    response := Response.FollowUserResponse{
        Message: fmt.Sprintf("Berhasil follow %s", targetUser.Username),
        CurrentUser: Response.FollowUserData{
            ID:        currentUser.ID,
            Username:  currentUser.Username,
            Following: int64(currentUser.Following), 
        },
        TargetUser: Response.FollowUserData{
            Username:  targetUser.Username,
            Followers: int64(targetUser.Followers), 
        },
    }

    c.JSON(http.StatusOK, response)
}

func UnFollow(c *gin.Context) {
    // Ambil username target
    targetUsername := c.Param("username")
    if targetUsername == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Username target tidak valid"})
        return
    }

    // Ambil current user dari context
    currentUserID := c.GetHeader("X-User-ID")
    if currentUserID == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    // Ambil target user
    var targetUser Entities.User
    if err := database.Db.Where("username = ?", targetUsername).First(&targetUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User target tidak ditemukan"})
        return
    }

    // Ambil current user
    var currentUser Entities.User
    if err := database.Db.Where("id = ?", currentUserID).First(&currentUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User saat ini tidak ditemukan"})
        return
    }

    // 1️ Cek apakah sudah follow (di table follows)
    var existingFollow Entities.Follow
    if err := database.Db.Where("follower_id = ? AND following_id = ?", currentUser.ID, targetUser.ID).First(&existingFollow).Error; err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Kamu belum follow user ini"})
        return
    }

    // 2️ Hapus relasi follow
    if err := database.Db.Delete(&existingFollow).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menghapus data follow"})
        return
    }


    if targetUser.Followers > 0 {
        targetUser.Followers -= 1
    }
    if currentUser.Following > 0 {
        currentUser.Following -= 1
    }

    if err := database.Db.Save(&targetUser).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update followers target"})
        return
    }
    if err := database.Db.Save(&currentUser).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update following user saat ini"})
        return
    }

    response := Response.FollowUserResponse{
        Message: fmt.Sprintf("Berhasil unfollow %s", targetUser.Username),
        CurrentUser: Response.FollowUserData{
            ID:        currentUser.ID,
            Username:  currentUser.Username,
            Following: int64(currentUser.Following),
        },
        TargetUser: Response.FollowUserData{
            ID:        targetUser.ID,
            Username:  targetUser.Username,
            Followers: int64(targetUser.Followers),
        },
    }

    c.JSON(http.StatusOK, response)
}


func Followers(c *gin.Context) {
    username := c.Param("username")

    // Ambil target user
    var targetUser Entities.User
    if err := database.Db.Where("username = ?", username).First(&targetUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan"})
        return
    }

    // Ambil daftar followers
    var followers []Entities.User
    if err := database.Db.Joins("JOIN follows ON follows.follower_id = users.id").
        Where("follows.following_id = ?", targetUser.ID).
        Find(&followers).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil followers"})
        return
    }

    // Mapping response
    var followerList []Response.FollowUserData
    for _, f := range followers {
        followerList = append(followerList, Response.FollowUserData{
            ID:       f.ID,
            Username: f.Username,
        })
    }

    c.JSON(http.StatusOK, gin.H{
        "user":      targetUser.Username,
        "followers": followerList,
    })
}


func Following(c *gin.Context) {
    username := c.Param("username")

    // Ambil target user
    var targetUser Entities.User
    if err := database.Db.Where("username = ?", username).First(&targetUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User tidak ditemukan"})
        return
    }

    // Ambil daftar user yang di-follow target user
    var following []Entities.User
    if err := database.Db.Joins("JOIN follows ON follows.following_id = users.id").
        Where("follows.follower_id = ?", targetUser.ID).
        Find(&following).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil following"})
        return
    }

    // Mapping response
    var followingList []Response.FollowUserData
    for _, f := range following {
        followingList = append(followingList, Response.FollowUserData{
            ID:       f.ID,
            Username: f.Username,
        })
    }

    c.JSON(http.StatusOK, gin.H{
        "user":      targetUser.Username,
        "following": followingList,
    })
}




package Handler

import (
	database "assigment_3/Database"
	rabitma "assigment_3/Database/Rabitmq"
	"assigment_3/Entities"
	request "assigment_3/Model/Request"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rabbitmq/amqp091-go"
)



// 📥 Upload post baru
func CreatePostHandler(c *gin.Context) {
    userID := c.GetHeader("X-User-ID")
    if userID == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }

    // Parse form-data
    caption := c.PostForm("caption")
    tags := c.PostForm("tags")

    // Get file from form-data
    file, err := c.FormFile("image")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Image is required"})
        return
    }

    // Save file to local folder
    uploadPath := "uploads/" // 📂 Folder upload
    if err := c.SaveUploadedFile(file, uploadPath+file.Filename); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
        return
    }

    // TODO: generate thumbnail here if needed
    thumbnailPath := uploadPath + "thumb_" + file.Filename
    // Example: copy original as placeholder for thumbnail
    if err := copyFile(uploadPath+file.Filename, thumbnailPath); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create thumbnail"})
        return
    }

    // Hitung post ke-berapa user ini
    var postCount int64
    if err := database.Db.Model(&Entities.Post{}).Where("user_id = ?", userID).Count(&postCount).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count posts"})
        return
    }

    post := Entities.Post{
        ID:            uuid.New().String(),
        UserID:        userID,
        PostNumber:    postCount + 1,
        Caption:       caption,
        Tags:          tags,
        ImageURL:      uploadPath + file.Filename,
        ThumbnailURL:  thumbnailPath,
        CreatedAt:     time.Now(),
        UpdatedAt:     time.Now(),
    }

    if err := database.Db.Create(&post).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create post"})
        return
    }

    c.JSON(http.StatusCreated, gin.H{
        "message": "Post created successfully",
        "post":    post,
    })
}

// Helper function to copy file (for thumbnail placeholder)
func copyFile(src, dst string) error {
    in, err := os.Open(src)
    if err != nil {
        return err
    }
    defer in.Close()

    out, err := os.Create(dst)
    if err != nil {
        return err
    }
    defer out.Close()

    _, err = io.Copy(out, in)
    return err
}


// 📄 Detail post tertentu
func GetPostHandler(c *gin.Context) {
    username := c.Param("username")
    postNumber := c.Param("postnumber")

    // Find user by username
    var user Entities.User
    if err := database.Db.Where("username = ?", username).First(&user).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }

    // Find post by user_id and post_number
    var post Entities.Post
    if err := database.Db.Where("user_id = ? AND post_number = ?", user.ID, postNumber).First(&post).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
        return
    }

    c.JSON(http.StatusOK, post)
}

// 🗑️ Hapus post
func DeletePostHandler(c *gin.Context) {
    userID := c.GetHeader("X-User-ID")
    if userID == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    postNumber := c.Param("postnumber")

    // Find and delete post
    if err := database.Db.Where("user_id = ? AND post_number = ?", userID, postNumber).Delete(&Entities.Post{}).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete post"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"message": "Post deleted"})
}

// ❤️ Like post
func LikePostHandler(c *gin.Context) {
    currentUserID := c.GetHeader("X-User-ID")
    if currentUserID == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    username := c.Param("username")
    postNumber := c.Param("postnumber")

       // 1. Ambil target user dari DB
    var targetUser Entities.User
    if err := database.Db.Where("username = ?", username).First(&targetUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User target tidak ditemukan"})
        return
    }

    // 2. Ambil current user dari DB
    var currentUser Entities.User
    if err := database.Db.Where("id = ?", currentUserID).First(&currentUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User saat ini tidak ditemukan"})
        return
    }

    var post Entities.Post
    if err := database.Db.Where("user_id = ? AND post_number = ?", targetUser.ID, postNumber).First(&post).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
        return
    }

    like := Entities.Like{
        ID:     uuid.New().String(),
        PostID: post.ID,
        UserID: currentUser.ID,
    }

    if err := database.Db.Create(&like).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to like post"})
        return
    }

    // Increment likes count
    database.Db.Model(&post).Update("likes_count", post.LikesCount+1)

	  // Kirim event ke RabbitMQ
    event := map[string]interface{}{
        "type": "like",
        "data": map[string]interface{}{
            "user_id":      currentUser.ID,
            "username":     currentUser.Username,
            "post_id":      post.ID,
			"post_number": 	post.PostNumber,
            "post_caption": post.Caption,
            "message":      fmt.Sprintf("%s menyukai postinganmu", currentUser.Username),
        },
    }
    body, _ := json.Marshal(event)

    err := rabitma.RabbitMQChannel.Publish(
        "notification.exchange",                              // exchange name
        fmt.Sprintf("user.%s.notification", post.UserID),     // routing key ke owner post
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
        log.Printf("📨 Event like dipublish ke RabbitMQ untuk user %s", post.UserID)
    }


    c.JSON(http.StatusOK, gin.H{"message": "Post liked"})
}

// 💔 Unlike post
func UnlikePostHandler(c *gin.Context) {
    userID := c.GetHeader("X-User-ID")
    if userID == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    username := c.Param("username")
    postNumber := c.Param("postnumber")

    // Find user & post
    var user Entities.User
    if err := database.Db.Where("username = ?", username).First(&user).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }
    var post Entities.Post
    if err := database.Db.Where("user_id = ? AND post_number = ?", user.ID, postNumber).First(&post).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
        return
    }

    // Delete like
    if err := database.Db.Where("post_id = ? AND user_id = ?", post.ID, userID).Delete(&Entities.Like{}).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unlike post"})
        return
    }

    // Decrement likes count
    database.Db.Model(&post).Update("likes_count", post.LikesCount-1)

    c.JSON(http.StatusOK, gin.H{"message": "Post unliked"})
}

// 👥 List user yang like post
func GetPostLikesHandler(c *gin.Context) {
    username := c.Param("username")
    postNumber := c.Param("postnumber")

    // Find user & post
    var user Entities.User
    if err := database.Db.Where("username = ?", username).First(&user).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }
    var post Entities.Post
    if err := database.Db.Where("user_id = ? AND post_number = ?", user.ID, postNumber).First(&post).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
        return
    }

    var likes []Entities.Like
    if err := database.Db.Where("post_id = ?", post.ID).Find(&likes).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get likes"})
        return
    }

    c.JSON(http.StatusOK, likes)
}

// 📝 Tambah komentar ke post
func AddCommentHandler(c *gin.Context) {
    currentUserID := c.GetHeader("X-User-ID")
    if currentUserID == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
        return
    }
    username := c.Param("username")
    postNumber := c.Param("postnumber")

 	 var req request.Command
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

   var targetUser Entities.User
    if err := database.Db.Where("username = ?", username).First(&targetUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User target tidak ditemukan"})
        return
    }

    // 2. Ambil current user dari DB
    var currentUser Entities.User
    if err := database.Db.Where("id = ?", currentUserID).First(&currentUser).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User saat ini tidak ditemukan"})
        return
    }
    var post Entities.Post
    if err := database.Db.Where("user_id = ? AND post_number = ?", targetUser.ID, postNumber).First(&post).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
        return
    }

    comment := Entities.Comment{
        ID:      uuid.New().String(),
        PostID:  post.ID,
        UserID:  targetUser.ID,
        Context: req.Context,
    }

    if err := database.Db.Create(&comment).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add comment"})
        return
    }

    // Increment comment count
    database.Db.Model(&post).Update("comments_count", post.CommentsCount+1)

	    // Kirim event ke RabbitMQ
    event := map[string]interface{}{
        "type": "comment",
        "data": map[string]interface{}{
            "user_id":      currentUser.ID,
            "username":     currentUser.Username,
            "post_id":      post.ID,
            "post_caption": post.Caption,
            "comment":      req.Context,
            "message":      fmt.Sprintf("%s mengomentari postinganmu", currentUser.Username),
        },
    }
    body, _ := json.Marshal(event)

    err := rabitma.RabbitMQChannel.Publish(
        "notification.exchange",                              // exchange name
        fmt.Sprintf("user.%s.notification", post.UserID),     // routing key ke owner post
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
        log.Printf("📨 Event comment dipublish ke RabbitMQ untuk user %s", post.UserID)
    }

    c.JSON(http.StatusCreated, gin.H{"message": "Comment added", "comment": comment})
}

// 📄 List komentar pada post
func GetPostCommentsHandler(c *gin.Context) {
    username := c.Param("username")
    postNumber := c.Param("postnumber")

    // Find user & post
    var user Entities.User
    if err := database.Db.Where("username = ?", username).First(&user).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
        return
    }
    var post Entities.Post
    if err := database.Db.Where("user_id = ? AND post_number = ?", user.ID, postNumber).First(&post).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Post not found"})
        return
    }

    var comments []Entities.Comment
    if err := database.Db.Where("post_id = ?", post.ID).Find(&comments).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get comments"})
        return
    }

    c.JSON(http.StatusOK, comments)
}



package Handler

import (
	database "assigment_3/Database"
	redisi "assigment_3/Database/Redis"
	"assigment_3/Entities"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"net/http"

	"github.com/gin-gonic/gin"
)

var postServiceBaseURL = os.Getenv("POST_URL")

func GetTimelineHandler(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	cacheKey := "timeline:" + userID

	// 🛑 Cek cache Redis
	if cached, err := redisi.RedisClient.Get(redisi.Ctx, cacheKey).Result(); err == nil {
		var cachedPosts []Entities.Post
		if err := json.Unmarshal([]byte(cached), &cachedPosts); err == nil {
			c.JSON(http.StatusOK, gin.H{"timeline": cachedPosts, "source": "cache"})
			return
		}
	}

	// 🛠️ Query DB: cari user yang di-follow
	var follows []Entities.Follow
	if err := database.Db.Where("follower_id = ?", userID).Find(&follows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch follows"})
		return
	}

	var followingIDs []string
	for _, f := range follows {
		followingIDs = append(followingIDs, f.FollowingID)
	}

	// 🛠️ Query DB: ambil postingan user yang di-follow
	var posts []Entities.Post
	if err := database.Db.Where("user_id IN ?", followingIDs).
		Order("created_at DESC").Limit(50).
		Find(&posts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch posts"})
		return
	}

    	// 🔗 Update image URL agar jadi full path
	for i, post := range posts {
		localPath := "/app/uploads/" + filepath.Base(post.ImageURL)
		_, err := os.Stat(localPath)
		if err != nil {
		    if os.IsNotExist(err) {
		        // File tidak ada di container, fallback ke default
		        posts[i].ImageURL = postServiceBaseURL + "/uploads/default.png"
		    } else {
		        // Ada error lain saat cek (izin, dsb.), log error
		        fmt.Printf("⚠️ Error cek file %s: %v\n", localPath, err)
		        posts[i].ImageURL = postServiceBaseURL + "/uploads/default.png"
		    }
		} else {
		    // File ada, gunakan URL asli
		    posts[i].ImageURL = postServiceBaseURL + "/uploads/" + filepath.Base(post.ImageURL)
		}

	}

	// 💾 Cache timeline di Redis selama 30 detik
	data, _ := json.Marshal(posts)
	redisi.RedisClient.Set(redisi.Ctx, cacheKey, data, 30*time.Second)

	c.JSON(http.StatusOK, gin.H{"timeline": posts, "source": "database"})
}




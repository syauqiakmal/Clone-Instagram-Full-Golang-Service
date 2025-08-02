package Handler

import (
	"assigment_3/Entities"
	"assigment_3/Model/Request"
	"assigment_3/Model/Response"
	"assigment_3/Usecase"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// Base URL user-service
var  userServiceBaseURL = os.Getenv("FOLLOW_UNFOLLOW_URL")

func proxyRequest(c *gin.Context, targetServiceURL string, method string) {
    // Get user_id from context (set by JWT middleware)
    userID := c.GetString("user_id")

    // Create request to target service
    req, err := http.NewRequest(method, userServiceBaseURL+targetServiceURL, c.Request.Body)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create proxy request"})
        return
    }

    // Copy original headers
    req.Header = c.Request.Header

    // Inject user_id into header
    req.Header.Set("X-User-ID", userID)

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to forward request"})
        return
    }
    defer resp.Body.Close()

    // Forward the response
    body, _ := io.ReadAll(resp.Body)
    c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
}

func RegisterHandler(c *gin.Context) {
    var register Request.RegisterRequest

    // 1. Bind request body ke struct
    if err := c.ShouldBindJSON(&register); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 2. Mapping request ke Entities.User
    user := Entities.User{
        Email:    register.Email,
        Password: register.Password,  
	    Username: register.Username,
    }

    // 3. Simpan user ke DB lewat usecase
    if err := Usecase.CreateUser(&user); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
        return
    }


    c.JSON(http.StatusCreated, Response.UserRegisterResponse{
        ID:       user.ID,
        Username: user.Username,
        Email:    user.Email,
		CreatedAt: user.CreatedAt,
        Message:  "User created successfully",
    })
}


func LoginHandler(c *gin.Context) {
	var req Request.LoginRequest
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

	// Check password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Create access token
	accessToken, err := Usecase.CreateAccessToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create access token"})
		return
	}

	// Generate JWT
	jwtToken, err := Usecase.GenerateJWT(accessToken.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate JWT"})
		return
	}

	c.JSON(http.StatusOK, Response.LoginResponse{
		Token:     jwtToken,
		ExpiresAt: accessToken.ExpiresAt.Unix(),
	})
}


func LogoutHandler(c *gin.Context) {
	tokenID := c.GetString("token_id")
	if tokenID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Token ID not found"})
		return
	}

	if err := Usecase.RevokeAccessToken(tokenID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to revoke token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully logged out"})
}


func DetailHandler(c *gin.Context) {
    proxyRequest(c, "/api/users/detail_profile", "GET")
}


func UpdateHandler(c *gin.Context) {
    proxyRequest(c, "/api/users/update_profile", "PUT")
}


func FollowUserHandler(c *gin.Context) {
    username := c.Param("username")
    proxyRequest(c,"/api/users/"+username+"/follow", http.MethodPost)
}

// 🔥 Unfollow user
func UnfollowUserHandler(c *gin.Context) {
    username := c.Param("username")
    proxyRequest(c,"/api/users/"+username+"/unfollow", http.MethodPost )
}

// 👥 Get followers
func GetFollowersHandler(c *gin.Context) {
    username := c.Param("username")
    proxyRequest(c, "/api/users/"+username+"/followers", http.MethodGet)
}

// 👥 Get following
func GetFollowingHandler(c *gin.Context) {
    username := c.Param("username")
    proxyRequest(c, "/api/users/"+username+"/following", http.MethodGet)
}



var PostServiceBaseURL = os.Getenv("POST_URL")

func proxyRequestPost(c *gin.Context, method, targetPath string) {
    userID := c.GetString("user_id") // Injected by JWT middleware

    req, err := http.NewRequest(method, PostServiceBaseURL+targetPath, c.Request.Body)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create proxy request"})
        return
    }

    req.Header = c.Request.Header
    req.Header.Set("X-User-ID", userID)

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to forward request"})
        return
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)
    c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
}

func CreatePostHandler(c *gin.Context) {
    proxyRequestPost(c, http.MethodPost, "/api/posts")
}

func GetPostHandler(c *gin.Context) {
    username := c.Param("username")
    postnumber := c.Param("postnumber")
    proxyRequestPost(c, http.MethodGet, fmt.Sprintf("/api/posts/%s/u/detail_post/%s", username, postnumber))
}

func DeletePostHandler(c *gin.Context) {
    postnumber := c.Param("postnumber")
    proxyRequestPost(c, http.MethodDelete, fmt.Sprintf("/api/posts/%s/delate_post", postnumber))
}

func LikePostHandler(c *gin.Context) {
    username := c.Param("username")
    postnumber := c.Param("postnumber")
    proxyRequestPost(c, http.MethodPost, fmt.Sprintf("/api/posts/u/%s/like/%s", username, postnumber))
}

func UnlikePostHandler(c *gin.Context) {
    username := c.Param("username")
    postnumber := c.Param("postnumber")
    proxyRequestPost(c, http.MethodDelete, fmt.Sprintf("/api/posts/u/%s/unlike/%s", username, postnumber))
}

func GetPostLikesHandler(c *gin.Context) {
    username := c.Param("username")
    postnumber := c.Param("postnumber")
    proxyRequestPost(c, http.MethodGet, fmt.Sprintf("/api/posts/u/%s/likes/%s", username, postnumber))
}

func AddCommentHandler(c *gin.Context) {
    username := c.Param("username")
    postnumber := c.Param("postnumber")
    proxyRequestPost(c, http.MethodPost, fmt.Sprintf("/api/posts/u/%s/comments/%s", username, postnumber))
}

func GetPostCommentsHandler(c *gin.Context) {
    username := c.Param("username")
    postnumber := c.Param("postnumber")
    proxyRequestPost(c, http.MethodGet, fmt.Sprintf("/api/posts/u/%s/comments/%s", username, postnumber))
}





var timelineServiceBaseURL = os.Getenv("TIMELINE_URL")

func proxyRequestTimeline(c *gin.Context, targetPath string, method string) {
    userID := c.GetString("user_id") // Injected by JWT middleware
    if userID == "" {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "Missing user_id"})
        return
    }

    req, err := http.NewRequest(method, timelineServiceBaseURL+targetPath, nil)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create proxy request"})
        return
    }

    // Copy all headers and inject X-User-ID
    req.Header = c.Request.Header
    req.Header.Set("X-User-ID", userID)

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to forward request to timeline-service"})
        return
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)
    c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
}

func GetTimelineHandler(c *gin.Context) {
    proxyRequestTimeline(c, "/api/timeline", http.MethodGet)
}

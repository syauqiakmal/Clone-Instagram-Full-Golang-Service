package Usecase

import (
	database "assigment_3/Database"
	redis "assigment_3/Database/Redis"

	"assigment_3/Entities"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)



func CreateUser( user *Entities.User) error {
    // Generate UUID untuk ID user
    user.ID = uuid.New().String()

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
    if err != nil {
        return err
    }
    user.Password = string(hashedPassword)
    user.CreatedAt = time.Now()
    user.UpdatedAt = time.Now()

    // Simpan ke database
	return database.Db.Create(&user).Error
}

func GetUserByEmail(email string) (*Entities.User, error) {
	var user Entities.User
	err := database.Db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func UpdateUser(user *Entities.User) error {
    updates := map[string]interface{}{
        "username":   user.Username,
        "fullname":  user.FullName,
        "bio":        user.Bio,
        "avatar":     user.Avatar,
        "updated_at": user.UpdatedAt,
    }

    if err := database.Db.Model(&Entities.User{}).Where("id = ?", user.ID).Updates(updates).Error; err != nil {
        return err
    }
    return nil
}



type Claims struct {
	TokenID string `json:"token_id"`
	jwt.RegisteredClaims
}
const (
	tokenCachePrefix = "token:"
	tokenCacheTTL    = 24 * time.Hour // Cache tokens for 24 hours
)

// Cache token in Redis
func CacheToken(ctx context.Context, token *Entities.AccessToken) error {
	key := tokenCachePrefix + token.ID
	data, err := json.Marshal(token)
	if err != nil {
		return err
	}

	return redis.RedisClient.Set(ctx, key, data, tokenCacheTTL).Err()
}

// Get token from Redis cache
func GetCachedToken(ctx context.Context, tokenID string) (*Entities.AccessToken, error) {
	key := tokenCachePrefix + tokenID
	data, err := redis.RedisClient.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var token Entities.AccessToken
	err = json.Unmarshal([]byte(data), &token)
	return &token, err
}

// Invalidate token cache
func InvalidateTokenCache(ctx context.Context, tokenID string) error {
	key := tokenCachePrefix + tokenID
	return redis.RedisClient.Del(ctx, key).Err()
}

func CreateAccessToken(userID string) (*Entities.AccessToken, error) {
	token := &Entities.AccessToken{
		ID:        uuid.New().String(),
		UserID:    userID,
		Revoked:   false,
		ExpiresAt: time.Now().Add(24 * time.Hour),
		CreatedAt: time.Now(),
	}

	if err := database.Db.Create(token).Error; err != nil {
		return nil, err
	}

	ctx := context.Background()
	if err := CacheToken(ctx, token); err != nil {
		log.Printf("Failed to cache token: %v", err)
	}

	return token, nil
}

func GetAccessToken(tokenID string) (*Entities.AccessToken, error) {
	ctx := context.Background()

	// Cek Redis cache dulu
	if cachedToken, err := GetCachedToken(ctx, tokenID); err == nil {
		return cachedToken, nil
	}

	// Kalau tidak ditemukan di cache, ambil dari database
	var token Entities.AccessToken
	err := database.Db.Where("id = ?", tokenID).First(&token).Error
	if err != nil {
		return nil, err
	}

	// Cache token ke Redis
	if err := CacheToken(ctx, &token); err != nil {
		log.Printf("Failed to cache token: %v", err)
	}

	return &token, nil
}

func RevokeAccessToken(tokenID string) error {
	if err := database.Db.Model(&Entities.AccessToken{}).
		Where("id = ?", tokenID).
		Update("revoked", true).Error; err != nil {
		return err
	}

	// Hapus dari Redis
	ctx := context.Background()
	if err := InvalidateTokenCache(ctx, tokenID); err != nil {
		log.Printf("Failed to invalidate token cache: %v", err)
	}

	return nil
}

// JWT operations
func GenerateJWT(tokenID string) (string, error) {
	claims := &Claims{
		TokenID: tokenID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(database.JwtSecret)
}

func parseJWT(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return database.JwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}


func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Extract token from "Bearer {token}"
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format"})
			c.Abort()
			return
		}

		// Parse JWT token
		claims, err := parseJWT(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Check token in database/cache
		accessToken, err := GetAccessToken(claims.TokenID)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token not found"})
			c.Abort()
			return
		}

		// Check if token is revoked
		if accessToken.Revoked {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token has been revoked"})
			c.Abort()
			return
		}

		// Check if token is expired
		if time.Now().After(accessToken.ExpiresAt) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token has expired"})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", accessToken.UserID)
		c.Set("token_id", accessToken.ID)
		c.Next()
	}

}
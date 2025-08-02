package redis

import (
	logger "assigment_3/Log"
	"context"

	"log"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)


var (
    RedisClient *redis.Client
    ctx         = context.Background()
)

// SetupRedis initializes the Redis connection
func SetupRedis() {
	    redisAddr := os.Getenv("REDIS_HOST")
    if redisAddr == "" {
    	redisAddr = "localhost:6379" // default untuk local dev
    }
	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB, _ := strconv.Atoi(os.Getenv("REDIS_DB"))

	RedisClient = redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	ctx := context.Background()
	_, err := RedisClient.Ping(ctx).Result()
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}

	log.Println("Redis connected successfully")
}

// SetUserOnline sets user status to online in Redis
func SetUserOnline(userID string) {
    key := "user:" + userID + ":online"
    err := RedisClient.Set(ctx, key, true, 10*time.Minute).Err() // set with TTL
    if err != nil {
        logger.Error("❌ Failed to set user online",
            zap.String("user_id", userID),
            zap.Error(err),
        )
        return
    }
    logger.Info("📡 User marked as online",
        zap.String("user_id", userID),
    )
}

// SetUserOffline removes user online status from Redis
func SetUserOffline(userID string) {
    key := "user:" + userID + ":online"
    err := RedisClient.Del(ctx, key).Err()
    if err != nil {
        logger.Error("❌ Failed to set user offline",
            zap.String("user_id", userID),
            zap.Error(err),
        )
        return
    }
    logger.Info("📴 User marked as offline",
        zap.String("user_id", userID),
    )
}

// IsUserOnline checks if user is currently online
func IsUserOnline(userID string) bool {
    key := "user:" + userID + ":online"
    exists, err := RedisClient.Exists(ctx, key).Result()
    if err != nil {
        logger.Error("❌ Failed to check user online status",
            zap.String("user_id", userID),
            zap.Error(err),
        )
        return false
    }
    return exists == 1
}
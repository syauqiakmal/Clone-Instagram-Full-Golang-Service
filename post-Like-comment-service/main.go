package main

import (
	// database "assigment_3/Database"
	// rabitma "assigment_3/Database/Rabitmq"
	// redis "assigment_3/Database/Redis"
	// "assigment_3/Handler"
	// logger "assigment_3/Log"
	// monitor "assigment_3/Monitoring"
	// "assigment_3/Usecase"
	// Websocket "assigment_3/Websoket"
	database "assigment_3/Database"
	rabitma "assigment_3/Database/Rabitmq"
	redis "assigment_3/Database/Redis"
	"assigment_3/Handler"
	logger "assigment_3/Log"
	monitor "assigment_3/Monitoring"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)


func main() {
    logger.InitLogger()
    defer logger.Log.Sync() // flush logs on exit

	if err := godotenv.Load(); err != nil {
		log.Println(" No .env file found; using system environment variables")
	} else {
		log.Println(" Environment variables loaded from .env")
	}



	database.SetupDatabase()
	redis.SetupRedis()
	rabitma.SetupRabbitMQ()
	go rabitma.StartConsumer() // Start RabbitMQ consumer in background
	defer rabitma.CloseRabbitMQ()
	


	r := gin.Default()
	monitor.SetupMonitoring(r)
	
	api := r.Group("/api") 
	
	{

    // 📸 Post API
    api.POST("/posts", Handler.CreatePostHandler)                                             // Upload post baru
    api.GET("/posts/u/:username/detail_post/:postnumber", Handler.GetPostHandler)                 // Detail post tertentu
    api.DELETE("/posts/:postnumber/delate_post", Handler.DeletePostHandler)                      // Hapus post

    // ❤️ Like API
    api.POST("/posts/u/:username/like/:postnumber", Handler.LikePostHandler)                    // Like post
	api.DELETE("/posts/u/:username/unlike/:postnumber", Handler.UnlikePostHandler)              // Unlike post
    api.GET("/posts/u/:username/likes/:postnumber", Handler.GetPostLikesHandler)                // List user yang like post

    // 💬 Comment API
    api.POST("/posts/u/:username/comments/:postnumber", Handler.AddCommentHandler)              // Tambah komentar
    api.GET("/posts/u/:username/comments/:postnumber", Handler.GetPostCommentsHandler)          // List komentar pada post

		
	}
	r.Static("/uploads", "./uploads")


	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	log.Printf("Server running on http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

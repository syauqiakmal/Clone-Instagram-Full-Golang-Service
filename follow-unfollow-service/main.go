package main

import (
	database "assigment_3/Database"
	rabitma "assigment_3/Database/Rabitmq"
	redis "assigment_3/Database/Redis"
	"assigment_3/Handler"
	logger "assigment_3/Log"
	monitor "assigment_3/Monitoring"
	// Websocket "assigment_3/Websoket"

	// Websocket "assigment_3/Websoket"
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
		api.GET("/users/detail_profile", Handler.DetailHandler)
		api.PUT("/users/update_profile", Handler.UpdateHandler)
		api.POST("/users/:username/follow", Handler.Follow)
		api.POST("/users/:username/unfollow", Handler.UnFollow)
		api.GET("/users/:username/following", Handler.Following)
		api.GET("/users/:username/followers", Handler.Followers)

		    // WebSocket endpoint
    	// r.GET("/ws/:user_id", Websocket.HandleWebSocket)
	}


	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Server running on http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

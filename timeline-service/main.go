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
	redisi "assigment_3/Database/Redis"
	"assigment_3/Handler"
	logger "assigment_3/Log"
	"log"
	"os"
	"runtime"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)


func main() {
	runtime.GOMAXPROCS(runtime.NumCPU()) // ✅ pakai semua CPU core
    logger.InitLogger()
    defer logger.Log.Sync() // flush logs on exit

	if err := godotenv.Load(); err != nil {
		log.Println(" No .env file found; using system environment variables")
	} else {
		log.Println(" Environment variables loaded from .env")
	}

	database.SetupDatabase()
	redisi.SetupRedis()

	r := gin.Default()
	
	api := r.Group("/api") 
	
	{
			// 🌟 Timeline (Feed)
		api.GET("/timeline", Handler.GetTimelineHandler)
	}


	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	log.Printf("Server running on http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

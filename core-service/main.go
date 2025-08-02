package main

import (
	database "assigment_3/Database"
	middleware "assigment_3/Usecase"
	Websocket "assigment_3/Websoket"
	"time"

	rabitma "assigment_3/Database/Rabitmq"
	redis "assigment_3/Database/Redis"
	"assigment_3/Handler"
	logger "assigment_3/Log"
	monitor "assigment_3/Monitoring"

	"log"
	"net/http"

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
	
	public := r.Group("/api")
	{
		public.POST("/users/register", Handler.RegisterHandler)
		public.POST("/users/login", Handler.LoginHandler)
		public.GET("/users/logout", Handler.LogoutHandler)
		public.GET("/users/detail_profile", Handler.DetailHandler)
		public.PUT("/users/update_profile", Handler.UpdateHandler)
		r.GET("/ws/:user_id", Websocket.HandleWebSocket)
	}

	// Routes private (dengan JWT auth)
	private := r.Group("/api")
	private.Use(middleware.AuthMiddleware())
	{
		// 🌟 User Management
		private.POST("/users/:username/follow", Handler.FollowUserHandler)
		private.POST("/users/:username/unfollow", Handler.UnfollowUserHandler)
		private.GET("/users/:username/followers", Handler.GetFollowersHandler)
		private.GET("/users/:username/following", Handler.GetFollowingHandler)

		// 🌟 Post Management
    	// 📸 Post API
    	private.POST("/posts", Handler.CreatePostHandler)                                             // Upload post baru
    	private.GET("/posts/u/:username/detail_post/:postnumber", Handler.GetPostHandler)                           // Detail post tertentu
    	private.DELETE("/posts/:postnumber/delate_post", Handler.DeletePostHandler)                      // Hapus post


    	private.POST("/posts/u/:username/like/:postnumber", Handler.LikePostHandler)                    // Like post
    	private.DELETE("/posts/u/:username/unlike/:postnumber", Handler.UnlikePostHandler)              // Unlike post
    	private.GET("/posts/u/:username/likes/:postnumber", Handler.GetPostLikesHandler)                // List user yang like post

		
    	private.POST("/posts/u/:username/comments/:postnumber", Handler.AddCommentHandler)              // Tambah komentar
    	private.GET("/posts/u/:username/comments/:postnumber", Handler.GetPostCommentsHandler)          // List komentar pada post


		// 🌟 Timeline (Feed)
		private.GET("/timeline", Handler.GetTimelineHandler)

	}


	// Run server
	srv := &http.Server{
		Addr:           ":8080",
		Handler:        r,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	log.Println("Core Service running on port 8080 🚀")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

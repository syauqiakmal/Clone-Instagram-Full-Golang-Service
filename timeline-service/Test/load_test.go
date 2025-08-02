package test

import (
	database "assigment_3/Database"
	redisi "assigment_3/Database/Redis"
	"assigment_3/Entities"
	"assigment_3/Handler"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

func TestTimelineConcurrency(t *testing.T) {
	
	    // ✅ Set dummy env variables
    os.Setenv("DB_HOST", "localhost")
    os.Setenv("DB_PORT", "5432")
    os.Setenv("DB_USER", "postgres")        // Ganti ini
    os.Setenv("DB_PASSWORD", "15032003")        // Ganti ini
    os.Setenv("DB_NAME", "final_botcamp_backend")   // Ganti ini
    os.Setenv("DB_SSLMODE", "disable")

    // Dummy Redis untuk test
    redisi.RedisClient = redis.NewClient(&redis.Options{
        Addr: "localhost:6379",
        DB:   0,
    })

    // ✅ Init DB & Redis
	database.SetupDatabase()

database.Db.Where("id = ?", "test-user-id").Delete(&Entities.User{})
uniqueEmail := fmt.Sprintf("dummy_%s@example.com", uuid.New().String())
uniqueUsername := fmt.Sprintf("dummy_%s", uuid.New().String())

    // Setup dummy user + follow + post
    userID := "test-user-id"
    dummyUser := Entities.User{
        ID:        uuid.NewString(),
		Email:     uniqueEmail,
        Username: uniqueUsername,
    }
    if err := database.Db.Create(&dummyUser).Error; err != nil {
        t.Fatalf("❌ Failed to insert dummy user: %v", err)
    }

    follow := Entities.Follow{
		ID: uuid.NewString(),
        FollowerID:  userID,
        FollowingID: userID,
    }
    if err := database.Db.Create(&follow).Error; err != nil {
        t.Fatalf("❌ Failed to insert dummy follow: %v", err)
    }

    post := Entities.Post{
        ID: uuid.NewString(),
        UserID:    userID,
        Caption:   "Hello from load test",
        ImageURL:  "dummy.jpg",
        CreatedAt: time.Now(),
    }
    if err := database.Db.Create(&post).Error; err != nil {
        t.Fatalf("❌ Failed to insert dummy post: %v", err)
    }	
    runtime.GOMAXPROCS(runtime.NumCPU())
    redisi.RedisClient.FlushAll(redisi.Ctx) // flush Redis

    // Setup Gin server
    gin.SetMode(gin.ReleaseMode)
    router := gin.Default()
    router.GET("/api/timeline", Handler.GetTimelineHandler)
    server := httptest.NewServer(router)
    defer func() {
        // ✅ Delay sebelum server.Close untuk memastikan koneksi selesai
        time.Sleep(2 * time.Second)
        server.Close()
    }()

    // HTTP client pool (DisableKeepAlives biar koneksi tidak reused)
    client := &http.Client{
        Transport: &http.Transport{
            DisableKeepAlives: true,
        },
        Timeout: 5 * time.Second,
    }

    const totalRequests = 1000
    var wg sync.WaitGroup
    wg.Add(totalRequests)

    sem := make(chan struct{}, 50) // 🔥 Batas 50 goroutine aktif sekaligus

    for i := 0; i < totalRequests; i++ {
        go func(i int) {
            defer wg.Done()
            sem <- struct{}{} // acquire slot
            defer func() { <-sem }() // release slot

            req, err := http.NewRequest("GET", server.URL+"/api/timeline", nil)
            if err != nil {
                t.Errorf("[Request %d] Failed to create request: %v", i, err)
                return
            }

            req.Header.Set("X-User-ID", userID)

            resp, err := client.Do(req)
            if err != nil {
                t.Logf("[Request %d] Failed: %v", i, err)
                return
            }
            defer resp.Body.Close()

            if resp.StatusCode != http.StatusOK {
                t.Logf("[Request %d] Unexpected status: %d", i, resp.StatusCode)
            }
        }(i)
    }

    wg.Wait()
    t.Logf("✅ Completed %d concurrent requests", totalRequests)
}

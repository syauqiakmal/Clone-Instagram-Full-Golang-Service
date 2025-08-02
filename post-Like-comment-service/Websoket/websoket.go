package Websocket

import (
	redis "assigment_3/Database/Redis"
	logger "assigment_3/Log"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

var (
    upgrader    = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool { return true }, // Allow all origins
    }

    Connections = make(map[string]*websocket.Conn) 
    connMutex   sync.RWMutex
)

// HandleWebSocket handles WebSocket connections from clients
func HandleWebSocket(c *gin.Context) {
    userID := c.Param("user_id")
    ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        logger.Error("❌ Failed to upgrade to WebSocket",
            zap.String("user_id", userID),
            zap.Error(err),
        )
        return
    }
    defer ws.Close()

    // Store connection
    connMutex.Lock()
    Connections[userID] = ws
    connMutex.Unlock()

    // Cache user online in Redis
    redis.SetUserOnline(userID)
    logger.Info("🔗 User connected",
        zap.String("user_id", userID),
    )

    // Listen for incoming messages (keep alive)
    for {
        _, _, err := ws.ReadMessage()
        if err != nil {
            logger.Warn("🔌 User disconnected",
                zap.String("user_id", userID),
                zap.Error(err),
            )

            // Remove connection from map
            connMutex.Lock()
            delete(Connections, userID)
            connMutex.Unlock()

            // Set user offline in Redis
            redis.SetUserOffline(userID)
            break
        }
    }
}

// SendToUser sends a notification message to a specific user via WebSocket
func SendToUser(userID string, message []byte) {
    connMutex.RLock()
    ws, ok := Connections[userID]
    connMutex.RUnlock()

    if ok {
        err := ws.WriteMessage(websocket.TextMessage, message)
        if err != nil {
            logger.Error("❌ Failed to send message",
                zap.String("user_id", userID),
                zap.Error(err),
            )
        } else {
            logger.Info("📤 Sent message to user",
                zap.String("user_id", userID),
                zap.ByteString("message", message),
            )
        }
    } else {
        logger.Warn("⚠️ User not connected",
            zap.String("user_id", userID),
        )
    }
}

package monitor

import (
	Websocket "assigment_3/Websoket"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupMonitoring(r *gin.Engine) {
    r.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"status": "ok"})
    })
    r.GET("/metrics", func(c *gin.Context) {
        c.String(http.StatusOK, "active_connections: %d\n", len(Websocket.Connections))
    })
}

package rabitma

import (
	logger "assigment_3/Log"
	Websocket "assigment_3/Websoket"
	"encoding/json"
	"log"
	"os"

	"github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)
var(RedisClient *redis.Client)
var RabbitMQConn *amqp091.Connection
var RabbitMQChannel *amqp091.Channel

func SetupRabbitMQ() {
	 rabbitURL := os.Getenv("RABBITMQ_URL")
    if rabbitURL == "" {
        rabbitURL = "amqp://guest:guest@localhost:5672/"
    }
	var err error
	RabbitMQConn, err = amqp091.Dial(rabbitURL)
	if err != nil {
		logger.Fatal("Failed to connect to RabbitMQ: ", zap.Error(err))
	}
	logger.Info("✅ Connected to RabbitMQ")

	RabbitMQChannel, err = RabbitMQConn.Channel()
	if err != nil {
		logger.Fatal("Failed to open RabbitMQ channel: ", zap.Error(err))
	}

	err = RabbitMQChannel.ExchangeDeclare(
		"notification.exchange", "topic", true, false, false, false, nil,
	)
	if err != nil {
		logger.Fatal("Failed to declare exchange: ", zap.Error(err))
	}

	_, err = RabbitMQChannel.QueueDeclare(
		"notification.queue", true, false, false, false, nil,
	)
	if err != nil {
		logger.Fatal("Failed to declare queue: ", zap.Error(err))
	}

	err = RabbitMQChannel.QueueBind(
		"notification.queue", "user.*.notification", "notification.exchange", false, nil,
	)
	if err != nil {
		logger.Fatal("Failed to bind queue: ", zap.Error(err))
	}
}

func StartConsumer() {
    msgs, err := RabbitMQChannel.Consume(
        "notification.queue", // Queue name
        "",                   // Consumer tag (empty = auto)
        true,                 // Auto-ack
        false,                // Exclusive
        false,                // No-local
        false,                // No-wait
        nil,                  // Args
    )
    if err != nil {
        logger.Fatal("❌ Failed to start RabbitMQ consumer",
            zap.Error(err),
        )
        return
    }

    logger.Info("📥 Waiting for notifications from RabbitMQ...")

    for msg := range msgs {
        logger.Info("📨 Received message from RabbitMQ",
            zap.ByteString("body", msg.Body),
        )

        // Parse JSON message
        var notif map[string]interface{}
        if err := json.Unmarshal(msg.Body, &notif); err != nil {
            logger.Error("❌ Failed to parse RabbitMQ message",
                zap.Error(err),
            )
            continue
        }

        // Extract user_id target
        data, ok := notif["data"].(map[string]interface{})
        if !ok {
            logger.Error("❌ Invalid message format: missing 'data'")
            continue
        }

        // Handle different notification types (follow, like, comment)
        var userID string
        if id, ok := data["following_id"].(string); ok {
            userID = id // For follow event
        } else if id, ok := data["post_owner_id"].(string); ok {
            userID = id // For like/comment events
        } else if id, ok := data["user_id"].(string); ok {
            userID = id // Fallback
        }

        if userID == "" {
            logger.Error("❌ Target user_id not found in notification data")
            continue
        }

        logger.Info("📤 Sending notification to WebSocket",
            zap.String("target_user_id", userID),
        )

        // Send message to WebSocket if user is connected
        Websocket.SendToUser(userID, msg.Body)
    }
}

func CloseRabbitMQ() {
    if RabbitMQChannel != nil {
        RabbitMQChannel.Close()
    }
    if RabbitMQConn != nil {
        RabbitMQConn.Close()
    }
    log.Println("RabbitMQ connection closed")
}
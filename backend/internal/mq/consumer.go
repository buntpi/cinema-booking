package mq

import (
	"cinema-backend/internal/models"
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
)

func StartAuditLogConsumer(db *mongo.Database, rdb *redis.Client) {
	go func() {
		log.Println("audit log consumer started")

		sub := rdb.Subscribe(context.Background(), "booking-events")
		ch := sub.Channel()

		for msg := range ch {
			var event BookingEvent

			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				log.Println("invalid booking event:", err)
				continue
			}

			logEntry := models.AuditLog{
				ID:        uuid.New().String(),
				Event:     event.Event,
				UserID:    event.UserID,
				Username:  event.Username,
				BookingID: event.BookingID,
				ShowID:    event.ShowID,
				SeatID:    event.SeatID,
				Message:   event.Message,
				CreatedAt: time.Now(),
			}

			_, err := db.Collection("audit_logs").InsertOne(context.Background(), logEntry)
			if err != nil {
				log.Println("failed to insert audit log:", err)
				continue
			}

			log.Println("audit log saved:", event.Event)
		}
	}()
}

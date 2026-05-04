package worker

import (
	"cinema-backend/internal/models"
	"cinema-backend/internal/mq"
	"cinema-backend/internal/ws"

	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func StartTimeoutWorker(
	db *mongo.Database,
	rdb *redis.Client,
	hub *ws.Hub,
	interval time.Duration,
) {
	go func() {
		for {
			ctx := context.Background()

			cursor, err := db.Collection("bookings").Find(ctx, bson.M{
				"status": "PENDING",
				"expires_at": bson.M{
					"$lt": time.Now(),
				},
			})
			if err != nil {
				log.Println("timeout worker find error:", err)
				time.Sleep(interval)
				continue
			}

			var bookings []models.Booking
			if err := cursor.All(ctx, &bookings); err != nil {
				log.Println("timeout worker decode error:", err)
				time.Sleep(interval)
				continue
			}

			for _, booking := range bookings {
				lockKey := fmt.Sprintf("lock:%s:%s", booking.ShowID, booking.SeatID)

				_ = rdb.Del(ctx, lockKey).Err()

				_, err := db.Collection("bookings").UpdateOne(
					ctx,
					bson.M{
						"_id":    booking.ID,
						"status": "PENDING",
					},
					bson.M{
						"$set": bson.M{
							"status":     "TIMEOUT",
							"updated_at": time.Now(),
						},
					},
				)

				if err != nil {
					log.Println("timeout worker update error:", err)
					continue
				}
				_ = mq.PublishBookingEvent(ctx, rdb, mq.BookingEvent{
					Event:     "BOOKING_TIMEOUT",
					UserID:    booking.UserID,
					Username:  booking.Username,
					BookingID: booking.ID,
					ShowID:    booking.ShowID,
					SeatID:    booking.SeatID,
					Message:   "booking expired by timeout worker",
				})

				_ = mq.PublishBookingEvent(ctx, rdb, mq.BookingEvent{
					Event:     "SEAT_RELEASED",
					UserID:    booking.UserID,
					Username:  booking.Username,
					BookingID: booking.ID,
					ShowID:    booking.ShowID,
					SeatID:    booking.SeatID,
					Message:   "seat released after timeout",
				})
				log.Println("booking timeout:", booking.ID)

				hub.Broadcast <- ws.Event{
					Type:   "SEAT_UPDATED",
					ShowID: booking.ShowID,
					SeatID: booking.SeatID,
					Status: "AVAILABLE",
				}
			}

			time.Sleep(interval)
		}
	}()
}

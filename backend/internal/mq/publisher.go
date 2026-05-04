package mq

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type BookingEvent struct {
	Event     string `json:"event"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	BookingID string `json:"booking_id"`
	ShowID    string `json:"show_id"`
	SeatID    string `json:"seat_id"`
	Message   string `json:"message"`
}

func PublishBookingEvent(ctx context.Context, rdb *redis.Client, event BookingEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	return rdb.Publish(ctx, "booking-events", data).Err()
}

package models

import "time"

type AuditLog struct {
	ID        string    `bson:"_id" json:"id"`
	Event     string    `bson:"event" json:"event"`
	UserID    string    `bson:"user_id" json:"user_id"`
	Username  string    `bson:"username" json:"username"`
	BookingID string    `bson:"booking_id" json:"booking_id"`
	ShowID    string    `bson:"show_id" json:"show_id"`
	SeatID    string    `bson:"seat_id" json:"seat_id"`
	Message   string    `bson:"message" json:"message"`
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}

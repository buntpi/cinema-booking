package models

import "time"

type Booking struct {
	ID        string    `bson:"_id" json:"id"`
	ShowID    string    `bson:"show_id" json:"show_id"`
	SeatID    string    `bson:"seat_id" json:"seat_id"`
	UserID    string    `bson:"user_id" json:"user_id"`
	Username  string    `bson:"username" json:"username"`
	Status    string    `bson:"status" json:"status"` // PENDING PAID TIMEOUT
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	ExpiresAt time.Time `bson:"expires_at" json:"expires_at"`
}

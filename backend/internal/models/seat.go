package models

type SeatStatus string

const (
	SeatAvailable SeatStatus = "AVAILABLE"
	SeatLocked    SeatStatus = "LOCKED"
	SeatBooked    SeatStatus = "BOOKED"
)

type Seat struct {
	ID     string     `bson:"_id" json:"id"`
	ShowID string     `bson:"show_id" json:"show_id"`
	Row    string     `bson:"row" json:"row"`
	Number int        `bson:"number" json:"number"`
	Status SeatStatus `bson:"status" json:"status"`
}

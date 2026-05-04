package handlers

import (
	"cinema-backend/internal/models"
	"cinema-backend/internal/mq"
	"cinema-backend/internal/ws"
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"

	"fmt"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type SeatHandler struct {
	DB      *mongo.Database
	Redis   *redis.Client
	Hub     *ws.Hub
	LockTTL time.Duration
}

func NewSeatHandler(
	db *mongo.Database,
	rdb *redis.Client,
	hub *ws.Hub,
	ttl time.Duration,
) *SeatHandler {
	return &SeatHandler{
		DB:      db,
		Redis:   rdb,
		Hub:     hub,
		LockTTL: ttl,
	}
}

func (h *SeatHandler) SeedSeats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	collection := h.DB.Collection("seats")

	// clear old mock seats
	_, err := collection.DeleteMany(ctx, bson.M{"show_id": "show_1"})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clear seats"})
		return
	}

	var seats []interface{}

	rows := []string{"A", "B", "C"}

	for _, row := range rows {
		for i := 1; i <= 10; i++ {
			seatID := row + string(rune('0'+i))

			if i == 10 {
				seatID = row + "10"
			}

			seats = append(seats, models.Seat{
				ID:     seatID,
				ShowID: "show_1",
				Row:    row,
				Number: i,
				Status: models.SeatAvailable,
			})
		}
	}

	_, err = collection.InsertMany(ctx, seats)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to seed seats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "seats seeded",
		"show_id": "show_1",
		"count":   len(seats),
	})
}

func (h *SeatHandler) GetSeats(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()

	showID := c.Param("showId")

	collection := h.DB.Collection("seats")

	cursor, err := collection.Find(ctx, bson.M{"show_id": showID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get seats"})
		return
	}
	defer cursor.Close(ctx)

	var seats []models.Seat
	if err := cursor.All(ctx, &seats); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to decode seats"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"show_id": showID,
		"seats":   seats,
	})
}

func (h *SeatHandler) LockSeat(c *gin.Context) {
	ctx := c.Request.Context()

	showID := c.Param("showId")
	seatID := c.Param("seatId")

	userID := c.GetHeader("X-User-ID")
	username := c.GetHeader("X-Username")

	if userID == "" {
		userID = "anonymous"
	}
	if username == "" {
		username = "Guest"
	}

	lockKey := fmt.Sprintf("lock:%s:%s", showID, seatID)

	var seat models.Seat

	err := h.DB.Collection("seats").FindOne(ctx, bson.M{
		"_id":     seatID,
		"show_id": showID,
	}).Decode(&seat)

	if err != nil {
		c.JSON(404, gin.H{"error": "seat not found"})
		return
	}

	if seat.Status == models.SeatBooked {
		c.JSON(409, gin.H{"error": "seat already booked"})
		return
	}

	ok, err := h.Redis.SetNX(ctx, lockKey, userID, h.LockTTL).Result()
	if err != nil {
		c.JSON(500, gin.H{"error": "redis error"})
		return
	}

	if !ok {
		_ = mq.PublishBookingEvent(ctx, h.Redis, mq.BookingEvent{
			Event:    "LOCK_FAILED",
			UserID:   userID,
			Username: username,
			ShowID:   showID,
			SeatID:   seatID,
			Message:  "seat already locked",
		})
		c.JSON(409, gin.H{
			"error": "seat already locked",
		})
		return
	}

	booking := models.Booking{
		ID:        uuid.New().String(),
		ShowID:    showID,
		SeatID:    seatID,
		UserID:    userID,
		Username:  username,
		Status:    "PENDING",
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(h.LockTTL),
	}

	_, err = h.DB.Collection("bookings").InsertOne(ctx, booking)
	if err != nil {
		c.JSON(500, gin.H{"error": "booking insert fail"})
		return
	}

	h.Hub.Broadcast <- ws.Event{
		Type:   "SEAT_UPDATED",
		ShowID: showID,
		SeatID: seatID,
		Status: string(models.SeatLocked),
	}

	c.JSON(200, gin.H{
		"message": "seat locked",
		"booking": booking,
	})
}

func (h *SeatHandler) PayBooking(c *gin.Context) {
	ctx := c.Request.Context()

	bookingID := c.Param("bookingId")

	var booking models.Booking

	err := h.DB.Collection("bookings").
		FindOne(ctx, bson.M{"_id": bookingID}).
		Decode(&booking)

	if err != nil {
		c.JSON(404, gin.H{"error": "booking not found"})
		return
	}

	lockKey := fmt.Sprintf("lock:%s:%s", booking.ShowID, booking.SeatID)

	exists, _ := h.Redis.Exists(ctx, lockKey).Result()

	if exists == 0 {
		c.JSON(400, gin.H{"error": "lock expired"})
		return
	}

	// seat -> BOOKED
	_, err = h.DB.Collection("seats").UpdateOne(
		ctx,
		bson.M{
			"_id":     booking.SeatID,
			"show_id": booking.ShowID,
		},
		bson.M{
			"$set": bson.M{
				"status": models.SeatBooked,
			},
		},
	)

	if err != nil {
		c.JSON(500, gin.H{"error": "seat update fail"})
		return
	}

	// booking -> PAID
	_, _ = h.DB.Collection("bookings").UpdateOne(
		ctx,
		bson.M{"_id": bookingID},
		bson.M{
			"$set": bson.M{
				"status": "PAID",
			},
		},
	)

	h.Redis.Del(ctx, lockKey)

	h.Hub.Broadcast <- ws.Event{
		Type:   "SEAT_UPDATED",
		ShowID: booking.ShowID,
		SeatID: booking.SeatID,
		Status: string(models.SeatBooked),
	}

	_ = mq.PublishBookingEvent(ctx, h.Redis, mq.BookingEvent{
		Event:     "BOOKING_SUCCESS",
		UserID:    booking.UserID,
		Username:  booking.Username,
		BookingID: booking.ID,
		ShowID:    booking.ShowID,
		SeatID:    booking.SeatID,
		Message:   "booking payment success",
	})

	c.JSON(200, gin.H{
		"message": "booking success",
	})
}

func (h *SeatHandler) GetBookings(c *gin.Context) {
	ctx := c.Request.Context()

	status := c.Query("status")

	filter := bson.M{}
	if status != "" {
		filter["status"] = status
	}

	cursor, err := h.DB.Collection("bookings").Find(ctx, filter)
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to get bookings"})
		return
	}
	defer cursor.Close(ctx)

	var bookings []models.Booking
	if err := cursor.All(ctx, &bookings); err != nil {
		c.JSON(500, gin.H{"error": "failed to decode bookings"})
		return
	}

	c.JSON(200, gin.H{
		"bookings": bookings,
	})
}

func (h *SeatHandler) GetAuditLogs(c *gin.Context) {
	ctx := c.Request.Context()

	cursor, err := h.DB.Collection("audit_logs").Find(ctx, bson.M{})
	if err != nil {
		c.JSON(500, gin.H{"error": "failed to get audit logs"})
		return
	}
	defer cursor.Close(ctx)

	var logs []models.AuditLog
	if err := cursor.All(ctx, &logs); err != nil {
		c.JSON(500, gin.H{"error": "failed to decode audit logs"})
		return
	}

	c.JSON(200, gin.H{
		"logs": logs,
	})
}

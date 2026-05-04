package main

import (
	"cinema-backend/internal/config"
	"cinema-backend/internal/db"
	"cinema-backend/internal/handlers"
	"cinema-backend/internal/middleware"
	"cinema-backend/internal/mq"
	"cinema-backend/internal/worker"
	"cinema-backend/internal/ws"
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	mongoClient, err := db.ConnectMongo(cfg.MongoURI)
	if err != nil {
		log.Fatal("MongoDB connection failed: ", err)
	}

	redisClient, err := db.ConnectRedis(cfg.RedisAddr)
	if err != nil {
		log.Fatal("Redis connection failed: ", err)
	}

	database := mongoClient.Database(cfg.MongoDB)
	mq.StartAuditLogConsumer(database, redisClient)

	hub := ws.NewHub()
	go hub.Run()

	workerInterval := time.Duration(cfg.WorkerIntervalSeconds) * time.Second

	worker.StartTimeoutWorker(
		database,
		redisClient,
		hub,
		workerInterval,
	)

	lockTTL := time.Duration(cfg.LockTTLSeconds) * time.Second

	seatHandler := handlers.NewSeatHandler(
		database,
		redisClient,
		hub,
		lockTTL,
	)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{cfg.FrontendURL},
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
			"X-User-ID",
			"X-Username",
			"X-Role",
		},
		AllowCredentials: true,
	}))

	r.GET("/ws", hub.HandleWS)
	r.GET("/health", func(c *gin.Context) {
		mongoStatus := "connected"
		redisStatus := "connected"

		if err := mongoClient.Ping(c.Request.Context(), nil); err != nil {
			mongoStatus = "disconnected"
		}

		if err := redisClient.Ping(c.Request.Context()).Err(); err != nil {
			redisStatus = "disconnected"
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"mongo":  mongoStatus,
			"redis":  redisStatus,
		})
	})

	r.POST("/dev/seed-seats", seatHandler.SeedSeats)
	r.GET("/shows/:showId/seats", seatHandler.GetSeats)
	r.POST("/shows/:showId/seats/:seatId/lock", seatHandler.LockSeat)
	r.POST("/bookings/:bookingId/pay", seatHandler.PayBooking)

	admin := r.Group("/admin")
	admin.Use(middleware.RequireAdmin())
	admin.GET("/bookings", seatHandler.GetBookings)
	admin.GET("/audit-logs", seatHandler.GetAuditLogs)

	r.Run(":" + cfg.Port)
}

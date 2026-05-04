# cinema-booking
```txt
1. System Architecture Diagram
                ┌──────────────────────┐
                │     Vue Frontend     │
                │  (Firebase Auth)     │
                └─────────┬────────────┘
                          │ HTTP / WS
                          ▼
                ┌──────────────────────┐
                │     Go Backend       │
                │       (Gin)          │
                └─────────┬────────────┘
                          │
        ┌─────────────────┼──────────────────┐
        ▼                 ▼                  ▼
┌──────────────┐  ┌──────────────┐   ┌──────────────┐
│   MongoDB    │  │    Redis     │   │ WebSocket Hub│
│ (Bookings)   │  │ (Lock + MQ)  │   │  Realtime    │
└──────────────┘  └──────┬───────┘   └──────────────┘
                          │
                          ▼
                ┌──────────────────────┐
                │   Background Worker  │
                │ (Timeout Processor)  │
                └──────────────────────┘

2. Tech Stack Overview
Frontend
  - Vue 3
  - Axios
  - Firebase Authentication (Google Login)
Backend
  - Go (Golang)
  - Gin Framework
Database
  - MongoDB (Bookings, Seats, Audit Logs)
Infrastructure
  - Redis (Distributed Lock + Pub/Sub MQ)
  - Docker & Docker Compose
Realtime
  - WebSocket

3. Booking Flow
  1. User logs in using Google (Firebase Auth)
  2. User selects a seat
  3. Backend checks seat availability in MongoDB
  4. Backend creates Redis lock
  5. If lock succeeds:
      Create booking with status PENDING
      Broadcast LOCKED via WebSocket
  6.1 If user pays:
      Update booking → PAID
      Update seat → BOOKED
      Remove Redis lock
      Broadcast BOOKED
  6.2 If user does not pay:
      Worker detects expired booking
      Update booking → TIMEOUT
      Release lock
      Broadcast AVAILABLE
     
4. Redis Lock Strategy
    Each seat has a unique lock key:
      lock:{showId}:{seatId}
    Redis command:
      SET key value NX EX TTL
    Meaning:
      NX → only set if not exists
      EX TTL → auto expire
    This ensures:
      No double booking
      Distributed safety across instances
   
5. Message Queue
    Channel:
      booking-events
    Used for:
      Booking success event
      Booking timeout event
      Seat released event
      Lock failed event
    Flow:
      Producer (API / Worker)
              ↓
      Redis Pub/Sub
              ↓
      Consumer
              ↓
      MongoDB (audit_logs)
      
6. How to Run
  1. Setup environment
    cp .env.example .env
  2. Run system
    docker compose up --build
  3. Access
    Frontend: http://localhost:5173
    Backend:  http://localhost:8080
  4. Seed data
    curl -X POST http://localhost:8080/dev/seed-seats
  addition
    MongoDB
      docker exec -it cinema-mongo mongosh
      use cinema
      db.bookings.find().pretty()
      db.audit_logs.find().pretty()
    Redis
      docker exec -it cinema-redis redis-cli
      SUBSCRIBE booking-events

7. Assumptions & Trade-offs
    Assumptions
      Single show (show_1) for demo simplicity
      Payment is mocked
      Firebase used for authentication only (frontend)
    Trade-offs
      Admin auth is simplified via header (X-Role)
      No backend token verification (for demo speed)
```

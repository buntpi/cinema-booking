package ws

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Event struct {
	Type   string `json:"type"`
	ShowID string `json:"show_id"`
	SeatID string `json:"seat_id"`
	Status string `json:"status"`
}

type Hub struct {
	clients   map[*websocket.Conn]bool
	Broadcast chan Event
}

func NewHub() *Hub {
	return &Hub{
		clients:   make(map[*websocket.Conn]bool),
		Broadcast: make(chan Event),
	}
}

func (h *Hub) Run() {
	for event := range h.Broadcast {
		data, _ := json.Marshal(event)

		for client := range h.clients {
			err := client.WriteMessage(websocket.TextMessage, data)
			if err != nil {
				client.Close()
				delete(h.clients, client)
			}
		}
	}
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func (h *Hub) HandleWS(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("ws upgrade error:", err)
		return
	}

	h.clients[conn] = true
	log.Println("ws client connected")

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			delete(h.clients, conn)
			conn.Close()
			log.Println("ws client disconnected")
			break
		}
	}
}

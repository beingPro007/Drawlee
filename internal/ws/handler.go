package ws

import (
	"net/http"
	"strings"

	"drawly/internal/game"

	"github.com/gorilla/websocket"
	"log/slog"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// in production you'd check the origin header
		// for now allow all origins during development
		return true
	},
}

type Handler struct {
	hub *game.Hub
}

func NewHandler(hub *game.Hub) *Handler {
	return &Handler{hub: hub}
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	// read room ID and player info from query params
	// URL will look like: /ws?room=ABC123&name=Alice&id=some-unique-id
	roomID     := r.URL.Query().Get("room")
	playerName := r.URL.Query().Get("name")
	playerID   := r.URL.Query().Get("id")

	// validate query params
	if roomID == "" || playerName == "" || playerID == "" {
		http.Error(w, "missing room, name, or id", http.StatusBadRequest)
		return
	}

	playerName = strings.TrimSpace(playerName)
	if len(playerName) < 1 || len(playerName) > 20 {
		http.Error(w, "name must be between 1 and 20 characters", http.StatusBadRequest)
		return
	}

	// upgrade the HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("failed to upgrade connection", "err", err)
		return
	}

	// join the room through the hub
	room, player, err := h.hub.JoinRoom(roomID, playerID, playerName)
	if err != nil {
		slog.Warn("failed to join room", "room", roomID, "player", playerName, "err", err)
		conn.WriteMessage(
			websocket.CloseMessage,
			websocket.FormatCloseMessage(websocket.CloseNormalClosure, err.Error()),
		)
		conn.Close()
		return
	}

	// create the client and start its goroutines
	client := NewClient(playerID, playerName, conn, room, player, h.hub)
	client.Run()

	slog.Info("client connected", "room", roomID, "player", playerName)
}
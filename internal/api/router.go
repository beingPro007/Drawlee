package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"drawly/internal/game"
	"drawly/internal/ws"
)

type Router struct {
	hub     *game.Hub
	handler *ws.Handler
}

func NewRouter(hub *game.Hub) *Router {
	wsHandler := ws.NewHandler(hub)
	return &Router{
		hub:     hub,
		handler: wsHandler,
	}
}

func (ro *Router) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/ws", ro.handler.ServeWS)
	mux.HandleFunc("/api/rooms", ro.handleRooms)
	mux.HandleFunc("/health", ro.handleHealth)
	mux.HandleFunc("/", ro.handleIndex)
}

// POST /api/rooms  — create a new room
// GET  /api/rooms  — list all rooms
func (ro *Router) handleRooms(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodPost:
		ro.createRoom(w, r)

	case http.MethodGet:
		ro.listRooms(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (ro *Router) createRoom(w http.ResponseWriter, r *http.Request) {
	room, err := ro.hub.CreateRoom()
	if err != nil {
		slog.Error("failed to create room", "err", err)
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"id": room.ID,
	})
}

func (ro *Router) listRooms(w http.ResponseWriter, r *http.Request) {
	rooms := ro.hub.ListRooms()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"rooms": rooms,
		"count": len(rooms),
	})
}

func (ro *Router) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"rooms":  ro.hub.RoomCount(),
	})
}

func (ro *Router) handleIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "frontend/index.html")
}
package game

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"sync"
	"time"
)

const roomIDChars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func generateRoomID() string {
	b := make([]byte, 6)
	for i := range b {
		b[i] = roomIDChars[rand.Intn(len(roomIDChars))]
	}
	return string(b)
}

type Hub struct {
	rooms       map[string]*Room
	mu          sync.RWMutex
	maxRooms    int
	roundTime   int
	gracePeriod int
}

func NewHub(maxRooms int, roundTime int, gracePeriod int) *Hub {
	return &Hub{
		rooms:       make(map[string]*Room),
		maxRooms:    maxRooms,
		roundTime:   roundTime,
		gracePeriod: gracePeriod,
	}
}

func (h *Hub) CreateRoom() (*Room, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if len(h.rooms) >= h.maxRooms {
		return nil, fmt.Errorf("server is full, max rooms reached")
	}

	id := generateRoomID()

	// make sure the ID is unique
	for {
		if _, exists := h.rooms[id]; !exists {
			break
		}
		id = generateRoomID()
	}

	room := NewRoom(id, h.roundTime, h.gracePeriod)
	h.rooms[id] = room

	// start the room's event loop in its own goroutine
	go room.Run()

	slog.Info("room created", "room", id)
	return room, nil
}

func (h *Hub) GetRoom(id string) (*Room, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	room, exists := h.rooms[id]
	return room, exists
}

func (h *Hub) DeleteRoom(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.rooms, id)
	slog.Info("room deleted", "room", id)
}

func (h *Hub) RoomCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.rooms)
}

type RoomInfo struct {
	ID          string    `json:"id"`
	PlayerCount int       `json:"player_count"`
	Phase       GamePhase `json:"phase"`
}

func (h *Hub) ListRooms() []RoomInfo {
	h.mu.RLock()
	defer h.mu.RUnlock()

	list := []RoomInfo{}
	for _, room := range h.rooms {
		room.mu.RLock()
		info := RoomInfo{
			ID:          room.ID,
			PlayerCount: len(room.Players),
			Phase:       room.Phase,
		}
		room.mu.RUnlock()

		list = append(list, info)
	}
	return list
}

func (h *Hub) JoinRoom(roomID string, playerID string, playerName string) (*Room, *Player, error) {
	room, exists := h.GetRoom(roomID)
	if !exists {
		return nil, nil, fmt.Errorf("room %s not found", roomID)
	}

	room.mu.RLock()
	existingPlayer, isReconnecting := room.Players[playerID]
	room.mu.RUnlock()

	if isReconnecting {
		room.Events <- RoomEvent{
			Type:     EventPlayerReconnect,
			PlayerID: playerID,
		}
		return room, existingPlayer, nil
	}

	// create the player HERE before sending the event
	// so the client has a valid player with a SendChan immediately
	player := NewPlayer(playerID, playerName)

	room.mu.Lock()
	room.Players[playerID] = player
	room.PlayerOrder = append(room.PlayerOrder, playerID)
	room.mu.Unlock()

	// tell the room a player joined so it can handle game logic
	data, err := json.Marshal(map[string]string{"name": playerName})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to encode player data: %w", err)
	}

	room.Events <- RoomEvent{
		Type:     EventPlayerJoin,
		PlayerID: playerID,
		Data:     data,
	}

	return room, player, nil
}

func (h *Hub) StartCleanup() {
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			h.cleanup()
		}
	}()
}

func (h *Hub) cleanup() {
	h.mu.Lock()
	defer h.mu.Unlock()

	for id, room := range h.rooms {
		room.mu.RLock()
		playerCount := len(room.Players)
		phase := room.Phase
		room.mu.RUnlock()

		isEmpty := playerCount == 0
		isOver := phase == PhaseGameOver
		isOldEnough := time.Since(room.CreatedAt) > 1*time.Minute

		if (isEmpty || isOver) && isOldEnough {
			delete(h.rooms, id)
			slog.Info("room cleaned up", "room", id, "reason", map[bool]string{
				true: "empty",
			}[isEmpty])
		}
	}
}

package game

import "time"

type PlayerStatus string

const (
	StatusConnected    PlayerStatus = "connected"
	StatusDisconnected PlayerStatus = "disconnected"
	StatusRemoved      PlayerStatus = "removed"
)

type Player struct {
	ID             string
	Name           string
	Score          int
	IsDrawing      bool
	HasGuessed     bool
	Status         PlayerStatus
	DisconnectedAt time.Time
	SendChan       chan []byte
}

func NewPlayer(id string, name string) *Player {
	return &Player{
		ID:       id,
		Name:     name,
		Score:    0,
		Status:   StatusConnected,
		SendChan: make(chan []byte, 256),
	}
}

func (p *Player) AddScore(points int) {
	p.Score += points
}

func (p *Player) Disconnect() {
	p.Status = StatusDisconnected
	p.DisconnectedAt = time.Now()
}

func (p *Player) Reconnect() {
	p.Status = StatusConnected
	p.DisconnectedAt = time.Time{}
}

func (p *Player) IsExpired(gracePeriod int) bool {
	if p.Status != StatusDisconnected {
		return false
	}
	elapsed := time.Since(p.DisconnectedAt).Seconds()
	return elapsed > float64(gracePeriod)
}

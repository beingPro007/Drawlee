package game

// Hold the list of players
// Know the current game phase
// Know the current word
// Run the round timer
// Process incoming events from players
// Broadcast outgoing messages to players
// Handle disconnections and reconnections
// Advance through the game loop

import (
	"drawly/pkg/words"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"
)

type Room struct {
	ID          string
	Phase       GamePhase
	Players     map[string]*Player
	PlayerOrder []string
	DrawerIndex int
	CurrentWord string
	WordChoices []string
	Round       int
	MaxRounds   int
	TimeLeft    int
	RoundTime   int
	GracePeriod int
	CanvasLog   [][]byte
	Events      chan RoomEvent
	mu          sync.RWMutex
	CreatedAt   time.Time
}

type RoomEventType string

const (
	EventPlayerJoin      RoomEventType = "player_join"
	EventPlayerLeave     RoomEventType = "player_leave"
	EventPlayerReconnect RoomEventType = "player_reconnect"
	EventGuess           RoomEventType = "guess"
	EventDraw            RoomEventType = "draw"
	EventWordChosen      RoomEventType = "word_chosen"
	EventTimerTick       RoomEventType = "timer_tick"
	EventForceEnd        RoomEventType = "force_end"
)

type RoomEvent struct {
	Type     RoomEventType
	PlayerID string
	Data     []byte
}

type Message struct {
	Type    MessageType `json:"type"`
	Payload interface{} `json:"payload"`
}

func encodeMessage(msgType MessageType, payload interface{}) []byte {
	msg := Message{Type: msgType, Payload: payload}
	data, err := json.Marshal(msg)
	if err != nil {
		slog.Error("failed to encode message", "type", msgType, "err", err)
		return nil
	}
	return data
}

func NewRoom(id string, roundTime int, gracePeriod int) *Room {
	return &Room{
		ID:          id,
		Phase:       PhaseWaiting,
		Players:     make(map[string]*Player),
		PlayerOrder: []string{},
		DrawerIndex: 0,
		Round:       0,
		MaxRounds:   3,
		RoundTime:   roundTime,
		GracePeriod: gracePeriod,
		CanvasLog:   [][]byte{},
		Events:      make(chan RoomEvent, 256),
		CreatedAt:   time.Now(),
	}
}

func (r *Room) getDrawer() *Player {
	if len(r.PlayerOrder) == 0 {
		return nil
	}
	id := r.PlayerOrder[r.DrawerIndex]
	return r.Players[id]
}

func (r *Room) connectedPlayerCount() int {
	count := 0
	for _, p := range r.Players {
		if p.Status == StatusConnected {
			count++
		}
	}
	return count
}

func (r *Room) broadcast(data []byte, excludeID string) {
	for _, p := range r.Players {
		if p.ID == excludeID || p.Status != StatusConnected {
			continue
		}
		select {
		case p.SendChan <- data:
		default:
			slog.Warn("send channel full, dropping client", "player", p.ID)
			p.Status = StatusDisconnected
		}
	}
}

func (r *Room) sendTo(playerID string, data []byte) {
	p, exists := r.Players[playerID]
	if !exists || p.Status != StatusConnected {
		return
	}
	select {
	case p.SendChan <- data:
	default:
		slog.Warn("send channel full, dropping client", "player", p.ID)
		p.Status = StatusDisconnected
	}
}

func (r *Room) onPlayerJoin(playerID string, data []byte) {
	player, exists := r.Players[playerID]
	if !exists {
		return
	}

	slog.Info("player joined", "room", r.ID, "player", player.Name)

	msg := encodeMessage(MsgPlayerJoin, map[string]string{
		"id":   playerID,
		"name": player.Name,
	})
	r.broadcast(msg, playerID)

	if r.Phase == PhaseWaiting && r.connectedPlayerCount() >= 2 {
		r.startGame()
	}
}

func (r *Room) onPlayerLeave(playerID string) {
	player, exists := r.Players[playerID]
	if !exists {
		return
	}

	player.Disconnect()
	slog.Info("player disconnected", "room", r.ID, "player", player.Name)

	msg := encodeMessage(MsgPlayerLeave, map[string]string{
		"id":   playerID,
		"name": player.Name,
	})
	r.broadcast(msg, playerID)

	// if the drawer left, end the round early
	drawer := r.getDrawer()
	if drawer != nil && drawer.ID == playerID && r.Phase == PhaseDrawing {
		r.endRound()
	}
}

func (r *Room) onPlayerReconnect(playerID string) {
	player, exists := r.Players[playerID]
	if !exists {
		return
	}

	player.Reconnect()
	slog.Info("player reconnected", "room", r.ID, "player", player.Name)

	r.sendStateSyncTo(playerID)
}

func (r *Room) sendStateSyncTo(playerID string) {
	player := r.Players[playerID]
	if player == nil {
		return
	}

	type playerInfo struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Score     int    `json:"score"`
		IsDrawing bool   `json:"is_drawing"`
	}

	playerList := []playerInfo{}
	for _, p := range r.Players {
		playerList = append(playerList, playerInfo{
			ID:        p.ID,
			Name:      p.Name,
			Score:     p.Score,
			IsDrawing: p.IsDrawing,
		})
	}

	stateMsg := encodeMessage(MsgGameState, map[string]interface{}{
		"phase":    r.Phase,
		"round":    r.Round,
		"timeLeft": r.TimeLeft,
		"players":  playerList,
	})
	r.sendTo(playerID, stateMsg)

	for _, stroke := range r.CanvasLog {
		r.sendTo(playerID, stroke)
	}
}

func (r *Room) startGame() {
	r.Phase = PhaseStarting
	r.Round = 0

	msg := encodeMessage(MsgRoundStart, map[string]interface{}{
		"message": "Game is starting!",
	})

	r.broadcast(msg, "")

	go func() {
		time.Sleep(3 * time.Second)
		r.Events <- RoomEvent{Type: EventForceEnd}
	}()
}

func (r *Room) startRound() {
	r.Round++
	r.CanvasLog = [][]byte{}
	r.TimeLeft = r.RoundTime

	for _, p := range r.Players {
		p.IsDrawing = false
		p.HasGuessed = false
	}

	drawer := r.getDrawer()
	if drawer == nil {
		return
	}

	drawer.IsDrawing = true
	r.WordChoices = words.PickMultiple(3)
	r.Phase = PhasePickWord

	choiceMessgae := encodeMessage(MsgWordChoices, map[string]interface{}{
		"choices": r.WordChoices,
	})
	r.sendTo(drawer.ID, choiceMessgae)

	drawingMsg := encodeMessage(MsgRoundStart, map[string]interface{}{
		"round":    r.Round,
		"drawerID": drawer.ID,
		"drawer":   drawer.Name,
	})
	// broadcast to ALL players, including the drawer — the drawer needs
	// to receive drawerID so the frontend can enable drawing mode
	r.broadcast(drawingMsg, "")

	slog.Info("round started", "room", r.ID, "round", r.Round, "drawer", drawer.Name)

	// if the drawer doesn't pick a word in 15 seconds, we force it
	go func() {
		time.Sleep(15 * time.Second)
		r.Events <- RoomEvent{Type: EventForceEnd}
	}()
}

func (r *Room) endRound() {
	r.Phase = PhaseRoundEnd

	msg := encodeMessage(MsgRoundEnd, map[string]interface{}{
		"word":  r.CurrentWord,
		"round": r.Round,
	})
	r.broadcast(msg, "")

	r.DrawerIndex = (r.DrawerIndex + 1) % len(r.PlayerOrder)

	if r.DrawerIndex == 0 {
		if r.Round >= r.MaxRounds {
			r.endGame()
			return
		}
	}

	go func() {
		time.Sleep(5 * time.Second)
		r.Events <- RoomEvent{Type: EventForceEnd}
	}()
}

func (r *Room) endGame() {
	r.Phase = PhaseGameOver

	type score struct {
		Name  string `json:"name"`
		Score int    `json:"score"`
	}
	scores := []score{}
	for _, p := range r.Players {
		scores = append(scores, score{Name: p.Name, Score: p.Score})
	}

	msg := encodeMessage(MsgGameOver, map[string]interface{}{
		"scores": scores,
	})
	r.broadcast(msg, "")

	slog.Info("game over", "room", r.ID)
}

func (r *Room) handleEvent(event RoomEvent) {
	switch event.Type {

	case EventPlayerJoin:
		r.onPlayerJoin(event.PlayerID, event.Data)

	case EventPlayerLeave:
		r.onPlayerLeave(event.PlayerID)

	case EventPlayerReconnect:
		r.onPlayerReconnect(event.PlayerID)

	case EventGuess:
		r.onGuess(event.PlayerID, event.Data)

	case EventDraw:
		r.onDraw(event.PlayerID, event.Data)

	case EventWordChosen:
		r.onWordChosen(event.PlayerID, event.Data)

	case EventForceEnd:
		r.onForceEnd()
	}
}

func (r *Room) onForceEnd() {
	switch r.Phase {
	case PhaseStarting, PhaseRoundEnd:
		r.startRound()
	case PhasePickWord:
		// pick a random word if the drawer failed to pick one in time
		if len(r.WordChoices) > 0 {
			r.onWordChosen(r.PlayerOrder[r.DrawerIndex], []byte(`{"word":"`+r.WordChoices[0]+`"}`))
		}
	}
}

func (r *Room) handleTick() {

	for id, p := range r.Players {
		if p.IsExpired(r.GracePeriod) {
			slog.Info("player expired", "room", r.ID, "player", p.Name)
			delete(r.Players, id)
		}
	}

	if r.Phase != PhaseDrawing {
		return
	}

	r.TimeLeft--

	if r.TimeLeft%5 == 0 || r.TimeLeft <= 10 {
		msg := encodeMessage(MsgTimerUpdate, map[string]int{
			"timeLeft": r.TimeLeft,
		})
		r.broadcast(msg, "")
	}

	if r.TimeLeft <= 0 {
		r.endRound()
	}
}

func (r *Room) Run() {
	slog.Info("room started", "room", r.ID)

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case event := <-r.Events:
			r.mu.Lock()
			r.handleEvent(event)
			r.mu.Unlock()

		case <-ticker.C:
			r.mu.Lock()
			r.handleTick()
			r.mu.Unlock()
		}
	}
}

func normalizeText(s string) string {
	return strings.TrimSpace(strings.ToLower(s))
}

func (r *Room) onGuess(playerID string, data []byte) {
	if r.Phase != PhaseDrawing {
		return
	}

	drawer := r.getDrawer()
	if drawer != nil && drawer.ID == playerID {
		return
	}

	var payload struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return
	}

	player := r.Players[playerID]
	if player == nil {
		return
	}
	guess := normalizeText(payload.Text)
	word := normalizeText(r.CurrentWord)

	if guess == word {
		points := 50 + r.TimeLeft
		player.HasGuessed = true
		player.AddScore(points)

		msg := encodeMessage(MsgCorrectGuess, map[string]interface{}{
			"playerID": playerID,
			"name":     player.Name,
			"points":   points,
		})
		r.broadcast(msg, "")

		r.checkAllGuessed()
	} else if !player.HasGuessed {
		msg := encodeMessage(MsgChat, map[string]interface{}{
			"playerID": playerID,
			"name":     player.Name,
			"text":     payload.Text,
		})
		r.broadcast(msg, "")
	}
}

func (r *Room) checkAllGuessed() {
	drawer := r.getDrawer()
	for _, p := range r.Players {
		if p.Status != StatusConnected {
			continue
		}
		if drawer != nil && p.ID == drawer.ID {
			continue
		}
		if !p.HasGuessed {
			return // at least one guesser hasn't scored yet
		}
	}
	r.endRound()
}

func (r *Room) onDraw(playerID string, data []byte) {
	if r.Phase != PhaseDrawing {
		return
	}

	drawer := r.getDrawer()
	if drawer == nil || drawer.ID != playerID {
		return
	}

	var action struct {
		Type string `json:"type"`
	}
	_ = json.Unmarshal(data, &action)

	if action.Type == "clear" {
		r.CanvasLog = [][]byte{}
	} else {
		r.CanvasLog = append(r.CanvasLog, data)
	}

	msg := encodeMessage(MsgDraw, json.RawMessage(data))
	r.broadcast(msg, playerID)
}

func (r *Room) onWordChosen(playerID string, data []byte) {
	if r.Phase != PhasePickWord {
		return
	}

	drawer := r.getDrawer()
	if drawer == nil || drawer.ID != playerID {
		return
	}

	var payload struct {
		Word string `json:"word"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return
	}

	valid := false
	for _, w := range r.WordChoices {
		if w == payload.Word {
			valid = true
			break
		}
	}
	if !valid {
		return
	}

	r.CurrentWord = payload.Word
	r.Phase = PhaseDrawing

	r.sendTo(playerID, encodeMessage(MsgWordChosen, map[string]string{
		"word": r.CurrentWord,
	}))

	hint := words.GenerateHint(r.CurrentWord, 0)
	r.broadcast(encodeMessage(MsgWordChosen, map[string]string{
		"hint": hint,
	}), playerID)
}

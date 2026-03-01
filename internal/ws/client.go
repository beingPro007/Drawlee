package ws

import (
	"encoding/json"
	"log/slog"
	"time"

	"drawly/internal/game"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

type Client struct {
	ID       string
	Name     string
	conn     *websocket.Conn
	room     *game.Room
	player   *game.Player
	hub      *game.Hub
}

type IncomingMessage struct {
	Type    game.MessageType `json:"type"`
	Payload json.RawMessage  `json:"payload"`
}

func (c *Client) handleIncoming(rawMsg []byte) {
	var msg IncomingMessage
	if err := json.Unmarshal(rawMsg, &msg); err != nil {
		slog.Warn("invalid json from client", "player", c.ID)
		return
	}

	switch msg.Type {

	case game.MsgDraw:
		c.room.Events <- game.RoomEvent{
			Type:     game.EventDraw,
			PlayerID: c.ID,
			Data:     msg.Payload,
		}

	case game.MsgGuess:
		c.room.Events <- game.RoomEvent{
			Type:     game.EventGuess,
			PlayerID: c.ID,
			Data:     msg.Payload,
		}

	case game.MsgWordChosen:
		c.room.Events <- game.RoomEvent{
			Type:     game.EventWordChosen,
			PlayerID: c.ID,
			Data:     msg.Payload,
		}

	default:
		slog.Warn("unknown message type", "player", c.ID, "type", msg.Type)
	}
}

func (c *Client) ReadPump() {
	defer func() {
		slog.Info("client disconnected", "player", c.ID)
		c.room.Events <- game.RoomEvent{
			Type:     game.EventPlayerLeave,
			PlayerID: c.ID,
		}
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, rawMsg, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway,
				websocket.CloseAbnormalClosure,
			) {
				slog.Warn("unexpected close", "player", c.ID, "err", err)
			}
			return
		}

		c.handleIncoming(rawMsg)
	}
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)

	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case msg, ok := <-c.player.SendChan:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))

			if !ok {
				// send channel was closed
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				slog.Warn("write error", "player", c.ID, "err", err)
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))

			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				slog.Warn("ping failed", "player", c.ID, "err", err)
				return
			}
		}
	}
}

func NewClient(
	id string,
	name string,
	conn *websocket.Conn,
	room *game.Room,
	player *game.Player,
	hub *game.Hub,
) *Client {
	return &Client{
		ID:     id,
		Name:   name,
		conn:   conn,
		room:   room,
		player: player,
		hub:    hub,
	}
}

func (c *Client) Run() {
	go c.WritePump()
	go c.ReadPump()
}
package ws

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rupuin/raspcast/server/player"
)

type Player interface {
	Play(url string) error
	Pause() error
	Stop() error
	Seek(percent float64) error
	Skip(seconds float64) error
	Volume(val float64) error
	State() (player.State, <-chan struct{})
}

type clientMessage struct {
	Type    string  `json:"type"`
	URL     string  `json:"url,omitempty"`
	Percent float64 `json:"percent,omitempty"`
	Seconds float64 `json:"seconds,omitempty"`
	Value   float64 `json:"value,omitempty"`
}

type Handler struct {
	player Player
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func NewHandler(p Player) *Handler {
	return &Handler{
		player: p,
	}
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("error serving websocket", "err", err)
		return
	}
	defer conn.Close()

	clientLeft := make(chan struct{})
	go func() {
		defer close(clientLeft)
		h.readCommands(conn)
	}()

	for {
		state, changed := h.player.State()
		conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		if err := conn.WriteJSON(state); err != nil {
			return
		}

		select {
		case <-changed:
		case <-clientLeft:
			return
		}
	}
}

func (h *Handler) readCommands(conn *websocket.Conn) {
	for {
		var msg clientMessage
		if err := conn.ReadJSON(&msg); err != nil {
			slog.Info("client disconnected", "reason", err)
			return
		}

		if err := h.dispatch(msg); err != nil {
			slog.Error("run command", "type", msg.Type, "err", err)
		}

	}
}

func (h *Handler) dispatch(msg clientMessage) error {
	switch msg.Type {
	case "play":
		return h.player.Play(msg.URL)
	case "pause":
		return h.player.Pause()
	case "volume":
		return h.player.Volume(msg.Value)
	case "seek":
		return h.player.Seek(msg.Percent)
	case "skip":
		return h.player.Skip(msg.Seconds)
	case "stop":
		return h.player.Stop()
	default:
		slog.Warn("unknown message type", "type", msg.Type)
	}
	return nil
}

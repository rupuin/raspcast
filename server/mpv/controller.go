package mpv

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync/atomic"
	"time"
)

const startupTimeout time.Duration = 10 * time.Second

type Event interface{ isEvent() }
type Loading struct{}
type Loaded struct{}
type Idle struct{}
type Failed struct{ Reason string }
type Title string
type Position float64
type Duration float64
type Paused bool
type Volume float64

func (Loading) isEvent()  {}
func (Loaded) isEvent()   {}
func (Idle) isEvent()     {}
func (Failed) isEvent()   {}
func (Title) isEvent()    {}
func (Position) isEvent() {}
func (Duration) isEvent() {}
func (Paused) isEvent()   {}
func (Volume) isEvent()   {}

var observedProperties = [8]string{
	"media-title",
	"time-pos",
	"duration",
	"pause",
	"volume",
	"track-list",
	"sub-visibility",
	"idle-active",
}

type Controller struct {
	events        chan Event
	session       *session
	nextRequestID atomic.Int64
}

func Launch(ctx context.Context, socketPath string) (*Controller, error) {
	startupCtx, cancel := context.WithTimeout(ctx, startupTimeout)
	defer cancel()
	session, err := startSession(startupCtx, socketPath)
	if err != nil {
		return nil, fmt.Errorf("start mpv session: %w", err)
	}
	events := make(chan Event, 16)
	c := &Controller{
		events:  events,
		session: session,
	}

	if err := c.subscribeToProperties(observedProperties); err != nil {
		cleanupErr := c.session.close()
		return nil, errors.Join(err, cleanupErr)
	}

	return c, nil
}

func (c *Controller) Run(ctx context.Context) error {
	defer close(c.events)

	lines := c.session.lines()
	for {
		select {
		case <-ctx.Done():
			return c.session.close()
		case line, ok := <-lines:
			if !ok {
				err := c.session.close()
				return errors.Join(errors.New("mpv session ended unexpectedly"), err)
			}

			decoded, err := decodeMessage(line)
			if err != nil {
				slog.Warn("decode mpv message", "err", err)
				continue
			}

			c.handleMessage(decoded)
		}
	}
}

func (c *Controller) Events() <-chan Event {
	return c.events
}

func (c *Controller) LoadMedia(url string) error {
	return c.sendCommand([]any{"loadfile", url, "replace"})
}

func (c *Controller) Stop() error {
	return c.sendCommand([]any{"stop"})
}

func (c *Controller) TogglePause() error {
	return c.sendCommand([]any{"cycle", "pause"})
}

func (c *Controller) SetVolume(percent float64) error {
	return c.sendCommand([]any{"set_property", "volume", percent})
}

func (c *Controller) SeekToPercent(percent float64) error {
	return c.sendCommand([]any{"seek", percent, "absolute-percent"})
}

func (c *Controller) SkipSeconds(seconds float64) error {
	return c.sendCommand([]any{"seek", seconds, "relative"})
}

func (c *Controller) handleMessage(m message) {
	switch m.Event {
	// lifecycle
	case "start-file":
		c.events <- Loading{}
	case "file-loaded":
		c.events <- Loaded{}
	case "end-file":
		if m.Reason == "error" {
			c.events <- Failed{Reason: m.FileError}
		}
	// reply
	case "":
		if m.Error != "success" {
			slog.Warn("mpv reply", "request ID", m.RequestID, "err", m.Error)
		}
	// playback
	case "property-change":
		if m.Data == nil {
			return
		}
		switch m.Name {
		case "idle-active":
			var isIdle bool
			if err := json.Unmarshal(m.Data, &isIdle); err != nil {
				slog.Error("decode mpv playback idle event", "err", err)
				return
			}
			if isIdle {
				c.events <- Idle{}
			}
		case "media-title":
			emitProperty[Title](c.events, m.Data)
		case "time-pos":
			emitProperty[Position](c.events, m.Data)
		case "duration":
			emitProperty[Duration](c.events, m.Data)
		case "pause":
			emitProperty[Paused](c.events, m.Data)
		case "volume":
			emitProperty[Volume](c.events, m.Data)
		}
	default:
		slog.Debug("ignored mpv event", "event", m.Event)
	}
}

func (c *Controller) subscribeToProperties(props [8]string) error {
	for i, prop := range props {
		if err := c.sendCommand([]any{"observe_property", i + 1, prop}); err != nil {
			return fmt.Errorf("observe property %q: %w", prop, err)
		}
	}
	return nil
}

func (c *Controller) sendCommand(cmd []any) error {
	r := request{
		Command:   cmd,
		RequestID: c.nextRequestID.Add(1),
	}
	payload, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("serializing mpv request: %w", err)
	}
	if err := c.session.send(payload); err != nil {
		return fmt.Errorf("send mpv request %d: %w", r.RequestID, err)
	}
	return nil
}

func emitProperty[T Event](events chan<- Event, data json.RawMessage) {
	var prop T
	if err := json.Unmarshal(data, &prop); err != nil {
		slog.Error("decode mpv playback event", "type", fmt.Sprintf("%T", prop), "err", err)
		return
	}
	events <- prop
}

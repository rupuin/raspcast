package player

import (
	"fmt"
	"sync"

	"github.com/rupuin/raspcast/server/mpv"
)

type MpvController interface {
	LoadMedia(url string) error
	Stop() error
	TogglePause() error
	SetVolume(percent float64) error
	SeekToPercent(percent float64) error
	SkipSeconds(seconds float64) error
}

type Status string

const (
	Idle    Status = "idle"
	Loading Status = "loading"
	Loaded  Status = "loaded"
)

type CurrentMedia struct {
	URL      string  `json:"url"`
	Title    string  `json:"title"`
	Position float64 `json:"position"`
	Duration float64 `json:"duration"`
	Paused   bool    `json:"paused"`
}

type State struct {
	Status    Status       `json:"status"`
	Media     CurrentMedia `json:"media"`
	Volume    float64      `json:"volume"`
	LoadError string       `json:"loadError"`
}

type Player struct {
	mu         sync.Mutex
	ctrl       MpvController
	ctrlEvents <-chan mpv.Event
	state      State
	changed    chan struct{}
	pendingURL string
}

func New(ctrl MpvController, ctrlEvents <-chan mpv.Event) *Player {
	return &Player{
		ctrl:       ctrl,
		ctrlEvents: ctrlEvents,
		state:      State{Status: Idle},
		changed:    make(chan struct{}),
	}
}

func (p *Player) Run() {
	for event := range p.ctrlEvents {
		p.update(event)
	}
}

func (p *Player) State() (State, <-chan struct{}) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state, p.changed
}

func (p *Player) Play(url string) error {
	if url == "" {
		return fmt.Errorf("empty media url")
	}
	p.mu.Lock()
	p.pendingURL = url
	p.mu.Unlock()

	return p.ctrl.LoadMedia(url)
}

func (p *Player) Stop() error {
	return p.ctrl.Stop()
}

func (p *Player) Pause() error {
	return p.ctrl.TogglePause()
}

func (p *Player) Volume(val float64) error {
	return p.ctrl.SetVolume(val)
}

func (p *Player) Seek(percent float64) error {
	return p.ctrl.SeekToPercent(percent)
}

func (p *Player) Skip(seconds float64) error {
	return p.ctrl.SkipSeconds(seconds)
}

func (p *Player) update(event mpv.Event) {
	p.mu.Lock()
	defer p.mu.Unlock()

	switch e := event.(type) {
	case mpv.Loading:
		p.state.Status = Loading
		p.state.LoadError = ""
		p.state.Media = CurrentMedia{URL: p.pendingURL}
	case mpv.Loaded:
		p.state.Status = Loaded
	case mpv.Failed:
		p.state.Status = Idle
		p.state.LoadError = e.Reason
	case mpv.Idle:
		p.state.Status = Idle
		p.state.Media = CurrentMedia{}
	case mpv.Volume:
		p.state.Volume = float64(e)
	case mpv.Title:
		p.state.Media.Title = string(e)
	case mpv.Paused:
		p.state.Media.Paused = bool(e)
	case mpv.Position:
		p.state.Media.Position = float64(e)
	case mpv.Duration:
		p.state.Media.Duration = float64(e)
	}

	p.notifyChanged()

}

func (p *Player) notifyChanged() {
	close(p.changed)
	p.changed = make(chan struct{})
}

package player

import (
	"testing"

	"github.com/rupuin/raspcast/server/mpv"
)

type fakeController struct{ MpvController }

func (fakeController) LoadMedia(string) error { return nil }

func TestErrorStaysVisibleAfterIdle(t *testing.T) {
	player := New(&fakeController{}, nil)

	player.update(mpv.Loading{})
	player.update(mpv.Failed{Reason: "loading failed"})
	player.update(mpv.Idle{})
	state, _ := player.State()
	if state.LoadError != "loading failed" {
		t.Errorf("got error: %q", state.LoadError)
	}
}

func TestSwitchingVideosReplacesMedia(t *testing.T) {
	player := New(&fakeController{}, nil)

	player.Play("https://a")
	player.update(mpv.Loading{})
	player.update(mpv.Title("A"))
	player.update(mpv.Position(42))
	player.update(mpv.Duration(600))
	player.update(mpv.Paused(true))
	player.update(mpv.Loaded{})

	player.Play("https://b")
	player.update(mpv.Loading{})

	state, _ := player.State()
	want := CurrentMedia{URL: "https://b"}
	if state.Media != want {
		t.Errorf("after loading: got %+v, want %+v", state.Media, want)
	}

	player.update(mpv.Title("B"))
	player.update(mpv.Loaded{})

	state, _ = player.State()
	if state.Media.Title != "B" {
		t.Errorf("after loaded: got title %q, want B", state.Media.Title)
	}
}

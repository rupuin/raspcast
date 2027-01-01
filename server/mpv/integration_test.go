package mpv

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type runningMpv struct {
	*Controller
	shutdown context.CancelFunc
	runErr   chan error
}

func startMpv(t *testing.T) *runningMpv {
	dir, err := os.MkdirTemp("", "mpv")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	controller, err := Launch(ctx, filepath.Join(dir, "mpv.sock"))
	if err != nil {
		t.Fatal(err)
	}

	m := &runningMpv{Controller: controller, shutdown: cancel, runErr: make(chan error, 1)}
	go func() { m.runErr <- controller.Run(ctx) }()

	t.Cleanup(func() {
		cancel()
		m.drainEvents()
		os.RemoveAll(dir)
	})
	return m
}

func (m *runningMpv) drainEvents() {
	for range m.Events() {
	}
}

func (m *runningMpv) waitUntilStopped() error {
	m.drainEvents()
	return <-m.runErr
}

func waitFor[T Event](t *testing.T, m *runningMpv) {
	t.Helper()
	for event := range m.Events() {
		if _, ok := event.(T); ok {
			return
		}
	}
	var wanted T
	t.Fatalf("mpv stopped before sending %T", wanted)
}

func TestFailedLoadKeepsMpvRunning(t *testing.T) {
	m := startMpv(t)

	for range 2 {
		if err := m.LoadMedia("/missing.mp4"); err != nil {
			t.Fatal(err)
		}
		waitFor[Loading](t, m)
		waitFor[Failed](t, m)
		waitFor[Idle](t, m)
	}
}

func TestShutdownClosesMpv(t *testing.T) {
	m := startMpv(t)

	m.shutdown()

	if err := m.waitUntilStopped(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	select {
	case <-m.session.process.done:
	default:
		t.Error("mpv is still running")
	}
}

func TestControllerStopsWhenMpvDies(t *testing.T) {
	m := startMpv(t)

	m.session.process.mpv.Kill()

	if err := m.waitUntilStopped(); err == nil {
		t.Error("expected an error")
	}
}

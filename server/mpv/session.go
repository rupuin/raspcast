package mpv

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rupuin/raspcast/server/ipc"
)

const MPV_SOCKET_PATH string = "/tmp/mpv-socket"

type session struct {
	process *process
	socket  *ipc.Socket
}

func newSession(ctx context.Context) (*session, error) {
	s := &session{}
	if err := s.startMpvProcess(MPV_SOCKET_PATH); err != nil {
		return nil, err
	}

	if err := s.establishIPC(ctx, MPV_SOCKET_PATH); err != nil {
		cleanupErr := s.process.cleanup()

		return nil, errors.Join(fmt.Errorf("establish mpv IPC: %w", err), cleanupErr)
	}

	return s, nil
}

func (s *session) startMpvProcess(socketPath string) error {
	process, err := newProcess(socketPath)
	if err != nil {
		return err
	}
	s.process = process
	return nil
}

func (s *session) establishIPC(ctx context.Context, path string) error {
	for {
		socket, err := ipc.NewSocket(path)
		if err != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-s.process.done:
				if err := s.process.waitErr; err != nil {
					return fmt.Errorf("waiting for mpv during startup: %w", err)
				}
				return fmt.Errorf("mpv exited before IPC connected: %v", s.process.state)
			case <-time.After(100 * time.Millisecond):
			}
			continue
		}
		s.socket = socket
		return nil
	}
}

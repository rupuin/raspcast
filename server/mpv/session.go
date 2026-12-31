package mpv

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/rupuin/raspcast/server/ipc"
)

const socketPath string = "/tmp/mpv-socket"
const exitTimeout time.Duration = 2 * time.Second

type session struct {
	process *process
	socket  *ipc.Socket
}

func startSession(ctx context.Context) (*session, error) {
	mpvProcess, err := startProcess(socketPath)
	if err != nil {
		return nil, fmt.Errorf("start mpv process: %w", err)
	}

	ipcSocket, err := connectIPC(ctx, mpvProcess, socketPath)
	if err != nil {
		cleanupErr := mpvProcess.terminate()
		return nil, errors.Join(fmt.Errorf("establish mpv IPC: %w", err), cleanupErr)
	}

	return &session{
		process: mpvProcess,
		socket:  ipcSocket,
	}, nil
}

func (s *session) send(payload []byte) error {
	return s.socket.Send(payload)
}

func (s *session) lines() <-chan []byte {
	return s.socket.Lines()
}

func (s *session) close() error {
	_ = s.process.requestExit()
	disconnectErr := s.socket.Disconnect()

	var exitErr error
	select {
	case <-s.process.done:
		exitErr = s.process.waitErr
	case <-time.After(exitTimeout):
		exitErr = s.process.terminate()
	}

	<-s.socket.Done()
	return errors.Join(disconnectErr, exitErr)

}

func connectIPC(ctx context.Context, p *process, path string) (*ipc.Socket, error) {
	for {
		socket, err := ipc.NewSocket(path)
		if err != nil {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-p.done:
				if err := p.waitErr; err != nil {
					return nil, fmt.Errorf("waiting for mpv during startup: %w", err)
				}
				return nil, fmt.Errorf("mpv exited before IPC connected: %v", p.state)
			case <-time.After(100 * time.Millisecond):
			}
			continue
		}
		return socket, nil
	}
}

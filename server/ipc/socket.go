package ipc

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync"
	"time"
)

const writeTimeout = time.Second

// Socket exchanges newline-delimited payloads over a Unix connection.
type Socket struct {
	conn           net.Conn
	messages       chan []byte
	done           chan struct{} // informs when readLoop exits
	stop           chan struct{} // cancels message delivery
	disconnectOnce sync.Once     // prevents repeated Disconnect() calls from closing stop twice
	disconnectErr  error
}

// NewSocket connects to path and starts reading incoming lines.
func NewSocket(path string) (*Socket, error) {
	conn, err := net.Dial("unix", path)

	if err != nil {
		return nil, err
	}

	s := &Socket{
		conn:     conn,
		messages: make(chan []byte, 16),
		done:     make(chan struct{}),
		stop:     make(chan struct{}),
	}
	go s.readLoop()

	return s, nil
}

// Send writes one payload followed by a newline. Payload must not contain literal newlines.
// The write is bounded and the socket disconnects if timeout is exceeded.
func (s *Socket) Send(payload []byte) error {
	if s.conn == nil {
		return fmt.Errorf("socket not connected")
	}

	// cloning to not modify the caller's buffer
	framed := append(bytes.Clone(payload), '\n')

	if err := s.conn.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
		return errors.Join(
			fmt.Errorf("set socket write deadline: %w", err),
			s.Disconnect(),
		)
	}
	_, err := s.conn.Write(framed)
	if err != nil {
		return errors.Join(
			fmt.Errorf("write to socket: %w", err),
			s.Disconnect(),
		)
	}
	return nil

}

// Messages returns incoming lines without delimiters.
// The channel closes when the reader exits; buffered lines remain readable.
func (s *Socket) Lines() <-chan []byte {
	return s.messages
}

// Done returns a channel closed when the reader exits.
func (s *Socket) Done() <-chan struct{} {
	return s.done
}

// Disconnect requests reader shutdown and closes the connection.
// It is safe to call repeatedly. Use Done to await reader completion.
func (s *Socket) Disconnect() error {
	if s.conn != nil {
		s.disconnectOnce.Do(func() {
			close(s.stop)
			s.disconnectErr = s.conn.Close()
		})
	}
	if s.disconnectErr != nil {
		return fmt.Errorf("disconnect socket: %w", s.disconnectErr)
	}
	return nil
}

func (s *Socket) readLoop() {
	defer close(s.done)
	defer close(s.messages) // tell consumers no more msgs will arrive

	scanner := bufio.NewScanner(s.conn)
	// allows lines up to 1MB, grows as it needs to
	scanner.Buffer(nil, 1024*1024)
	for scanner.Scan() {
		msg := bytes.Clone(scanner.Bytes())

		select {
		case s.messages <- msg:
		case <-s.stop:
			return
		}
	}

	if err := scanner.Err(); err != nil && !errors.Is(err, net.ErrClosed) {
		slog.Error("ipc socket scan", "err", err)
	}
}

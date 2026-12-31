package ipc

import (
	"bufio"
	"fmt"
	"net"
	"path/filepath"
	"testing"
	"time"
)

// TODO: A Socket timeout regression test : use a peer that never reads, verify Send returns a deadline error and the Socket reader completes after disconnection. Existing tests don’t exercise that new failure path. Session lifecycle tests can remain deferred.

func startFakeServer(t *testing.T) (path string, listener net.Listener) {
	t.Helper()
	path = fmt.Sprintf("/tmp/test-mpv-%d.sock", time.Now().UnixNano())
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	return path, l
}

func connectedSocket(t *testing.T) (*Socket, net.Conn) {
	t.Helper()

	path, listener := startFakeServer(t)
	t.Cleanup(func() {
		listener.Close()
	})

	socket, err := NewSocket(path)
	if err != nil {
		t.Fatalf("connect socket: %v", err)
	}

	t.Cleanup(func() {
		err := socket.Disconnect()
		if err != nil {
			t.Errorf("disconnect socket: %v", err)
		}
	})

	peerConn, err := listener.Accept()
	if err != nil {
		t.Fatalf("accept socket connection: %v", err)
	}
	t.Cleanup(func() {
		peerConn.Close()
	})

	return socket, peerConn
}

func TestNewSocket_Success(t *testing.T) {
	path, listener := startFakeServer(t)
	defer listener.Close()

	socket, err := NewSocket(path)
	if err != nil {
		t.Fatalf("connect socket: %v", err)
	}
	if socket == nil {
		t.Fatalf("expected non-nil socket")
	}

	defer socket.Disconnect()

	peerConn, err := listener.Accept()
	if err != nil {
		t.Fatalf("accept socket connection: %v", err)
	}
	defer peerConn.Close()

}

func TestNewSocket_Failure(t *testing.T) {
	path := filepath.Join(t.TempDir(), "doesnotexist.sock")
	_, err := NewSocket(path)

	if err == nil {
		t.Errorf("expected err, got nil")
	}
}

func TestSend_WritesPayloadWithDelimiter(t *testing.T) {
	socket, peerConn := connectedSocket(t)

	err := peerConn.SetReadDeadline(time.Now().Add(time.Second))
	if err != nil {
		t.Fatalf("set read deadline: %v", err)
	}

	if err := socket.Send([]byte("hello")); err != nil {
		t.Fatalf("send payload: %v", err)
	}

	got, err := bufio.NewReader(peerConn).ReadString('\n')
	if err != nil {
		t.Fatalf("expected no err, got: %v", err)
	}

	want := "hello\n"
	if got != want {
		t.Errorf("expected: %q, got: %q", want, got)
	}
}

func TestReadLoop_DeliversLines(t *testing.T) {
	socket, peerConn := connectedSocket(t)

	err := peerConn.SetWriteDeadline(time.Now().Add(time.Second))
	if err != nil {
		t.Fatalf("set write deadline: %v", err)
	}

	message := []byte("hello\nworld\n")
	_, err = peerConn.Write(message)
	if err != nil {
		t.Fatalf("write test input: %v", err)
	}

	for _, want := range []string{"hello", "world"} {
		select {
		case msg, ok := <-socket.Lines():
			if !ok {
				t.Fatal("message channel closed unexpectedly")
			}
			if string(msg) != want {
				t.Fatalf("expected: %q, got: %q", want, msg)
			}
		case <-time.After(time.Second):
			t.Fatalf("timed out waiting for: %q", want)
		}
	}
}

func TestReadLoop_PeerCloses(t *testing.T) {
	socket, peerConn := connectedSocket(t)

	err := peerConn.SetWriteDeadline(time.Now().Add(time.Second))
	if err != nil {
		t.Fatalf("set write deadline: %v", err)
	}

	message := []byte("goodbye\n")
	if _, err := peerConn.Write(message); err != nil {
		t.Fatalf("write test input: %v", err)
	}

	err = peerConn.Close()
	if err != nil {
		t.Fatalf("close peer connection: %v", err)
	}

	want := "goodbye"

	select {
	case msg, ok := <-socket.Lines():
		if !ok {
			t.Fatal("messages closed before deliverinng last message")
		}
		if string(msg) != want {
			t.Fatalf("expected: %q, got: %q", want, msg)
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for: %q", want)
	}

	select {
	case msg, ok := <-socket.Lines():
		if ok {
			t.Fatalf("unexpected last message: %q", msg)
		}
	case <-time.After(time.Second):
		t.Fatalf("messages channel did not close")
	}
}

func TestDisconnect_StopsIdleReader(t *testing.T) {
	socket, _ := connectedSocket(t)
	socket.Disconnect()

	select {
	case <-socket.Done():
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("reader did not stop after Disconnect()")
	}
}

func TestDisconnect_WithUnreadMessages(t *testing.T) {
	// using net.Pipe() guarantees that the readConn read the message
	readConn, peerConn := net.Pipe()

	socket := &Socket{
		conn:     readConn,
		messages: make(chan []byte, 16),
		done:     make(chan struct{}),
		stop:     make(chan struct{}),
	}

	t.Cleanup(func() {
		err := socket.Disconnect()
		if err != nil {
			t.Errorf("disconnect socket: %v", err)
		}
	})
	t.Cleanup(func() { peerConn.Close() })

	go socket.readLoop()

	err := peerConn.SetWriteDeadline(time.Now().Add(time.Second))
	if err != nil {
		t.Fatalf("set write deadline: %v", err)
	}

	for i := range 17 {
		msgStr := fmt.Sprintf("message%d\n", i)
		msgBytes := []byte(msgStr)
		_, err = peerConn.Write(msgBytes)
		if err != nil {
			t.Fatalf("writing message to peer: %v", err)
		}
	}

	if got := len(socket.messages); got != cap(socket.messages) {
		t.Fatalf("queued messages: %d, want %d", got, cap(socket.messages))
	}

	// Disconnect() must stop readLoop even when channel delivery cannot proceed
	socket.Disconnect()

	select {
	case <-socket.Done():
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("reader did not stop after the timeout")
	}
}

func TestDisconnect_RepeatedCallsDoesNotPanic(t *testing.T) {
	socket, _ := connectedSocket(t)
	socket.Disconnect()
	socket.Disconnect()

	select {
	case <-socket.Done():
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("reader did not stop after the timeout")
	}
}

package webrtc

import (
	"slices"
	"testing"
	"time"

	"github.com/pion/webrtc/v4"
)

func TestConnStateClose(t *testing.T) {
	newConn := func(t *testing.T) (*Conn, <-chan error) {
		pc, err := webrtc.NewPeerConnection(webrtc.Configuration{})
		if err != nil {
			t.Fatal(err)
		}

		conn := NewConn(pc)

		// Start blocks until connection closed
		started := make(chan error, 1)
		go func() { started <- conn.Start() }()

		return conn, started
	}

	requireClosed := func(t *testing.T, conn *Conn, started <-chan error, want bool) {
		t.Helper()
		got := false
		select {
		case <-started:
			got = true
		case <-time.After(100 * time.Millisecond):
		}
		if got != want {
			t.Fatalf("Start returned = %v, want %v", got, want)
		}
		if got := conn.pc.ConnectionState() == webrtc.PeerConnectionStateClosed; got != want {
			t.Fatalf("peer connection closed = %v, want %v", got, want)
		}
	}

	t.Run("default close on disconnected", func(t *testing.T) {
		conn, started := newConn(t)
		conn.onConnectionStateChange(webrtc.PeerConnectionStateDisconnected)
		requireClosed(t, conn, started, true)
	})

	t.Run("ignore disconnected wait failed", func(t *testing.T) {
		conn, started := newConn(t)
		conn.IgnoreDisconnected = true

		var states []webrtc.PeerConnectionState
		conn.Listen(func(msg any) {
			if state, ok := msg.(webrtc.PeerConnectionState); ok {
				states = append(states, state)
			}
		})

		conn.onConnectionStateChange(webrtc.PeerConnectionStateDisconnected)
		requireClosed(t, conn, started, false)

		// listeners still get the state
		if want := []webrtc.PeerConnectionState{webrtc.PeerConnectionStateDisconnected}; !slices.Equal(states, want) {
			t.Fatalf("states = %v, want %v", states, want)
		}

		// connection can recover
		conn.onConnectionStateChange(webrtc.PeerConnectionStateConnected)
		requireClosed(t, conn, started, false)

		conn.onConnectionStateChange(webrtc.PeerConnectionStateFailed)
		requireClosed(t, conn, started, true)
	})

	t.Run("ignore disconnected close on closed", func(t *testing.T) {
		conn, started := newConn(t)
		conn.IgnoreDisconnected = true
		conn.onConnectionStateChange(webrtc.PeerConnectionStateClosed)
		requireClosed(t, conn, started, true)
	})
}

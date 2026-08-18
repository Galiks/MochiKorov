package ws

import (
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

type fakeConn struct{}

func (fakeConn) WriteMessage(messageType int, data []byte) error { return nil }
func (fakeConn) SetWriteDeadline(t time.Time) error              { return nil }
func (fakeConn) SetReadLimit(n int64)                            {}
func (fakeConn) SetReadDeadline(t time.Time) error               { return nil }
func (fakeConn) SetPongHandler(h func(string) error)             {}
func (fakeConn) ReadMessage() (int, []byte, error)               { return 0, nil, nil }
func (fakeConn) Close() error                                    { return nil }

func waitForSend(t *testing.T, c *Client, timeout time.Duration) {
	t.Helper()
	select {
	case <-c.send:
	case <-time.After(timeout):
		t.Fatal("client got no payload")
	}
}

func assertNoSend(t *testing.T, c *Client, timeout time.Duration) {
	t.Helper()
	select {
	case <-c.send:
		t.Fatal("client should not receive payload")
	case <-time.After(timeout):
	}
}

func waitClosed(t *testing.T, c *Client, timeout time.Duration) {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case _, ok := <-c.send:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("channel should be closed")
		}
	}
}

func TestHubBroadcast(t *testing.T) {
	hub := NewHub()

	c1 := NewClient(fakeConn{}, "sess1", 0)
	c2 := NewClient(fakeConn{}, "sess1", 1)
	hub.Register(c1)
	hub.Register(c2)

	hub.Broadcast("sess1", func(playerID int) interface{} {
		return map[string]interface{}{"player_id": playerID}
	})

	waitForSend(t, c1, time.Second)
	waitForSend(t, c2, time.Second)
}

func TestHubUnregister(t *testing.T) {
	hub := NewHub()

	c := NewClient(fakeConn{}, "sess1", 0)
	hub.Register(c)
	hub.Unregister(c)

	waitClosed(t, c, time.Second)

	hub.Broadcast("sess1", func(playerID int) interface{} {
		return map[string]interface{}{"player_id": playerID}
	})
}

func TestHubIsolatedSessions(t *testing.T) {
	hub := NewHub()

	c1 := NewClient(fakeConn{}, "sess1", 0)
	c2 := NewClient(fakeConn{}, "sess2", 0)
	hub.Register(c1)
	hub.Register(c2)

	hub.Broadcast("sess1", func(playerID int) interface{} {
		return map[string]interface{}{"player_id": playerID}
	})

	waitForSend(t, c1, time.Second)
	assertNoSend(t, c2, 100*time.Millisecond)
}

func TestHubSlowClientDropped(t *testing.T) {
	hub := NewHub()

	c := NewClient(fakeConn{}, "sess1", 0)
	hub.Register(c)

	for i := 0; i < cap(c.send)+10; i++ {
		hub.Broadcast("sess1", func(playerID int) interface{} {
			return map[string]interface{}{"n": i}
		})
	}

	// The slow client's channel must eventually be closed by the hub.
	waitClosed(t, c, 2*time.Second)
}

func TestBroadcastNoSession(t *testing.T) {
	hub := NewHub()
	hub.Broadcast("unknown", func(playerID int) interface{} {
		return map[string]interface{}{"player_id": playerID}
	})
}

func TestHubDeleteSession(t *testing.T) {
	hub := NewHub()

	c1 := NewClient(fakeConn{}, "sess1", 0)
	c2 := NewClient(fakeConn{}, "sess1", 1)
	hub.Register(c1)
	hub.Register(c2)

	hub.DeleteSession("sess1")

	waitClosed(t, c1, time.Second)
	waitClosed(t, c2, time.Second)

	hub.Broadcast("sess1", func(playerID int) interface{} {
		return map[string]interface{}{"player_id": playerID}
	})
}

var _ = websocket.CloseMessage
package ws

import (
	"encoding/json"
)

type Hub struct {
	register      chan *Client
	unregister    chan *Client
	broadcast     chan broadcastMsg
	deleteSession chan string

	sessions map[string]*session
}

type broadcastMsg struct {
	sessionID   string
	makePayload func(playerID int) interface{}
}

type session struct {
	clients map[*Client]struct{}
}

func NewHub() *Hub {
	h := &Hub{
		register:      make(chan *Client),
		unregister:    make(chan *Client),
		broadcast:     make(chan broadcastMsg),
		deleteSession: make(chan string),
		sessions:      make(map[string]*session),
	}
	go h.run()
	return h
}

func (h *Hub) run() {
	for {
		select {
		case c := <-h.register:
			sess := h.sessions[c.sessionID]
			if sess == nil {
				sess = &session{clients: make(map[*Client]struct{})}
				h.sessions[c.sessionID] = sess
			}
			sess.clients[c] = struct{}{}

		case c := <-h.unregister:
			sess := h.sessions[c.sessionID]
			if sess == nil {
				continue
			}
			if _, ok := sess.clients[c]; ok {
				delete(sess.clients, c)
				close(c.send)
				if len(sess.clients) == 0 {
					delete(h.sessions, c.sessionID)
				}
			}

		case m := <-h.broadcast:
			sess := h.sessions[m.sessionID]
			if sess == nil {
				continue
			}
			for c := range sess.clients {
				payload := m.makePayload(c.playerID)
				if payload == nil {
					continue
				}
				b, err := json.Marshal(payload)
				if err != nil {
					continue
				}
				select {
				case c.send <- b:
				default:
					delete(sess.clients, c)
					close(c.send)
				}
			}

		case id := <-h.deleteSession:
			sess := h.sessions[id]
			if sess == nil {
				continue
			}
			for c := range sess.clients {
				close(c.send)
			}
			delete(h.sessions, id)
		}
	}
}

func (h *Hub) Register(c *Client) {
	h.register <- c
}

func (h *Hub) Unregister(c *Client) {
	h.unregister <- c
}

func (h *Hub) DeleteSession(sessionID string) {
	h.deleteSession <- sessionID
}

func (h *Hub) Broadcast(sessionID string, makePayload func(playerID int) interface{}) {
	h.broadcast <- broadcastMsg{sessionID: sessionID, makePayload: makePayload}
}
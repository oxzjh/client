package ws

import (
	"time"

	"github.com/gorilla/websocket"
	"github.com/oxzjh/client"
)

type socket struct {
	conn    *websocket.Conn
	sendC   chan []byte
	handler client.IHandler
	opts    *options
}

func (s *socket) run() {
	s.scheduleHeartbeat()
	for {
		if s.opts.timeout > 0 {
			s.conn.SetReadDeadline(time.Now().Add(s.opts.timeout))
		}
		_, msg, err := s.conn.ReadMessage()
		if err != nil {
			if s.sendC != nil {
				close(s.sendC)
				s.sendC = nil
			}
			s.handler.OnClose(s)
			return
		}
		s.handler.OnMessage(s, msg)
	}
}

func (s *socket) scheduleHeartbeat() {
	time.AfterFunc(s.opts.heartbeatInterval, s.sendHeartbeat)
}

func (s *socket) sendHeartbeat() {
	if s.Write(s.opts.heartbeatMessage) {
		s.scheduleHeartbeat()
	}
}

func (s *socket) write() {
	for data := range s.sendC {
		s.conn.WriteMessage(websocket.BinaryMessage, data)
	}
}

func (s *socket) GetID() uint64 {
	return s.opts.id
}

func (s *socket) Write(data []byte) bool {
	if s.sendC == nil {
		return false
	}
	s.sendC <- data
	return true
}

func (s *socket) Close() {
	if s.sendC != nil {
		close(s.sendC)
		s.sendC = nil
		s.conn.Close()
	}
}

func New(url string, handler client.IHandler, opts ...Option) (client.ISocket, error) {
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		return nil, err
	}
	o := &options{
		sendCap:           128,
		heartbeatMessage:  []byte("{\"method\":\"heartbeat\"}"),
		heartbeatInterval: time.Minute,
	}
	for _, opt := range opts {
		opt(o)
	}
	s := &socket{conn, make(chan []byte, o.sendCap), handler, o}
	go s.run()
	go s.write()
	return s, nil
}

package client

import (
	"encoding/json"
	"log"
	"runtime/debug"
	"strconv"
)

type IHandler interface {
	OnMessage(ISocket, []byte)
	OnClose(ISocket)
}

type jsonResponse struct {
	Method string          `json:"method"`
	Code   int             `json:"code,omitempty"`
	Data   json.RawMessage `json:"data,omitempty"`
}

type JsonHandler struct {
	OnResponse func(ISocket, string, json.RawMessage)
	register   map[string]func(ISocket, json.RawMessage)
}

func (jh *JsonHandler) Reg(method string, h func(ISocket, json.RawMessage)) {
	if _, ok := jh.register[method]; ok {
		panic("Duplicate register method: " + method)
	}
	jh.register[method] = h
}

func (jh *JsonHandler) OnMessage(socket ISocket, message []byte) {
	var resp jsonResponse
	if json.Unmarshal(message, &resp) != nil {
		jh.OnError(socket, "unmarshal failed")
		return
	}

	if resp.Method == "" {
		jh.OnError(socket, "no method")
		return
	}

	h, ok := jh.register[resp.Method]
	if !ok {
		jh.OnError(socket, "unregistered method: "+resp.Method)
		return
	}

	if jh.OnResponse != nil {
		jh.OnResponse(socket, resp.Method, resp.Data)
	}

	if resp.Code != 0 {
		jh.OnError(socket, "response code: "+strconv.Itoa(resp.Code))
	}

	defer func() {
		if err := recover(); err != nil {
			jh.OnPanic(socket, resp.Method, err)
		}
	}()

	h(socket, resp.Data)
}

func (*JsonHandler) OnPanic(socket ISocket, method string, err any) {
	log.Println("PANIC:", socket.GetId(), method, err)
	log.Writer().Write(debug.Stack())
}

func (*JsonHandler) OnError(socket ISocket, err string) {
	log.Println("ERROR:", socket.GetId(), err)
}

func (*JsonHandler) OnClose(socket ISocket) {
	log.Println("CLOSE:", socket.GetId())
}

func NewJsonHandler() *JsonHandler {
	return &JsonHandler{register: map[string]func(ISocket, json.RawMessage){}}
}

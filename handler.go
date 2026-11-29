package client

type IHandler interface {
	OnMessage(ISocket, []byte)
	OnClose(ISocket)
}

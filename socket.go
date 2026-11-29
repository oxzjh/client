package client

type ISocket interface {
	GetID() uint64
	Write([]byte) bool
	Close()
}

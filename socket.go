package client

type ISocket interface {
	GetId() uint64
	Write([]byte) bool
	Close()
}

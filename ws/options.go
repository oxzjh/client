package ws

import "time"

type options struct {
	id                uint64
	sendCap           int
	heartbeatMessage  []byte
	heartbeatInterval time.Duration
	timeout           time.Duration
}

type Option func(*options)

func WithID(id uint64) Option {
	return func(o *options) {
		o.id = id
	}
}

func WithSendCap(sendCap int) Option {
	return func(o *options) {
		o.sendCap = sendCap
	}
}

func WithHeartbeatMessage(msg []byte) Option {
	return func(o *options) {
		o.heartbeatMessage = msg
	}
}

func WithHeartbeatInterval(d time.Duration) Option {
	return func(o *options) {
		o.heartbeatInterval = d
	}
}

func WithTimeout(d time.Duration) Option {
	return func(o *options) {
		o.timeout = d
	}
}

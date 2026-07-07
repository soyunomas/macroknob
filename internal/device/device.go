package device

import "github.com/soyunomas/macroknob/internal/protocol"

const (
	TargetVID       uint16 = 0x1189
	TargetPID       uint16 = 0x8890
	TargetConfig    int    = 1
	TargetInterface int    = 1
	TargetAlt       int    = 0
	OutEndpoint     int    = 0x02
)

type Info struct {
	Name string
	VID  uint16
	PID  uint16
	Mock bool
}

type Device interface {
	Open() error
	Close() error
	WritePacket(packet protocol.Packet) error
	Info() Info
}

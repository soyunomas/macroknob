package device

import (
	"fmt"
	"io"
	"sync"

	"github.com/soyunomas/macroknob/internal/protocol"
)

type MockDevice struct {
	mu      sync.Mutex
	writer  io.Writer
	opened  bool
	written []protocol.Packet
}

func NewMockDevice(writer io.Writer) *MockDevice {
	return &MockDevice{writer: writer}
}

func (d *MockDevice) Open() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.opened = true
	return nil
}

func (d *MockDevice) Close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.opened = false
	return nil
}

func (d *MockDevice) WritePacket(packet protocol.Packet) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.opened {
		return fmt.Errorf("mock device no esta abierto")
	}
	d.written = append(d.written, packet)
	if d.writer != nil {
		_, _ = fmt.Fprintf(d.writer, "% X\n", packet[:])
	}
	return nil
}

func (d *MockDevice) Info() Info {
	return Info{
		Name: "Mock 6keys-1knob",
		VID:  0x1189,
		PID:  0x8890,
		Mock: true,
	}
}

func (d *MockDevice) WrittenPackets() []protocol.Packet {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]protocol.Packet, len(d.written))
	copy(out, d.written)
	return out
}

//go:build !linux || !cgo

package device

import (
	"fmt"

	"github.com/soyunomas/macroknob/internal/protocol"
)

type USBDevice struct{}

func NewUSBDevice() *USBDevice {
	return &USBDevice{}
}

func (d *USBDevice) Open() error {
	return fmt.Errorf("USB real no disponible en este binario; recompila en Linux con CGO_ENABLED=1 y libusb-1.0")
}

func (d *USBDevice) Close() error {
	return nil
}

func (d *USBDevice) WritePacket(_ protocol.Packet) error {
	return fmt.Errorf("USB real no disponible")
}

func (d *USBDevice) Info() Info {
	return Info{
		Name: "USB real no disponible",
		VID:  TargetVID,
		PID:  TargetPID,
		Mock: false,
	}
}

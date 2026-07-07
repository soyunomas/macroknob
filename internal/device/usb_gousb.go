//go:build linux && cgo

package device

import (
	"context"
	"fmt"
	"time"

	"github.com/google/gousb"
	"github.com/soyunomas/macroknob/internal/protocol"
)

type USBDevice struct {
	ctx     *gousb.Context
	dev     *gousb.Device
	done    func()
	out     *gousb.OutEndpoint
	timeout time.Duration
}

func NewUSBDevice() *USBDevice {
	return &USBDevice{timeout: 3 * time.Second}
}

func (d *USBDevice) Open() error {
	if d.ctx != nil {
		return nil
	}

	d.ctx = gousb.NewContext()
	dev, err := d.ctx.OpenDeviceWithVIDPID(gousb.ID(TargetVID), gousb.ID(TargetPID))
	if err != nil {
		d.Close()
		return fmt.Errorf("abrir USB 0x%04X:0x%04X: %w%s", TargetVID, TargetPID, err, USBPermissionHint())
	}
	if dev == nil {
		d.Close()
		return fmt.Errorf("dispositivo USB 0x%04X:0x%04X no encontrado", TargetVID, TargetPID)
	}
	d.dev = dev

	out, done, err := d.openTargetEndpoint()
	if err != nil {
		d.Close()
		return err
	}
	d.out = out
	d.done = done
	return nil
}

func (d *USBDevice) openTargetEndpoint() (*gousb.OutEndpoint, func(), error) {
	out, done, err := d.claimOutEndpoint(TargetConfig, TargetInterface, TargetAlt, OutEndpoint)
	if err == nil {
		return out, done, nil
	}
	firstErr := err

	for _, cfgDesc := range d.dev.Desc.Configs {
		for _, ifaceDesc := range cfgDesc.Interfaces {
			for _, alt := range ifaceDesc.AltSettings {
				if _, ok := alt.Endpoints[gousb.EndpointAddress(OutEndpoint)]; !ok {
					continue
				}
				out, done, err := d.claimOutEndpoint(cfgDesc.Number, ifaceDesc.Number, alt.Alternate, OutEndpoint)
				if err == nil {
					return out, done, nil
				}
			}
		}
	}
	return nil, nil, fmt.Errorf("abrir endpoint OUT 0x%02X en config=%d interface=%d alt=%d: %w", OutEndpoint, TargetConfig, TargetInterface, TargetAlt, firstErr)
}

func (d *USBDevice) claimOutEndpoint(configNum, interfaceNum, altNum, endpointNum int) (*gousb.OutEndpoint, func(), error) {
	cfg, err := d.dev.Config(configNum)
	if err != nil {
		return nil, nil, fmt.Errorf("reclamar config %d: %w", configNum, err)
	}

	intf, err := cfg.Interface(interfaceNum, altNum)
	if err != nil {
		_ = cfg.Close()
		return nil, nil, fmt.Errorf("reclamar interface %d alt %d: %w", interfaceNum, altNum, err)
	}

	out, err := intf.OutEndpoint(endpointNum)
	if err != nil {
		intf.Close()
		_ = cfg.Close()
		return nil, nil, fmt.Errorf("abrir endpoint OUT 0x%02X: %w", endpointNum, err)
	}

	done := func() {
		intf.Close()
		_ = cfg.Close()
	}
	return out, done, nil
}

func (d *USBDevice) Close() error {
	if d.done != nil {
		d.done()
		d.done = nil
	}
	if d.dev != nil {
		d.dev.Close()
		d.dev = nil
	}
	if d.ctx != nil {
		d.ctx.Close()
		d.ctx = nil
	}
	d.out = nil
	return nil
}

func (d *USBDevice) WritePacket(packet protocol.Packet) error {
	if d.out == nil {
		return fmt.Errorf("dispositivo USB no abierto")
	}
	ctx, cancel := context.WithTimeout(context.Background(), d.timeout)
	defer cancel()
	n, err := d.out.WriteContext(ctx, packet[:])
	if n != protocol.PacketSize {
		if err != nil {
			return fmt.Errorf("escritura parcial: %d/%d bytes: %w", n, protocol.PacketSize, err)
		}
		return fmt.Errorf("escritura parcial: %d/%d bytes", n, protocol.PacketSize)
	}
	if err != nil {
		return err
	}
	return nil
}

func (d *USBDevice) Info() Info {
	return Info{
		Name: "USB 6keys-1knob",
		VID:  TargetVID,
		PID:  TargetPID,
		Mock: false,
	}
}

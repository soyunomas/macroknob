package device

import (
	"fmt"
	"io"
	"time"

	"github.com/soyunomas/macroknob/internal/app"
	"github.com/soyunomas/macroknob/internal/display"
	"github.com/soyunomas/macroknob/internal/protocol"
)

func UploadProfile(w io.Writer, dev Device, profile app.Profile, slots []protocol.SlotID) error {
	if len(slots) == 0 {
		slots = protocol.AllSlots()
	}
	info := dev.Info()
	fmt.Fprintf(w, "Dispositivo: %s VID=0x%04X PID=0x%04X\n", info.Name, info.VID, info.PID)

	if err := dev.Open(); err != nil {
		return err
	}
	defer dev.Close()

	for _, slot := range slots {
		binding := profile.Binding(slot)
		packets, err := profile.Packets(slot)
		if err != nil {
			return err
		}
		fw, err := protocol.FirmwareSlot(slot)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s slot=0x%02X action=%s %s\n", slot, fw, binding.Type, display.DescribeBinding(binding))
		for i, packet := range packets {
			fmt.Fprintf(w, "  #%02d %s\n", i+1, packetSummary(packet))
			if err := dev.WritePacket(packet); err != nil {
				return fmt.Errorf("%s paquete %d: %w", slot, i+1, err)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	return nil
}

func packetSummary(packet protocol.Packet) string {
	return fmt.Sprintf("% X ... (%d bytes)", packet[:9], protocol.PacketSize)
}

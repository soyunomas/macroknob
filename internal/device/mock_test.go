package device

import (
	"bytes"
	"testing"

	"github.com/soyunomas/macroknob/internal/protocol"
)

func TestMockDeviceWritesPackets(t *testing.T) {
	var log bytes.Buffer
	mock := NewMockDevice(&log)

	if err := mock.Open(); err != nil {
		t.Fatalf("Open devolvio error: %v", err)
	}
	packets, err := protocol.ShortcutPackets(protocol.SlotK1, []protocol.Modifier{protocol.ModifierCtrl}, protocol.KeyC)
	if err != nil {
		t.Fatalf("ShortcutPackets devolvio error: %v", err)
	}
	for _, packet := range packets {
		if err := mock.WritePacket(packet); err != nil {
			t.Fatalf("WritePacket devolvio error: %v", err)
		}
	}

	written := mock.WrittenPackets()
	if len(written) != len(packets) {
		t.Fatalf("len(written) = %d, want %d", len(written), len(packets))
	}
	if log.Len() == 0 {
		t.Fatal("mock no escribio log hexadecimal")
	}
}

func TestMockDeviceRequiresOpen(t *testing.T) {
	mock := NewMockDevice(nil)
	packet, err := protocol.Pad64([]byte{0x03, 0xAA, 0xAA})
	if err != nil {
		t.Fatalf("Pad64 devolvio error: %v", err)
	}
	if err := mock.WritePacket(packet); err == nil {
		t.Fatal("WritePacket sin Open no devolvio error")
	}
}

package protocol

import "testing"

func TestFirmwareSlotMapping(t *testing.T) {
	tests := map[SlotID]byte{
		SlotK1:        0x01,
		SlotK6:        0x06,
		SlotKnobCCW:   0x0D,
		SlotKnobPress: 0x0E,
		SlotKnobCW:    0x0F,
	}

	for slot, want := range tests {
		got, err := FirmwareSlot(slot)
		if err != nil {
			t.Fatalf("FirmwareSlot(%q) devolvio error: %v", slot, err)
		}
		if got != want {
			t.Fatalf("FirmwareSlot(%q) = 0x%02X, want 0x%02X", slot, got, want)
		}
	}
}

func TestUnknownSlot(t *testing.T) {
	if _, err := FirmwareSlot(SlotID("K99")); err == nil {
		t.Fatal("FirmwareSlot(K99) no devolvio error")
	}
}

func TestPad64(t *testing.T) {
	packet, err := Pad64([]byte{0x03, 0xAA, 0xAA})
	if err != nil {
		t.Fatalf("Pad64 devolvio error: %v", err)
	}
	if len(packet) != PacketSize {
		t.Fatalf("len(packet) = %d, want %d", len(packet), PacketSize)
	}
	if packet[0] != 0x03 || packet[1] != 0xAA || packet[2] != 0xAA {
		t.Fatalf("prefijo inesperado: % X", packet[:3])
	}
	if packet[3] != 0x00 || packet[63] != 0x00 {
		t.Fatalf("padding no esta a cero")
	}
}

func TestShortcutCtrlC(t *testing.T) {
	packets, err := ShortcutPackets(SlotK1, []Modifier{ModifierCtrl}, KeyC)
	if err != nil {
		t.Fatalf("ShortcutPackets devolvio error: %v", err)
	}
	assertPacketCountAndSize(t, packets, 4)
	assertStartPacket(t, packets[0])

	actual := packets[2]
	want := []byte{0x03, 0x01, 0x11, 0x01, 0x01, 0x01, 0x06}
	for i, b := range want {
		if actual[i] != b {
			t.Fatalf("actual[%d] = 0x%02X, want 0x%02X; packet=% X", i, actual[i], b, actual[:7])
		}
	}
}

func TestShortcutF13(t *testing.T) {
	packets, err := ShortcutPackets(SlotK2, nil, KeyF13)
	if err != nil {
		t.Fatalf("ShortcutPackets devolvio error: %v", err)
	}
	assertPacketCountAndSize(t, packets, 4)

	actual := packets[2]
	if actual[5] != 0x00 || actual[6] != 0x68 {
		t.Fatalf("F13 packet = % X, want mod=0x00 key=0x68", actual[:7])
	}
}

func TestMediaVolumeUp(t *testing.T) {
	packets, err := MediaPackets(SlotKnobCW, MediaVolumeUp)
	if err != nil {
		t.Fatalf("MediaPackets devolvio error: %v", err)
	}
	assertPacketCountAndSize(t, packets, 3)
	assertStartPacket(t, packets[0])

	actual := packets[1]
	want := []byte{0x03, 0x0F, 0x12, 0xE9, 0x00}
	for i, b := range want {
		if actual[i] != b {
			t.Fatalf("actual[%d] = 0x%02X, want 0x%02X; packet=% X", i, actual[i], b, actual[:5])
		}
	}
}

func TestClearAssignment(t *testing.T) {
	packets, err := ClearPackets(SlotK3)
	if err != nil {
		t.Fatalf("ClearPackets devolvio error: %v", err)
	}
	assertPacketCountAndSize(t, packets, 3)

	clear := packets[1]
	want := []byte{0x03, 0x03, 0x11, 0x01, 0x00, 0x00, 0x00}
	for i, b := range want {
		if clear[i] != b {
			t.Fatalf("clear[%d] = 0x%02X, want 0x%02X; packet=% X", i, clear[i], b, clear[:7])
		}
	}
}

func assertPacketCountAndSize(t *testing.T, packets []Packet, wantCount int) {
	t.Helper()
	if len(packets) != wantCount {
		t.Fatalf("len(packets) = %d, want %d", len(packets), wantCount)
	}
	for i, packet := range packets {
		if len(packet) != PacketSize {
			t.Fatalf("len(packets[%d]) = %d, want %d", i, len(packet), PacketSize)
		}
	}
}

func assertStartPacket(t *testing.T, packet Packet) {
	t.Helper()
	want := []byte{0x03, 0xFE, 0x01, 0x01, 0x01}
	for i, b := range want {
		if packet[i] != b {
			t.Fatalf("start[%d] = 0x%02X, want 0x%02X; packet=% X", i, packet[i], b, packet[:4])
		}
	}
}

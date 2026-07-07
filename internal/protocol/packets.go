package protocol

import "fmt"

const PacketSize = 64

type Packet [PacketSize]byte

func Pad64(prefix []byte) (Packet, error) {
	var packet Packet
	if len(prefix) > PacketSize {
		return packet, fmt.Errorf("paquete demasiado largo: %d bytes", len(prefix))
	}
	copy(packet[:], prefix)
	return packet, nil
}

func ShortcutPackets(slot SlotID, modifiers []Modifier, key HIDKey) ([]Packet, error) {
	slotByte, err := FirmwareSlot(slot)
	if err != nil {
		return nil, err
	}
	modifierMask, err := ModifierMask(modifiers)
	if err != nil {
		return nil, err
	}
	keyCode, err := HIDKeyCode(key)
	if err != nil {
		return nil, err
	}

	return packetsFromPrefixes(
		[]byte{0x03, 0xFE, 0x01, 0x01, 0x01},
		[]byte{0x03, slotByte, 0x11, 0x01, 0x00, 0x00, 0x00},
		[]byte{0x03, slotByte, 0x11, 0x01, 0x01, modifierMask, keyCode},
		[]byte{0x03, 0xAA, 0xAA},
	)
}

func MediaPackets(slot SlotID, code MediaCode) ([]Packet, error) {
	slotByte, err := FirmwareSlot(slot)
	if err != nil {
		return nil, err
	}
	consumer, err := ConsumerCode(code)
	if err != nil {
		return nil, err
	}

	return packetsFromPrefixes(
		[]byte{0x03, 0xFE, 0x01, 0x01, 0x01},
		[]byte{0x03, slotByte, 0x12, byte(consumer), byte(consumer >> 8)},
		[]byte{0x03, 0xAA, 0xAA},
	)
}

func ClearPackets(slot SlotID) ([]Packet, error) {
	slotByte, err := FirmwareSlot(slot)
	if err != nil {
		return nil, err
	}

	return packetsFromPrefixes(
		[]byte{0x03, 0xFE, 0x01, 0x01, 0x01},
		[]byte{0x03, slotByte, 0x11, 0x01, 0x00, 0x00, 0x00},
		[]byte{0x03, 0xAA, 0xAA},
	)
}

func packetsFromPrefixes(prefixes ...[]byte) ([]Packet, error) {
	packets := make([]Packet, 0, len(prefixes))
	for _, prefix := range prefixes {
		packet, err := Pad64(prefix)
		if err != nil {
			return nil, err
		}
		packets = append(packets, packet)
	}
	return packets, nil
}

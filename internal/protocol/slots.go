package protocol

import "fmt"

type SlotID string

const (
	SlotK1 SlotID = "K1"
	SlotK2 SlotID = "K2"
	SlotK3 SlotID = "K3"
	SlotK4 SlotID = "K4"
	SlotK5 SlotID = "K5"
	SlotK6 SlotID = "K6"

	SlotKnobCCW   SlotID = "knob_ccw"
	SlotKnobPress SlotID = "knob_press"
	SlotKnobCW    SlotID = "knob_cw"
)

var slotBytes = map[SlotID]byte{
	SlotK1:        0x01,
	SlotK2:        0x02,
	SlotK3:        0x03,
	SlotK4:        0x04,
	SlotK5:        0x05,
	SlotK6:        0x06,
	SlotKnobCCW:   0x0D,
	SlotKnobPress: 0x0E,
	SlotKnobCW:    0x0F,
}

var slotAliases = map[string]SlotID{
	"k1":         SlotK1,
	"k2":         SlotK2,
	"k3":         SlotK3,
	"k4":         SlotK4,
	"k5":         SlotK5,
	"k6":         SlotK6,
	"knob_ccw":   SlotKnobCCW,
	"ccw":        SlotKnobCCW,
	"knob_press": SlotKnobPress,
	"press":      SlotKnobPress,
	"knob_cw":    SlotKnobCW,
	"cw":         SlotKnobCW,
}

func AllSlots() []SlotID {
	return []SlotID{
		SlotK1,
		SlotK2,
		SlotK3,
		SlotK4,
		SlotK5,
		SlotK6,
		SlotKnobCCW,
		SlotKnobPress,
		SlotKnobCW,
	}
}

func FirmwareSlot(slot SlotID) (byte, error) {
	fw, ok := slotBytes[slot]
	if !ok {
		return 0, fmt.Errorf("slot desconocido %q", slot)
	}
	return fw, nil
}

func ParseSlotID(s string) (SlotID, error) {
	slot, ok := slotAliases[lower(s)]
	if !ok {
		return "", fmt.Errorf("slot desconocido %q", s)
	}
	return slot, nil
}

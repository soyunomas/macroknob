package protocol

import "fmt"

type ActionKind string

const (
	ActionNone     ActionKind = "none"
	ActionShortcut ActionKind = "shortcut"
	ActionMedia    ActionKind = "media"
)

type Modifier string

const (
	ModifierCtrl  Modifier = "Ctrl"
	ModifierShift Modifier = "Shift"
	ModifierAlt   Modifier = "Alt"
	ModifierWin   Modifier = "Win"
)

var modifierBits = map[Modifier]byte{
	ModifierCtrl:  0x01,
	ModifierShift: 0x02,
	ModifierAlt:   0x04,
	ModifierWin:   0x08,
}

func ModifierMask(modifiers []Modifier) (byte, error) {
	var mask byte
	for _, modifier := range modifiers {
		bit, ok := modifierBits[modifier]
		if !ok {
			return 0, fmt.Errorf("modificador desconocido %q", modifier)
		}
		mask |= bit
	}
	return mask, nil
}

type HIDKey string

const (
	KeyA         HIDKey = "A"
	KeyB         HIDKey = "B"
	KeyC         HIDKey = "C"
	KeyD         HIDKey = "D"
	KeyE         HIDKey = "E"
	KeyF         HIDKey = "F"
	KeyG         HIDKey = "G"
	KeyH         HIDKey = "H"
	KeyI         HIDKey = "I"
	KeyJ         HIDKey = "J"
	KeyK         HIDKey = "K"
	KeyL         HIDKey = "L"
	KeyM         HIDKey = "M"
	KeyN         HIDKey = "N"
	KeyO         HIDKey = "O"
	KeyP         HIDKey = "P"
	KeyQ         HIDKey = "Q"
	KeyR         HIDKey = "R"
	KeyS         HIDKey = "S"
	KeyT         HIDKey = "T"
	KeyU         HIDKey = "U"
	KeyV         HIDKey = "V"
	KeyW         HIDKey = "W"
	KeyX         HIDKey = "X"
	KeyY         HIDKey = "Y"
	KeyZ         HIDKey = "Z"
	Key1         HIDKey = "1"
	Key2         HIDKey = "2"
	Key3         HIDKey = "3"
	Key4         HIDKey = "4"
	Key5         HIDKey = "5"
	Key6         HIDKey = "6"
	Key7         HIDKey = "7"
	Key8         HIDKey = "8"
	Key9         HIDKey = "9"
	Key0         HIDKey = "0"
	KeyEnter     HIDKey = "Enter"
	KeyEscape    HIDKey = "Escape"
	KeyBackspace HIDKey = "Backspace"
	KeyTab       HIDKey = "Tab"
	KeySpace     HIDKey = "Space"
	KeyF1        HIDKey = "F1"
	KeyF2        HIDKey = "F2"
	KeyF3        HIDKey = "F3"
	KeyF4        HIDKey = "F4"
	KeyF5        HIDKey = "F5"
	KeyF6        HIDKey = "F6"
	KeyF7        HIDKey = "F7"
	KeyF8        HIDKey = "F8"
	KeyF9        HIDKey = "F9"
	KeyF10       HIDKey = "F10"
	KeyF11       HIDKey = "F11"
	KeyF12       HIDKey = "F12"
	KeyF13       HIDKey = "F13"
	KeyF14       HIDKey = "F14"
	KeyF15       HIDKey = "F15"
	KeyF16       HIDKey = "F16"
	KeyF17       HIDKey = "F17"
	KeyF18       HIDKey = "F18"
	KeyF19       HIDKey = "F19"
	KeyF20       HIDKey = "F20"
	KeyF21       HIDKey = "F21"
	KeyF22       HIDKey = "F22"
	KeyF23       HIDKey = "F23"
	KeyF24       HIDKey = "F24"
)

var hidKeyCodes = map[HIDKey]byte{
	KeyA:         0x04,
	KeyB:         0x05,
	KeyC:         0x06,
	KeyD:         0x07,
	KeyE:         0x08,
	KeyF:         0x09,
	KeyG:         0x0A,
	KeyH:         0x0B,
	KeyI:         0x0C,
	KeyJ:         0x0D,
	KeyK:         0x0E,
	KeyL:         0x0F,
	KeyM:         0x10,
	KeyN:         0x11,
	KeyO:         0x12,
	KeyP:         0x13,
	KeyQ:         0x14,
	KeyR:         0x15,
	KeyS:         0x16,
	KeyT:         0x17,
	KeyU:         0x18,
	KeyV:         0x19,
	KeyW:         0x1A,
	KeyX:         0x1B,
	KeyY:         0x1C,
	KeyZ:         0x1D,
	Key1:         0x1E,
	Key2:         0x1F,
	Key3:         0x20,
	Key4:         0x21,
	Key5:         0x22,
	Key6:         0x23,
	Key7:         0x24,
	Key8:         0x25,
	Key9:         0x26,
	Key0:         0x27,
	KeyEnter:     0x28,
	KeyEscape:    0x29,
	KeyBackspace: 0x2A,
	KeyTab:       0x2B,
	KeySpace:     0x2C,
	KeyF1:        0x3A,
	KeyF2:        0x3B,
	KeyF3:        0x3C,
	KeyF4:        0x3D,
	KeyF5:        0x3E,
	KeyF6:        0x3F,
	KeyF7:        0x40,
	KeyF8:        0x41,
	KeyF9:        0x42,
	KeyF10:       0x43,
	KeyF11:       0x44,
	KeyF12:       0x45,
	KeyF13:       0x68,
	KeyF14:       0x69,
	KeyF15:       0x6A,
	KeyF16:       0x6B,
	KeyF17:       0x6C,
	KeyF18:       0x6D,
	KeyF19:       0x6E,
	KeyF20:       0x6F,
	KeyF21:       0x70,
	KeyF22:       0x71,
	KeyF23:       0x72,
	KeyF24:       0x73,
}

var modifierAliases = map[string]Modifier{
	"ctrl":    ModifierCtrl,
	"control": ModifierCtrl,
	"shift":   ModifierShift,
	"alt":     ModifierAlt,
	"win":     ModifierWin,
	"meta":    ModifierWin,
	"super":   ModifierWin,
}

var keyAliases = map[string]HIDKey{
	"a": KeyA, "b": KeyB, "c": KeyC, "d": KeyD, "e": KeyE, "f": KeyF, "g": KeyG, "h": KeyH, "i": KeyI, "j": KeyJ, "k": KeyK, "l": KeyL, "m": KeyM,
	"n": KeyN, "o": KeyO, "p": KeyP, "q": KeyQ, "r": KeyR, "s": KeyS, "t": KeyT, "u": KeyU, "v": KeyV, "w": KeyW, "x": KeyX, "y": KeyY, "z": KeyZ,
	"1": Key1, "2": Key2, "3": Key3, "4": Key4, "5": Key5, "6": Key6, "7": Key7, "8": Key8, "9": Key9, "0": Key0,
	"enter": KeyEnter, "escape": KeyEscape, "esc": KeyEscape, "backspace": KeyBackspace, "tab": KeyTab, "space": KeySpace,
	"f1": KeyF1, "f2": KeyF2, "f3": KeyF3, "f4": KeyF4, "f5": KeyF5, "f6": KeyF6, "f7": KeyF7, "f8": KeyF8, "f9": KeyF9, "f10": KeyF10, "f11": KeyF11, "f12": KeyF12,
	"f13": KeyF13, "f14": KeyF14, "f15": KeyF15, "f16": KeyF16, "f17": KeyF17, "f18": KeyF18, "f19": KeyF19, "f20": KeyF20, "f21": KeyF21, "f22": KeyF22, "f23": KeyF23, "f24": KeyF24,
}

func HIDKeyCode(key HIDKey) (byte, error) {
	code, ok := hidKeyCodes[key]
	if !ok {
		return 0, fmt.Errorf("tecla HID desconocida %q", key)
	}
	return code, nil
}

func ParseModifier(s string) (Modifier, error) {
	modifier, ok := modifierAliases[lower(s)]
	if !ok {
		return "", fmt.Errorf("modificador desconocido %q", s)
	}
	return modifier, nil
}

func ParseHIDKey(s string) (HIDKey, error) {
	key, ok := keyAliases[lower(s)]
	if !ok {
		return "", fmt.Errorf("tecla HID desconocida %q", s)
	}
	return key, nil
}

func AllModifiers() []Modifier {
	return []Modifier{ModifierCtrl, ModifierShift, ModifierAlt, ModifierWin}
}

func AllHIDKeys() []HIDKey {
	return []HIDKey{
		KeyA, KeyB, KeyC, KeyD, KeyE, KeyF, KeyG, KeyH, KeyI, KeyJ, KeyK, KeyL, KeyM,
		KeyN, KeyO, KeyP, KeyQ, KeyR, KeyS, KeyT, KeyU, KeyV, KeyW, KeyX, KeyY, KeyZ,
		Key1, Key2, Key3, Key4, Key5, Key6, Key7, Key8, Key9, Key0,
		KeyEnter, KeyEscape, KeyBackspace, KeyTab, KeySpace,
		KeyF1, KeyF2, KeyF3, KeyF4, KeyF5, KeyF6, KeyF7, KeyF8, KeyF9, KeyF10, KeyF11, KeyF12,
		KeyF13, KeyF14, KeyF15, KeyF16, KeyF17, KeyF18, KeyF19, KeyF20, KeyF21, KeyF22, KeyF23, KeyF24,
	}
}

func lower(s string) string {
	out := make([]byte, len(s))
	for i := range s {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		out[i] = c
	}
	return string(out)
}

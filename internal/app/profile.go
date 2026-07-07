package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/soyunomas/macroknob/internal/protocol"
)

const (
	DefaultProfilePath = "profiles/current.json"
	ProfileVersion     = 1
	DeviceVID          = "0x1189"
	DevicePID          = "0x8890"
	DeviceLayout       = "6keys-1knob"
)

type DeviceProfile struct {
	VID    string `json:"vid"`
	PID    string `json:"pid"`
	Layout string `json:"layout"`
}

type Profile struct {
	Version     int                    `json:"version"`
	Device      DeviceProfile          `json:"device"`
	ProfileName string                 `json:"profileName"`
	Slots       map[string]SlotBinding `json:"slots"`
}

type SlotBinding struct {
	Type     protocol.ActionKind `json:"type"`
	Label    string              `json:"label"`
	Shortcut *ShortcutBinding    `json:"shortcut,omitempty"`
	Media    protocol.MediaCode  `json:"media,omitempty"`
}

type ShortcutBinding struct {
	Modifiers []protocol.Modifier `json:"modifiers"`
	Key       protocol.HIDKey     `json:"key"`
}

func DefaultProfile() Profile {
	p := Profile{
		Version: ProfileVersion,
		Device: DeviceProfile{
			VID:    DeviceVID,
			PID:    DevicePID,
			Layout: DeviceLayout,
		},
		ProfileName: "Current",
		Slots:       make(map[string]SlotBinding),
	}
	for _, slot := range protocol.AllSlots() {
		p.Slots[string(slot)] = SlotBinding{Type: protocol.ActionNone}
	}
	return p
}

func LoadProfile(path string) (Profile, error) {
	if path == "" {
		path = DefaultProfilePath
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultProfile(), nil
	}
	if err != nil {
		return Profile{}, err
	}

	var profile Profile
	if err := json.Unmarshal(data, &profile); err != nil {
		return Profile{}, err
	}
	profile.ensureDefaults()
	return profile, nil
}

func SaveProfile(path string, profile Profile) error {
	if path == "" {
		path = DefaultProfilePath
	}
	profile.ensureDefaults()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func (p *Profile) SetShortcut(slot protocol.SlotID, key protocol.HIDKey, modifiers []protocol.Modifier, label string) error {
	if _, err := protocol.FirmwareSlot(slot); err != nil {
		return err
	}
	if _, err := protocol.HIDKeyCode(key); err != nil {
		return err
	}
	if _, err := protocol.ModifierMask(modifiers); err != nil {
		return err
	}
	if label == "" {
		label = shortcutLabel(modifiers, key)
	}
	p.ensureDefaults()
	p.Slots[string(slot)] = SlotBinding{
		Type:  protocol.ActionShortcut,
		Label: label,
		Shortcut: &ShortcutBinding{
			Modifiers: modifiers,
			Key:       key,
		},
	}
	return nil
}

func (p *Profile) SetMedia(slot protocol.SlotID, code protocol.MediaCode, label string) error {
	if _, err := protocol.FirmwareSlot(slot); err != nil {
		return err
	}
	if _, err := protocol.ConsumerCode(code); err != nil {
		return err
	}
	if label == "" {
		label = string(code)
	}
	p.ensureDefaults()
	p.Slots[string(slot)] = SlotBinding{
		Type:  protocol.ActionMedia,
		Label: label,
		Media: code,
	}
	return nil
}

func (p *Profile) Clear(slot protocol.SlotID) error {
	if _, err := protocol.FirmwareSlot(slot); err != nil {
		return err
	}
	p.ensureDefaults()
	p.Slots[string(slot)] = SlotBinding{Type: protocol.ActionNone}
	return nil
}

func (p Profile) Binding(slot protocol.SlotID) SlotBinding {
	if binding, ok := p.Slots[string(slot)]; ok {
		return binding
	}
	return SlotBinding{Type: protocol.ActionNone}
}

func (p Profile) Packets(slot protocol.SlotID) ([]protocol.Packet, error) {
	binding := p.Binding(slot)
	switch binding.Type {
	case protocol.ActionNone, "":
		return protocol.ClearPackets(slot)
	case protocol.ActionShortcut:
		if binding.Shortcut == nil {
			return nil, fmt.Errorf("slot %s es shortcut pero no tiene datos shortcut", slot)
		}
		return protocol.ShortcutPackets(slot, binding.Shortcut.Modifiers, binding.Shortcut.Key)
	case protocol.ActionMedia:
		return protocol.MediaPackets(slot, binding.Media)
	default:
		return nil, fmt.Errorf("tipo de accion desconocido %q en slot %s", binding.Type, slot)
	}
}

func (p Profile) AllPackets() (map[string][]protocol.Packet, error) {
	out := make(map[string][]protocol.Packet)
	for _, slot := range protocol.AllSlots() {
		packets, err := p.Packets(slot)
		if err != nil {
			return nil, err
		}
		out[string(slot)] = packets
	}
	return out, nil
}

func (p *Profile) ensureDefaults() {
	if p.Version == 0 {
		p.Version = ProfileVersion
	}
	if p.Device.VID == "" {
		p.Device.VID = DeviceVID
	}
	if p.Device.PID == "" {
		p.Device.PID = DevicePID
	}
	if p.Device.Layout == "" {
		p.Device.Layout = DeviceLayout
	}
	if p.ProfileName == "" {
		p.ProfileName = "Current"
	}
	if p.Slots == nil {
		p.Slots = make(map[string]SlotBinding)
	}
	for _, slot := range protocol.AllSlots() {
		if _, ok := p.Slots[string(slot)]; !ok {
			p.Slots[string(slot)] = SlotBinding{Type: protocol.ActionNone}
		}
	}
}

func shortcutLabel(modifiers []protocol.Modifier, key protocol.HIDKey) string {
	if len(modifiers) == 0 {
		return string(key)
	}
	label := ""
	for i, modifier := range modifiers {
		if i > 0 {
			label += "+"
		}
		label += string(modifier)
	}
	return label + "+" + string(key)
}

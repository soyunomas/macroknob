package app

import (
	"path/filepath"
	"testing"

	"github.com/soyunomas/macroknob/internal/protocol"
)

func TestDefaultProfileHasAllSlots(t *testing.T) {
	profile := DefaultProfile()
	for _, slot := range protocol.AllSlots() {
		if _, ok := profile.Slots[string(slot)]; !ok {
			t.Fatalf("falta slot %s", slot)
		}
	}
}

func TestProfileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile.json")
	profile := DefaultProfile()
	if err := profile.SetShortcut(protocol.SlotK1, protocol.KeyC, []protocol.Modifier{protocol.ModifierCtrl}, "Copy"); err != nil {
		t.Fatalf("SetShortcut devolvio error: %v", err)
	}
	if err := profile.SetMedia(protocol.SlotKnobCW, protocol.MediaVolumeUp, "Volume Up"); err != nil {
		t.Fatalf("SetMedia devolvio error: %v", err)
	}
	if err := SaveProfile(path, profile); err != nil {
		t.Fatalf("SaveProfile devolvio error: %v", err)
	}

	loaded, err := LoadProfile(path)
	if err != nil {
		t.Fatalf("LoadProfile devolvio error: %v", err)
	}
	if got := loaded.Binding(protocol.SlotK1).Shortcut.Key; got != protocol.KeyC {
		t.Fatalf("K1 key = %s, want %s", got, protocol.KeyC)
	}
	if got := loaded.Binding(protocol.SlotKnobCW).Media; got != protocol.MediaVolumeUp {
		t.Fatalf("knob_cw media = %s, want %s", got, protocol.MediaVolumeUp)
	}
}

func TestProfilePackets(t *testing.T) {
	profile := DefaultProfile()
	if err := profile.SetShortcut(protocol.SlotK1, protocol.KeyC, []protocol.Modifier{protocol.ModifierCtrl}, ""); err != nil {
		t.Fatalf("SetShortcut devolvio error: %v", err)
	}
	packets, err := profile.Packets(protocol.SlotK1)
	if err != nil {
		t.Fatalf("Packets devolvio error: %v", err)
	}
	if len(packets) != 4 {
		t.Fatalf("len(packets) = %d, want 4", len(packets))
	}
}

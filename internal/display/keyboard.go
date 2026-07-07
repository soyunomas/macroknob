package display

import (
	"fmt"
	"io"
	"strings"

	"github.com/soyunomas/macroknob/internal/app"
	"github.com/soyunomas/macroknob/internal/protocol"
)

func WriteKeyboard(w io.Writer, profile app.Profile, selected protocol.SlotID) {
	cell := func(slot protocol.SlotID) string {
		binding := profile.Binding(slot)
		label := DescribeBinding(binding)
		title := string(slot)
		if selected == slot {
			title = "*" + title
		}
		return fmt.Sprintf("%-4s %-9s", title, truncate(label, 9))
	}
	knobCell := func(slot protocol.SlotID) string {
		label := truncate(DescribeBinding(profile.Binding(slot)), 9)
		if selected == slot {
			return "*" + label
		}
		return label
	}

	fmt.Fprintln(w, "Macropad 6K + knob")
	fmt.Fprintf(w, "[%-14s] [%-14s] [%-14s]  CCW   %-10s\n", cell(protocol.SlotK1), cell(protocol.SlotK2), cell(protocol.SlotK3), knobCell(protocol.SlotKnobCCW))
	fmt.Fprintf(w, "[%-14s] [%-14s] [%-14s]  PRESS %-10s\n", cell(protocol.SlotK4), cell(protocol.SlotK5), cell(protocol.SlotK6), knobCell(protocol.SlotKnobPress))
	fmt.Fprintf(w, "                                             CW    %-10s\n", knobCell(protocol.SlotKnobCW))
	fmt.Fprintln(w, "")
}

func WriteSlotList(w io.Writer, profile app.Profile) {
	for _, slot := range protocol.AllSlots() {
		binding := profile.Binding(slot)
		fmt.Fprintf(w, "%-10s %-9s %s\n", slot, binding.Type, DescribeBinding(binding))
	}
}

func DescribeBinding(binding app.SlotBinding) string {
	switch binding.Type {
	case protocol.ActionShortcut:
		if binding.Shortcut == nil {
			return "(shortcut incompleto)"
		}
		parts := make([]string, 0, len(binding.Shortcut.Modifiers)+1)
		for _, modifier := range binding.Shortcut.Modifiers {
			parts = append(parts, string(modifier))
		}
		parts = append(parts, string(binding.Shortcut.Key))
		return strings.Join(parts, "+")
	case protocol.ActionMedia:
		return string(binding.Media)
	default:
		return "-"
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	if max <= 1 {
		return s[:max]
	}
	return s[:max-1] + "."
}

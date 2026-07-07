package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/soyunomas/macroknob/internal/app"
	"github.com/soyunomas/macroknob/internal/device"
	"github.com/soyunomas/macroknob/internal/display"
	"github.com/soyunomas/macroknob/internal/protocol"
	"github.com/soyunomas/macroknob/internal/webui"
)

var (
	version = "dev"
	commit  = "none"
)

type options struct {
	profilePath string
	addr        string
	dryRun      bool
	args        []string
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string) error {
	opts, err := parseOptions(args)
	if err != nil {
		return err
	}
	if len(opts.args) == 0 {
		profile, err := app.LoadProfile(opts.profilePath)
		if err != nil {
			return err
		}
		display.WriteKeyboard(os.Stdout, profile, "")
		printUsage()
		return nil
	}

	switch opts.args[0] {
	case "version", "--version", "-v":
		fmt.Printf("macroknob %s (%s)\n", version, commit)
		return nil
	case "help", "--help", "-h":
		printUsage()
		return nil
	case "slots":
		return printSlots()
	case "draw":
		profile, err := app.LoadProfile(opts.profilePath)
		if err != nil {
			return err
		}
		selected, err := selectedSlot(opts.args[1:])
		if err != nil {
			return err
		}
		display.WriteKeyboard(os.Stdout, profile, selected)
		return nil
	case "list":
		profile, err := app.LoadProfile(opts.profilePath)
		if err != nil {
			return err
		}
		display.WriteKeyboard(os.Stdout, profile, "")
		display.WriteSlotList(os.Stdout, profile)
		return nil
	case "set-shortcut":
		return setShortcut(opts)
	case "set-media":
		return setMedia(opts)
	case "clear":
		return clearSlot(opts)
	case "packets":
		return printPackets(opts)
	case "doctor":
		fmt.Print(device.USBPermissionHint())
		return nil
	case "upload":
		return upload(opts)
	case "gui":
		return serveGUI(opts)
	default:
		return fmt.Errorf("comando desconocido %q\n\n%s", opts.args[0], usageText())
	}
}

func parseOptions(args []string) (options, error) {
	opts := options{
		profilePath: app.DefaultProfilePath,
		addr:        "127.0.0.1:8787",
	}
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--profile":
			i++
			if i >= len(args) {
				return opts, errors.New("falta valor para --profile")
			}
			opts.profilePath = args[i]
		case "--addr":
			i++
			if i >= len(args) {
				return opts, errors.New("falta valor para --addr")
			}
			opts.addr = args[i]
		case "--dry-run":
			opts.dryRun = true
		default:
			opts.args = append(opts.args, args[i])
		}
	}
	return opts, nil
}

func upload(opts options) error {
	if len(opts.args) > 2 {
		return errors.New("uso: macroknob upload [SLOT|all] [--dry-run]")
	}
	profile, err := app.LoadProfile(opts.profilePath)
	if err != nil {
		return err
	}
	display.WriteKeyboard(os.Stdout, profile, "")

	slots, err := uploadSlots(opts.args[1:])
	if err != nil {
		return err
	}

	var dev device.Device
	if opts.dryRun {
		dev = device.NewMockDevice(nil)
		fmt.Println("Modo dry-run: no se escribe al USB.")
	} else {
		dev = device.NewUSBDevice()
		fmt.Println("Modo USB real: se escribiran paquetes al dispositivo.")
	}
	return device.UploadProfile(os.Stdout, dev, profile, slots)
}

func setShortcut(opts options) error {
	if len(opts.args) < 3 {
		return errors.New("uso: macroknob set-shortcut SLOT KEY [Ctrl] [Shift] [Alt] [Win]")
	}
	slot, err := protocol.ParseSlotID(opts.args[1])
	if err != nil {
		return err
	}
	key, err := protocol.ParseHIDKey(opts.args[2])
	if err != nil {
		return err
	}
	modifiers := make([]protocol.Modifier, 0, len(opts.args)-3)
	for _, raw := range opts.args[3:] {
		modifier, err := protocol.ParseModifier(raw)
		if err != nil {
			return err
		}
		modifiers = append(modifiers, modifier)
	}

	profile, err := app.LoadProfile(opts.profilePath)
	if err != nil {
		return err
	}
	if err := profile.SetShortcut(slot, key, modifiers, ""); err != nil {
		return err
	}
	if err := app.SaveProfile(opts.profilePath, profile); err != nil {
		return err
	}
	display.WriteKeyboard(os.Stdout, profile, slot)
	fmt.Printf("Guardado en %s\n", opts.profilePath)
	return nil
}

func setMedia(opts options) error {
	if len(opts.args) != 3 {
		return errors.New("uso: macroknob set-media SLOT MEDIA")
	}
	slot, err := protocol.ParseSlotID(opts.args[1])
	if err != nil {
		return err
	}
	media, err := protocol.ParseMediaCode(opts.args[2])
	if err != nil {
		return err
	}

	profile, err := app.LoadProfile(opts.profilePath)
	if err != nil {
		return err
	}
	if err := profile.SetMedia(slot, media, ""); err != nil {
		return err
	}
	if err := app.SaveProfile(opts.profilePath, profile); err != nil {
		return err
	}
	display.WriteKeyboard(os.Stdout, profile, slot)
	fmt.Printf("Guardado en %s\n", opts.profilePath)
	return nil
}

func clearSlot(opts options) error {
	if len(opts.args) != 2 {
		return errors.New("uso: macroknob clear SLOT")
	}
	slot, err := protocol.ParseSlotID(opts.args[1])
	if err != nil {
		return err
	}

	profile, err := app.LoadProfile(opts.profilePath)
	if err != nil {
		return err
	}
	if err := profile.Clear(slot); err != nil {
		return err
	}
	if err := app.SaveProfile(opts.profilePath, profile); err != nil {
		return err
	}
	display.WriteKeyboard(os.Stdout, profile, slot)
	fmt.Printf("Guardado en %s\n", opts.profilePath)
	return nil
}

func printPackets(opts options) error {
	profile, err := app.LoadProfile(opts.profilePath)
	if err != nil {
		return err
	}
	display.WriteKeyboard(os.Stdout, profile, "")

	if len(opts.args) > 2 {
		return errors.New("uso: macroknob packets [SLOT|all]")
	}
	if len(opts.args) == 2 && opts.args[1] != "all" {
		slot, err := protocol.ParseSlotID(opts.args[1])
		if err != nil {
			return err
		}
		return writePacketsForSlot(profile, slot)
	}
	for _, slot := range protocol.AllSlots() {
		if err := writePacketsForSlot(profile, slot); err != nil {
			return err
		}
	}
	return nil
}

func writePacketsForSlot(profile app.Profile, slot protocol.SlotID) error {
	packets, err := profile.Packets(slot)
	if err != nil {
		return err
	}
	fmt.Printf("%s:\n", slot)
	for _, packet := range packets {
		fmt.Printf("  % X\n", packet[:])
	}
	return nil
}

func serveGUI(opts options) error {
	profile, err := app.LoadProfile(opts.profilePath)
	if err != nil {
		return err
	}
	if err := app.SaveProfile(opts.profilePath, profile); err != nil {
		return err
	}

	display.WriteKeyboard(os.Stdout, profile, "")
	fmt.Printf("GUI local: http://%s\n", opts.addr)
	fmt.Printf("Perfil: %s\n", opts.profilePath)
	server := &http.Server{
		Addr:    opts.addr,
		Handler: webui.NewServer(profile, opts.profilePath).Handler(),
	}
	return server.ListenAndServe()
}

func printSlots() error {
	for _, slot := range protocol.AllSlots() {
		fw, err := protocol.FirmwareSlot(slot)
		if err != nil {
			return err
		}
		fmt.Printf("%-10s -> 0x%02X\n", strings.TrimSpace(string(slot)), fw)
	}
	return nil
}

func selectedSlot(args []string) (protocol.SlotID, error) {
	if len(args) == 0 {
		return "", nil
	}
	return protocol.ParseSlotID(args[0])
}

func uploadSlots(args []string) ([]protocol.SlotID, error) {
	if len(args) == 0 || args[0] == "all" {
		return protocol.AllSlots(), nil
	}
	slot, err := protocol.ParseSlotID(args[0])
	if err != nil {
		return nil, err
	}
	return []protocol.SlotID{slot}, nil
}

func printUsage() {
	fmt.Print(usageText())
}

func usageText() string {
	return `Uso:
  macroknob draw [SLOT]
  macroknob list
  macroknob set-shortcut SLOT KEY [Ctrl] [Shift] [Alt] [Win]
  macroknob set-media SLOT MEDIA
  macroknob clear SLOT
  macroknob packets [SLOT|all]
  macroknob doctor
  macroknob upload [SLOT|all] [--dry-run]
  macroknob gui [--addr 127.0.0.1:8787]

Opciones:
  --profile PATH   Perfil JSON a usar (por defecto profiles/current.json)
  --addr ADDR      Direccion de la GUI local
  --dry-run        Simula upload sin escribir al USB

Ejemplos:
  macroknob set-shortcut K1 C Ctrl
  macroknob set-media knob_cw volume_up
  macroknob upload all --dry-run
  macroknob clear K3
  macroknob gui
`
}

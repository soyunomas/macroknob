package device

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func USBPermissionHint() string {
	nodes, err := findUSBNodes(TargetVID, TargetPID)
	if err != nil || len(nodes) == 0 {
		return fmt.Sprintf("\nNo encuentro el nodo /dev/bus/usb para 0x%04X:0x%04X.", TargetVID, TargetPID)
	}

	var b strings.Builder
	b.WriteString("\nPermisos USB insuficientes. Nodos detectados:\n")
	for _, node := range nodes {
		b.WriteString("  ")
		b.WriteString(node)
		if info, err := os.Stat(node); err == nil {
			b.WriteString(" ")
			b.WriteString(info.Mode().Perm().String())
		}
		b.WriteByte('\n')
	}
	b.WriteString("\nArreglo permanente:\n")
	b.WriteString(`sudo tee /etc/udev/rules.d/50-usb-macrokeyboard.rules >/dev/null <<'EOF'` + "\n")
	b.WriteString(`SUBSYSTEM=="usb", ATTR{idVendor}=="1189", ATTR{idProduct}=="8890", TAG+="uaccess", MODE="0666"` + "\n")
	b.WriteString("EOF\n")
	b.WriteString("sudo udevadm control --reload-rules\n")
	b.WriteString("sudo udevadm trigger\n")
	b.WriteString("desconecta y reconecta el macropad\n\n")
	b.WriteString("Arreglo temporal para esta conexion:\n")
	for _, node := range nodes {
		b.WriteString("sudo chmod a+rw ")
		b.WriteString(node)
		b.WriteByte('\n')
	}
	return b.String()
}

func findUSBNodes(vid, pid uint16) ([]string, error) {
	matches, err := filepath.Glob("/sys/bus/usb/devices/*/idVendor")
	if err != nil {
		return nil, err
	}

	var nodes []string
	for _, vendorPath := range matches {
		dir := filepath.Dir(vendorPath)
		vendor, err := readTrim(vendorPath)
		if err != nil || !strings.EqualFold(vendor, fmt.Sprintf("%04x", vid)) {
			continue
		}
		product, err := readTrim(filepath.Join(dir, "idProduct"))
		if err != nil || !strings.EqualFold(product, fmt.Sprintf("%04x", pid)) {
			continue
		}
		busRaw, err := readTrim(filepath.Join(dir, "busnum"))
		if err != nil {
			continue
		}
		devRaw, err := readTrim(filepath.Join(dir, "devnum"))
		if err != nil {
			continue
		}
		bus, err := strconv.Atoi(busRaw)
		if err != nil {
			continue
		}
		dev, err := strconv.Atoi(devRaw)
		if err != nil {
			continue
		}
		nodes = append(nodes, fmt.Sprintf("/dev/bus/usb/%03d/%03d", bus, dev))
	}
	return nodes, nil
}

func readTrim(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

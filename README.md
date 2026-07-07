# 🎛️ Macroknob

![Go](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go&logoColor=white)![License](https://img.shields.io/badge/license-MIT-green)![Platform](https://img.shields.io/badge/platform-Linux%20USB-lightgrey)

Configurador en Go para macropads USB `VID 0x1189 / PID 0x8890`, variante **6 botones + 1 knob**.

Permite configurar el dispositivo por comandos o desde una GUI local en navegador, guardar perfiles JSON, revisar los paquetes antes de escribir y grabar la configuración por USB en Linux.

**CLI + GUI local + USB real**, sin depender del software del vendedor.

## ✨ Funciones

- 🎛️ Vista del macropad 3x2 + knob en CLI y GUI.
- ⌨️ Edición de botones `K1` a `K6`.
- 🔄 Edición de acciones del knob: `CCW`, `press`, `CW`.
- Acciones `shortcut`, `media` y `none`.
- Perfiles JSON reutilizables.
- Modo `dry-run` para revisar paquetes antes de escribir.
- 🔌 Escritura USB real usando `libusb/gousb`.
- 🩺 Diagnóstico de permisos USB con `macroknob doctor`.

## 🎛️ Layout soportado

```text
┌──────┐ ┌──────┐ ┌──────┐     ╭───────╮
│  K1  │ │  K2  │ │  K3  │     │ Knob  │
├──────┤ ├──────┤ ├──────┤     │ Press │
│  K4  │ │  K5  │ │  K6  │     ╰───────╯
└──────┘ └──────┘ └──────┘    ◀ CCW  CW ▶
```

| Slot UI | Slot firmware |
|---|---:|
| K1 | `0x01` |
| K2 | `0x02` |
| K3 | `0x03` |
| K4 | `0x04` |
| K5 | `0x05` |
| K6 | `0x06` |
| Knob CCW | `0x0D` |
| Knob press | `0x0E` |
| Knob CW | `0x0F` |

## 🚀 Inicio rápido

Instala la dependencia USB de Linux:

```bash
sudo apt install libusb-1.0-0-dev
```

Compila:

```bash
make build
```

Abre la GUI local:

```bash
./build/macroknob gui
```

Después abre:

```text
http://127.0.0.1:8787
```

## 🧩 Configuración por comandos

El perfil por defecto es `profiles/current.json`. También puedes pasar otro con `--profile`.

```bash
./build/macroknob draw
./build/macroknob list
./build/macroknob set-shortcut K1 C Ctrl
./build/macroknob set-shortcut knob_press Enter
./build/macroknob set-media knob_ccw volume_down
./build/macroknob set-media knob_cw volume_up
./build/macroknob clear K3
```

Ver paquetes sin escribir:

```bash
./build/macroknob packets all
```

Simular subida:

```bash
./build/macroknob --profile profiles/linux.json upload all --dry-run
```

Grabar en el dispositivo:

```bash
./build/macroknob --profile profiles/linux.json upload all
```

Para una prueba rápida con permisos de root:

```bash
sudo ./build/macroknob --profile profiles/linux.json upload all
```

## 🖥️ GUI local

La GUI se sirve desde el propio binario:

```bash
./build/macroknob gui
```

Incluye:

- dibujo del teclado y knob;
- editor de slot;
- selector de acción;
- guardado de perfil JSON;
- vista previa de paquetes;
- botón de simulación;
- botón de subida USB con confirmación.

## 🔌 Permisos USB en Linux

Si `upload` falla con `libusb: bad access`, ejecuta:

```bash
./build/macroknob doctor
```

Regla udev recomendada:

```bash
sudo tee /etc/udev/rules.d/50-usb-macrokeyboard.rules >/dev/null <<'EOF'
SUBSYSTEM=="usb", ATTR{idVendor}=="1189", ATTR{idProduct}=="8890", TAG+="uaccess", MODE="0666"
EOF

sudo udevadm control --reload-rules
sudo udevadm trigger
```

Después desconecta y reconecta el macropad.

## 🛠️ Build

```bash
make build          # sistema actual, con USB real en Linux
make build-linux    # Linux amd64, portable sin USB real
make build-windows  # Windows amd64, portable sin USB real
make build-raspi    # Raspberry Pi OS 32-bit armv7
make build-raspi64  # Raspberry Pi OS 64-bit arm64
make build-all
make test
```

`make build` usa `CGO_ENABLED=1` para habilitar `libusb/gousb`. Los builds cruzados usan `CGO_ENABLED=0`, por lo que compilan CLI y GUI, pero dejan el backend USB real deshabilitado.

## 📦 Perfiles

Ejemplo de perfil diario para Linux:

```bash
./build/macroknob --profile profiles/linux.json list
```

Slots aceptados:

```text
K1 K2 K3 K4 K5 K6 knob_ccw knob_press knob_cw
```

Acciones multimedia aceptadas:

```text
volume_down volume_up mute play_pause next previous stop
```

## 🧱 Arquitectura

```text
cmd/macroknob        CLI y servidor GUI
internal/app         perfiles y estado
internal/protocol    slots, keycodes, media y paquetes HID
internal/device      mock, upload y USB real
internal/display     dibujo compacto del macropad en terminal
internal/webui       GUI local embebida
docs/                notas de protocolo
profiles/            perfiles JSON
```

El endpoint USB de configuración observado es:

```text
config=1 interface=1 alt=0 endpoint=0x02 OUT
```

Los paquetes de configuración son reportes HID de 64 bytes con report ID `0x03`.

## 📄 Licencia

MIT. Ver [LICENSE](LICENSE).

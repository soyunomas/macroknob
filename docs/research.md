# docs/research.md

## Repositorios revisados

### kriomant/ch57x-keyboard-tool

URL: https://github.com/kriomant/ch57x-keyboard-tool

Hallazgos:

- Soporta `1189:8890`, `1189:8840` y `1189:8842`.
- Declara soporte para variante `3x2 with 1 knob`.
- Usa Rust y `rusb`.
- El modelo `0x8890` usa endpoint preferente `0x02`.
- Implementa una abstracción de teclado con `bind_key`.
- Para `Keyboard8890`, inicia binding, manda uno o más mensajes y finaliza con `AA AA`.
- Incluye soporte para teclado, media y mouse en su driver `k8890`.
- Rellena mensajes a 64 bytes mediante helper central.

Implicación para Go:

- Implementar primero un paquete `internal/protocol`.
- Usar tests equivalentes a los del driver Rust.
- No acoplar el protocolo a la GUI.

### nonatofabio/macrokey-driver

URL: https://github.com/nonatofabio/macrokey-driver

Hallazgos:

- Enfocado explícitamente en `VID 1189 / PID 8890`.
- Modelo documentado: 6 botones + rotary encoder.
- Usa Python + pyusb.
- Define:
  - `CONFIG_INTERFACE = 1`,
  - `CONFIG_ENDPOINT = 0x02`,
  - botones `0x01..0x06`,
  - knob CW `0x0F`,
  - knob CCW `0x0D`,
  - knob click `0x0E`.
- Secuencia simple:
  - init,
  - query/control,
  - set,
  - save.
- Incluye monitor básico de hidraw.

Implicación para Go:

- Usar esos IDs como base para el MVP.
- Implementar `WritePacket`.
- Añadir modo monitor más tarde, no en MVP.

### rodoramco/6keys-1knob_Keyboard_Config

URL: https://github.com/rodoramco/6keys-1knob_Keyboard_Config

Hallazgos:

- App de configuración en un solo HTML.
- UI visual para 6 teclas + knob.
- Soporta perfiles, presets, import/export JSON y WebHID.
- Declara `USB VID 0x1189`, `USB PID 0x8890`, `Keys 6 + 1 rotary knob`.
- Usa report ID `0x03`.
- Documenta layout K1–K6 + knob.
- La UI separa:
  - device layout,
  - key editor,
  - send/log tools.

Implicación para Go:

- La UI debe copiar el concepto, no el código:
  - panel visual,
  - editor lateral,
  - logs.
- Mantener perfiles JSON desde el principio.

### cho45/webhid-mini-keyboard-configurator

URL: https://github.com/cho45/webhid-mini-keyboard-configurator

Hallazgos:

- Configurador WebHID para mini keyboards.
- Documenta limitaciones de WebHID:
  - Chrome puede bloquear escrituras HID,
  - Edge suele ser más permisivo,
  - Firefox/Safari no soportan WebHID.
- Protocolo descrito como custom HID de 8 bytes en reportes.

Implicación para Go:

- Una app nativa evita limitaciones de WebHID del navegador.
- Aun así, mantener logs de descriptor/endpoint como herramienta diagnóstica.

### devkev/hid-minikb-libusb

URL: https://github.com/devkev/hid-minikb-libusb

Hallazgos:

- Proyecto Linux/libusb para dispositivos `1189:8890`.
- El autor migró a libusb tras no conseguir hacerlo con hidraw.
- Advierte que el software propietario del vendedor es Windows-only y problemático.
- Requiere compilar y ejecutar con permisos elevados.

Implicación para Go:

- Considerar libusb/gousb antes que hidraw puro.
- Documentar permisos Linux.
- Evitar software propietario.

### jonnytest1/minikeyboard

URL: https://github.com/jonnytest1/minikeyboard

Hallazgos:

- Confirma funcionamiento con `1189:8890`.
- Indica que para layouts distintos conviene contar botones de izquierda a derecha y de arriba a abajo, manteniendo knobs a la derecha.
- Sugiere que el mismo VID/PID puede cubrir hasta 16 keys y 3 knobs, aunque el MVP no debe generalizar.

Implicación para Go:

- Para 6 botones, usar orden visual:
  - fila 1: K1 K2 K3,
  - fila 2: K4 K5 K6,
  - knob a la derecha.

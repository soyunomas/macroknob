# docs/protocol.md

## Dispositivo objetivo

```text
VID: 0x1189
PID: 0x8890
Variante MVP: 6 botones + 1 rotary encoder
```

## Acciones configurables

```text
K1
K2
K3
K4
K5
K6
knob_ccw
knob_press
knob_cw
```

## Slot IDs

```text
K1         -> 0x01
K2         -> 0x02
K3         -> 0x03
K4         -> 0x04
K5         -> 0x05
K6         -> 0x06
knob_ccw   -> 0x0D
knob_press -> 0x0E
knob_cw    -> 0x0F
```

## Endpoint

Endpoint de salida observado para configuración:

```text
config=1 interface=1 alt=0 endpoint=0x02 OUT
```

La interfaz por defecto `0` expone `0x81 IN` y no sirve para escribir la configuración.

## Tamaño de paquete

Cada mensaje debe ser enviado como paquete de 64 bytes, rellenando con cero.

Función conceptual:

```go
func Pad64(prefix []byte) ([64]byte, error) {
    var out [64]byte
    if len(prefix) > 64 {
        return out, ErrPacketTooLong
    }
    copy(out[:], prefix)
    return out, nil
}
```

## Modificadores

```text
Ctrl  -> 0x01
Shift -> 0x02
Alt   -> 0x04
Win   -> 0x08
```

Combinaciones por OR bitwise.

Ejemplo:

```text
Ctrl+Shift -> 0x03
Ctrl+Alt   -> 0x05
```

## HID keycodes mínimos

```text
A -> 0x04
B -> 0x05
C -> 0x06
D -> 0x07
E -> 0x08
F -> 0x09
...
Z -> 0x1D

1 -> 0x1E
2 -> 0x1F
3 -> 0x20
4 -> 0x21
5 -> 0x22
6 -> 0x23
7 -> 0x24
8 -> 0x25
9 -> 0x26
0 -> 0x27

Enter     -> 0x28
Escape    -> 0x29
Backspace -> 0x2A
Tab       -> 0x2B
Space     -> 0x2C

F1  -> 0x3A
F2  -> 0x3B
...
F12 -> 0x45

F13 -> 0x68
F14 -> 0x69
F15 -> 0x6A
F16 -> 0x6B
F17 -> 0x6C
F18 -> 0x6D
F19 -> 0x6E
F20 -> 0x6F
F21 -> 0x70
F22 -> 0x71
F23 -> 0x72
F24 -> 0x73
```

## Media codes mínimos

Consumer Control:

```text
Volume Down -> 0x00EA
Volume Up   -> 0x00E9
Mute        -> 0x00E2
Play/Pause  -> 0x00CD
Next        -> 0x00B5
Previous    -> 0x00B6
Stop        -> 0x00B7
```

## Secuencia shortcut MVP

Para capa 1:

```text
start:
03 FE 01 01 01 00 00 00 00 ...

empty/init:
03 SLOT 11 01 00 00 00 00 00 ...

actual:
03 SLOT 11 01 01 MOD KEYCODE 00 00 ...

finish:
03 AA AA 00 00 00 00 00 00 ...
```

Ejemplo conceptual: K1 = Ctrl+C.

```text
03 FE 01 01 01 ...
03 01 11 01 00 00 00 ...
03 01 11 01 01 01 06 ...
03 AA AA ...
```

## Secuencia media MVP

Para capa 1:

```text
start:
03 FE 01 01 01 ...

media:
03 SLOT 12 LOW HIGH 00 00 ...

finish:
03 AA AA ...
```

Ejemplo conceptual: knob CW = Volume Up.

```text
slot = 0x0F
consumer code = 0x00E9
low = 0xE9
high = 0x00
```

Paquete central:

```text
03 0F 12 E9 00 00 00 ...
```

## Clear assignment

Usar acción `none/null` y enviar una secuencia clara validada por tests. Mantenerla aislada para poder corregirla si el hardware requiere patrón distinto.

## Incertidumbres

- El patrón de binding confirmado por `kriomant/ch57x-keyboard-tool` para `k8890` usa `FE`.
- Confirmar si `config=1 interface=1 alt=0 endpoint=0x02 OUT` se mantiene en todos los lotes del mismo modelo.
- Confirmar si media requiere siempre low/high o si acepta un byte según modo.
- Confirmar persistencia tras desconectar físicamente.

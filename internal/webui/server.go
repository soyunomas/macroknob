package webui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/soyunomas/macroknob/internal/app"
	"github.com/soyunomas/macroknob/internal/device"
	"github.com/soyunomas/macroknob/internal/protocol"
)

type Server struct {
	mu      sync.Mutex
	profile app.Profile
	path    string
}

func NewServer(profile app.Profile, profilePath string) *Server {
	return &Server{profile: profile, path: profilePath}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.index)
	mux.HandleFunc("/api/meta", s.meta)
	mux.HandleFunc("/api/profile", s.profileAPI)
	mux.HandleFunc("/api/slot", s.slotAPI)
	mux.HandleFunc("/api/packets", s.packetsAPI)
	mux.HandleFunc("/api/upload", s.uploadAPI)
	return mux
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}

func (s *Server) meta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{
		"slots":     protocol.AllSlots(),
		"keys":      protocol.AllHIDKeys(),
		"modifiers": protocol.AllModifiers(),
		"media":     protocol.AllMediaCodes(),
	})
}

func (s *Server) profileAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "metodo no permitido", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, s.profile)
}

func (s *Server) slotAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "metodo no permitido", http.StatusMethodNotAllowed)
		return
	}
	var req slotRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	slot, err := protocol.ParseSlotID(req.Slot)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	switch protocol.ActionKind(req.Type) {
	case protocol.ActionNone:
		err = s.profile.Clear(slot)
	case protocol.ActionShortcut:
		key, parseErr := protocol.ParseHIDKey(req.Key)
		if parseErr != nil {
			http.Error(w, parseErr.Error(), http.StatusBadRequest)
			return
		}
		modifiers := make([]protocol.Modifier, 0, len(req.Modifiers))
		for _, raw := range req.Modifiers {
			modifier, parseErr := protocol.ParseModifier(raw)
			if parseErr != nil {
				http.Error(w, parseErr.Error(), http.StatusBadRequest)
				return
			}
			modifiers = append(modifiers, modifier)
		}
		err = s.profile.SetShortcut(slot, key, modifiers, strings.TrimSpace(req.Label))
	case protocol.ActionMedia:
		media, parseErr := protocol.ParseMediaCode(req.Media)
		if parseErr != nil {
			http.Error(w, parseErr.Error(), http.StatusBadRequest)
			return
		}
		err = s.profile.SetMedia(slot, media, strings.TrimSpace(req.Label))
	default:
		err = fmt.Errorf("tipo de accion desconocido %q", req.Type)
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := app.SaveProfile(s.path, s.profile); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, s.profile)
}

func (s *Server) packetsAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "metodo no permitido", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make(map[string][]string)
	for _, slot := range protocol.AllSlots() {
		packets, err := s.profile.Packets(slot)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		lines := make([]string, 0, len(packets))
		for _, packet := range packets {
			lines = append(lines, fmt.Sprintf("% X", packet[:]))
		}
		out[string(slot)] = lines
	}
	writeJSON(w, out)
}

func (s *Server) uploadAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "metodo no permitido", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	profile := s.profile
	s.mu.Unlock()

	var dev device.Device
	dryRun := r.URL.Query().Get("dryRun") != "false"
	if dryRun {
		dev = device.NewMockDevice(nil)
	} else {
		dev = device.NewUSBDevice()
	}

	var log bytes.Buffer
	if dryRun {
		log.WriteString("Modo dry-run: no se escribe al USB.\n")
	} else {
		log.WriteString("Modo USB real: se escribiran paquetes al dispositivo.\n")
	}
	err := device.UploadProfile(&log, dev, profile, nil)
	writeJSON(w, map[string]any{
		"ok":     err == nil,
		"dryRun": dryRun,
		"log":    log.String(),
		"error":  errorString(err),
	})
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}

type slotRequest struct {
	Slot      string   `json:"slot"`
	Type      string   `json:"type"`
	Label     string   `json:"label"`
	Key       string   `json:"key"`
	Modifiers []string `json:"modifiers"`
	Media     string   `json:"media"`
}

const indexHTML = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>macroknob</title>
  <style>
    :root {
      color-scheme: light;
      --bg: #f5f7f8;
      --ink: #182026;
      --muted: #64717d;
      --line: #cfd8df;
      --panel: #ffffff;
      --accent: #006d77;
      --accent-2: #9b5de5;
      --warn: #b35c00;
      --empty: #eef2f4;
      font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
    }
    * { box-sizing: border-box; }
    body { margin: 0; background: var(--bg); color: var(--ink); }
    main { min-height: 100vh; display: grid; grid-template-columns: minmax(360px, 1fr) 360px; gap: 20px; padding: 24px; }
    .workspace, .editor, .logs { background: var(--panel); border: 1px solid var(--line); border-radius: 8px; }
    .workspace { padding: 20px; display: flex; flex-direction: column; gap: 18px; }
    .topbar { display: flex; align-items: center; justify-content: space-between; gap: 16px; }
    h1, h2 { margin: 0; letter-spacing: 0; }
    h1 { font-size: 22px; }
    h2 { font-size: 16px; }
    .status { color: var(--muted); font-size: 14px; }
    .device { display: grid; grid-template-columns: minmax(330px, 620px) 150px; gap: 24px; align-items: center; justify-content: center; padding: 24px 8px; }
    .keys { display: grid; grid-template-columns: repeat(3, minmax(96px, 1fr)); gap: 14px; }
    .key, .knob-action, .knob-center { border: 1px solid var(--line); background: var(--empty); color: var(--ink); cursor: pointer; transition: border-color .15s, box-shadow .15s, background .15s; }
    .key { min-height: 96px; border-radius: 8px; padding: 12px; text-align: left; display: flex; flex-direction: column; justify-content: space-between; }
    .key strong, .knob-action strong { font-size: 15px; }
    .key span, .knob-action span { color: var(--muted); font-size: 13px; overflow-wrap: anywhere; }
    .assigned { background: #e8f4f3; border-color: #95c9c5; }
    .selected { border-color: var(--accent); box-shadow: 0 0 0 3px rgba(0, 109, 119, .18); }
    .knob { display: grid; gap: 10px; justify-items: center; }
    .knob-center { width: 118px; height: 118px; border-radius: 999px; display: grid; place-items: center; font-weight: 700; background: #f0edf8; border-color: #d9c9f2; }
    .knob-action { width: 144px; min-height: 62px; border-radius: 8px; padding: 10px; text-align: center; display: grid; align-content: center; gap: 4px; }
    .side { display: grid; grid-template-rows: auto minmax(180px, 1fr); gap: 20px; }
    .editor { padding: 18px; display: grid; gap: 14px; align-content: start; }
    label { display: grid; gap: 6px; font-size: 13px; color: var(--muted); }
    select, input { width: 100%; min-height: 38px; border: 1px solid var(--line); border-radius: 6px; padding: 8px 10px; background: #fff; color: var(--ink); font: inherit; }
    .checks { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 8px; }
    .checks label { display: flex; align-items: center; gap: 8px; color: var(--ink); }
    .checks input { width: auto; min-height: 0; }
    .buttons { display: flex; gap: 10px; flex-wrap: wrap; }
    button.primary, button.secondary { border: 0; border-radius: 6px; min-height: 38px; padding: 8px 12px; font: inherit; cursor: pointer; }
    button.primary { background: var(--accent); color: white; }
    button.secondary { background: #eceff1; color: var(--ink); }
    .logs { padding: 18px; overflow: hidden; display: grid; gap: 12px; }
    pre { margin: 0; min-height: 140px; max-height: 45vh; overflow: auto; background: #111820; color: #d7e2ea; border-radius: 8px; padding: 12px; font-size: 12px; line-height: 1.45; }
    @media (max-width: 860px) {
      main { grid-template-columns: 1fr; padding: 14px; }
      .device { grid-template-columns: 1fr; }
      .keys { grid-template-columns: repeat(3, minmax(76px, 1fr)); gap: 10px; }
      .key { min-height: 82px; }
      .side { grid-template-rows: auto auto; }
    }
  </style>
</head>
<body>
<main>
  <section class="workspace" aria-labelledby="title">
    <div class="topbar">
      <div>
        <h1 id="title">macroknob</h1>
        <div class="status" id="profileName">Perfil</div>
      </div>
      <button class="secondary" id="refreshPackets" type="button">Paquetes</button>
    </div>
    <div class="device" aria-label="Teclado 6 botones con knob">
      <div class="keys" id="keys"></div>
      <div class="knob">
        <button class="knob-action" data-slot="knob_ccw" type="button"></button>
        <button class="knob-center" data-slot="knob_press" type="button">KNOB</button>
        <button class="knob-action" data-slot="knob_cw" type="button"></button>
      </div>
    </div>
  </section>
  <aside class="side">
    <section class="editor" aria-labelledby="editorTitle">
      <h2 id="editorTitle">Slot</h2>
      <label>Slot seleccionado<input id="slot" readonly></label>
      <label>Tipo<select id="type"><option value="none">none</option><option value="shortcut">shortcut</option><option value="media">media</option></select></label>
      <label>Etiqueta<input id="label" maxlength="24"></label>
      <label data-mode="shortcut">Tecla<select id="key"></select></label>
      <div data-mode="shortcut">
        <div class="status">Modificadores</div>
        <div class="checks" id="modifiers"></div>
      </div>
      <label data-mode="media">Media<select id="media"></select></label>
      <div class="buttons">
        <button class="primary" id="save" type="button">Guardar</button>
        <button class="secondary" id="clear" type="button">Limpiar</button>
        <button class="secondary" id="dryUpload" type="button">Simular</button>
        <button class="primary" id="realUpload" type="button">Subir USB</button>
      </div>
    </section>
    <section class="logs" aria-labelledby="logsTitle">
      <h2 id="logsTitle">Vista de paquetes</h2>
      <pre id="logs"></pre>
    </section>
  </aside>
</main>
<script>
const state = { meta: null, profile: null, selected: 'K1' };
const keySlots = ['K1','K2','K3','K4','K5','K6'];
const knobSlots = ['knob_ccw','knob_press','knob_cw'];

async function init() {
  state.meta = await fetchJSON('/api/meta');
  state.profile = await fetchJSON('/api/profile');
  fillOptions();
  render();
  await refreshPackets();
}

async function fetchJSON(url, options) {
  const res = await fetch(url, options);
  if (!res.ok) throw new Error(await res.text());
  return await res.json();
}

function fillOptions() {
  document.querySelector('#key').innerHTML = state.meta.keys.map(k => '<option value="' + k + '">' + k + '</option>').join('');
  document.querySelector('#media').innerHTML = state.meta.media.map(m => '<option value="' + m + '">' + m + '</option>').join('');
  document.querySelector('#modifiers').innerHTML = state.meta.modifiers.map(m => '<label><input type="checkbox" value="' + m + '"> ' + m + '</label>').join('');
}

function render() {
  document.querySelector('#profileName').textContent = state.profile.profileName + ' - ' + state.profile.device.layout;
  const keys = document.querySelector('#keys');
  keys.innerHTML = keySlots.map(slot => buttonHTML(slot, 'key')).join('');
  for (const slot of knobSlots) {
    const btn = document.querySelector('[data-slot="' + slot + '"]');
    btn.innerHTML = '<strong>' + slot + '</strong><span>' + describe(slot) + '</span>';
    btn.classList.toggle('assigned', binding(slot).type !== 'none');
    btn.classList.toggle('selected', state.selected === slot);
    btn.onclick = () => selectSlot(slot);
  }
  document.querySelectorAll('.key').forEach(btn => btn.onclick = () => selectSlot(btn.dataset.slot));
  syncEditor();
}

function buttonHTML(slot, cls) {
  return '<button class="' + cls + classState(slot) + '" data-slot="' + slot + '" type="button"><strong>' + slot + '</strong><span>' + describe(slot) + '</span></button>';
}

function classState(slot) {
  let out = binding(slot).type !== 'none' ? ' assigned' : '';
  if (state.selected === slot) out += ' selected';
  return out;
}

function binding(slot) {
  return state.profile.slots[slot] || {type:'none', label:''};
}

function describe(slot) {
  const b = binding(slot);
  if (b.label) return b.label;
  if (b.type === 'shortcut' && b.shortcut) return [...b.shortcut.modifiers, b.shortcut.key].join('+');
  if (b.type === 'media') return b.media || 'media';
  return '-';
}

function selectSlot(slot) {
  state.selected = slot;
  render();
}

function syncEditor() {
  const b = binding(state.selected);
  document.querySelector('#slot').value = state.selected;
  document.querySelector('#type').value = b.type || 'none';
  document.querySelector('#label').value = b.label || '';
  document.querySelector('#key').value = b.shortcut?.key || 'C';
  document.querySelector('#media').value = b.media || 'volume_up';
  document.querySelectorAll('#modifiers input').forEach(input => input.checked = (b.shortcut?.modifiers || []).includes(input.value));
  updateModes();
}

function updateModes() {
  const type = document.querySelector('#type').value;
  document.querySelectorAll('[data-mode]').forEach(el => el.style.display = el.dataset.mode === type ? '' : 'none');
}

async function saveSlot(typeOverride) {
  const type = typeOverride || document.querySelector('#type').value;
  const modifiers = [...document.querySelectorAll('#modifiers input:checked')].map(i => i.value);
  state.profile = await fetchJSON('/api/slot', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({
      slot: state.selected,
      type,
      label: document.querySelector('#label').value,
      key: document.querySelector('#key').value,
      modifiers,
      media: document.querySelector('#media').value
    })
  });
  render();
  await refreshPackets();
}

async function refreshPackets() {
  const packets = await fetchJSON('/api/packets');
  const lines = [];
  for (const slot of [...keySlots, ...knobSlots]) {
    lines.push(slot + ':');
    for (const packet of packets[slot]) lines.push('  ' + packet);
  }
  document.querySelector('#logs').textContent = lines.join('\n');
}

async function upload(dryRun) {
  if (!dryRun && !confirm('Vas a escribir la configuracion en el dispositivo USB 1189:8890.')) return;
  const res = await fetchJSON('/api/upload?dryRun=' + (dryRun ? 'true' : 'false'), {method: 'POST'});
  document.querySelector('#logs').textContent = res.log + (res.error ? '\nERROR: ' + res.error : '');
}

document.querySelector('#type').addEventListener('change', updateModes);
document.querySelector('#save').addEventListener('click', () => saveSlot());
document.querySelector('#clear').addEventListener('click', () => saveSlot('none'));
document.querySelector('#refreshPackets').addEventListener('click', refreshPackets);
document.querySelector('#dryUpload').addEventListener('click', () => upload(true));
document.querySelector('#realUpload').addEventListener('click', () => upload(false));
init().catch(err => document.querySelector('#logs').textContent = err.message);
</script>
</body>
</html>`

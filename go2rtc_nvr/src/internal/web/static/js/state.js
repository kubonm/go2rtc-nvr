// Data shared between the views, kept current by server-sent events.
import { api, reload } from './util.js';

export const LEVELS = ['none', 'live', 'view', 'control', 'delete']; // each includes the ones before

export const state = {
  me: null, // rights of the user, see can()
  cameras: [], // those that are turned on; the whole app works only with them
  available: [], // all streams known to the NVR, for the settings
  servers: [],
  recorded: [], // {id, name} of cameras that have recordings
  health: null,
};

/** Whether the user has this level for a camera, or without one for any camera. */
export function can(need, cameraId) {
  const { me } = state;
  if (me.admin) return true;
  const enough = level => LEVELS.indexOf(level) >= LEVELS.indexOf(need);
  if (cameraId !== undefined) return enough(me.cameras?.[cameraId] ?? me.level);
  return enough(me.level) || Object.values(me.cameras || {}).some(enough);
}

/** Cameras whose recordings are shown: those turned on, and Tapo folders without a camera. */
export function inUse(need) {
  const known = new Set(state.available.map(c => c.id));
  return [...state.cameras, ...state.recorded.filter(c => c.external && !known.has(c.id))].filter(c => can(need, c.id));
}

/** Limits a query for the recordings of all cameras to those in use. */
export function onlyUsed(query) {
  const used = new Set(inUse('view').map(c => c.id));
  if (state.recorded.some(c => !used.has(c.id))) for (const id of ['-', ...used]) query.append('camera', id); // "-" when there is none
  return query;
}

export async function loadMe() { state.me = await api.get('api/me'); }

/** The user has looked at the events up to this time, maybe on another device. */
const seen = time => document.dispatchEvent(new CustomEvent('seen', { detail: time }));

/** Plays the recordings of cameras from a moment in the history. */
export const watch = (ids, ms) => document.dispatchEvent(new CustomEvent('watch', { detail: { ids, ms } }));

const changed = name => document.dispatchEvent(new CustomEvent(name));

/** Remembers since when the camera records, by the clock of this device. */
const arrived = cam => Object.assign(cam, { recording_from: cam.recording ? Date.now() - (cam.recording_sec || 0) * 1000 : null });

export async function loadCameras() {
  const data = await api.get('api/cameras');
  state.available = data.cameras.map(arrived);
  state.cameras = data.cameras.filter(c => c.enabled);
  state.servers = data.servers;
  state.recorded = data.recorded;
  changed('cameras');
}

let reports = []; // of the last minute and a half, to count the current load from

/** Adds what the NVR takes of one core: on average since its start, and now, which needs two reports. */
function measure(health) {
  const { cpu_seconds: cpu, up_seconds: up } = health;
  if (!up) return; // only administrators get it
  health.cpu = { average: 100 * cpu / up, now: state.health?.cpu?.now };
  reports = reports.filter(r => r.up < up && up - r.up < 90);
  const from = reports.findLast(r => up - r.up >= 5); // a shorter time does not tell much
  if (from) health.cpu.now = 100 * (cpu - from.cpu) / (up - from.up);
  else if (!reports.length) health.cpu.now = undefined;
  reports.push({ cpu, up });
}

export async function loadHealth() {
  const health = await api.get('api/health');
  // The add-on was updated while the page was open: its scripts are outdated.
  if (state.health && state.health.version !== health.version) return reload();
  measure(health);
  state.health = health;
  changed('health');
}

/** Remembers that the camera has recordings of this kind, for the filters. */
function known({ camera_id: id, camera_name: name, trigger, external, things = [], vehicle_color: color }) {
  let ref = state.recorded.find(c => c.id === id);
  if (!ref) state.recorded.push(ref = { id, name, kinds: [] });
  if (external) ref.external ||= 1;
  for (const kind of [trigger, ...things, color && 'vehicle:' + color]) if (kind && !ref.kinds.includes(kind)) ref.kinds.push(kind);
}

export function updateCamera(status) {
  const i = state.cameras.findIndex(c => c.id === status.id);
  if (i < 0 !== !status.enabled) return void loadCameras().catch(() => {});
  if (i < 0) return;
  const old = state.cameras[i];
  state.cameras[i] = arrived(status);
  document.dispatchEvent(new CustomEvent('camera', { detail: status }));
  if (old.name !== status.name) changed('cameras');
}

/** Connects to the event stream and keeps reconnecting. */
export function connectEvents({ onRecording, onChanged, onLink }) {
  let lost = false, source;
  const connect = () => {
    source = new EventSource(new URL('api/events', document.baseURI));
    source.onopen = () => {
      onLink(true);
      if (!lost) return;
      lost = false; // catch up on everything missed meanwhile
      loadCameras().catch(() => {});
      loadHealth().catch(() => {});
      loadMe().then(() => seen(state.me.seen), () => {});
      onRecording(null);
    };
    source.onmessage = e => {
      const msg = JSON.parse(e.data);
      if (msg.type === 'camera_status') updateCamera(msg.camera);
      else if (msg.type === 'cameras_changed') loadCameras().catch(() => {});
      else if (msg.type === 'recording_saved') {
        if (msg.recording) known(msg.recording);
        onRecording(msg.recording || null);
      }
      else if (msg.type === 'recording_changed') { known(msg.recording); onChanged(msg.recording); }
      else if (msg.type === 'seen') seen(msg.seen);
      else if (msg.type === 'retention_ran') onRecording(null);
      else if (msg.type === 'access_changed') reload();
    };
    source.onerror = () => {
      lost = true;
      onLink(false);
      // The browser gives up after an HTTP error, e.g. while the add-on restarts.
      if (source.readyState === EventSource.CLOSED) setTimeout(connect, 3000);
    };
  };
  connect();
  // A browser opens only six connections to a server. A page that it keeps for
  // the back button must not hold one of them.
  addEventListener('pagehide', () => source.close());
  addEventListener('pageshow', e => { if (e.persisted) { lost = true; connect(); } });
}

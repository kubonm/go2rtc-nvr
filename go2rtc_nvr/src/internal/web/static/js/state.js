// Data shared between the views, kept current by server-sent events.
import { api } from './util.js';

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

const changed = name => document.dispatchEvent(new CustomEvent(name));

export async function loadCameras() {
  const data = await api.get('api/cameras');
  state.available = data.cameras;
  state.cameras = data.cameras.filter(c => c.enabled);
  state.servers = data.servers;
  state.recorded = data.recorded;
  changed('cameras');
}

export async function loadHealth() {
  const health = await api.get('api/health');
  // The add-on was updated while the page was open: its scripts are outdated.
  if (state.health && state.health.version !== health.version) return location.reload();
  state.health = health;
  changed('health');
}

/** Remembers that the camera has recordings of this kind, for the filters. */
function known({ camera_id: id, camera_name: name, trigger, external }) {
  let ref = state.recorded.find(c => c.id === id);
  if (!ref) state.recorded.push(ref = { id, name, kinds: [] });
  if (external) ref.external ||= 1;
  if (!ref.kinds.includes(trigger)) ref.kinds.push(trigger);
}

export function updateCamera(status) {
  const i = state.cameras.findIndex(c => c.id === status.id);
  if (i < 0 !== !status.enabled) return void loadCameras().catch(() => {});
  if (i < 0) return;
  const old = state.cameras[i];
  state.cameras[i] = status;
  document.dispatchEvent(new CustomEvent('camera', { detail: status }));
  if (old.name !== status.name) changed('cameras');
}

/** Connects to the event stream and keeps reconnecting. */
export function connectEvents({ onRecording, onLink }) {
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
      else if (msg.type === 'seen') seen(msg.seen);
      else if (msg.type === 'retention_ran') onRecording(null);
      else if (msg.type === 'access_changed') location.reload();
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

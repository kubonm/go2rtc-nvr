// Data shared between the views, kept current by server-sent events.
import { api } from './util.js';

export const state = {
  cameras: [],
  servers: [],
  recorded: [], // {id, name} of cameras that have recordings
  health: null,
};

const changed = name => document.dispatchEvent(new CustomEvent(name));

export async function loadCameras() {
  const data = await api.get('api/cameras');
  state.cameras = data.cameras;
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

export function updateCamera(status) {
  const i = state.cameras.findIndex(c => c.id === status.id);
  if (i < 0) return void loadCameras().catch(() => {});
  const old = state.cameras[i];
  state.cameras[i] = status;
  document.dispatchEvent(new CustomEvent('camera', { detail: status }));
  if (old.enabled !== status.enabled || old.name !== status.name) changed('cameras');
}

/** Connects to the event stream and keeps reconnecting. */
export function connectEvents({ onRecording, onLink }) {
  let lost = false;
  const connect = () => {
    const source = new EventSource(new URL('api/events', document.baseURI));
    source.onopen = () => {
      onLink(true);
      if (!lost) return;
      lost = false; // catch up on everything missed meanwhile
      loadCameras().catch(() => {});
      loadHealth().catch(() => {});
      onRecording(null);
    };
    source.onmessage = e => {
      const msg = JSON.parse(e.data);
      if (msg.type === 'camera_status') updateCamera(msg.camera);
      else if (msg.type === 'recording_saved') onRecording(msg.recording || null);
      else if (msg.type === 'retention_ran') onRecording(null);
    };
    source.onerror = () => {
      lost = true;
      onLink(false);
      // The browser gives up after an HTTP error, e.g. while the add-on restarts.
      if (source.readyState === EventSource.CLOSED) setTimeout(connect, 3000);
    };
  };
  connect();
}

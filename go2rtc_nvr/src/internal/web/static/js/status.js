// The state of a camera: follows the picture from the camera through go2rtc and
// the NVR to this device, and says in one sentence where it got stuck.
import { api, attempt, cameraPath, h, icon } from './util.js';
import { t } from './i18n.js';
import { state } from './state.js';
import { openDialog } from './dialogs.js';

const EVERY = 2000;
const FROZEN = 5000; // without a byte from a connected camera

const rate = kbps => (kbps >= 1000 ? `${(kbps / 1000).toFixed(1)} Mbit/s` : `${Math.round(kbps)} kbit/s`);

/** Adds up what changed since the last answer: {kbps, still} of every stream. */
export function measure(before, now) {
  const out = {};
  for (const s of now.streams) {
    const bytes = (s.sources || []).reduce((sum, x) => sum + x.bytes, 0), old = before?.[s.name];
    const passed = old ? now.at - old.at : 0;
    // Another connection starts to count from zero.
    const kbps = passed > 0 && bytes >= old.bytes ? (bytes - old.bytes) * 8 / passed : null;
    out[s.name] = { bytes, at: now.at, kbps, still: old && bytes === old.bytes ? old.still + passed : 0 };
  }
  return out;
}

/** What is wrong, the most important first: [level, text key, values]. */
export function verdict(cam, info, flow, own) {
  if (!cam.enabled) return ['info', 'st_disabled'];
  if (info.error) return ['bad', 'st_no_go2rtc', { server: info.server, error: info.error }];
  const [main] = info.streams, records = cam.motion_mode !== 'live';
  const gone = info.streams.find(s => !s.found);
  if (gone) return ['bad', 'st_no_stream', { name: gone.name }];
  const used = info.streams.filter(s => s.use !== 'talk' && (s === main && records || s.viewers.length));
  if (used.some(s => !s.sources.some(x => x.connected))) return ['bad', 'st_no_camera'];
  if (used.some(s => flow[s.name].still >= FROZEN)) return ['bad', 'st_frozen'];
  if (records && !cam.connected) return ['bad', 'st_no_nvr', { error: cam.last_error || t('connecting') }];
  if (cam.last_error) return ['warn', 'st_problem', { error: cam.last_error }];
  if (own?.lost > .03) return ['warn', 'st_lossy', { n: Math.round(own.lost * 100) }];
  if (own?.dropped > .15) return ['warn', 'st_slow'];
  if (!used.length) return ['info', 'st_asleep'];
  return ['ok', 'st_ok'];
}

const LOOK = { ok: ['check', 'var(--success-color)'], warn: ['alert', 'var(--warning-color)'], bad: ['alert', 'var(--error-color)'], info: ['info', 'var(--secondary-text-color)'] };

const WHO = { nvr: () => 'NVR', snapshot: () => t('st_snapshot'), browser: () => t('st_browser') };

const track = x => [x.codec, x.profile, x.rate && `${x.rate / 1000} kHz`, x.channels > 1 && 'stereo'].filter(Boolean).join(' · ');

/** player() returns the LivePlayer of the camera on this page, if there is one. */
export const openStatus = (cam, player = () => null) => attempt(async () => {
  const path = cameraPath(cam.id, '/stream');
  const box = h('div', { class: 'status' });
  let flow = null, last = null, closed = false, timer = 0, info = null, own = null;

  const row = (name, value, note) => value && h('div', { class: 'status-row' }, h('span', {}, name), h('div', {}, value, note && h('small', {}, note)));
  const step = (name, level, ...rows) => h('section', {}, h('h3', { style: `--c:${LOOK[level][1]}` }, h('i'), name), rows);

  // What the NVR gets has sound for certain, whatever go2rtc tells about its sources.
  const recordedSound = () => {
    const { connected, codecs = '' } = info.camera || state.cameras.find(x => x.id === cam.id) || cam;
    return connected && (/mp4a/.test(codecs) ? 'AAC' : /flac/i.test(codecs) ? 'FLAC' : /opus/i.test(codecs) && 'Opus');
  };

  const streamRows = s => {
    // A stream may have its picture and its sound from two sources.
    const live = (s.sources || []).filter(x => x.connected), [src] = live, { kbps } = flow[s.name];
    const tracks = kind => [...new Set(live.flatMap(x => x.tracks || []).filter(x => x.kind === kind).map(track))].join(', ');
    const audio = tracks('audio') || (s.use === 'main' && recordedSound());
    const viewers = [...Map.groupBy(s.viewers || [], v => (WHO[v.who]?.() || v.who || v.format))].map(([who, all]) => (all.length > 1 ? `${who} ${all.length}×` : who)).join(', ');
    return [
      row(t('st_use_' + s.use), s.name, !s.found ? t('st_missing') : src ? [src.kind.toUpperCase(), src.protocol?.split('+')[1]?.toUpperCase(), kbps !== null && rate(kbps)].filter(Boolean).join(' · ') : t('st_asleep_short')),
      row(t('st_video'), tracks('video')),
      src && s.use !== 'talk' && row(t('sound'), audio || t('st_no_sound')),
      row(t('st_viewers'), viewers),
    ];
  };

  const motionRows = c => {
    const jpeg = c.motion_mode === 'jpeg', size = ['bitrate', 'hybrid'].includes(c.motion_mode);
    if (!c.enabled || (!jpeg && !size)) return null;
    // The mark stands at 55 %, where the threshold is.
    const width = Math.min(100, jpeg ? (c.motion_score || 0) * 15 : c.last_p_bytes / (c.threshold_p_bytes || 1) * 55);
    return h('div', { class: 'status-row' }, h('span', {}, t('motion')), h('div', {},
      h('div', { class: 'meter' + (c.motion_active ? ' hot' : '') + (size ? ' marked' : '') }, h('i', { style: `width:${width}%` })),
      h('small', {}, jpeg ? t('diag_jpeg', { n: (c.motion_score || 0).toFixed(1) }) : t('diag_gop', { last: c.last_p_bytes, limit: Math.round(c.threshold_p_bytes) }))));
  };

  const draw = () => {
    if (closed || !info) return;
    const c = info.camera || state.cameras.find(x => x.id === cam.id) || cam, records = c.motion_mode !== 'live';
    const [level, key, values] = verdict(c, info, flow, own), [main] = info.streams;
    const connected = main.sources?.some(x => x.connected), stuck = flow[main.name].still >= FROZEN;
    const reached = !info.error && main.found;
    box.replaceChildren(...[
      h('div', { class: 'status-verdict', role: 'status', style: `--c:${LOOK[level][1]}` }, icon(LOOK[level][0]), h('p', {}, t(key, values))),
      step(t('st_camera'), !reached ? 'info' : connected ? (stuck ? 'bad' : 'ok') : records && c.enabled || main.viewers.length ? 'bad' : 'info', reached ? info.streams.map(streamRows) : row(t('st_state'), t('st_unknown'))),
      step('go2rtc', info.error || info.streams.some(s => !s.found) ? 'bad' : 'ok', row(t('server'), info.server, info.error || [info.version && t('st_version', { version: info.version }), `${info.ms} ms`].filter(Boolean).join(' · '))),
      step('NVR', !c.enabled || !records ? 'info' : c.connected ? 'ok' : 'bad',
        row(t('mode'), t('mode_' + c.motion_mode), c.enabled && records && c.connected && `${c.fps.toFixed(0)} fps · ${rate(c.bitrate_kbps)}`),
        row(t('st_error'), c.last_error), motionRows(c)),
      own && step(t('st_device'), own.lost > .03 || own.dropped > .15 ? 'warn' : own.mode ? 'ok' : 'info',
        row(t('nav_live'), own.mode || t('connecting'), own.mode && t(own.mode === 'WebRTC' ? 'st_direct' : 'st_through')),
        own.width > 0 && row(t('st_picture'), `${own.width} × ${own.height}`, own.fps !== null && `${own.fps} fps`),
        own.lost > .005 && row(t('st_lost'), `${(own.lost * 100).toFixed(1)} %`)),
    ].filter(Boolean));
  };

  const look = async () => {
    const now = await api.get(path).catch(err => ({ server: cam.server_name, error: err.message, streams: [{ name: cam.stream, use: 'main', found: false }] }));
    if (closed) return;
    flow = measure(flow, { ...now, at: performance.now() });
    info = now;
    const seen = await player()?.stats();
    if (seen) {
      const passed = last && seen.mode === last.mode ? seen.at - last.at : 0, frames = passed ? seen.frames - last.frames : 0;
      const packets = passed ? seen.received - last.received + seen.lost - last.lost : 0;
      own = {
        ...seen, fps: passed && frames >= 0 ? Math.round(frames * 1000 / passed) : null,
        lost: packets > 0 ? Math.max(0, seen.lost - last.lost) / packets : 0,
        dropped: frames > 0 ? Math.max(0, seen.dropped - last.dropped) / frames : 0,
      };
      last = seen;
    } else own = last = null;
    draw();
    if (!closed) timer = setTimeout(look, EVERY);
  };
  await look();
  document.addEventListener('camera', draw);
  openDialog({ title: t('status'), subtitle: cam.name, body: box, onClose: () => { closed = true; clearTimeout(timer); document.removeEventListener('camera', draw); } });
});

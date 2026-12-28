// Settings: general, storage, recording defaults, go2rtc servers and cameras.
import { $, api, attempt, bytes, clockShort, dateShort, duration, h, icon, iconButton, pref, saverMode, setSaver, toast, url } from './util.js';
import { LANGUAGES, langMode, setLang, t } from './i18n.js';
import { buzz, buzzing, canBuzz } from './haptic.js';
import { applyTheme, embedded, themeMode } from './ha.js';
import { openMenu } from './menu.js';
import { state, loadCameras, loadHealth } from './state.js';
import { COLORS } from './colors.js';
import { confirmDialog, field, openDialog, section, select, toggle } from './dialogs.js';
import { zoneEditor } from './zones.js';
import { openTuning } from './tuning.js';
import { usersCard } from './users.js';
import { notifyCard } from './notify.js';
import { openStatus } from './status.js';
import { tapoCard } from './tapo.js';
import { turnable, turnables } from './ptz.js';
import { backupCard } from './backup.js';
import { installRow } from './install.js';

let active = false;
let config = null;

const number = (value, min, max, step = 1) => h('input', { type: 'number', value, min, max, step, required: true, inputMode: 'decimal' });
const text = (value = '', props = {}) => h('input', { type: 'text', value, autocomplete: 'off', spellcheck: false, ...props });
const button = (label, onclick, cls = '') => h('button', { type: 'button', class: 'btn ' + cls, onclick }, label);
const row = (label, control, hint) => h('label', { class: 'setting' }, h('span', {}, label, hint && h('small', {}, hint)), control);
const path = (kind, id, rest = '') => `api/${kind}/${encodeURIComponent(id)}${rest}`;

const MODES = () => ['hybrid', 'bitrate', 'jpeg', 'continuous', 'off', 'live'].map(m => [m, t('mode_' + m)]);

/** Reads inputs keyed by API field; numbers stay numbers. */
const values = inputs => Object.fromEntries(Object.entries(inputs).map(([k, el]) =>
  [k, el.type === 'number' ? Number(el.value) : el.type === 'checkbox' ? el.checked : el.value.trim()]));

async function reload() {
  if (!state.me.admin) return render();
  config = await api.get('api/config');
  await Promise.all([loadCameras(), loadHealth()]);
  await render();
}

/** Submits a form: saves, confirms and redraws. */
const form = (body, save, ...actions) => h('form', {
  onsubmit: e => {
    e.preventDefault();
    attempt(async () => { await save(); toast(t('saved')); await reload(); });
  },
}, h('div', { class: 'card-content' }, body), h('div', { class: 'card-actions' }, actions, h('button', { type: 'submit', class: 'btn' }, t('save'))));

// --- Cards ---

function appearanceCard() {
  const box = (options, value, onchange) => select(options, value, { class: 'field-box', onchange: e => onchange(e.target.value) });
  const own = [
    row(t('theme'), box([['auto', t(embedded ? 'theme_auto' : 'theme_system')], ['light', t('theme_light')], ['dark', t('theme_dark')]], themeMode(), applyTheme)),
    row(t('language'), box([['auto', t(embedded ? 'lang_auto' : 'lang_system')], ...LANGUAGES], langMode(), setLang)),
    row(t('saver'), box([['auto', t('saver_auto')], ['on', t('saver_on')], ['off', t('saver_off')]], saverMode(), setSaver), t('saver_hint')),
    canBuzz() && row(t('haptic'), box([['on', t('state_on')], ['off', t('state_off')]], buzzing() ? 'on' : 'off', value => { pref.set('haptic', value === 'on'); buzz(); }), t('haptic_hint')),
    installRow(),
    h('p', { class: 'hint', style: 'padding:0 0 16px' }, t('device_hint')),
  ];
  if (!state.me.admin) return section('look', 'palette', t('appearance'), '', h('div', { class: 'card-content' }, own));
  const name = text(config.server_name, { required: true });
  return section('look', 'palette', t('appearance'), '', form([...own, field(t('nvr_name'), name)], () => api.put('api/config', { server_name: name.value })));
}

/** What fills the disk, like in the storage settings of Home Assistant. */
function diskUsage(health) {
  const locked = health.stats.locked_bytes, bin = health.stats.bin_bytes, recordings = health.stats.total_bytes - locked;
  const total = health.total_bytes, free = health.free_bytes;
  const parts = [
    ['bar_rec', recordings, 'var(--primary-color)'], ['bar_locked', locked, 'var(--accent-color)'], ['bin', bin, 'var(--warning-color)'],
    ['bar_other', Math.max(0, total - free - recordings - locked - bin), 'var(--secondary-text-color)'],
  ].filter(([, size]) => size > 0);
  return [
    total > 0 && h('div', { class: 'bar' }, parts.map(([, size, color]) => h('i', { style: `width:${size / total * 100}%;--c:${color}` }))),
    h('div', { class: 'legend' }, [...parts, total > 0 && ['bar_free', free, 'color-mix(in srgb, var(--disabled-color) 40%, transparent)']].filter(Boolean)
      .map(([key, size, color]) => h('span', { class: 'tag', style: `--c:${color}` }, t(key), h('b', {}, bytes(size))))),
  ];
}

/** For how long the space lasts and which camera takes the most. */
function lasting(usage, retention) {
  if (!usage) return null;
  const days = Math.floor(usage.days ?? -1), most = Math.max(1, ...usage.cameras.map(c => c.bytes));
  const names = new Map(state.available.map(c => [c.id, c.name]));
  const text = days < 0 ? t('lasts_unknown') : [
    t(days > 999 ? 'lasts_long' : 'lasts', { n: days, size: bytes(usage.per_day) }),
    retention > 0 && days > retention && t('lasts_age', { n: retention }),
  ].filter(Boolean).join(' ');
  return h('div', { class: 'lasting' }, h('p', {}, text),
    usage.cameras.length > 0 && h('details', {}, h('summary', {}, t('takes_most')), usage.cameras.map(c => h('div', { class: 'takes' },
      h('span', {}, names.get(c.id) || c.name), h('span', { class: 'muted' }, [bytes(c.bytes), c.per_day > 0 && t('per_day', { size: bytes(c.per_day) })].filter(Boolean).join(' · ')),
      h('div', { class: 'bar' }, h('i', { style: `width:${c.bytes / most * 100}%;--c:var(--primary-color)` }))))));
}

async function storageCard() {
  const def = config.defaults, health = state.health;
  const dir = text(config.data_dir, { required: true });
  const quota = number(def.max_storage_gb, 0, 1e6, 'any'), days = number(def.retention_days, 0, 3650);
  const max = def.max_storage_gb * 1024 ** 3;
  const [{ locations }, usage] = await Promise.all([api.get('api/storage/locations').catch(() => ({ locations: [] })), api.get('api/storage/usage').catch(() => null)]);
  const chips = locations.map(loc => h('button', {
    type: 'button', class: 'chip', title: loc.path, 'aria-pressed': String(loc.path === config.data_dir),
    onclick: e => { dir.value = loc.path; for (const c of e.currentTarget.parentElement.children) c.setAttribute('aria-pressed', String(c === e.currentTarget)); },
  }, icon('harddisk'), `${loc.label} (${bytes(loc.free_bytes)})`));
  // The NVR frees space by itself, so this means that it has nothing left to delete.
  const low = health.free_bytes < health.reserve_bytes;
  const line = low ? t('low_space', { free: bytes(health.free_bytes) }) : [t('storage_line', { used: bytes(health.stats.total_bytes), free: bytes(health.free_bytes) }), usage?.days > 0 && usage.days < 1000 && t('lasts_short', { n: Math.floor(usage.days) })].filter(Boolean).join(' · ');
  return section('storage', 'harddisk', t('storage'), line, form([
    low && h('div', { class: 'alert' }, icon('alert'), h('span', {}, t('low_space', { free: bytes(health.free_bytes) }))),
    diskUsage(health),
    lasting(usage, def.retention_days),
    h('div', { class: 'form' },
      field(t('quota'), quota, max > 0 && t('quota_line', { used: bytes(health.stats.total_bytes - health.stats.locked_bytes), max: bytes(max) })), field(t('retention'), days)),
    h('details', {}, h('summary', {}, t('storage_path')), h('div', { class: 'form' },
      h('div', { class: 'full' }, field(t('storage_path'), dir, t(embedded ? 'storage_hint' : 'storage_hint_docker'))),
      h('div', { class: 'chips full' }, chips))),
  ], () => api.put('api/config', { data_dir: dir.value, defaults: { max_storage_gb: Number(quota.value), retention_days: Number(days.value) } }),
  button(t('clear_disk') + '…', clearDisk, 'plain danger-text')));
}

/** Deletes everything that is not locked, after showing how much that is. */
function clearDisk() {
  const total = { id: '', name: t('all_cameras'), clips: 0, bytes: 0, locked: 0 };
  for (const cam of state.recorded) for (const key of ['clips', 'bytes', 'locked']) total[key] += cam[key];
  const names = new Map(state.available.map(c => [c.id, c.name]));
  const all = [total, ...state.recorded.filter(c => c.clips || c.locked)];
  if (!total.clips) return toast(t(total.locked ? 'only_locked' : 'no_recordings'));
  const which = select(all.map(c => [c.id, `${names.get(c.id) || c.name} (${bytes(c.bytes)})`]), '');
  const info = h('p');
  const describe = () => {
    const cam = all.find(c => c.id === which.value);
    info.replaceChildren(t('clear_n', { n: cam.clips, size: bytes(cam.bytes) }), cam.locked ? ' ' + t('clear_locked', { n: cam.locked }) : '');
  };
  which.onchange = describe;
  describe();
  openDialog({
    title: t('clear_disk'), submit: t('delete'), danger: true, cls: 'confirm',
    body: [field(t('camera'), which), h('div', { class: 'alert', style: 'margin:16px 0 0' }, icon('alert'), h('div', {}, info, h('p', {}, t('clear_final'))))],
    onSubmit: () => attempt(async () => {
      const res = await api.post('api/storage/clear', { camera: which.value, confirm: true });
      if (res.error) toast(res.error, true);
      else toast(t('cleared', { n: res.deleted, size: bytes(res.freed_bytes) }));
      await reload();
      return true;
    }).then(done => done === true),
  });
}

// --- History ---

const HISTORY_ICONS = { started: 'play', offline: 'video-off', snapshot: 'image', record: 'alert', disk_full: 'harddisk', deleted: 'delete', notify: 'alert', changed: 'pencil' };
const HISTORY_SHOWN = 6;
let allHistory = false;

function historyTitle(e) {
  const title = e.kind === 'changed' ? t('did_' + e.what, { name: e.text || '' }) : e.kind === 'deleted' ? t('hist_deleted', { n: e.count, size: bytes(e.bytes || 0) }) : t('hist_' + e.kind);
  return e.camera_name ? `${e.camera_name}: ${title}` : title;
}

function historyRow(e) {
  const start = Date.parse(e.start), end = e.end ? Date.parse(e.end) : null;
  const lasting = ['offline', 'snapshot', 'disk_full'].includes(e.kind);
  const span = lasting && (e.open ? t('hist_still') : end ? t('hist_for', { time: duration((end - start) / 1000) }) : '');
  const details = [
    span, e.count > 1 && e.kind !== 'deleted' && `${e.count}×`, e.kind === 'deleted' && !e.user && t('hist_by_' + e.reason), e.user, e.kind !== 'changed' && e.text,
  ].filter(Boolean).join(' · ');
  return h('div', { class: 'list-row' + (e.open ? ' problem' : '') }, icon(HISTORY_ICONS[e.kind] || 'info'),
    h('div', { class: 'list-main' }, h('strong', {}, historyTitle(e)), details && h('small', {}, details)),
    h('time', {}, `${dateShort(start)} ${clockShort(start)}`));
}

async function historyCard() {
  const { entries } = await api.get('api/history').catch(() => ({ entries: [] }));
  const shown = allHistory ? entries : entries.slice(0, HISTORY_SHOWN);
  const open = entries.find(e => e.open);
  return section('history', 'history', t('history'), open ? historyTitle(open) : t('hist_quiet'),
    h('div', { class: 'list history' }, shown.length ? shown.map(historyRow) : h('p', { class: 'card-content muted' }, t('hist_none'))),
    entries.length > HISTORY_SHOWN && h('div', { class: 'card-actions' },
      button(t(allHistory ? 'show_less' : 'show_all'), () => { allHistory = !allHistory; attempt(render); }, 'plain')));
}

// --- Access, only outside of Home Assistant ---

function accessCard() {
  return section('access', 'lock', t('access'), state.me.name, h('p', { class: 'card-content muted' }, t('access_hint', { name: state.me.name })),
    h('div', { class: 'card-actions' },
      button(t('sign_out'), () => attempt(async () => { await api.post('api/logout'); location.reload(); }), 'plain'),
      button(t('change_password'), passwordDialog, 'plain')));
}

function passwordDialog() {
  const input = autocomplete => h('input', { type: 'password', autocomplete, required: true, maxLength: 200 });
  const old = input('current-password'), next = input('new-password'), again = input('new-password');
  next.minLength = 8;
  openDialog({
    title: t('change_password'), submit: t('save'),
    body: h('div', { class: 'form' }, h('div', { class: 'full' }, field(t('current_password'), old)), field(t('new_password'), next, t('password_rule')), field(t('repeat_password'), again)),
    onSubmit: () => attempt(async () => {
      if (next.value !== again.value) throw new Error(t('passwords_differ'));
      await api.put('api/login/password', { password: old.value, new: next.value })
        .catch(err => { throw err.status === 403 ? new Error(t('wrong_password')) : err; });
      toast(t('password_changed'));
      return true;
    }).then(done => done === true),
  });
}

const SOUND = () => [['on', t('sound_rec_on')], ['off', t('sound_rec_off')]];
const INTERVALS = () => [[60, t('tl_every_hour')], [30, t('tl_every_30')], [15, t('tl_every_15')], [-1, t('tl_never')]];
const commonInterval = () => INTERVALS().find(([n]) => n === config.defaults.timelapse_minutes)?.[1] || '';

function timelapseCard() {
  const every = select(INTERVALS(), config.defaults.timelapse_minutes);
  const own = config.cameras.filter(c => c.enabled && (c.timelapse_minutes || c.timelapse === false)).map(c => c.name);
  return section('timelapse', 'timelapse', t('timelapse'), commonInterval(), form([
    h('div', { class: 'form' }, h('div', { class: 'full' }, field(t('tl_take'), every, t('tl_take_hint')))),
    own.length > 0 && h('p', { class: 'muted' }, t('tl_differs', { names: own.join(', ') })),
  ], () => api.put('api/config', { defaults: { timelapse_minutes: Number(every.value) } })));
}

function defaultsCard() {
  const d = config.defaults;
  const inputs = {
    motion_mode: select(MODES(), d.motion_mode),
    sound: select(SOUND(), d.sound),
    pre_buffer_seconds: number(d.pre_buffer_seconds, 1, 60),
    post_record_seconds: number(d.post_record_seconds, 1, 600),
    max_clip_seconds: number(d.max_clip_seconds, 10, 3600),
    bitrate_sensitivity: number(d.bitrate_sensitivity, 1.05, 20, 'any'),
    bitrate_min_bytes: number(d.bitrate_min_bytes, 1, 1e6),
    bitrate_consecutive: number(d.bitrate_consecutive, 1, 15),
    jpeg_interval_ms: number(d.jpeg_interval_ms, 500, 60000),
    jpeg_threshold: number(d.jpeg_threshold, 1, 255),
    jpeg_area_percent: number(d.jpeg_area_percent, .1, 100, 'any'),
  };
  return section('record', 'record', t('defaults'), t('mode_' + d.motion_mode), form([
      h('div', { class: 'form' },
        h('div', { class: 'full' }, field(t('mode'), inputs.motion_mode, t('mode_hint'))),
        field(t('pre_buffer'), inputs.pre_buffer_seconds), field(t('post_record'), inputs.post_record_seconds), field(t('max_clip'), inputs.max_clip_seconds),
        h('div', { class: 'full' }, field(t('sound_rec'), inputs.sound, t('sound_rec_hint')))),
      h('details', {}, h('summary', {}, t('advanced')), h('div', { class: 'form' },
        field(t('sensitivity'), inputs.bitrate_sensitivity, t('sensitivity_hint')), field(t('min_bytes'), inputs.bitrate_min_bytes), field(t('consecutive'), inputs.bitrate_consecutive),
        field(t('jpeg_interval'), inputs.jpeg_interval_ms), field(t('jpeg_threshold'), inputs.jpeg_threshold), field(t('jpeg_area'), inputs.jpeg_area_percent))),
    ], () => api.put('api/config', { defaults: values(inputs) })));
}

const discover = () => attempt(async () => {
  const { added } = await api.post('api/go2rtc/discover');
  toast(t('discovered', { n: added }));
  if (added) moreCameras = true;
  await reload();
});

const removeServer = s => attempt(async () => {
  if (!await confirmDialog(t('delete'), t('confirm_del_server', { name: s.name }))) return;
  await api.del(path('servers', s.id));
  await reload();
});

const testServer = s => attempt(async () => {
  const res = await api.post(path('servers', s.id, '/test'));
  toast(t('test_ok', { version: res.version, n: res.stream_count }));
});

/** A list item: a click opens it, the rest is in its menu. */
function listRow(name, title, hint, open, control, menu, cls = '') {
  const more = iconButton('dots', t('more'), () => openMenu(more, menu));
  return h('div', { class: 'list-row ' + cls }, icon(name),
    h('button', { type: 'button', class: 'list-main', onclick: open }, h('strong', {}, title), h('small', {}, hint)), control, more);
}

function serversCard() {
  return section('servers', 'server', t('servers'), config.servers.map(s => s.name).join(', ') || t('no_servers'),
    h('div', { class: 'list' }, config.servers.length
      ? config.servers.map(s => listRow('server', s.name, `${s.url} · ${t('cameras_n', { n: s.camera_count })}`, () => serverDialog(s), null, [
        { icon: 'pulse', label: t('test'), run: () => testServer(s) },
        '-',
        { icon: 'delete', label: t('delete'), danger: true, run: () => removeServer(s) },
      ]))
      : h('p', { class: 'card-content muted' }, t('no_servers'))),
    h('div', { class: 'card-actions' }, button(t('add_server'), () => serverDialog(null), 'plain')));
}

function serverDialog(s) {
  const inputs = {
    name: text(s?.name),
    url: text(s?.url, { required: true, placeholder: 'http://192.168.1.10:1984' }),
    username: text(s?.username),
    password: h('input', { type: 'password', autocomplete: 'new-password' }),
  };
  const tls = toggle(t('insecure_tls'), { checked: !!s?.insecure_tls });
  const find = toggle(t('find_after_add'), { checked: true });
  openDialog({
    title: s ? t('edit_server', { name: s.name }) : t('add_server'),
    submit: t('save'),
    body: h('div', { class: 'form' },
      field(t('name'), inputs.name), field(t('url'), inputs.url),
      field(t('username'), inputs.username), field(s ? t('password_keep') : t('password'), inputs.password),
      h('div', { class: 'full' }, tls), !s && h('div', { class: 'full' }, find)),
    onSubmit: () => attempt(async () => {
      const body = { ...values(inputs), password: inputs.password.value, insecure_tls: tls.firstChild.checked };
      const res = s ? await api.put(path('servers', s.id), body)
        : await api.post('api/servers' + (find.firstChild.checked ? '?discover=1' : ''), body);
      if (res.discover_error) toast(res.discover_error, true);
      else toast(res.added ? t('discovered', { n: res.added }) : t('saved'));
      await reload();
      return true;
    }).then(done => done === true),
  });
}

const removeCamera = c => attempt(async () => {
  if (!await confirmDialog(t('delete'), t('confirm_del_camera', { name: c.name }))) return;
  await api.del(path('cameras', c.id));
  await reload();
});

let moreCameras = false; // whether those that are not added are open
/** Opens the list of cameras that can be added. */
export function showNotAdded() {
  moreCameras = true;
  pref.set('settings.open', [...new Set([...pref.get('settings.open', []), 'cameras'])]);
  openView('settings');
}

/** One picture, to tell the cameras apart before they are added. */
function lookAt(c) {
  const note = h('div', { class: 'spinner' });
  const image = h('img', { alt: c.name, hidden: true, onload: () => { note.remove(); image.hidden = false; }, onerror: () => note.replaceWith(h('p', { class: 'muted' }, t('zones_no_image'))) });
  image.src = url(`${path('cameras', c.id, '/snapshot.jpg')}?quality=hd`);
  openDialog({ title: c.name, subtitle: c.stream, body: h('div', { class: 'look-at' }, note, image) });
}

function camerasCard() {
  const servers = new Map(config.servers.map(s => [s.id, s.name]));
  const edit = c => attempt(() => editCamera(c.id));
  const position = new Map(state.available.map((c, i) => [c.id, i]));
  const list = config.cameras.toSorted((a, b) => position.get(a.id) - position.get(b.id));
  const cameraRow = c => listRow('live', c.name,
    [servers.size > 1 && servers.get(c.server_id), c.stream, c.motion_mode && t('mode_' + c.motion_mode)].filter(Boolean).join(' · '),
    () => edit(c),
    toggle('', {
      checked: c.enabled, title: t('cam_enabled'), 'aria-label': `${t('cam_enabled')}: ${c.name}`,
      onchange: e => attempt(async () => { await api.post(path('cameras', c.id, '/enable'), { enabled: e.target.checked }); await reload(); }),
    }), [
      ...(c.enabled ? [] : [
        { icon: 'video', label: t('live_only'), run: () => attempt(async () => { await api.put(path('cameras', c.id), { enabled: true, live_only: true }); await reload(); }) },
        { icon: 'image', label: t('preview'), run: () => lookAt(c) },
      ]),
      { icon: 'pulse', label: t('status'), run: () => openStatus(state.available.find(x => x.id === c.id) || c) },
      { icon: 'tune', label: t('tuning'), run: () => attempt(() => openTuning(c.id, c.name)) },
      '-',
      { icon: 'delete', label: t('delete'), danger: true, run: () => removeCamera(c) },
    ], c.enabled ? '' : 'off');
  const bad = state.cameras.filter(c => c.last_error), on = list.filter(c => c.enabled), off = list.filter(c => !c.enabled);
  return section('cameras', 'live', t('cameras'), bad.length ? t('cameras_bad', { names: bad.map(c => c.name).join(', ') }) : t('cameras_on', { n: on.length }),
    h('div', { class: 'list' }, on.length ? on.map(cameraRow) : h('p', { class: 'card-content muted' }, t('no_cameras'))),
    off.length > 0 && h('details', { class: 'more-cameras', open: moreCameras || !on.length, ontoggle: e => { moreCameras = e.target.open; } },
      h('summary', {}, t('cameras_off', { n: off.length })), h('div', { class: 'list' }, off.map(cameraRow))),
    h('div', { class: 'card-actions' },
      button(t('discover_cams'), discover, 'plain'),
      button(t('add_camera'), () => attempt(() => editCamera(null)), 'plain')));
}

/** Opens the dialog of an existing camera, or of a new one for id === null. */
export async function editCamera(id) {
  // Always start from the stored values: a status only knows effective ones.
  config = await api.get('api/config');
  const c = config.cameras.find(x => x.id === id) || { enabled: true, server_id: config.servers[0]?.id };
  const streams = h('datalist', { id: 'streams' });
  const inputs = {
    name: text(c.name),
    server_id: select(config.servers.map(s => [s.id, s.name]), c.server_id),
    stream: text(c.stream, { required: true, list: 'streams' }),
    detect_stream: text(c.detect_stream, { list: 'streams' }),
    motion_mode: select([['', t('mode_default')], ...MODES()], c.motion_mode || ''),
    sound: select([['', `${t('mode_default')} (${SOUND().find(([v]) => v === config.defaults.sound)[1].toLowerCase()})`], ...SOUND()], c.sound || ''),
    pre_buffer_seconds: number(c.pre_buffer_seconds || 0, 0, 60),
    post_record_seconds: number(c.post_record_seconds || 0, 0, 600),
    bitrate_sensitivity: number(c.bitrate_sensitivity || 0, 0, 20, 'any'),
    bitrate_min_bytes: number(c.bitrate_min_bytes || 0, 0, 1e6),
    bitrate_consecutive: number(c.bitrate_consecutive || 0, 0, 15),
    jpeg_area_percent: number(c.jpeg_area_percent || 0, 0, 100, 'any'),
    talk_stream: h('select'),
  };
  const every = c.timelapse === false ? -1 : c.timelapse_minutes || 0;
  const pictures = select([[0, `${t('mode_default')} (${commonInterval().toLowerCase()})`], ...INTERVALS()], every);
  // Only Home Assistant knows what can turn; without it the choice stays as it is.
  const motors = turnables();
  if (motors.length) {
    const found = turnable({ ...c, ptz: '' });
    inputs.ptz = select([['', found ? `${t('auto')} (${found.name})` : t('auto')], ['off', t('ptz_none')], ...motors.map(m => [m.key, m.name])], c.ptz || '');
  }
  const enabled = toggle(t('cam_enabled'), { checked: c.enabled });
  const colors = h('div', { class: 'swatches', role: 'radiogroup', 'aria-label': t('cam_color') }, ['', ...COLORS].map(value =>
    h('label', { class: 'chip', style: value && `--c:${value}` }, h('input', { type: 'radio', name: 'color', value, checked: value === (c.color || ''), 'aria-label': value || t('auto') }), value ? h('span', { class: 'dot' }) : t('auto'))));
  const talking = field(t('talk_stream'), inputs.talk_stream, t('talk_stream_hint'));
  const listStreams = () => api.get(path('servers', inputs.server_id.value, '/streams'))
    .then(res => res.streams, () => [])
    .then(all => {
      streams.replaceChildren(...all.map(s => h('option', { value: s.name })));
      const names = all.toSorted((a, b) => b.two_way - a.two_way).map(s => s.name), chosen = inputs.talk_stream.value || c.talk_stream || '';
      if (chosen && chosen !== 'off' && !names.includes(chosen)) names.unshift(chosen);
      inputs.talk_stream.replaceChildren(...[['', t('auto')], ['off', t('talk_none')], ...names.map(n => [n, n])].map(([value, label]) => h('option', { value }, label)));
      inputs.talk_stream.value = chosen;
      talking.hidden = !chosen && !all.some(s => s.two_way);
    });
  inputs.server_id.onchange = listStreams;
  listStreams();

  let zones = null;
  const zoneDetails = id && h('details', {
    ontoggle: e => { if (e.target.open && !zones) { zones = zoneEditor(id, c.zones, c.min_motion_percent); e.target.append(zones.el); } },
  }, h('summary', {}, t('zones') + (c.zones?.length ? ` (${c.zones.length})` : '')));

  // Settings that do nothing in the chosen mode would only confuse.
  const byMotion = [field(t('pre_buffer'), inputs.pre_buffer_seconds), field(t('post_record'), inputs.post_record_seconds)];
  const bySize = [field(t('sensitivity'), inputs.bitrate_sensitivity, t('sensitivity_hint')), field(t('min_bytes'), inputs.bitrate_min_bytes), field(t('consecutive'), inputs.bitrate_consecutive)];
  const byPicture = [field(t('jpeg_area'), inputs.jpeg_area_percent)];
  const fine = h('details', {}, h('summary', {}, t('advanced')), h('p', { class: 'muted', style: 'padding-bottom:16px' }, t('zero_default')), h('div', { class: 'form' }, byMotion, bySize, byPicture));
  const sort = () => {
    const mode = inputs.motion_mode.value || config.defaults.motion_mode, size = ['hybrid', 'bitrate'].includes(mode), picture = ['hybrid', 'jpeg'].includes(mode);
    for (const el of bySize) el.hidden = !size;
    for (const el of byPicture) el.hidden = !picture;
    fine.hidden = !size && !picture;
    if (zoneDetails) zoneDetails.hidden = !picture;
  };
  inputs.motion_mode.onchange = sort;
  sort();

  openDialog({
    title: c.name || t('add_camera'),
    submit: t('save'),
    body: [streams, h('div', { class: 'form' },
      h('div', { class: 'full' }, enabled),
      field(t('name'), inputs.name), config.servers.length > 1 && field(t('server'), inputs.server_id),
      field(t('main_stream'), inputs.stream), field(t('detect_stream'), inputs.detect_stream),
      h('div', { class: 'full' }, h('span', { class: 'swatches-name' }, t('cam_color')), colors),
      h('div', { class: 'full' }, field(t('mode'), inputs.motion_mode)),
      h('div', { class: 'full' }, field(t('sound_rec'), inputs.sound))),
    zoneDetails,
    h('details', {}, h('summary', {}, t('extras')), h('div', { class: 'form' },
      h('div', { class: 'full' }, field(t('tl_take'), pictures, t('tl_take_own'))),
      talking,
      inputs.ptz && field(t('ptz_from'), inputs.ptz))),
    fine],
    onSubmit: () => attempt(async () => {
      const body = { ...values(inputs), enabled: enabled.firstChild.checked, color: colors.querySelector(':checked').value };
      // What nobody touched keeps following the way the camera is used.
      body.timelapse_minutes = Number(pictures.value);
      if (zones) Object.assign(body, { zones: zones.value(), min_motion_percent: zones.size() });
      if (id) await api.put(path('cameras', id), body); else await api.post('api/cameras', body);
      toast(t('saved'));
      if (active) await reload(); else await loadCameras();
      return true;
    }).then(done => done === true),
  });
}

async function render() {
  if (!active || !state.health) return;
  if (!state.me.admin) {
    return $('tab-settings').replaceChildren(...(state.me.login ? [accessCard()] : []), appearanceCard(), h('p', { class: 'about' }, `NVR (go2rtc) ${state.health.version}`));
  }
  if (!config) return;
  const [storage, history, users, notify, tapo] = await Promise.all([storageCard(), historyCard(), usersCard(reload), notifyCard(reload), tapoCard(reload)]);
  const { health } = state;
  $('tab-settings').replaceChildren(camerasCard(), defaultsCard(), timelapseCard(), storage, notify, tapo, users, ...(health.login ? [accessCard()] : []), serversCard(), appearanceCard(), backupCard(), history,
    h('p', { class: 'about' }, `NVR (go2rtc) ${health.version} · ${t('about_line', { n: health.stats.total_recordings, mb: health.sys_mb.toFixed(0) })}`, h('br'), 'made by ',
      h('a', { href: 'https://kjubounmedia.com/', target: '_blank', rel: 'noopener' }, 'kjubounmedia'), ' & AI'));
}

export const settingsView = {
  show() { active = true; return attempt(reload); },
  hide() { active = false; },
  relabel() { if (active) render(); },
  tuned() { if (active) attempt(reload); },
};

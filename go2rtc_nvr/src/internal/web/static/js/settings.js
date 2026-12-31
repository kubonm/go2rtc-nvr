// Settings: general, storage, recording defaults, go2rtc servers and cameras.
import { $, api, attempt, below, cameraPath, h, icon, iconButton, pref, saverMode, setSaver, toast, url } from './util.js';
import { LANGUAGES, lang, langMode, setLang, t } from './i18n.js';
import { buzz, buzzing, canBuzz } from './haptic.js';
import { moving, setMoving } from './moves.js';
import { applyTheme, embedded, themeMode } from './ha.js';
import { openMenu, rightClick } from './menu.js';
import { state, loadCameras, loadHealth } from './state.js';
import { button, confirmDialog, field, form, number, openDialog, section, select, text, toggle, values } from './dialogs.js';
import { openView } from './back.js';
import { editCamera, intervalName, intervals, lights, modes, onOff, sounds } from './camera.js';
import { storageCard } from './storage.js';
import { historyCard } from './history.js';
import { debugCard, tapVersion } from './debug.js';
import { openTuning } from './tuning.js';
import { openLearning } from './learning.js';
import { openColors } from './colors.js';
import { usersCard } from './users.js';
import { notifyCard } from './notify.js';
import { openStatus } from './status.js';
import { finder } from './find.js';
import { tapoCard } from './tapo.js';
import { backupCard } from './backup.js';
import { installRow } from './install.js';

let active = false;
let config = null;
let finding = null; // the field above the cards

const row = (label, control, hint) => h('label', { class: 'setting' }, h('span', {}, label, hint && h('small', {}, hint)), control);

async function reload() {
  if (!state.me.admin) return render();
  config = await api.get('api/config');
  await Promise.all([loadCameras(), loadHealth()]);
  await render();
}

// --- Cards ---

function appearanceCard() {
  const box = (options, value, onchange) => select(options, value, { class: 'field-box', onchange: e => onchange(e.target.value) });
  const own = [
    row(t('theme'), box([['auto', t(embedded ? 'theme_auto' : 'theme_system')], ['light', t('theme_light')], ['dark', t('theme_dark')]], themeMode(), applyTheme)),
    row(t('language'), box([['auto', t(embedded ? 'lang_auto' : 'lang_system')], ...LANGUAGES], langMode(), setLang)),
    row(t('saver'), box([['auto', t('saver_auto')], ['on', t('saver_on')], ['off', t('saver_off')]], saverMode(), setSaver), t('saver_hint')),
    row(t('moves'), box([['on', t('state_on')], ['off', t('state_off')]], moving() ? 'on' : 'off', value => setMoving(value === 'on')), t('moves_hint')),
    canBuzz() && row(t('haptic'), box([['on', t('state_on')], ['off', t('state_off')]], buzzing() ? 'on' : 'off', value => { pref.set('haptic', value === 'on'); buzz(); }), t('haptic_hint')),
    installRow(),
    h('p', { class: 'hint', style: 'padding:0 0 16px' }, t('device_hint')),
  ];
  if (!state.me.admin) return section('look', 'palette', t('appearance'), '', h('div', { class: 'card-content' }, own));
  const name = text(config.server_name, { required: true });
  return section('look', 'palette', t('appearance'), '', form([...own, field(t('nvr_name'), name, t('nvr_name_hint'))], () => api.put('api/config', { server_name: name.value }), reload));
}

// --- Access, only outside of Home Assistant ---

async function accessCard() {
  const { code, https } = await api.get('api/login/access'), bad = https?.error;
  return section('access', 'lock', t('access'), bad ? t('https_bad') : state.me.name, h('p', { class: 'card-content muted' }, t('access_hint', { name: state.me.name })),
    https && h('div', { class: 'card-content' }, bad ? h('div', { class: 'alert' }, icon('alert'), h('span', {}, `${t('https_bad')}: ${https.error}`))
      : h('p', { class: 'muted' }, https.until ? t('https_ok', { names: https.names.join(', '), date: new Date(https.until).toLocaleDateString(lang()) }) + (https.renews ? ' ' + t('https_renews') : '') : t('https_waits', { names: https.names.join(', ') }))),
    h('div', { class: 'card-actions' },
      button(t(code ? 'code_off' : 'code_on'), () => attempt(() => (code ? codeOffDialog() : codeDialog())), 'plain'),
      button(t('sign_out'), () => attempt(async () => { await api.post('api/logout'); location.reload(); }), 'plain'),
      button(t('change_password'), passwordDialog, 'plain')));
}

const passwordField = () => h('input', { type: 'password', autocomplete: 'current-password', required: true, maxLength: 200 });
const wrongPassword = err => { throw err.status === 403 ? new Error(t('wrong_password')) : err; };

function codeOffDialog() {
  const password = passwordField();
  openDialog({
    title: t('code_off'), submit: t('code_off_go'), danger: true, cls: 'confirm', body: [h('p', {}, t('code_off_hint')), field(t('current_password'), password)],
    onSubmit: async () => { await api.post('api/login/code/off', { password: password.value }).catch(wrongPassword); toast(t('saved')); attempt(reload); },
  });
}

/** First the password, then a picture for the app in the phone and a code from it. */
function codeDialog() {
  const password = passwordField();
  openDialog({
    title: t('code_on'), submit: t('wizard_next'), cls: 'confirm', body: [h('p', {}, t('code_hint')), field(t('current_password'), password)],
    onSubmit: async () => showCode(password.value, await api.post('api/login/code', { password: password.value }).catch(wrongPassword)),
  });
}
function showCode(password, { secret, link, size, path }) {
  const code = h('input', { type: 'text', autocomplete: 'one-time-code', inputMode: 'numeric', required: true, maxLength: 7 });
  const picture = h('a', { class: 'qr', href: link, title: t('code_link'), 'aria-label': t('code_link') });
  // White around and black inside also in a dark theme, otherwise phones do not read it.
  if (path) picture.innerHTML = `<svg viewBox="-4 -4 ${size + 8} ${size + 8}" shape-rendering="crispEdges"><rect x="-4" y="-4" width="100%" height="100%" fill="#fff"/><path fill="#000" d="${path}"/></svg>`;
  else picture.textContent = t('code_link');
  openDialog({
    title: t('code_on'), submit: t('code_on_go'), cls: 'confirm code-dialog',
    body: [h('p', {}, t('code_scan')), picture, h('p', { class: 'muted' }, t('code_secret'), h('code', {}, secret.match(/.{4}/g).join(' '))), field(t('code'), code)],
    onSubmit: async () => {
      await api.put('api/login/code', { password, secret, code: code.value.replaceAll(' ', '') }).catch(err => { throw err.status === 422 ? new Error(t('code_wrong')) : err; });
      toast(t('code_works'), { ms: 8000 });
      attempt(reload);
    },
  });
}

function passwordDialog() {
  const input = autocomplete => h('input', { type: 'password', autocomplete, required: true, maxLength: 200 });
  const old = input('current-password'), next = input('new-password'), again = input('new-password');
  next.minLength = 8;
  openDialog({
    title: t('change_password'), submit: t('save'),
    body: h('div', { class: 'form' }, h('div', { class: 'full' }, field(t('current_password'), old)), field(t('new_password'), next, t('password_rule')), field(t('repeat_password'), again)),
    onSubmit: async () => {
      if (next.value !== again.value) throw new Error(t('passwords_differ'));
      await api.put('api/login/password', { password: old.value, new: next.value })
        .catch(err => { throw err.status === 403 ? new Error(t('wrong_password')) : err; });
      toast(t('password_changed'));
    },
  });
}

function timelapseCard() {
  const every = select(intervals(), config.defaults.timelapse_minutes);
  const own = config.cameras.filter(c => c.enabled && (c.timelapse_minutes || c.timelapse === false)).map(c => c.name);
  return section('timelapse', 'timelapse', t('timelapse'), intervalName(config), form([
    h('div', { class: 'form' }, h('div', { class: 'full' }, field(t('tl_take'), every, t('tl_take_hint')))),
    own.length > 0 && h('p', { class: 'muted' }, t('tl_differs', { names: own.join(', ') })),
  ], () => api.put('api/config', { defaults: { timelapse_minutes: Number(every.value) } }), reload));
}

/** A switch with its explanation below. */
const choice = (name, checked, hint) => h('div', { class: 'full' }, toggle(t(name), { checked }), h('small', { class: 'hint beside' }, t(hint)));

function recognitionCard() {
  const r = config.defaults.recognition;
  const on = choice('rec_on', r.enabled, 'rec_on_hint');
  const parts = Object.fromEntries(['people', 'animals', 'vehicles', 'thorough', 'inside', 'shorten'].map(name => [name, choice('rec_' + name, r[name], `rec_${name}_hint`)]));
  const box = el => el.querySelector('input');
  const own = config.cameras.filter(c => c.enabled && c.recognize).map(c => `${c.name} (${onOff(c.recognize === 'on').toLowerCase()})`);
  return section('recognition', 'person', t('recognition'), onOff(r.enabled), form([
    h('div', { class: 'form' }, on, Object.values(parts)),
    (r.enabled || config.lessons > 0) && h('div', { class: 'setting wraps' }, h('span', {}, t('rec_learned', { n: config.lessons }), h('small', {}, t('rec_learned_hint'))),
      h('div', { class: 'setting-actions' }, button(t('statistics'), openLearning, 'plain'),
        config.lessons > 0 && button(t('forget'), () => attempt(async () => { await api.del('api/recognition/lessons'); await reload(); }), 'plain'))),
    own.length > 0 && h('p', { class: 'muted' }, t('rec_differs', { names: own.join(', ') })),
  ], () => api.put('api/config', { defaults: { recognition: { enabled: box(on).checked, ...Object.fromEntries(Object.entries(parts).map(([name, el]) => [name, box(el).checked])) } } }), reload));
}

function defaultsCard() {
  const d = config.defaults;
  const inputs = {
    motion_mode: select(modes(), d.motion_mode),
    sound: select(sounds(), d.sound),
    pre_buffer_seconds: number(d.pre_buffer_seconds, 1, 60),
    post_record_seconds: number(d.post_record_seconds, 1, 600),
    max_clip_seconds: number(d.max_clip_seconds, 10, 3600),
    bitrate_sensitivity: number(d.bitrate_sensitivity, 1.05, 20, 'any'),
    bitrate_min_bytes: number(d.bitrate_min_bytes, 1, 1e6),
    bitrate_consecutive: number(d.bitrate_consecutive, 1, 15),
    jpeg_interval_ms: number(d.jpeg_interval_ms, 500, 60000),
    jpeg_threshold: number(d.jpeg_threshold, 1, 255),
    jpeg_area_percent: number(d.jpeg_area_percent, .1, 100, 'any'),
    light_motion: select(lights(), d.light_motion),
  };
  return section('record', 'record', t('defaults'), t('mode_' + d.motion_mode), form([
      h('div', { class: 'form' },
        h('div', { class: 'full' }, field(t('mode'), inputs.motion_mode, t('mode_hint'))),
        field(t('pre_buffer'), inputs.pre_buffer_seconds, t('pre_buffer_hint')), field(t('post_record'), inputs.post_record_seconds, t('post_record_hint')), field(t('max_clip'), inputs.max_clip_seconds, t('max_clip_hint')),
        h('div', { class: 'full' }, field(t('sound_rec'), inputs.sound, t('sound_rec_hint')))),
      h('details', {}, h('summary', {}, t('advanced')), h('div', { class: 'form' },
        field(t('sensitivity'), inputs.bitrate_sensitivity, t('sensitivity_hint')), field(t('min_bytes'), inputs.bitrate_min_bytes, t('min_bytes_hint')), field(t('consecutive'), inputs.bitrate_consecutive, t('consecutive_hint')),
        field(t('jpeg_interval'), inputs.jpeg_interval_ms, t('jpeg_interval_hint')), field(t('jpeg_threshold'), inputs.jpeg_threshold, t('jpeg_threshold_hint')), field(t('jpeg_area'), inputs.jpeg_area_percent, t('jpeg_area_hint')),
        h('div', { class: 'full' }, field(t('light_motion'), inputs.light_motion, t('light_motion_hint'))))),
    ], () => api.put('api/config', { defaults: values(inputs) }), reload));
}

const discover = () => attempt(async () => {
  const { added } = await api.post('api/go2rtc/discover');
  toast(t('discovered', { n: added }));
  if (added) moreCameras = true;
  await reload();
});

const removeServer = s => attempt(async () => {
  if (!await confirmDialog(t('delete'), t('confirm_del_server', { name: s.name }))) return;
  await api.del(below('servers', s.id));
  await reload();
});

const testServer = s => attempt(async () => {
  const res = await api.post(below('servers', s.id, '/test'));
  toast(t('test_ok', { version: res.version, n: res.stream_count }));
});

/** A list item: a click opens it, the rest is in its menu. */
function listRow(name, title, hint, open, control, menu, cls = '') {
  const more = iconButton('dots', t('more'), () => openMenu(more, menu));
  const row = h('div', { class: 'list-row ' + cls }, icon(name),
    h('button', { type: 'button', class: 'list-main', onclick: open }, h('strong', {}, title), h('small', {}, hint)), control, more);
  rightClick(row, '.list-row', (el, anchor) => openMenu(anchor, menu));
  return row;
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
    onSubmit: async () => {
      const body = { ...values(inputs), password: inputs.password.value, insecure_tls: tls.firstChild.checked };
      const res = s ? await api.put(below('servers', s.id), body)
        : await api.post('api/servers' + (find.firstChild.checked ? '?discover=1' : ''), body);
      if (res.discover_error) toast(res.discover_error, true);
      else toast(res.added ? t('discovered', { n: res.added }) : t('saved'));
      await reload();
    },
  });
}

const removeCamera = c => attempt(async () => {
  if (!await confirmDialog(t('delete'), t('confirm_del_camera', { name: c.name }))) return;
  await api.del(cameraPath(c.id));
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
  image.src = url(`${cameraPath(c.id, '/snapshot.jpg')}?quality=hd`);
  openDialog({ title: c.name, subtitle: c.stream, body: h('div', { class: 'look-at' }, note, image) });
}

function camerasCard() {
  const servers = new Map(config.servers.map(s => [s.id, s.name]));
  const edit = c => attempt(() => editCamera(c.id, reload));
  const position = new Map(state.available.map((c, i) => [c.id, i]));
  const list = config.cameras.toSorted((a, b) => position.get(a.id) - position.get(b.id));
  const cameraRow = c => listRow('live', c.name,
    [servers.size > 1 && servers.get(c.server_id), c.stream, c.motion_mode && t('mode_' + c.motion_mode)].filter(Boolean).join(' · '),
    () => edit(c),
    toggle('', {
      checked: c.enabled, title: t('cam_enabled'), 'aria-label': `${t('cam_enabled')}: ${c.name}`,
      onchange: e => attempt(async () => { await api.post(cameraPath(c.id, '/enable'), { enabled: e.target.checked }); await reload(); }),
    }), [
      ...(c.enabled ? [] : [
        { icon: 'video', label: t('live_only'), run: () => attempt(async () => { await api.put(cameraPath(c.id), { enabled: true, live_only: true }); await reload(); }) },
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
      on.length > 0 && button(t('colors'), () => openColors(reload), 'plain'),
      button(t('discover_cams'), discover, 'plain'),
      button(t('add_camera'), () => attempt(() => editCamera(null, reload)), 'plain')));
}

/** The last line: the version and what the NVR itself takes. */
function about() {
  const { version, stats, sys_mb: mb, cpu, catching_up: older } = state.health;
  const percent = n => t('about_core', { n: n.toLocaleString(lang(), { maximumFractionDigits: n < 10 ? 1 : 0 }) });
  return h('p', { class: 'about', onclick: e => { if (!e.target.closest('a')) attempt(() => tapVersion(render)); } }, h('span', { class: 'version', title: t('debug_tip') }, `NVR (go2rtc) ${version}`), ` · ${t('about_line', { n: stats.total_recordings, mb: mb.toFixed(0) })}`, h('br'),
    cpu && [cpu.now === undefined ? t('about_cpu_average', { average: percent(cpu.average) }) : t('about_cpu', { now: percent(cpu.now), average: percent(cpu.average) }), h('br')],
    older > 4 && [t('about_older', { n: older }), h('br')], 'made by ',
    h('a', { href: 'https://kjubounmedia.com/', target: '_blank', rel: 'noopener' }, 'kjubounmedia'), ' & AI');
}

// What the cards show of the state of the NVR changes while they are open, without
// drawing them again: somebody may be writing into them. A card with something to
// change has a function update(health).
let timer = 0, turn = 0, drawing = 0;
async function refresh() {
  if (document.hidden) return;
  await loadHealth();
  const old = $('tab-settings').querySelector('.history')?.closest('.section');
  if (++turn % 5 || !old || !state.me.admin) return;
  const card = await historyCard(render);
  for (const part of ['summary small', '.history']) {
    const from = card.querySelector(part), to = old.querySelector(part);
    if (from && to && from.textContent !== to.textContent) to.replaceChildren(...from.childNodes);
  }
}

async function render(hidden = false) {
  if (!(active || hidden) || !state.health) return;
  if (!state.me.admin) {
    return $('tab-settings').replaceChildren(...(state.me.login ? [await accessCard()] : []), appearanceCard(), h('p', { class: 'about' }, `NVR (go2rtc) ${state.health.version}`));
  }
  if (!config) return;
  const mine = ++drawing;
  const [storage, history, debug, users, notify, tapo, access] = await Promise.all([storageCard(reload, config), historyCard(render), debugCard(render), usersCard(reload), notifyCard(reload, config), tapoCard(reload), state.health.login && accessCard()]);
  if (mine !== drawing) return; // a later one has newer data
  const { health } = state;
  finding ??= finder($('tab-settings'));
  $('tab-settings').replaceChildren(finding.el, camerasCard(), defaultsCard(), timelapseCard(), recognitionCard(), storage, notify, tapo, users, ...(access ? [access] : []), serversCard(), appearanceCard(), backupCard(), history, ...(debug ? [debug] : []), about());
  finding.apply();
}

export const settingsView = {
  show() {
    active = true;
    clearInterval(timer);
    timer = setInterval(() => refresh().catch(() => {}), 3000);
    return attempt(reload);
  },
  hide() { active = false; clearInterval(timer); },
  /** Shows what is found for a query, see find.js. */
  find(query) {
    finding.find(query);
    if (!active) openView('settings');
  },
  /** What can be found, also while another view is open. */
  async lines() {
    if (!active) { config = await api.get('api/config'); await render(true); }
    return finding.lines();
  },
  relabel() { finding = null; if (active) render(); },
  tuned() { if (active) attempt(reload); },
  healthChanged() {
    if (!active || !state.me.admin) return;
    $('tab-settings').querySelector(':scope > .about')?.replaceChildren(...about().childNodes);
    for (const card of $('tab-settings').children) card.update?.(state.health);
  },
};

// Live view: all cameras side by side, or one of them in full size with a
// player over it, in the same layout as the recordings.
//
// Cards are kept between updates, so a changed filter or a started recording
// never interrupts the running video.
import {
  $, api, attempt, clock, dayName, dayStart, debounce, duration, h, icon, iconButton, keepAwake, outdated, pref, pressed, redraw, saveBlob, saving, setIcon, stamp, thumbURL, toast, toClip, url,
} from './util.js';
import { t } from './i18n.js';
import { can, state, loadCameras, updateCamera } from './state.js';
import { LivePlayer } from './liveplayer.js';
import { openMenu } from './menu.js';
import { openRecording } from './playback.js';
import { editCamera } from './settings.js';
import { openWizard } from './wizard.js';
import { groupEvents } from './clips.js';
import { openOrder } from './order.js';
import { Stage, arrange, oneColumn } from './stage.js';
import { Zoom } from './zoom.js';
import { sound, unlock } from './sound.js';

const SEARCH_FROM = 13; // fewer cameras are found faster by eye
const MIN_WIDTH = 300; // smaller pictures are scrolled instead
const GAP = 4, DIAGNOSTICS = 48;

const cards = new Map(); // camera id -> card
let active = false, hidden = false;
let cols = pref.get('live.cols', 'auto');
let showDisabled = pref.get('live.disabled', false);
let diagnostics = pref.get('live.diag', false);
let solo = pref.get('live.solo', ''); // camera shown alone, '' = all of them
let server = '';

const path = (cam, rest) => `api/cameras/${encodeURIComponent(cam.id)}/${rest}`;
const hasSD = cam => !!cam.detect_stream && cam.detect_stream !== cam.stream;
const soloCam = () => state.cameras.find(c => c.id === solo);
const soloCard = () => cards.get(solo);

// --- Actions ---

const record = cam => can('control', cam.id) && attempt(async () => updateCamera(await api.post(path(cam, 'record'), { recording: !cam.manual_hold })));

const enable = (cam, enabled) => attempt(async () => {
  await api.post(path(cam, 'enable'), { enabled });
  await loadCameras();
});

/** Turns recording off, and with it the stream that is open all the time, or on again. */
const liveOnly = (cam, on) => attempt(async () => {
  await api.put(`api/cameras/${encodeURIComponent(cam.id)}`, { enabled: true, motion_mode: on ? 'live' : '' });
  await loadCameras();
});

const snapshot = cam => attempt(async () => {
  const res = await fetch(url(path(cam, 'snapshot.jpg?quality=hd')));
  if (!res.ok) throw new Error(t('zones_no_image'));
  saveBlob(await res.blob(), `${cam.id}_${stamp(Date.now())}.jpg`);
});

const openLatest = cam => attempt(async () => {
  const { recordings } = await api.get(`api/recordings?limit=1&camera=${encodeURIComponent(cam.id)}`);
  if (recordings.length) openRecording(cam.id, Date.parse(recordings[0].start_time));
  else toast(t('no_recordings'));
});

/** Moves a camera next to another card, for all users. */
const move = (cam, neighbour, after) => attempt(async () => {
  const other = [...cards].find(([, card]) => card.el === neighbour)[0];
  const ids = state.cameras.map(c => c.id).filter(id => id !== cam.id);
  ids.splice(ids.indexOf(other) + after, 0, cam.id);
  await api.post('api/cameras/order', { ids });
  await loadCameras();
});

/** Shows one camera alone, or all of them for ''. */
function show(id) {
  if (solo) soloCard()?.zoom.reset();
  solo = id;
  pref.set('live.solo', solo);
  render();
  if (solo) unlock(soloCard().video);
  else cards.forEach(card => { card.video.muted = true; });
  loadRecent();
}

function applySound() {
  if (!solo) return;
  soloCard().video.muted = !sound.audible;
  renderPlayer();
}

/** Whether the NVR records the camera at all, see the mode "live". */
const records = cam => cam.motion_mode !== 'live';
const pip = () => {
  if (document.pictureInPictureElement) return document.exitPictureInPicture();
  soloCard()?.video.requestPictureInPicture().catch(() => toast(t('pip_failed'), true));
};

/** Cameras that were scrolled out of the window for a while are not streamed. */
const onScreen = new IntersectionObserver(entries => {
  for (const { target, isIntersecting } of entries) {
    const { card } = target;
    clearTimeout(card.leaving);
    if (isIntersecting) { card.near = true; card.sync(); }
    else card.leaving = setTimeout(() => { card.near = false; card.sync(); }, 5000);
  }
}, { rootMargin: '150px' });

class Card {
  player = null; previewing = false; forcedHD = false; near = true; leaving = 0;

  constructor(cam) {
    this.cam = cam;
    this.video = h('video', { muted: true, autoplay: true, playsInline: true });
    this.badges = h('div', { class: 'cam-badges' });
    this.note = h('div', { class: 'cam-note', hidden: true });
    this.name = h('span'); this.sub = h('small');
    this.recBtn = iconButton('stop', t('record_stop'), () => record(this.cam), 'recording');
    const more = iconButton('dots', t('more'), () => openMenu(more, this.menu()));
    this.view = h('div', { class: 'cam-view', tabIndex: 0 }, this.video, this.badges, this.note,
      h('div', { class: 'cam-foot' }, h('div', { class: 'cam-name' }, this.name, this.sub), this.recBtn, more));
    this.zoom = new Zoom(this.view, [this.video], () => solo === this.cam.id || !$('live-grid').classList.contains('scrolls'));
    this.view.addEventListener('click', e => { if (!solo && this.cam.enabled && !e.target.closest('button')) show(this.cam.id); });
    this.view.addEventListener('dblclick', e => { if (solo && !e.target.closest('button')) view.toggleFull(); });
    this.view.addEventListener('keydown', e => { if (e.key === 'Enter' && e.target === this.view) this.view.click(); });
    this.diag = h('div', { class: 'cam-diag' }, h('div', {}, h('span'), h('span')), h('div', { class: 'meter' }, h('i')));
    this.el = h('article', { class: 'cam' }, this.view, this.diag);
    this.el.card = this;
    onScreen.observe(this.el);
    this.update(cam);
  }

  /** Starts, stops or switches the stream according to the current state. */
  sync() {
    const { cam } = this;
    // Picture-in-picture is meant to be watched next to other pages.
    const seen = (!hidden && this.near) || document.pictureInPictureElement === this.video;
    const wanted = active && seen && this.el.isConnected && (cam.enabled || this.previewing);
    this.play(!wanted ? null : !hasSD(cam) || this.forcedHD || (!saving() && (cols === 1 || solo === cam.id)) ? 'hd' : 'sd');
    if (!cam.enabled && !this.previewing) this.showNote('disabled');
  }

  play(quality) {
    if (this.player && this.player.quality !== quality) {
      this.player.stop();
      this.player = null;
    }
    if (quality && !this.player) {
      this.player = new LivePlayer(this.video, this.cam.id, quality, (status, message) => this.showNote(status, message));
    }
  }

  showNote(status, message) {
    this.note.hidden = status === 'playing';
    if (status === 'connecting') this.note.replaceChildren(h('div', { class: 'spinner' }));
    else if (status === 'error') this.note.replaceChildren(icon('alert'), h('span', {}, message));
    else if (status === 'disabled') {
      this.note.replaceChildren(icon('video-off'), h('div', { class: 'chips' },
        state.me.admin && h('button', { type: 'button', class: 'btn small', onclick: () => enable(this.cam, true) }, t('enable')),
        state.me.admin && h('button', { type: 'button', class: 'btn tonal small', title: t('mode_live'), onclick: () => liveOnly(this.cam, true) }, t('live_only')),
        h('button', { type: 'button', class: 'btn tonal small', onclick: () => { this.previewing = true; this.sync(); } }, t('preview'))));
    }
  }

  menu() {
    const { cam } = this, alone = solo === cam.id, { admin } = state.me;
    return [
      !alone && can('view', cam.id) && { icon: 'history', label: t('open_recordings'), run: () => openLatest(cam) },
      !alone && cam.enabled && records(cam) && can('control', cam.id) && { icon: cam.manual_hold ? 'stop' : 'record', label: t(cam.manual_hold ? 'record_stop' : 'record'), disabled: !cam.connected, run: () => record(cam) },
      !alone && cam.enabled && { icon: 'camera', label: t('snapshot'), run: () => snapshot(cam) },
      !alone && cam.enabled && { icon: 'volume-on', label: t('sound'), checked: !this.video.muted, run: () => { this.video.muted = !this.video.muted; } },
      cam.enabled && hasSD(cam) && (saving() || (!alone && cols !== 1)) && { icon: 'hd', label: t('quality'), checked: this.forcedHD, run: () => { this.forcedHD = !this.forcedHD; this.sync(); } },
      alone && document.pictureInPictureEnabled && { icon: 'pip', label: t('pip'), run: pip },
      '-',
      !alone && admin && { icon: 'left', label: t('move_before'), disabled: !this.el.previousElementSibling, run: () => move(cam, this.el.previousElementSibling, 0) },
      !alone && admin && { icon: 'right', label: t('move_after'), disabled: !this.el.nextElementSibling, run: () => move(cam, this.el.nextElementSibling, 1) },
      !alone && '-',
      admin && { icon: 'pencil', label: t('edit'), run: () => attempt(() => editCamera(cam.id)) },
      admin && cam.enabled && { icon: 'video', label: t('live_only'), checked: !records(cam), run: () => liveOnly(cam, records(cam)) },
      admin && { icon: cam.enabled ? 'video-off' : 'video', label: t(cam.enabled ? 'disable' : 'enable'), run: () => enable(cam, !cam.enabled) },
    ];
  }

  update(cam) {
    const was = this.cam;
    this.cam = cam;
    this.name.textContent = this.view.ariaLabel = cam.name;
    // Like Home Assistant, say something only when it is not as expected.
    this.sub.textContent = this.sub.title = this.problem;
    const badges = [cam.recording && ['rec', duration(cam.recording_sec)], cam.motion_active && ['motion', t('motion')]].filter(Boolean);
    this.badges.replaceChildren(...badges.map(([cls, text]) => h('span', { class: 'badge ' + cls }, text)));
    this.recBtn.hidden = !cam.manual_hold || !can('control', cam.id);
    this.diag.hidden = !diagnostics;
    if (diagnostics) this.updateDiag();
    if (was.enabled !== cam.enabled || was.stream !== cam.stream || was.detect_stream !== cam.detect_stream) this.sync();
  }

  get problem() {
    const { cam } = this;
    return cam.enabled && cam.last_error ? cam.last_error : !cam.enabled ? t('cam_disabled') : !cam.connected ? t('connecting') : '';
  }

  updateDiag() {
    const { cam } = this, [left, right] = this.diag.firstChild.children;
    const score = cam.motion_score || 0, jpeg = cam.motion_mode === 'jpeg', bitrate = ['bitrate', 'hybrid'].includes(cam.motion_mode);
    left.textContent = !cam.enabled ? t('cam_disabled')
      : jpeg ? t('diag_jpeg', { n: score.toFixed(1) })
      : bitrate ? t('diag_gop', { last: cam.last_p_bytes, limit: Math.round(cam.threshold_p_bytes) })
      : cam.motion_mode === 'continuous' ? t('continuous') : t('diag_none');
    right.textContent = cam.enabled ? [this.player?.mode, records(cam) && `${cam.fps.toFixed(0)} fps · ${(cam.bitrate_kbps / 1000).toFixed(1)} Mbit/s`].filter(Boolean).join(' · ') : '';
    const meter = this.diag.lastChild;
    meter.hidden = !cam.enabled || (!jpeg && !bitrate);
    meter.classList.toggle('hot', cam.motion_active);
    meter.firstChild.style.width = Math.min(100, jpeg ? score * 15 : cam.last_p_bytes / (cam.threshold_p_bytes || 1) * 55) + '%';
  }
}

// --- Layout ---

const view = new Stage($('tab-live'), {
  button: $('live-full'),
  running: () => true,
  size: (W, H) => {
    const n = $('live-grid').children.length, extra = diagnostics ? DIAGNOSTICS : 0;
    if (solo) return n ? { height: W * 9 / 16 + extra, width: arrange(1, W, H, extra).width } : null;
    if (oneColumn() || !n) return null;
    return cols === 'auto' ? arrange(n, W, H, extra) : { width: W };
  },
});
view.onFull = () => { layout(); renderPlayer(); };

/** Fits all cameras into the window, unless they would be too small or the user chose the columns. */
function layout() {
  const grid = $('live-grid'), n = grid.children.length, extra = diagnostics ? DIAGNOSTICS : 0;
  const W = grid.offsetWidth, H = grid.offsetHeight;
  if (!n || !W) return;
  const flow = oneColumn() && !view.full; // the page scrolls, not the grid
  let { w, cols: columns } = arrange(n, W, H, extra);
  const fixed = !solo && cols !== 'auto' ? Math.min(cols, n) : 0;
  const width = (count, space = W) => (space - GAP * (count - 1)) / count;
  let scrolls = false;
  if (flow && !solo) {
    columns = fixed || Math.max(1, Math.floor(W / 340));
    w = width(columns);
  } else if (!solo && (fixed || w < Math.min(MIN_WIDTH, W))) {
    columns = fixed || Math.max(1, Math.floor(W / MIN_WIDTH));
    w = width(columns);
    const rows = Math.ceil(n / columns);
    scrolls = rows * (w * 9 / 16 + extra) + GAP * (rows - 1) > H + 1;
    if (scrolls) w = width(columns, W - 12);
  }
  grid.classList.toggle('scrolls', scrolls);
  grid.style.gridTemplateColumns = `repeat(${columns}, ${Math.floor(w)}px)`;
}

// --- View ---

function render() {
  if (solo && !soloCam()) solo = ''; // it was removed
  const query = $('live-search').value.trim().toLowerCase();
  const found = state.cameras.filter(c => (showDisabled || c.enabled || c.id === solo)
    && (!server || c.server_id === server)
    && (!query || `${c.name} ${c.stream}`.toLowerCase().includes(query)));
  const list = solo ? [soloCam()] : found;

  const root = $('tab-live'), grid = $('live-grid');
  root.classList.toggle('solo', !!solo);
  const wanted = new Set(list.map(c => c.id));
  for (const [id, card] of cards) {
    if (!wanted.has(id)) { card.el.remove(); card.sync(); }
    if (!state.cameras.some(c => c.id === id)) cards.delete(id);
  }
  list.forEach((cam, i) => {
    let card = cards.get(cam.id);
    if (card) card.update(cam); else cards.set(cam.id, card = new Card(cam));
    // Moving an element would restart its video, so touch only what is wrong.
    if (grid.children[i] !== card.el) grid.insertBefore(card.el, grid.children[i] || null);
    if (solo) card.video.muted = !sound.audible;
    card.sync();
  });
  $('live-empty').hidden = list.length > 0;
  $('live-wizard').hidden = $('live-discover').hidden = !state.me.admin;
  $('recent-list').parentElement.hidden = !can('view', solo || undefined);
  view.fit();
  layout();

  const usable = state.cameras.filter(c => showDisabled || c.enabled);
  const many = usable.length >= SEARCH_FROM;
  $('live-search').parentElement.hidden = !many && !query;
  for (const btn of $('live-mode').children) pressed(btn, (btn.dataset.mode === 'single') === !!solo);
  $('live-mode').hidden = usable.length < 2;
  const chip = (label, on, onclick) => h('button', { type: 'button', class: 'chip', 'aria-pressed': String(on), onclick }, on && icon('check'), label);
  $('live-servers').hidden = !!solo || state.servers.length < 2;
  $('live-servers').replaceChildren(...[['', t('all')], ...state.servers.map(s => [s.id, s.name])].map(([id, name]) => chip(name, server === id, () => { server = id; render(); })));
  $('live-cams').hidden = usable.length < 2;
  const shown = solo && !query ? usable : found;
  if (outdated($('live-cams'), solo, shown.map(c => [c.id, c.name]))) $('live-cams').replaceChildren(...shown.map(c => chip(c.name, c.id === solo, () => show(c.id))));
  renderPlayer();
  keepAwake(active && (!!solo || view.full));
}

function renderPlayer() {
  const cam = soloCam();
  $('live-name').textContent = cam ? [cam.name, soloCard()?.problem].filter(Boolean).join(' · ') : '';
  for (const id of ['live-rec', 'live-history', 'live-shot', 'live-sound', 'live-more']) $(id).hidden = !cam;
  if (cam) {
    $('live-rec').hidden = !can('control', cam.id) || !records(cam);
    $('live-history').hidden = !can('view', cam.id);
    $('live-more').hidden = !soloCard()?.menu().some(item => item && item !== '-');
  }
  $('live-all').hidden = !cam || state.cameras.filter(c => c.enabled).length < 2;
  if (!cam) return;
  $('live-rec').disabled = !cam.connected;
  $('live-rec').title = t(cam.manual_hold ? 'record_stop' : 'record');
  $('live-rec').classList.toggle('on', cam.manual_hold);
  setIcon($('live-rec'), cam.manual_hold ? 'stop' : 'record');
  setIcon($('live-sound'), sound.audible ? 'volume-on' : 'volume-off');
}

const setting = change => () => { change(); pref.set('live.cols', cols); pref.set('live.disabled', showDisabled); pref.set('live.diag', diagnostics); render(); };

const discover = () => attempt(async () => {
  const { added } = await api.post('api/go2rtc/discover');
  toast(t('discovered', { n: added }));
  if (added) { showDisabled = true; pref.set('live.disabled', true); } // new cameras start disabled
  await loadCameras();
});

export const clipCard = (clip, onclick) => h('button', { type: 'button', class: 'clip-card', onclick },
  h('span', { class: 'shot' + (clip.count > 1 ? ' stack' : '') }, clip.has_thumb && h('img', { src: thumbURL(clip), loading: 'lazy', alt: '' }), h('span', { class: 'len' }, duration(clip.duration_sec))),
  h('span', { class: 'text' },
    h('span', { class: 'name' }, clip.camera_name),
    h('span', { class: 'row' }, h('span', {}, clock(clip.start)),
      h('span', { class: `tag t-${clip.trigger}`, title: t(clip.trigger) }, clip.count > 1 ? t('clips_n', { n: clip.count }) : t(clip.trigger)))));

let request = 0;
const loadRecent = debounce(async () => {
  if (!active || !can('view', solo || undefined)) return;
  const id = ++request;
  const { recordings } = await api.get('api/recordings?limit=60' + (solo ? `&camera=${encodeURIComponent(solo)}` : '')).catch(() => ({ recordings: [] }));
  if (id !== request) return;
  const names = new Map(state.cameras.map(c => [c.id, c.name]));
  const nodes = [];
  let day = null;
  for (const event of groupEvents(recordings.map(toClip))) {
    const [first] = event, cams = [...new Set(event.map(c => c.camera_id))];
    if (dayStart(first.start) !== day) { day = dayStart(first.start); nodes.push(h('div', { class: 'hour' }, dayName(day))); }
    nodes.push(h('button', { type: 'button', class: 'clip' + (solo ? '' : ' named'), data: { clip: first.id }, onclick: () => openRecording(cams, first.start) },
      h('span', { class: 'shot' + (event.length > 1 ? ' stack' : '') }, first.has_thumb && h('img', { src: thumbURL(first), loading: 'lazy', alt: '' }),
        h('span', { class: 'len' }, duration((Math.max(...event.map(c => c.end)) - first.start) / 1000))),
      h('span', { class: 'clip-info' }, h('strong', {}, clock(first.start)),
        !solo && h('div', {}, cams.map(c => names.get(c) || first.camera_name).join(', ')),
        h('span', { class: `tag t-${first.trigger}` }, event.length > 1 ? t('clips_n', { n: event.length }) : t(first.trigger)))));
  }
  if (!nodes.length) nodes.push(h('div', { class: 'empty' }, t('no_recordings')));
  redraw($('recent-list'), nodes);
}, 200);

const KEYS = {
  escape: () => { if (view.full) view.leaveFull(); else if (solo) show(''); },
  f: () => view.toggleFull(), m: () => solo && sound.toggle(), s: () => solo && snapshot(soloCam()),
  p: () => solo && can('view', solo) && openLatest(soloCam()),
};

export function initLive() {
  $('live-search').oninput = render;
  $('live-discover').onclick = discover;
  $('live-wizard').onclick = () => attempt(openWizard);
  $('recent-all').onclick = () => { location.hash = 'events'; };
  for (const btn of $('live-mode').children) {
    btn.onclick = () => show(btn.dataset.mode === 'all' ? '' : solo || state.cameras.find(c => c.enabled)?.id || '');
  }
  $('live-rec').onclick = () => record(soloCam());
  $('live-history').onclick = () => openLatest(soloCam());
  $('live-all').onclick = () => show('');
  $('live-shot').onclick = () => snapshot(soloCam());
  $('live-sound').onclick = () => sound.toggle();
  sound.addEventListener('change', applySound);
  $('live-more').onclick = () => openMenu($('live-more'), soloCard().menu());

  document.addEventListener('keydown', e => {
    if (!active || e.ctrlKey || e.metaKey || e.altKey || e.target.matches?.('input, select, textarea') || document.querySelector('dialog[open], .popover')) return;
    const usable = state.cameras.filter(c => c.enabled);
    const action = /^\d$/.test(e.key) ? () => { if (e.key === '0') show(''); else if (usable[e.key - 1]) show(usable[e.key - 1].id); } : KEYS[e.key.toLowerCase()];
    if (!action) return;
    e.preventDefault();
    view.wake();
    action();
  });
  document.addEventListener('camera', e => {
    if (!active) return;
    cards.get(e.detail.id)?.update(e.detail);
    if (e.detail.id === solo) renderPlayer();
  });
  document.addEventListener('saver', () => cards.forEach(card => card.sync()));
  new ResizeObserver(() => requestAnimationFrame(layout)).observe($('live-grid'));
  setInterval(() => { if (active) $('live-time').textContent = clock(Date.now()); }, 1000);

  // Do not stream into a hidden tab or a locked phone.
  let timer;
  document.addEventListener('visibilitychange', () => {
    clearTimeout(timer);
    if (!document.hidden && !hidden) return;
    timer = setTimeout(() => {
      hidden = document.hidden;
      if (active) cards.forEach(card => card.sync());
    }, document.hidden ? 20000 : 0);
  });
  // Nor into a page that has been left and waits for the back button.
  for (const event of ['pagehide', 'pageshow']) {
    addEventListener(event, () => { hidden = event === 'pagehide'; cards.forEach(card => card.sync()); });
  }
}

export const liveView = {
  show(id) {
    active = true;
    $('live-time').textContent = clock(Date.now());
    if (id) show(id !== 'all' && state.cameras.some(c => c.id === id) ? id : '');
    else { render(); loadRecent(); }
  },
  hide() {
    active = false;
    view.leaveFull();
    cards.forEach(card => card.sync());
    keepAwake(false);
  },
  actions: () => [iconButton('fullscreen', t('wall'), () => view.toggleFull())],
  menu: () => [
    ...(solo ? [] : ['auto', 1, 2, 3, 4].map(n => ({ icon: 'grid', label: n === 'auto' ? t('cols_auto') : t('cols_' + n), checked: cols === n, run: setting(() => { cols = n; }) }))),
    !solo && '-',
    { icon: 'video-off', label: t('show_disabled'), checked: showDisabled, run: setting(() => { showDisabled = !showDisabled; }) },
    { icon: 'pulse', label: t('show_diag'), checked: diagnostics, run: setting(() => { diagnostics = !diagnostics; }) },
    state.me.admin && state.cameras.filter(c => c.enabled).length > 1 && { icon: 'sort', label: t('order'), run: openOrder },
    state.me.admin && { icon: 'refresh', label: t('discover_cams'), run: discover },
  ],
  relabel() { for (const card of cards.values()) { card.el.remove(); card.play(null); } cards.clear(); if (active) { render(); loadRecent(); } },
  camerasChanged() { if (active) render(); },
  recordingSaved() { loadRecent(); },
  reload() { loadRecent(); },
};

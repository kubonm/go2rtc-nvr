// Live view. Cards are kept between updates, so a changed filter or a started
// recording never interrupts the running video.
import {
  $, api, attempt, clock, dayName, dayStart, debounce, duration, h, icon, iconButton, keepAwake, pref, saveBlob, stamp, thumbURL, toast, toClip, url,
} from './util.js';
import { t } from './i18n.js';
import { state, loadCameras, updateCamera } from './state.js';
import { LivePlayer } from './liveplayer.js';
import { openMenu } from './menu.js';
import { openDialog } from './dialogs.js';
import { openRecording } from './playback.js';
import { editCamera } from './settings.js';

const SEARCH_FROM = 13; // fewer cameras are found faster by eye

const cards = new Map(); // camera id -> card
let active = false, hidden = false;
let cols = pref.get('live.cols', 'auto');
let showDisabled = pref.get('live.disabled', false);
let diagnostics = pref.get('live.diag', false);
let server = '';

const path = (cam, rest) => `api/cameras/${encodeURIComponent(cam.id)}/${rest}`;
const hasSD = cam => !!cam.detect_stream && cam.detect_stream !== cam.stream;

// --- Actions shared by the card and the detail of a camera ---

const record = cam => attempt(async () => updateCamera(await api.post(path(cam, 'record'), { recording: !cam.manual_hold })));

const enable = (cam, enabled) => attempt(async () => {
  await api.post(path(cam, 'enable'), { enabled });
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

/** Picture with badges and a note over it; the player is attached to it. */
class View {
  player = null;

  constructor(cam) {
    this.cam = cam;
    this.video = h('video', { muted: true, autoplay: true, playsInline: true });
    this.badges = h('div', { class: 'cam-badges' });
    this.note = h('div', { class: 'cam-note', hidden: true });
    this.view = h('div', { class: 'cam-view' }, this.video, this.badges, this.note);
  }

  /** Plays the given quality, or stops for null. */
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
  }

  renderBadges(cam) {
    const badges = [cam.recording && ['rec', duration(cam.recording_sec)], cam.motion_active && ['motion', t('motion')]].filter(Boolean);
    this.badges.replaceChildren(...badges.map(([cls, text]) => h('span', { class: 'badge ' + cls }, text)));
  }
}

class Card extends View {
  previewing = false; forcedHD = false;

  constructor(cam) {
    super(cam);
    this.name = h('span'); this.sub = h('small');
    this.recBtn = iconButton('stop', t('record_stop'), e => { e.stopPropagation(); record(this.cam); }, 'recording');
    const more = iconButton('dots', t('more'), e => { e.stopPropagation(); this.menu(more); });
    this.view.append(h('div', { class: 'cam-foot' }, h('div', { class: 'cam-name' }, this.name, this.sub), this.recBtn, more));
    this.view.tabIndex = 0;
    this.view.addEventListener('click', () => { if (this.cam.enabled && !document.fullscreenElement) openCamera(this.cam.id); });
    this.view.addEventListener('keydown', e => { if (e.key === 'Enter' && e.target === this.view) this.view.click(); });
    this.diag = h('div', { class: 'cam-diag' }, h('div', {}, h('span'), h('span')), h('div', { class: 'meter' }, h('i')));
    this.el = h('article', { class: 'cam' }, this.view, this.diag);
    this.update(cam);
  }

  /** Starts, stops or switches the stream according to the current state. */
  sync() {
    const { cam } = this;
    const wanted = active && !hidden && this.el.isConnected && (cam.enabled || this.previewing);
    this.play(!wanted ? null : !hasSD(cam) || this.forcedHD || cols === 1 ? 'hd' : 'sd');
    if (!cam.enabled && !this.previewing) this.showNote('disabled');
  }

  showNote(status, message) {
    super.showNote(status, message);
    if (status !== 'disabled') return;
    this.note.replaceChildren(icon('video-off'), h('div', { class: 'chips' },
      h('button', { type: 'button', class: 'btn small', onclick: () => enable(this.cam, true) }, t('enable')),
      h('button', { type: 'button', class: 'btn tonal small', onclick: () => { this.previewing = true; this.sync(); } }, t('preview'))));
  }

  menu(anchor) {
    const { cam } = this;
    openMenu(anchor, [
      { icon: 'history', label: t('open_recordings'), run: () => openLatest(cam) },
      cam.enabled && { icon: cam.manual_hold ? 'stop' : 'record', label: t(cam.manual_hold ? 'record_stop' : 'record'), disabled: !cam.connected, run: () => record(cam) },
      cam.enabled && { icon: 'camera', label: t('snapshot'), run: () => snapshot(cam) },
      cam.enabled && { icon: 'volume-on', label: t('sound'), checked: !this.video.muted, run: () => { this.video.muted = !this.video.muted; } },
      cam.enabled && hasSD(cam) && cols !== 1 && { icon: 'hd', label: t('quality'), checked: this.forcedHD, run: () => { this.forcedHD = !this.forcedHD; this.sync(); } },
      '-',
      { icon: 'left', label: t('move_before'), disabled: !this.el.previousElementSibling, run: () => move(cam, this.el.previousElementSibling, 0) },
      { icon: 'right', label: t('move_after'), disabled: !this.el.nextElementSibling, run: () => move(cam, this.el.nextElementSibling, 1) },
      '-',
      { icon: 'pencil', label: t('edit'), run: () => attempt(() => editCamera(cam.id)) },
      { icon: cam.enabled ? 'video-off' : 'video', label: t(cam.enabled ? 'disable' : 'enable'), run: () => enable(cam, !cam.enabled) },
    ]);
  }

  update(cam) {
    const was = this.cam;
    this.cam = cam;
    this.name.textContent = this.view.ariaLabel = cam.name;
    // Like Home Assistant, say something only when it is not as expected.
    const broken = cam.enabled && cam.last_error;
    this.sub.textContent = broken ? cam.last_error : !cam.enabled ? t('cam_disabled') : !cam.connected ? t('connecting') : '';
    this.sub.title = this.sub.textContent;
    this.renderBadges(cam);
    this.recBtn.hidden = !cam.manual_hold;
    this.diag.hidden = !diagnostics || !cam.enabled;
    if (!this.diag.hidden) this.updateDiag();
    if (was.enabled !== cam.enabled || was.stream !== cam.stream || was.detect_stream !== cam.detect_stream) this.sync();
  }

  updateDiag() {
    const { cam } = this, [left, right] = this.diag.firstChild.children;
    const score = cam.motion_score || 0, jpeg = cam.motion_mode === 'jpeg', bitrate = ['bitrate', 'hybrid'].includes(cam.motion_mode);
    left.textContent = jpeg ? t('diag_jpeg', { n: score.toFixed(1) })
      : bitrate ? t('diag_gop', { last: cam.last_p_bytes, limit: Math.round(cam.threshold_p_bytes) })
      : cam.motion_mode === 'continuous' ? t('continuous') : t('diag_none');
    right.textContent = `${cam.fps.toFixed(0)} fps · ${(cam.bitrate_kbps / 1000).toFixed(1)} Mbit/s`;
    const meter = this.diag.lastChild;
    meter.hidden = !jpeg && !bitrate;
    meter.classList.toggle('hot', cam.motion_active);
    meter.firstChild.style.width = Math.min(100, jpeg ? score * 15 : cam.last_p_bytes / (cam.threshold_p_bytes || 1) * 55) + '%';
  }
}

// --- Detail of one camera, like the more-info dialog of Home Assistant ---

let detail = null;

export function openCamera(id) {
  const cam = state.cameras.find(c => c.id === id);
  if (!cam?.enabled || detail) return;
  detail = new Detail(cam);
}

class Detail extends View {
  constructor(cam) {
    super(cam);
    const control = (name, label, run, cls = '') => h('button', { type: 'button', class: 'control ' + cls, onclick: run }, icon(name), h('span', {}, label));
    this.rec = control('record', t('record'), () => record(this.cam), 'hot');
    this.sound = control('volume-on', t('sound'), () => { this.video.muted = !this.video.muted; this.update(this.cam); });
    this.clips = h('div', { class: 'recent-list' });
    this.clipsBox = h('div', { hidden: true }, h('div', { class: 'heading' }, t('recent')), this.clips);
    this.view.ondblclick = () => this.fullscreen();
    const edit = iconButton('cog', t('edit'), () => { this.dialog.close(); attempt(() => editCamera(cam.id)); });
    const history = iconButton('history', t('open_recordings'), () => { this.dialog.close(); openLatest(this.cam); });
    this.dialog = openDialog({
      title: cam.name, cls: 'more-info', actions: [history, edit],
      body: [this.view, h('div', { class: 'controls' }, this.rec, this.sound,
        control('camera', t('snapshot'), () => snapshot(this.cam)),
        document.pictureInPictureEnabled && control('pip', t('pip'), () => this.pip()),
        control('fullscreen', t('fullscreen'), () => this.fullscreen())), this.clipsBox],
      onClose: () => { detail = null; this.play(null); keepAwake(false); },
    });
    this.update(cam);
    if (cam.enabled) this.play('hd');
    keepAwake(true);
    this.loadClips();
  }

  update(cam) {
    this.cam = cam;
    this.renderBadges(cam);
    this.rec.setAttribute('aria-pressed', String(!!cam.manual_hold));
    this.rec.disabled = !cam.connected;
    this.rec.lastChild.textContent = t(cam.manual_hold ? 'record_stop' : 'record');
    this.sound.setAttribute('aria-pressed', String(!this.video.muted));
  }

  async loadClips() {
    const { recordings } = await api.get(`api/recordings?limit=12&camera=${encodeURIComponent(this.cam.id)}`).catch(() => ({ recordings: [] }));
    this.clips.replaceChildren(...recordings.map(toClip).map(clip =>
      clipCard(clip, () => { this.dialog.close(); openRecording(clip.camera_id, clip.start); }, false)));
    this.clipsBox.hidden = !recordings.length;
  }

  fullscreen() {
    if (document.fullscreenElement) return document.exitFullscreen();
    if (this.view.requestFullscreen) this.view.requestFullscreen().catch(() => {});
    else this.video.webkitEnterFullscreen?.(); // iPhone
  }

  pip() {
    if (document.pictureInPictureElement) return document.exitPictureInPicture();
    this.video.requestPictureInPicture().catch(() => toast(t('pip_failed'), true));
  }
}

// --- View ---

function render() {
  const query = $('live-search').value.trim().toLowerCase();
  const list = state.cameras.filter(c => (showDisabled || c.enabled)
    && (!server || c.server_id === server)
    && (!query || `${c.name} ${c.stream}`.toLowerCase().includes(query)));

  const grid = $('live-grid');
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
    card.sync();
  });
  $('live-empty').hidden = list.length > 0;

  const many = state.cameras.filter(c => showDisabled || c.enabled).length >= SEARCH_FROM;
  $('live-search').parentElement.hidden = !many && !query;
  $('live-tools').hidden = !many && !query && state.servers.length < 2;
  $('live-servers').replaceChildren(...(state.servers.length < 2 ? [] : [['', t('all')], ...state.servers.map(s => [s.id, s.name])]).map(([id, name]) =>
    h('button', { type: 'button', class: 'chip', 'aria-pressed': String(server === id), onclick: () => { server = id; render(); } }, name)));
  if (cols === 'auto') grid.style.removeProperty('--cols');
  else grid.style.setProperty('--cols', cols);
}

const setting = change => () => { change(); pref.set('live.cols', cols); pref.set('live.disabled', showDisabled); pref.set('live.diag', diagnostics); render(); };

const discover = () => attempt(async () => {
  const { added } = await api.post('api/go2rtc/discover');
  toast(t('discovered', { n: added }));
  if (added) { showDisabled = true; pref.set('live.disabled', true); } // new cameras start disabled
  await loadCameras();
});

export const clipCard = (clip, onclick, named = true) => h('button', { type: 'button', class: 'clip-card', onclick },
  h('span', { class: 'shot' }, clip.has_thumb && h('img', { src: thumbURL(clip), loading: 'lazy', alt: '' }), h('span', { class: 'len' }, duration(clip.duration_sec))),
  h('span', { class: 'text' },
    named && h('span', { class: 'name' }, clip.camera_name),
    h('span', { class: 'row' }, h('span', {}, clock(clip.start)), h('span', { class: `tag t-${clip.trigger}`, title: t(clip.trigger) }, t(clip.trigger))),
    !named && h('span', { class: 'row' }, dayName(dayStart(clip.start)))));

const loadRecent = debounce(async () => {
  if (!active) return;
  const { recordings } = await api.get('api/recordings?limit=16').catch(() => ({ recordings: [] }));
  const names = new Map(state.cameras.map(c => [c.id, c.name]));
  $('recent-list').replaceChildren(...recordings.map(toClip).map(clip =>
    clipCard({ ...clip, camera_name: names.get(clip.camera_id) || clip.camera_name }, () => openRecording(clip.camera_id, clip.start))));
  $('recent-list').parentElement.hidden = !recordings.length;
}, 200);

export function initLive() {
  $('live-search').oninput = render;
  $('live-discover').onclick = discover;
  $('recent-all').onclick = () => { location.hash = 'events'; };

  document.addEventListener('camera', e => {
    if (active) cards.get(e.detail.id)?.update(e.detail);
    if (detail?.cam.id === e.detail.id) detail.update(e.detail);
  });
  document.addEventListener('fullscreenchange', () => active && keepAwake(!!document.fullscreenElement || !!detail));
  // Do not stream into a hidden tab or a locked phone.
  let timer;
  document.addEventListener('visibilitychange', () => {
    clearTimeout(timer);
    if (!document.hidden && !hidden) return;
    timer = setTimeout(() => {
      hidden = document.hidden;
      if (active) cards.forEach(card => card.sync());
      // Picture-in-picture is meant to be watched next to other pages.
      if (detail?.cam.enabled && !document.pictureInPictureElement) detail.play(hidden ? null : 'hd');
    }, document.hidden ? 20000 : 0);
  });
}

export const liveView = {
  show(id) { active = true; render(); loadRecent(); if (id) openCamera(id); },
  hide() { active = false; cards.forEach(card => card.sync()); },
  actions: () => [iconButton('fullscreen', t('wall'), () => $('live-grid').requestFullscreen?.().catch(() => {}))],
  menu: () => [
    ...['auto', 1, 2, 3, 4].map(n => ({ icon: 'grid', label: n === 'auto' ? t('cols_auto') : t('cols_' + n), checked: cols === n, run: setting(() => { cols = n; }) })),
    '-',
    { icon: 'video-off', label: t('show_disabled'), checked: showDisabled, run: setting(() => { showDisabled = !showDisabled; }) },
    { icon: 'pulse', label: t('show_diag'), checked: diagnostics, run: setting(() => { diagnostics = !diagnostics; }) },
    { icon: 'refresh', label: t('discover_cams'), run: discover },
  ],
  relabel() { for (const card of cards.values()) { card.el.remove(); card.play(null); } cards.clear(); if (active) { render(); loadRecent(); } },
  camerasChanged() { if (active) render(); },
  recordingSaved() { loadRecent(); if (detail) detail.loadClips(); },
  reload() { loadRecent(); },
};

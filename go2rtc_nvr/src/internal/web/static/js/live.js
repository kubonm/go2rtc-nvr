// Live view: all cameras side by side, or one of them in full size with a
// player over it, in the same layout as the recordings.
//
// Cards are kept between updates, so a changed filter or a started recording
// never interrupts the running video.
import {
  $, ago, api, attempt, cameraPath, clock, clockShort, dayName, dayStart, debounce, duration, h, icon, iconButton, keepAwake, outdated, pref, pressed, redraw, request, saveBlob, saving, setIcon, stamp, toast, toClip,
} from './util.js';
import { PAINT, shot, tagOf, vehicleName } from './kinds.js';
import { t } from './i18n.js';
import { can, onlyUsed, state, loadCameras, updateCamera } from './state.js';
import { allColors, cameraChip, colorOf, tint } from './colors.js';
import { LivePlayer } from './liveplayer.js';
import { openMenu, rightClick } from './menu.js';
import { clipItems, openRecording, sides } from './playback.js';
import { touchRows } from './rowtouch.js';
import { editCamera } from './camera.js';
import { showNotAdded } from './settings.js';
import { openWizard } from './wizard.js';
import { groupEvents } from './clips.js';
import { openOrder } from './order.js';
import { Stage, arrange, oneColumn, phone, place, scrollerOf } from './stage.js';
import { Zoom } from './zoom.js';
import { sound, unlock } from './sound.js';
import { Talk } from './talk.js';
import { hold, openView } from './back.js';
import { fastItem, fastTotal, hasTimelapse, openTimelapse, soon, timelapseItem } from './timelapse.js';
import { canAddCard, openCardDialog } from './dashboard.js';
import { confirmDialog, field, openDialog } from './dialogs.js';
import * as ptz from './ptz.js';
import { Floating } from './float.js';
import { buzz } from './haptic.js';
import { openStatus } from './status.js';
import { problem } from './problems.js';

const SEARCH_FROM = 13; // fewer cameras are found faster by eye
const MIN_WIDTH = 300; // of a picture where they are scrolled
const LEAST = 160; // down to which they get smaller, so that all are seen at once
const GAP = 4;

const cards = new Map(); // camera id -> card
let active = false, hidden = false;
let cols = pref.get('live.cols', 'auto');
let solo = pref.get('live.solo', ''); // camera shown alone, '' = all of them
let server = '';

const talk = new Talk();
let wallButton = h('button');
let turning = pref.get('live.ptz', true); // the arrows are shown
/** On a phone they fit below the small picture, too. Elsewhere the buttons are at its bottom. */
const arrows = new Floating($('ptz'), 'live.ptz.at', box => (oneColumn() && !view.full
  ? Math.max(box.bottom, Math.min(innerHeight, document.querySelector('.tabs').getBoundingClientRect().top))
  : document.querySelector('#tab-live .transport').getBoundingClientRect().top || box.bottom), () => !!held);
let target = null; // what turns the camera shown alone
let follow = pref.get('live.follow', false); // the camera with motion gets large
let spot = ''; // the one that is large because of motion

const path = (cam, rest) => cameraPath(cam.id, `/${rest}`);
const hasSD = cam => !!cam.detect_stream && cam.detect_stream !== cam.stream;
const soloCam = () => state.cameras.find(c => c.id === solo);
const soloCard = () => cards.get(solo);

// --- Actions ---

const record = cam => can('control', cam.id) && attempt(async () => {
  buzz();
  updateCamera(await api.post(path(cam, 'record'), { recording: !cam.manual_hold }));
});

/** Turns recording off, and with it the stream that is open all the time, or on again. */
const liveOnly = (cam, on = true) => attempt(async () => {
  await api.put(cameraPath(cam.id), { enabled: true, live_only: on });
  await loadCameras();
});

const snapshot = cam => attempt(async () => {
  buzz();
  const res = await request(path(cam, 'snapshot.jpg?quality=hd'));
  if (!res.ok) throw new Error(t('zones_no_image'));
  saveBlob(await res.blob(), `${cam.id}_${stamp(Date.now())}.jpg`);
});

const openLatest = cam => attempt(async () => {
  const { recordings } = await api.get(`api/recordings?limit=1&camera=${encodeURIComponent(cam.id)}`);
  if (recordings.length) openRecording(cam.id, Date.parse(recordings[0].start_time));
  else toast(t('no_recordings'));
});

/** Shows one camera alone, or all of them for ''. */
function show(id) {
  if (solo) soloCard()?.zoom.reset();
  if (id !== solo) talk.close();
  solo = id;
  pref.set('live.solo', solo);
  render();
  if (solo) unlock(soloCard().video);
  else cards.forEach(card => { card.video.muted = true; });
  loadRecent();
}

function applySound() {
  if (!solo) return;
  soloCard().video.muted = silent();
  renderPlayer();
}
/** While somebody talks, the camera must not hear itself. */
const silent = () => !sound.audible || talk.state === 'talking';

// --- Talking and turning ---

const speak = () => { if (solo && !$('live-talk').hidden) { buzz(); attempt(() => talk.press(solo)); } };

let moving = false;
/** One step; the camera needs a moment for it, so further presses are left out. Resolves to whether it turned. */
const turn = async way => {
  if (!target || moving) return false;
  if (!ptz.canTurn(target)) { toast(t('ptz_off'), true); return false; }
  moving = true;
  const done = await attempt(async () => { await ptz.turn(target, way); return true; });
  moving = false;
  return done === true;
};

const HOLD = 400, PACE = 300, LONGEST = 60e3;
let held = null; // the way of the arrow under the finger, once it is held long enough
/** While an arrow is held the camera makes one step after another; the next one waits for the one before. */
async function turnOn(btn) {
  const mine = held = { way: btn.dataset.way }, cam = solo, end = Date.now() + LONGEST;
  btn.classList.add('held');
  buzz(); // once, not at every step
  while (held === mine && solo === cam && !document.hidden && Date.now() < end) {
    const next = Date.now() + PACE;
    if (!await turn(mine.way)) break;
    await new Promise(r => setTimeout(r, next - Date.now()));
  }
  btn.classList.remove('held');
  if (held === mine) held = null;
  view.wake();
}

function holdable(btn) {
  let timer = 0, was = false;
  const end = () => { clearTimeout(timer); held = null; };
  btn.addEventListener('pointerdown', e => {
    was = false;
    if (e.button) return;
    timer = setTimeout(() => { if (!arrows.dragging) { was = true; turnOn(btn); } }, HOLD);
  });
  for (const name of ['pointerup', 'pointercancel']) addEventListener(name, end);
  addEventListener('blur', end);
  btn.onclick = e => {
    if (was) e.stopPropagation(); // the finger was lifted after holding
    else { buzz(); turn(btn.dataset.way); }
    was = false;
  };
}

/** Privacy, night vision, light and siren of a Tapo camera. */
function controlItems(cam, anchor) {
  const has = can('control', cam.id) && ptz.controls(cam);
  if (!has) return [];
  const run = fn => () => attempt(fn);
  const label = option => ({ auto: t('auto'), on: t('state_on'), off: t('state_off') }[option] || option);
  return [
    '-',
    has.privacy && { icon: 'eye-off', label: t('privacy'), checked: has.privacy.on, run: run(() => has.privacy.set(!has.privacy.on)) },
    has.night.length > 0 && { icon: 'night', label: t('night_vision') + '…', run: () => openMenu(anchor, has.night.flatMap((n, i) => [i > 0 && '-',
      ...n.options.map(o => ({ label: label(o), checked: o === n.now, run: run(() => n.set(o)) }))])) },
    ...has.lights.map(l => ({ icon: 'light', label: has.lights.length > 1 ? l.name : t('light'), checked: l.on, run: run(() => l.set(!l.on)) })),
    has.siren && { icon: 'siren', label: t(has.siren.on ? 'siren_stop' : 'siren'), danger: !has.siren.on, run: run(async () => {
      if (!has.siren.on && !await confirmDialog(t('siren'), t('siren_text', { name: cam.name }), t('siren_start'))) return;
      await has.siren.set(!has.siren.on, has.siren.on ? {} : { duration: 30 });
    }) },
  ];
}

function positionsMenu() {
  const all = ptz.positions(target), step = ptz.step(target), aim = target;
  const run = fn => () => attempt(fn);
  openMenu($('ptz-menu'), [
    ...all.map(name => ({ icon: 'star', label: name, run: run(() => ptz.goTo(aim, name)) })),
    '-',
    ptz.canSave(aim) && { icon: 'plus', label: t('ptz_save') + '…', run: () => savePosition(aim) },
    ptz.canSave(aim) && all.length > 0 && { icon: 'delete', label: t('ptz_delete') + '…', run: () => openMenu($('ptz-menu'), all.map(name => ({
      icon: 'delete', label: name, danger: true, run: run(async () => { if (await confirmDialog(t('ptz_delete'), t('ptz_delete_text', { name }), t('delete'))) await ptz.deletePosition(aim, name); }),
    }))) },
    '-',
    ...(step ? ptz.STEPS.map(n => ({ icon: 'move', label: t('ptz_step', { n }), checked: step === n, run: run(() => ptz.setStep(aim, n)) })) : []),
    '-',
    arrows.moved && { icon: 'undo', label: t('ptz_home'), run: () => arrows.reset() },
  ]);
}

function savePosition(aim) {
  const name = h('input', { type: 'text', required: true, maxLength: 32, autocomplete: 'off' });
  openDialog({
    title: t('ptz_save'), submit: t('save'), cls: 'confirm', body: field(t('ptz_name'), name, t('ptz_save_hint')),
    onSubmit: async () => { await ptz.savePosition(aim, name.value.trim()); toast(t('saved')); },
  });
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
  player = null; forcedHD = false; near = true; leaving = 0;
  taken = 0; // when the picture was that is shown until the stream plays
  asked = false; // for the one that the NVR has
  error = ''; // until it plays again

  constructor(cam) {
    this.cam = cam;
    this.video = h('video', { muted: true, autoplay: true, playsInline: true });
    this.still = h('canvas', { hidden: true, width: 0, height: 0 });
    this.marks = h('div', { class: 'marks' });
    this.fast = h('button', { type: 'button', class: 'badge fast', hidden: true, title: t('fast'), onclick: e => { e.stopPropagation(); openTimelapse(this.cam); } });
    this.badges = h('div', { class: 'cam-badges' }, this.marks, this.fast);
    this.note = h('div', { class: 'cam-note', hidden: true });
    this.name = h('span'); this.sub = h('small'); this.when = h('small', { class: 'when' });
    this.why = h('button', { type: 'button', class: 'why', title: t('status'), onclick: () => openStatus(this.cam, () => this.player) });
    this.recBtn = iconButton('stop', t('record_stop'), () => record(this.cam), 'recording');
    const more = iconButton('dots', t('more'), () => openMenu(more, this.menu(more)));
    this.view = h('div', { class: 'cam-view', tabIndex: 0 }, this.video, this.still, this.badges, this.note,
      h('div', { class: 'cam-foot' }, h('div', { class: 'cam-name' }, this.name, this.sub, this.why), this.recBtn, more));
    this.zoom = new Zoom(this.view, [this.video, this.still], () => solo === this.cam.id || !$('live-grid').classList.contains('scrolls'));
    this.view.addEventListener('click', e => { if (!solo && !e.target.closest('button')) show(this.cam.id); });
    this.view.addEventListener('dblclick', e => { if (solo && !e.target.closest('button')) view.toggleFull(); });
    this.view.addEventListener('keydown', e => { if (e.key === 'Enter' && e.target === this.view) this.view.click(); });
    this.el = h('article', { class: 'cam' }, this.view);
    this.el.card = this;
    onScreen.observe(this.el);
    this.update(cam);
  }

  /** Starts, stops or switches the stream according to the current state. */
  sync() {
    const { cam } = this;
    // Picture-in-picture is meant to be watched next to other pages.
    const seen = (!hidden && this.near) || document.pictureInPictureElement === this.video;
    const wanted = active && seen && this.el.isConnected;
    this.play(!wanted ? null : !hasSD(cam) || this.forcedHD || (!saving() && (cols === 1 || solo === cam.id || spot === cam.id)) ? 'hd' : 'sd');
  }

  play(quality) {
    if (this.player && this.player.quality !== quality) {
      this.player.stop();
      this.player = null;
    }
    if (quality && !this.player) {
      this.player = new LivePlayer(this.video, this.cam.id, quality, (status, message) => this.showNote(status, message), () => this.keepPicture());
    }
  }

  /** The last picture stays until the stream is back, so nothing turns black. */
  keepPicture() {
    if (this.video.videoWidth && this.video.readyState >= 2) this.paint(this.video, this.video.videoWidth, this.video.videoHeight, Date.now());
  }

  paint(picture, width, height, at) {
    const w = Math.min(960, width);
    Object.assign(this.still, { width: w, height: Math.round(w * height / width) });
    this.still.getContext('2d').drawImage(picture, 0, 0, this.still.width, this.still.height);
    this.taken = at;
  }

  /** On the first opening the NVR has one from the timelapse or the last recording. */
  async stored() {
    if (this.asked || this.taken || !can('view', this.cam.id)) return;
    this.asked = true;
    try {
      const res = await request(path(this.cam, 'last.jpg'));
      if (!res.ok) return;
      const picture = await createImageBitmap(await res.blob());
      if (this.taken) return;
      this.paint(picture, picture.width, picture.height, Date.parse(res.headers.get('Last-Modified')));
      if (!this.note.hidden) this.showStill();
    } catch { /* it stays black, as without it */ }
  }

  showStill() {
    this.still.hidden = !this.taken;
    const old = this.taken && Date.now() - this.taken > 60e3;
    this.when.textContent = old ? t('last_picture', { time: `${this.taken < dayStart(Date.now()) ? dayName(this.taken) + ' ' : ''}${clockShort(this.taken)}` }) : '';
  }


  showNote(status, message) {
    this.note.hidden = status === 'playing';
    if (status !== 'connecting') { this.error = status === 'error' ? message : ''; tellOnce(); }
    if (status === 'playing') { this.still.hidden = true; return; }
    this.stored();
    this.showStill();
    if (status === 'connecting') this.note.replaceChildren(h('div', { class: 'spinner' }), this.when);
    else if (status === 'error') {
      this.note.replaceChildren(icon('alert'), h('span', {}, message),
        state.me.admin && h('button', { type: 'button', class: 'btn tonal small', onclick: () => openStatus(this.cam, () => this.player) }, t('status')) || '', this.when);
    }
  }

  /** On the wall only what makes sense without opening the camera; one tap shows the rest. */
  menu(anchor) {
    const { cam } = this, alone = solo === cam.id, { admin } = state.me;
    return [
      ...(alone ? [
        document.pictureInPictureEnabled && { icon: 'pip', label: t('pip'), run: pip },
      ] : [
        can('view', cam.id) && { icon: 'history', label: t('open_recordings'), run: () => openLatest(cam) },
        records(cam) && can('control', cam.id) && { icon: cam.manual_hold ? 'stop' : 'record', label: t(cam.manual_hold ? 'record_stop' : 'record'), disabled: !cam.connected, run: () => record(cam) },
        { icon: 'camera', label: t('snapshot'), run: () => snapshot(cam) },
        { icon: 'volume-on', label: t('sound'), checked: !this.video.muted, run: () => { this.video.muted = !this.video.muted; } },
      ]),
      hasSD(cam) && (saving() || (!alone && cols !== 1)) && { icon: 'hd', label: t('quality'), checked: this.forcedHD, run: () => { this.forcedHD = !this.forcedHD; this.sync(); } },
      hasTimelapse(cam) && { icon: 'timelapse', label: t('timelapse'), run: () => openTimelapse(cam) },
      ...(alone ? controlItems(cam, anchor) : []),
      '-',
      alone && admin && { icon: 'video', label: t('live_only'), checked: !records(cam), run: () => liveOnly(cam, records(cam)) },
      admin && { icon: 'pulse', label: t('status'), run: () => openStatus(cam, () => this.player) },
      admin && { icon: 'pencil', label: t('edit'), run: () => attempt(() => editCamera(cam.id)) },
    ];
  }

  update(cam) {
    const was = this.cam;
    this.cam = cam;
    this.view.ariaLabel = cam.name;
    if (outdated(this.name, cam.name, colorOf(cam.id))) { this.name.textContent = cam.name; this.name.style.setProperty('--c', colorOf(cam.id)); }
    // Like Home Assistant, say something only when it is not as expected.
    const wrong = !!cam.last_error; // only administrators get to know it
    (wrong ? this.why : this.sub).textContent = this.problem;
    this.why.hidden = !wrong;
    this.sub.hidden = wrong;
    const badges = [cam.recording && ['rec', this.recorded], cam.motion_active && ['motion', t('motion')]].filter(Boolean);
    this.marks.replaceChildren(...badges.map(([cls, text]) => h('span', { class: 'badge ' + cls }, text)), ...(cam.vehicles || []).map(v => {
      const since = Date.parse(v.since), text = t('stands_since', { what: vehicleName(v.color), when: `${dayStart(since) === dayStart(Date.now()) ? '' : dayName(since) + ' '}${clockShort(since)}` });
      // Next to other cameras there is no room for words.
      return h('span', { class: 'badge vehicle', title: text, style: v.color && `--c:${PAINT[v.color]}` }, icon('car'), solo === cam.id && text);
    }));
    this.fast.hidden = !soon(cam.fast) || !can('view', cam.id);
    if (cam.fast) this.fast.textContent = cam.fast.planned ? t('fast_at', { time: clockShort(Date.parse(cam.fast.from)) }) : `${t('timelapse')} ${cam.fast.pictures}/${fastTotal(cam.fast)}${cam.fast.failing ? ' !' : ''}`;
    this.recBtn.hidden = !cam.manual_hold || !can('control', cam.id);
    if (was.stream !== cam.stream || was.detect_stream !== cam.detect_stream) this.sync();
  }

  get recorded() { return duration((Date.now() - this.cam.recording_from) / 1000); }

  /** Counts the seconds of a recording. */
  tick() { if (this.cam.recording) this.marks.querySelector('.rec').textContent = this.recorded; }

  get problem() {
    const { cam } = this;
    return cam.last_error ? problem(cam.last_error) : !cam.connected ? t('connecting') : '';
  }
}

// --- Layout ---

const view = new Stage($('tab-live'), {
  button: $('live-full'),
  running: () => true,
  busy: () => !!held || arrows.dragging,
  size: (W, H) => {
    const n = $('live-grid').children.length;
    if (solo) return n ? { height: W * 9 / 16, width: arrange(1, W, H).width } : null;
    if (oneColumn() || !n) return null;
    return cols === 'auto' ? arrange(n, W, H, Math.min(LEAST, W)) : { width: W };
  },
});
view.onFull = on => {
  if (follow) pref.set('live.wall', on);
  if (!on) setSpot('');
  layout();
  renderPlayer();
};

// --- Following motion, for a tablet on the wall ---

const LINGER = 10e3;
const since = new Map(); // camera id -> when its motion began
let calm = 0;

function setSpot(id) {
  clearTimeout(calm);
  calm = 0;
  if (id === spot) return;
  const was = cards.get(spot);
  spot = id;
  for (const [key, card] of cards) card.el.classList.toggle('spot', key === id);
  was?.sync();
  cards.get(id)?.sync();
}

/** The last camera in which something began to move is large until it is quiet for a while. */
function followMotion(cam) {
  if (cam.motion_active) { if (!since.has(cam.id)) since.set(cam.id, Date.now()); } else since.delete(cam.id);
  if (!follow || solo || (oneColumn() && !view.full)) return setSpot('');
  const [latest] = [...since].filter(([id]) => cards.get(id)?.el.isConnected).sort((a, b) => b[1] - a[1]).map(([id]) => id);
  if (latest) setSpot(latest);
  else if (spot && !calm) calm = setTimeout(() => setSpot(''), LINGER);
}

// --- Swiping to the next camera ---

const SWIPE = 60;
function swipes(box) {
  let start = null;
  const el = () => soloCard()?.view;
  const drop = () => { if (start) { start = null; if (el()) el().style.translate = ''; } };
  box.addEventListener('pointerdown', e => {
    if (e.pointerType === 'mouse' || start || !solo || soloCard().zoom.scale > 1 || e.target.closest('button')) return drop(); // the second finger zooms
    if (state.cameras.length > 1) start = { x: e.clientX, y: e.clientY, id: e.pointerId, across: false };
  });
  box.addEventListener('pointermove', e => {
    if (start?.id !== e.pointerId) return;
    const dx = e.clientX - start.x, dy = e.clientY - start.y;
    start.across ||= Math.abs(dx) > 12 && Math.abs(dx) > 1.5 * Math.abs(dy);
    if (start.across) el().style.translate = `${dx * .6}px`;
  });
  box.addEventListener('pointerup', e => {
    if (start?.id !== e.pointerId) return;
    const dx = e.clientX - start.x, go = start.across && Math.abs(dx) > SWIPE;
    drop();
    if (!go) return;
    const all = state.cameras, at = all.findIndex(c => c.id === solo);
    show(all[(at + (dx < 0 ? 1 : -1) + all.length) % all.length].id);
  });
  for (const name of ['pointercancel', 'pointerleave']) box.addEventListener(name, drop);
}

/** Fits all cameras into the window, unless they would be too small or the user chose the columns. */
function layout() {
  const grid = $('live-grid'), n = grid.children.length;
  const W = grid.offsetWidth, H = grid.offsetHeight;
  if (!n || !W) return;
  const flow = oneColumn() && !view.full; // the page scrolls, not the grid
  const best = arrange(n, W, H, Math.min(LEAST, W));
  const fixed = !solo && cols !== 'auto' ? Math.min(cols, n) : 0;
  let { w } = best, columns = 0; // 0: the rows that fit best
  const width = (count, space = W) => (space - GAP * (count - 1)) / count;
  let scrolls = false;
  if (flow && !solo) {
    columns = fixed || Math.max(1, Math.floor(W / 340));
    w = width(columns);
  } else if (!solo && (fixed || !best.fits)) {
    columns = fixed || Math.max(1, Math.floor(W / MIN_WIDTH));
    w = width(columns);
    const rows = Math.ceil(n / columns);
    scrolls = rows * (w * 9 / 16) + GAP * (rows - 1) > H + 1;
    if (scrolls) w = width(columns, W - 12);
  }
  grid.classList.toggle('scrolls', scrolls);
  place(grid, [...grid.children], columns ? null : best);
  grid.style.gridTemplateColumns = columns ? `repeat(${columns}, ${Math.floor(w)}px)` : '';
}

// --- View ---

/** What is wrong with all cameras, such as a server that does not answer, is said once instead of in each of them. */
function tellOnce() {
  const shown = [...cards.values()].filter(card => card.el.isConnected), error = shown[0]?.error, box = $('live-down');
  const all = shown.length > 1 && !!error && shown.every(card => card.error === error);
  $('live-grid').classList.toggle('down', all);
  box.hidden = !all;
  if (!all || !outdated(box, error, state.me.admin)) return;
  box.replaceChildren(icon('alert'), h('span', {}, error),
    state.me.admin && h('button', { type: 'button', class: 'btn tonal small', onclick: () => { const [card] = [...cards.values()].filter(x => x.el.isConnected); openStatus(card.cam, () => card.player); } }, t('status')) || '');
}

function render() {
  if (solo && !soloCam()) solo = ''; // it was removed
  hold('solo', !!solo, () => show(''));
  const query = $('live-search').value.trim().toLowerCase();
  const found = state.cameras.filter(c => (!server || c.server_id === server)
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
    if (solo) card.video.muted = silent();
    card.sync();
  });
  tellOnce();
  $('live-empty').hidden = list.length > 0;
  $('live-wizard').hidden = $('live-discover').hidden = !state.me.admin;
  $('recent-list').parentElement.hidden = !can('view', solo || undefined);
  view.fit();
  layout();
  if (solo || !follow || !cards.get(spot)?.el.isConnected) setSpot('');

  const usable = state.cameras;
  const many = usable.length >= SEARCH_FROM;
  $('live-search').parentElement.hidden = !many && !query;
  $('live-servers').hidden = !!solo || state.servers.length < 2;
  $('live-servers').replaceChildren(...[['', t('all')], ...state.servers.map(s => [s.id, s.name])].map(([id, name]) => cameraChip(name, server === id, () => { server = id; render(); })));
  $('live-cams').hidden = usable.length < 2;
  const shown = solo && !query ? usable : found;
  if (outdated($('live-cams'), solo, shown.map(c => [c.id, c.name]), t('all'), allColors())) {
    $('live-cams').replaceChildren(cameraChip(t('all'), !solo, () => show('')), ...shown.map(c => cameraChip(c.name, c.id === solo, () => show(c.id), c.id)));
  }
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
  const control = !!cam && can('control', cam.id);
  target = control ? ptz.turnable(cam) : null;
  $('live-talk').hidden = !control || !cam.talk;
  $('live-talk').className = 'play-btn talk ' + talk.state;
  $('live-talk').title = t(talk.state === 'connecting' ? 'connecting' : 'talk') + ' (T)';
  $('live-ptz').hidden = !target;
  pressed($('live-ptz'), turning);
  $('ptz').hidden = !target || !turning;
  arrows.place();
  $('live-all').hidden = !cam || state.cameras.length < 2;
  wallButton.hidden = !!cam; // the player has one
  if (!cam) return;
  $('live-rec').disabled = !cam.connected;
  $('live-rec').title = t(cam.manual_hold ? 'record_stop' : 'record');
  $('live-rec').classList.toggle('on', cam.manual_hold);
  setIcon($('live-rec'), cam.manual_hold ? 'stop' : 'record');
  setIcon($('live-sound'), sound.audible ? 'volume-on' : 'volume-off');
}

const setting = change => () => { change(); pref.set('live.cols', cols); render(); };

function toggleFollow() {
  follow = !follow;
  pref.set('live.follow', follow);
  if (!follow) return setSpot('');
  toast(t('follow_hint'));
  pref.set('live.wall', true);
  if (!view.full) view.toggleFull();
}

const discover = () => attempt(async () => {
  const { added } = await api.post('api/go2rtc/discover');
  toast(t('discovered', { n: added }));
  await loadCameras();
  showNotAdded(); // where they can be turned on
});

let asked = 0;
const shownAs = new WeakMap(); // row of the list -> its clips
const loadRecent = debounce(async () => {
  if (!active || !can('view', solo || undefined)) return;
  const id = ++asked;
  const { recordings } = await api.get('api/recordings?' + (solo ? new URLSearchParams({ limit: 60, camera: solo }) : onlyUsed(new URLSearchParams({ limit: 60 })))).catch(() => ({ recordings: [] }));
  if (id !== asked) return;
  const names = new Map(state.cameras.map(c => [c.id, c.name]));
  const nodes = [];
  let day = null;
  for (const event of groupEvents(recordings.map(toClip))) {
    const [first] = event, cams = [...new Set(event.map(c => c.camera_id))];
    if (dayStart(first.start) !== day) { day = dayStart(first.start); nodes.push(h('div', { class: 'hour' }, dayName(day))); }
    const row = h('button', { type: 'button', class: 'clip' + (solo ? '' : ' named tinted'), style: !solo && tint(cams), data: { clip: first.id }, onclick: () => openRecording(cams, first.start) },
      shot(event),
      h('span', { class: 'clip-info' }, h('strong', {}, clock(first.start), h('small', { class: 'ago', data: { ms: first.start } }, ago(first.start))),
        !solo && h('div', {}, cams.map(c => names.get(c) || first.camera_name).join(', ')),
        tagOf(event)),
      event.some(c => c.locked) && h('span', { class: 'lock-mark', title: t('locked') }, icon('lock')));
    shownAs.set(row, event);
    nodes.push(row);
  }
  if (!nodes.length) nodes.push(h('div', { class: 'empty' }, t('no_recordings')));
  redraw($('recent-list'), nodes, scrollerOf($('recent-list')));
}, 200);

const WAYS = { arrowup: 'up', arrowdown: 'down', arrowleft: 'left', arrowright: 'right' };
const KEYS = {
  escape: () => { if (view.full) view.leaveFull(); else if (solo) show(''); },
  f: () => view.toggleFull(), m: () => solo && sound.toggle(), s: () => solo && snapshot(soloCam()),
  p: () => solo && can('view', solo) && openLatest(soloCam()),
};

export function initLive() {
  $('live-search').oninput = render;
  $('live-discover').onclick = discover;
  $('live-wizard').onclick = () => attempt(openWizard);
  $('recent-all').onclick = () => { openView('events'); };
  $('live-rec').onclick = () => record(soloCam());
  $('live-history').onclick = () => openLatest(soloCam());
  $('live-all').onclick = () => show('');
  $('live-shot').onclick = () => snapshot(soloCam());
  $('live-sound').onclick = () => sound.toggle();
  sound.addEventListener('change', applySound);
  $('live-more').onclick = () => openMenu($('live-more'), soloCard().menu($('live-more')));

  const mic = $('live-talk');
  mic.onpointerdown = e => { if (!e.button) { mic.setPointerCapture(e.pointerId); speak(); } };
  for (const name of ['pointerup', 'pointercancel', 'lostpointercapture']) mic.addEventListener(name, () => talk.release());
  mic.oncontextmenu = e => e.preventDefault(); // holding a finger opens it
  mic.onkeydown = e => { if (e.key === ' ' || e.key === 'Enter') { e.preventDefault(); if (!e.repeat) speak(); } };
  mic.onkeyup = () => talk.release();
  document.addEventListener('keyup', e => { if (e.key.toLowerCase() === 't') talk.release(); });
  addEventListener('blur', () => talk.release());
  talk.onlevel = level => mic.style.setProperty('--level', level.toFixed(2));
  talk.addEventListener('silent', () => toast(t('talk_silent'), { ms: 7000 }));
  let before = talk.state;
  talk.addEventListener('change', () => {
    // The question for the microphone took the finger off the button.
    if (before === 'connecting' && talk.state === 'ready') toast(t('talk_ready'));
    before = talk.state;
    if (solo && soloCard()) applySound();
  });
  $('live-ptz').onclick = () => { turning = !turning; pref.set('live.ptz', turning); renderPlayer(); };
  swipes($('live-grid'));
  rightClick($('live-grid'), '.cam', (el, anchor) => openMenu(anchor, el.card.menu(anchor)));
  rightClick($('recent-list'), '.clip', (el, anchor) => openMenu(anchor, clipItems(shownAs.get(el), loadRecent)));
  touchRows($('recent-list'), { rows: '.clip', side: row => shownAs.has(row) && sides(shownAs.get(row), loadRecent), canHold: () => false });
  document.addEventListener('deleted', loadRecent);
  $('ptz').querySelectorAll('[data-way]').forEach(holdable);
  $('ptz-menu').onclick = positionsMenu;

  document.addEventListener('keydown', e => {
    if (!active || e.ctrlKey || e.metaKey || e.altKey || e.target.matches?.('input, select, textarea') || document.querySelector('dialog[open], .popover')) return;
    const usable = state.cameras, way = WAYS[e.key.toLowerCase()];
    if (e.key.toLowerCase() === 't' && solo) { if (!e.repeat) speak(); return; }
    if (way && !$('ptz').hidden) { e.preventDefault(); turn(way); return; }
    const action = /^\d$/.test(e.key) ? () => { if (e.key === '0') show(''); else if (usable[e.key - 1]) show(usable[e.key - 1].id); } : KEYS[e.key.toLowerCase()];
    if (!action) return;
    e.preventDefault();
    view.wake();
    action();
  });
  document.addEventListener('camera', e => {
    if (!active) return;
    cards.get(e.detail.id)?.update(e.detail);
    followMotion(e.detail);
    if (e.detail.id === solo) renderPlayer();
  });
  document.addEventListener('saver', () => cards.forEach(card => card.sync()));
  new ResizeObserver(() => requestAnimationFrame(layout)).observe($('live-grid'), { box: 'border-box' });
  new ResizeObserver(() => arrows.place()).observe($('ptz').parentElement);
  phone.addEventListener('change', () => { if (active) renderPlayer(); });
  setInterval(() => {
    if (!active || document.hidden) return;
    $('live-time').textContent = clock(Date.now());
    cards.forEach(card => card.tick());
    for (const el of $('recent-list').querySelectorAll('.ago')) { const text = ago(Number(el.dataset.ms)); if (el.textContent !== text) el.textContent = text; }
  }, 1000);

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
    addEventListener(event, () => {
      talk.close(); hidden = event === 'pagehide'; cards.forEach(card => card.sync()); });
  }
}

export const liveView = {
  show(id) {
    active = true;
    $('live-time').textContent = clock(Date.now());
    if (id) show(id !== 'all' && state.cameras.some(c => c.id === id) ? id : '');
    else { render(); loadRecent(); }
    if (follow && !solo && pref.get('live.wall', false)) view.toggleFull(); // a tablet that was restarted
  },
  hide() {
    active = false;
    hold('solo', false);
    talk.close();
    const wall = pref.get('live.wall', false);
    view.leaveFull();
    pref.set('live.wall', wall);
    setSpot('');
    cards.forEach(card => card.sync());
    keepAwake(false);
  },
  actions: () => { wallButton = iconButton('fullscreen', t('wall'), () => view.toggleFull()); wallButton.hidden = !!solo; return [wallButton]; },
  menu: () => [
    !solo && { icon: 'grid', label: t('layout') + '…', run: () => openMenu($('btn-more'), ['auto', 1, 2, 3, 4].map(n => ({ label: t('cols_' + n), checked: cols === n, run: setting(() => { cols = n; }) }))) },
    !solo && state.cameras.some(records) && { icon: 'expand', label: t('follow'), checked: follow, run: toggleFollow },
    '-',
    state.me.admin && state.cameras.length > 1 && { icon: 'sort', label: t('order'), run: openOrder },
    timelapseItem(),
    fastItem(),
    canAddCard() && { icon: 'dashboard', label: t('card_title'), run: () => openCardDialog(soloCam()) },
  ],
  relabel() { for (const card of cards.values()) { card.el.remove(); card.play(null); } cards.clear(); if (active) { render(); loadRecent(); } },
  camerasChanged() { if (active) render(); },
  recordingSaved() { loadRecent(); },
  recordingChanged(rec) { if (active && [...$('recent-list').children].some(row => shownAs.get(row)?.some(c => c.id === rec.id))) loadRecent(); },
  recordingsChanged() { loadRecent(); },
  reload() { loadRecent(); },
};

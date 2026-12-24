// Recordings view: day navigation, camera choice, synchronized player,
// timeline and clip list.
import {
  $, addDays, api, attempt, bytes, clock, copyText, dayKey, dayName, dayStart, debounce, duration, h, icon,
  keepAwake, parseDay, pref, pressed, saveBlob, setIcon, stamp, thumbURL, toast, toClip, url, videoURL,
} from './util.js';
import { linkTo } from './ha.js';
import { openMenu } from './menu.js';
import { openCalendar } from './calendar.js';
import { t } from './i18n.js';
import { confirmDialog, openDialog } from './dialogs.js';
import { state } from './state.js';
import { ClipIndex } from './clips.js';
import { SyncPlayer } from './syncplayer.js';
import { Timeline } from './timeline.js';

const TRIGGERS = ['motion', 'manual', 'continuous'];
const SPANS = [['24h', 24 * 3600e3], ['6h', 6 * 3600e3], ['1h', 3600e3], ['10m', 600e3]];
const RATES = [.5, 1, 2, 4, 8, 16];

export const clips = new ClipIndex();
const player = new SyncPlayer($('pb-stage'), clips);
const timeline = new Timeline($('pb-timeline'), clips, {
  seek: ms => goTo(snap(ms), { follow: false }),
  scrub: (ms, done) => scrub(ms, done),
  view: () => { loadView(); updateSpans(); },
  range: (edge, ms) => setEdge(edge, ms),
});

let mode = pref.get('pb.mode', 'single');
let single = pref.get('pb.cam', '');
let chosen = new Set(pref.get('pb.cams', [])); // empty = all cameras
let triggers = new Set(pref.get('pb.triggers', TRIGGERS));
let day = 0;
let active = false, positioned = false;
let selecting = false;
const selected = new Set();

// Cameras in use, plus disabled and removed ones as long as they have clips.
const cameras = () => {
  const recorded = new Set(state.recorded.map(c => c.id));
  const known = new Set(state.cameras.map(c => c.id));
  return [...state.cameras.filter(c => c.enabled || recorded.has(c.id)), ...state.recorded.filter(c => !known.has(c.id)).map(c => ({ ...c, removed: true }))];
};
const current = () => {
  const all = cameras();
  if (mode === 'together') {
    const some = all.filter(c => chosen.has(c.id));
    if (some.length) return some;
    const present = all.filter(c => !c.removed);
    return present.length ? present : all;
  }
  return [all.find(c => c.id === single) || all[0]].filter(Boolean);
};
const matches = clip => triggers.has(clip.trigger);

// --- Position ---

/** Moves a click that just misses a clip onto its beginning. */
function snap(ms) {
  const slack = timeline.span / 150;
  let best = null;
  for (const cam of current()) {
    if (clips.at(cam.id, ms)) return ms;
    const next = clips.next(cam.id, ms);
    if (next && next.start - ms < slack && (!best || next.start < best.start)) best = next;
  }
  return best ? best.start : ms;
}

function goTo(ms, { play = player.playing, follow = true } = {}) {
  player.seek(ms);
  if (play) player.play();
  if (follow && (ms < timeline.start || ms > timeline.end)) timeline.setView(ms - timeline.span / 2);
}

let resumeAfterScrub = false;
const scrubSeek = (() => { // at most one seek at a time keeps scrubbing fluid
  let pending = null, busy = false;
  const run = () => {
    if (pending === null) return;
    busy = true;
    player.seek(pending);
    pending = null;
    setTimeout(() => { busy = false; run(); }, 90);
  };
  return ms => { pending = ms; if (!busy) run(); };
})();
function scrub(ms, done) {
  if (player.playing) { resumeAfterScrub = true; player.pause(); }
  if (!done) return scrubSeek(ms);
  scrubSeek(ms);
  if (resumeAfterScrub) { resumeAfterScrub = false; setTimeout(() => player.play(), 120); }
}

const loadView = debounce(() => {
  if (active) attempt(() => clips.ensure(timeline.start, timeline.end));
}, 120);

async function openDay(ms) {
  const start = dayStart(ms);
  await clips.ensure(start, addDays(start, 1) - 1);
  timeline.setView(start, 24 * 3600e3);
  const first = clips.range(current().map(c => c.id), start, addDays(start, 1)).filter(matches);
  // A day is usually reviewed from its beginning.
  goTo(first.length ? first[0].start : start, { play: false });
}

async function openLatest() {
  const query = new URLSearchParams({ limit: 1 });
  for (const cam of current()) query.append('camera', cam.id);
  const { recordings } = await api.get('api/recordings?' + query);
  const start = recordings.length ? Date.parse(recordings[0].start_time) : Date.now();
  await clips.ensure(dayStart(start), start);
  timeline.setView(dayStart(start), 24 * 3600e3);
  goTo(start, { play: false });
}

/** Opens a camera at a given moment; used by the other views. */
export async function openRecording(cameraId, ms) {
  if (mode === 'single' || !current().some(c => c.id === cameraId)) { mode = 'single'; single = cameraId; }
  positioned = true;
  location.hash = 'playback';
  await attempt(async () => {
    await clips.ensure(ms, ms);
    applyCameras();
    timeline.setView(ms - 3 * 3600e3, 6 * 3600e3);
    goTo(ms, { play: true });
  });
}

/** Previous or next clip of the shown cameras. */
function step(direction) {
  const ids = player.visible.map(x => x.cam.id);
  const now = player.cursor;
  let target = null;
  for (const id of ids) {
    const list = clips.of(id).filter(matches);
    const hit = direction > 0
      ? list.find(c => c.start > now + 50)
      // Like on any player: back goes to the start of the clip first.
      : list.findLast(c => c.start < now - 2000);
    if (hit && (!target || (hit.start - target.start) * direction < 0)) target = hit;
  }
  if (target) goTo(target.start);
}

// --- Rendering ---

function applyCameras() {
  const cams = current();
  player.focus = null;
  player.setCameras(cams);
  timeline.setLanes(cams);
  $('pb-stage').parentElement.classList.toggle('many', cams.length > 1);
  $('pb-none').hidden = cams.length > 0;
  renderToolbar();
  renderList();
}

function renderToolbar() {
  for (const btn of $('pb-mode').children) pressed(btn, btn.dataset.mode === mode);
  const shown = new Set(current().map(c => c.id));
  const chip = (label, on, click, removed) => h('button', { type: 'button', class: 'chip' + (removed ? ' removed' : ''), title: removed ? t('cam_removed') : '', 'aria-pressed': String(on), onclick: click },
    on && icon('check'), label);
  const all = cameras();
  $('pb-cams').replaceChildren(...[
    mode === 'together' && all.length > 1 && chip(t('all'), !all.some(c => chosen.has(c.id)), () => choose(null)),
    ...all.map(cam => chip(cam.name, shown.has(cam.id), () => choose(cam.id), cam.removed)),
  ].filter(Boolean));
  $('pb-triggers').replaceChildren(...TRIGGERS.map(name =>
    h('button', { type: 'button', class: `chip t-${name}`, 'aria-pressed': String(triggers.has(name)), onclick: () => toggleTrigger(name) },
      h('span', { class: 'dot' }), t(name))));
}

function choose(id) {
  if (mode === 'single') {
    single = id;
  } else if (id === null) {
    chosen.clear();
  } else {
    // From "all" the first click narrows down to that camera.
    if (!cameras().some(c => chosen.has(c.id))) chosen = new Set([id]);
    else if (chosen.has(id)) chosen.delete(id);
    else chosen.add(id);
  }
  saveChoice();
  applyCameras();
}
function saveChoice() {
  pref.set('pb.mode', mode); pref.set('pb.cam', single); pref.set('pb.cams', [...chosen]);
}

function toggleTrigger(name) {
  if (triggers.has(name) && triggers.size > 1) triggers.delete(name);
  else if (triggers.has(name)) triggers = new Set(TRIGGERS); // never hide everything
  else triggers.add(name);
  pref.set('pb.triggers', [...triggers]);
  timeline.setFilter(matches);
  renderToolbar();
  renderList();
}

let shownClip;
function renderTime() {
  const ms = player.cursor;
  $('pb-time').textContent = clock(ms);
  timeline.setCursor(ms, player.playing);
  if (dayStart(ms) !== day) {
    day = dayStart(ms);
    $('pb-day').lastElementChild.textContent = dayName(ms);
    $('pb-day-next').disabled = day >= dayStart(Date.now());
    attempt(() => clips.ensure(day, addDays(day, 1) - 1));
    renderList();
  }
  const clip = player.currentClip;
  if (clip !== shownClip) {
    shownClip = clip;
    renderLock();
  }
  markCurrent();
}

function renderLock() {
  const clip = player.currentClip;
  $('pb-lock').disabled = !clip;
  pressed($('pb-lock'), clip?.locked);
  setIcon($('pb-lock'), clip?.locked ? 'lock' : 'lock-open');
  $('pb-lock').title = t(clip?.locked ? 'unlock' : 'lock');
}

let rows = [], marked = '';
function renderList() {
  if (!day) return;
  const cams = current();
  const list = clips.range(cams.map(c => c.id), day, addDays(day, 1)).filter(c => matches(c) && c.start >= day).reverse();
  for (const id of selected) if (!list.some(c => c.id === id)) selected.delete(id);
  const names = new Map(cams.map(c => [c.id, c.name]));
  const scroll = $('clips-list').scrollTop;
  rows = [];
  const nodes = [];
  let hour = null;
  for (const clip of list) {
    const at = new Date(clip.start).getHours();
    if (at !== hour) { hour = at; nodes.push(h('div', { class: 'hour' }, `${String(at).padStart(2, '0')}:00`)); }
    const row = h('button', { type: 'button', class: 'clip', onclick: () => clickClip(clip, row) },
      selecting && h('input', { type: 'checkbox', tabIndex: -1, checked: selected.has(clip.id) }),
      h('span', { class: 'shot' }, clip.has_thumb && h('img', { src: thumbURL(clip), loading: 'lazy', alt: '' }), h('span', { class: 'len' }, duration(clip.duration_sec))),
      h('span', { class: 'clip-info' }, h('strong', {}, clock(clip.start)),
        cams.length > 1 && h('div', {}, names.get(clip.camera_id)),
        h('span', { class: `tag t-${clip.trigger}` }, t(clip.trigger)), ' ', bytes(clip.size_bytes)),
      clip.locked && h('span', { class: 'lock-mark', title: t('locked') }, icon('lock')));
    rows.push([clip, row]);
    nodes.push(row);
  }
  if (!list.length) nodes.push(h('div', { class: 'empty' }, t('no_recordings')));
  $('clips-list').replaceChildren(...nodes);
  $('clips-list').scrollTop = scroll;
  $('clips-title').textContent = t('clips_n', { n: list.length });
  marked = '';
  markCurrent();
  renderSelection();
}

function markCurrent() {
  const playing = new Set(player.visible.map(x => x.clip?.id).filter(Boolean));
  const key = [...playing].join();
  if (key === marked) return;
  marked = key;
  let first = null;
  for (const [clip, row] of rows) {
    const on = playing.has(clip.id);
    row.classList.toggle('now', on);
    if (on) first ??= row;
  }
  if (first && !selecting) { // scroll only the list, never the page
    const box = $('clips-list');
    const top = first.offsetTop - box.offsetTop;
    if (top < box.scrollTop + 40 || top + first.offsetHeight > box.scrollTop + box.clientHeight) box.scrollTop = top - box.clientHeight / 3;
  }
}

function clickClip(clip, row) {
  if (!selecting) return goTo(clip.start, { play: true });
  if (!selected.delete(clip.id)) selected.add(clip.id);
  row.querySelector('input').checked = selected.has(clip.id);
  renderSelection();
}

function renderSelection() {
  pressed($('clips-select'), selecting);
  $('clips-all').hidden = !selecting;
  $('clips-delete').hidden = !selecting || !selected.size;
  $('clips-delete').textContent = t('delete_n', { n: selected.size });
}

/** Protects a clip from deleting or releases it. Returns the new state. */
export async function toggleLock(clip) {
  return await attempt(async () => {
    const rec = await api.put(`api/recordings/${encodeURIComponent(clip.id)}`, { locked: !clip.locked });
    clip.locked = !!rec.locked;
    clips.update(clip);
    renderLock();
    return clip.locked;
  });
}

// --- Export of a section ---

function setRange(range) {
  timeline.range = range;
  timeline.draw();
  $('pb-range').hidden = !range;
  pressed($('pb-export'), range);
  if (range) $('range-text').textContent = `${clock(range.from)} – ${clock(range.to)} · ${duration((range.to - range.from) / 1000)}`;
}

/** Moves one end of the section; the other end keeps at least a second away. */
function setEdge(edge, ms) {
  const range = { ...(timeline.range || startRange()) };
  range[edge] = Math.min(ms, Date.now());
  if (range.to - range.from < 1000) range[edge === 'from' ? 'to' : 'from'] = range[edge] + (edge === 'from' ? 1000 : -1000);
  setRange(range);
}

/** The current clip, or a part of the visible timeline. */
function startRange() {
  const clip = player.visible.find(x => x.clip)?.clip;
  if (clip) return { from: clip.start, to: clip.end };
  return { from: player.cursor, to: Math.min(player.cursor + timeline.span / 10, Date.now()) };
}

async function exportRange() {
  const { from, to } = timeline.range;
  const cams = player.visible.map(x => x.cam);
  const link = (cam, part) => {
    const query = new URLSearchParams({ camera: cam.id, from: new Date(from).toISOString(), to: new Date(to).toISOString() });
    if (part === undefined) return 'api/export?' + query;
    query.set('part', part);
    return url('api/export/video.mp4?' + query);
  };
  const results = await Promise.all(cams.map(cam => api.get(link(cam)).then(res => ({ cam, files: res.files }), err => ({ cam, err }))));
  const found = results.filter(x => x.files);
  // Cameras without a recording in the section are expected, other errors are not.
  const failed = results.find(x => x.err && x.err.status !== 404);
  if (failed) throw failed.err;
  if (!found.length) return toast(t('export_none'), true);
  openDialog({
    title: t('export'),
    body: [
      h('p', { class: 'muted' }, t('export_hint')),
      ...found.flatMap(({ cam, files }) => files.map((file, part) => h('div', { class: 'list-row' },
        h('div', { class: 'list-main' }, h('strong', {}, cam.name),
          h('small', {}, `${clock(Date.parse(file.start_time))} · ${duration(file.duration_sec)} · ${bytes(file.size_bytes)}`)),
        h('a', { class: 'btn tonal small', href: link(cam, part), download: '' }, icon('download'), t('download'))))),
    ],
  });
}

// --- Deleting ---

/** One clip can be brought back for a few seconds, more of them are asked for. */
export async function deleteClips(ids) {
  const all = ids;
  ids = all.filter(id => !clips.get(id)?.locked);
  const locked = all.length - ids.length;
  if (locked && !ids.length) return toast(t('is_locked'), true);
  if (ids.length === 1 && !locked) return deleteWithUndo(ids[0]);
  if (!ids.length || !await confirmDialog(t('delete_title'), t('confirm_del_clips', { n: ids.length }), t('delete'))) return;
  await attempt(async () => {
    releaseFiles(ids);
    const res = await api.post('api/recordings/bulk-delete', { ids });
    if (res.error) toast(res.error, true);
    else if (locked) toast(t('locked_kept', { n: locked }));
    else toast(t('deleted_n', { n: res.deleted }));
    if (res.deleted === ids.length) clips.remove(ids);
    else reload();
  });
}

function deleteWithUndo(id) {
  const UNDO_MS = 7000;
  releaseFiles([id]);
  const restore = clips.hide([id]);
  let decided = false;
  const decide = action => () => {
    if (decided) return;
    decided = true;
    clearTimeout(timer);
    removeEventListener('pagehide', commit);
    action();
  };
  // Closing the page must not bring the clip back, hence keepalive.
  const commit = decide(() => fetch(url(`api/recordings/${encodeURIComponent(id)}`), { method: 'DELETE', keepalive: true })
    .then(async res => { if (!res.ok && res.status !== 404) throw new Error((await res.json()).error); })
    .catch(err => { restore(); toast(err.message, true); }));
  const timer = setTimeout(commit, UNDO_MS);
  addEventListener('pagehide', commit);
  toast(t('deleted_one'), { ms: UNDO_MS, action: { label: t('undo'), run: decide(restore) } });
}

/** Windows cannot delete a file that is being streamed. */
function releaseFiles(ids) {
  if (player.tiles.some(x => ids.includes(x.clip?.id))) player.destroyMedia();
}

// --- More actions ---

function showMenu() {
  const clip = player.currentClip;
  const picture = player.visible.some(x => x.clip && x.video.readyState >= 2);
  openMenu($('pb-more'), [
    { icon: 'download', label: t('download'), disabled: !clip, href: clip && videoURL(clip, true) },
    { icon: 'image', label: t('save_picture'), disabled: !picture, run: savePicture },
    { icon: 'link', label: t('copy_link'), run: copyLink },
    document.pictureInPictureEnabled && player.visible.length === 1 && { icon: 'pip', label: t('pip'), disabled: !picture, run: () => player.visible[0].video.requestPictureInPicture().catch(() => toast(t('pip_failed'), true)) },
    '-',
    { icon: 'jump', label: t('skip_gaps'), checked: player.skipGaps, run: () => { player.skipGaps = !player.skipGaps; pref.set('pb.gaps', player.skipGaps); } },
    '-',
    { icon: 'delete', label: t('delete'), danger: true, disabled: !clip || clip.locked, run: () => deleteClips([clip.id]) },
  ]);
}

function showRates() {
  openMenu($('pb-rate'), RATES.map(rate => ({ label: `${rate}×`, checked: player.rate === rate, run: () => { player.setRate(rate); updateButtons(); } })));
}

/** Saves what is on the screen, all cameras in one picture, in full resolution. */
function savePicture() {
  const tiles = player.visible, stage = $('pb-stage').getBoundingClientRect();
  const boxes = tiles.map(x => x.el.getBoundingClientRect());
  const left = Math.min(...boxes.map(b => b.left)), top = Math.min(...boxes.map(b => b.top));
  const width = Math.max(...boxes.map(b => b.right)) - left, height = Math.max(...boxes.map(b => b.bottom)) - top;
  const scale = Math.min(Math.max(...tiles.map((x, i) => (x.clip ? x.video.videoWidth / boxes[i].width : 0))), 7680 / Math.max(width, stage.width));
  const canvas = h('canvas', { width: Math.round(width * scale), height: Math.round(height * scale) });
  const g = canvas.getContext('2d');
  g.fillRect(0, 0, canvas.width, canvas.height);
  tiles.forEach(({ clip, video }, i) => {
    if (!clip || !video.videoWidth) return;
    const box = boxes[i], fit = Math.min(box.width / video.videoWidth, box.height / video.videoHeight);
    const w = video.videoWidth * fit, hh = video.videoHeight * fit;
    g.drawImage(video, (box.left - left + (box.width - w) / 2) * scale, (box.top - top + (box.height - hh) / 2) * scale, w * scale, hh * scale);
  });
  const name = tiles.length === 1 ? tiles[0].cam.id : 'nvr';
  canvas.toBlob(blob => { if (blob) saveBlob(blob, `${name}_${stamp(player.cursor)}.jpg`); }, 'image/jpeg', .92);
}

const copyLink = () => attempt(async () => {
  const cam = player.visible.length === 1 ? player.visible[0].cam.id : 'all';
  await copyText(linkTo(`/playback/${encodeURIComponent(cam)}/${stamp(player.cursor, ':')}`));
  toast(t('link_copied'));
});

function reload() {
  clips.clear();
  if (active) attempt(() => clips.ensure(timeline.start, timeline.end));
}

function updateSpans() {
  for (const btn of $('pb-spans').children) pressed(btn, Math.abs(timeline.span / btn.value - 1) < .02);
}

function updateButtons() {
  setIcon($('pb-play'), player.playing ? 'pause' : 'play');
  $('pb-rate').textContent = `${player.rate}×`;
  keepAwake(active && player.playing);
  setIcon($('pb-mute'), player.muted ? 'volume-off' : 'volume-on');
}

function toggleFullscreen() {
  if (document.fullscreenElement) return document.exitFullscreen();
  const stage = $('pb-stage');
  if (stage.requestFullscreen) return stage.requestFullscreen().catch(() => {});
  player.visible[0]?.video.webkitEnterFullscreen?.(); // iPhone
}

// --- Wiring ---

const KEYS = {
  ' ': () => player.toggle(),
  j: () => goTo(player.cursor - 10e3), l: () => goTo(player.cursor + 10e3),
  ',': () => { player.pause(); player.seek(player.cursor - 1000 / 15); },
  '.': () => { player.pause(); player.seek(player.cursor + 1000 / 15); },
  arrowleft: () => step(-1), arrowright: () => step(1),
  '+': () => timeline.zoom(.5), '=': () => timeline.zoom(.5), '-': () => timeline.zoom(2),
  i: () => setEdge('from', player.cursor), o: () => setEdge('to', player.cursor),
  f: toggleFullscreen, m: () => $('pb-mute').click(), s: () => savePicture(),
};
/** Digits choose cameras, 0 all of them. */
const pickCamera = digit => {
  const cam = cameras()[digit - 1];
  if (cam) choose(cam.id);
  else if (!digit && mode === 'together') choose(null);
};

export function initPlayback() {
  $('pb-spans').append(...SPANS.map(([label, span]) =>
    h('button', { type: 'button', value: span, onclick: () => timeline.setView(player.cursor - span / 2, span) }, label)));

  $('pb-day').onclick = () => attempt(async () => {
    const query = new URLSearchParams({ limit: 1 });
    for (const cam of current()) query.append('camera', cam.id);
    const { dates } = await api.get('api/recordings?' + query);
    openCalendar($('pb-day'), { day: day || Date.now(), dates: new Set(dates), onPick: ms => attempt(() => openDay(ms)) });
  });
  $('pb-day-prev').onclick = () => attempt(() => openDay(addDays(day, -1)));
  $('pb-day-next').onclick = () => attempt(() => openDay(addDays(day, 1)));
  $('pb-latest').onclick = () => attempt(openLatest);
  for (const btn of $('pb-mode').children) {
    btn.onclick = () => {
      if (mode === 'together' && player.focus) single = player.focus;
      mode = btn.dataset.mode;
      saveChoice();
      applyCameras();
    };
  }
  $('pb-play').onclick = () => player.toggle();
  $('pb-back').onclick = KEYS.j;
  $('pb-fwd').onclick = KEYS.l;
  $('pb-prev').onclick = KEYS.arrowleft;
  $('pb-next').onclick = KEYS.arrowright;
  $('pb-rate').onclick = showRates;
  $('pb-more').onclick = showMenu;
  $('pb-mute').onclick = () => { player.setMuted(!player.muted); updateButtons(); };
  $('pb-full').onclick = toggleFullscreen;
  $('pb-zoom-in').onclick = KEYS['+'];
  $('pb-zoom-out').onclick = KEYS['-'];
  $('pb-lock').onclick = () => toggleLock(player.currentClip);
  $('pb-export').onclick = () => setRange(timeline.range ? null : startRange());
  $('range-from').onclick = KEYS.i;
  $('range-to').onclick = KEYS.o;
  $('range-save').onclick = () => attempt(exportRange);
  $('range-close').onclick = () => setRange(null);
  $('clips-select').onclick = () => { selecting = !selecting; selected.clear(); renderList(); };
  $('clips-all').onclick = () => {
    const all = selected.size < rows.length;
    selected.clear();
    if (all) rows.forEach(([clip]) => selected.add(clip.id));
    renderList();
  };
  $('clips-delete').onclick = () => deleteClips([...selected]);

  document.addEventListener('keydown', e => {
    if (!active || e.ctrlKey || e.metaKey || e.altKey || document.querySelector('dialog[open]')) return;
    if (e.target.matches?.('input, select, textarea')) return;
    const action = /^\d$/.test(e.key) ? () => pickCamera(Number(e.key)) : KEYS[e.key.toLowerCase()];
    if (!action) return;
    e.preventDefault(); // also keeps Space from pressing the focused button
    action();
  });

  player.skipGaps = pref.get('pb.gaps', true);
  player.addEventListener('time', renderTime);
  player.addEventListener('state', updateButtons);
  player.addEventListener('focus', () => { timeline.setLanes(player.visible.map(x => x.cam)); renderTime(); });
  clips.addEventListener('change', () => { if (active) { player.refresh(false); renderList(); } });
  timeline.setFilter(matches);
  timeline.setLive(id => {
    const cam = state.cameras.find(c => c.id === id);
    return cam?.recording ? Date.now() - cam.recording_sec * 1000 : null;
  });
  setInterval(() => { if (active && timeline.end > Date.now()) timeline.draw(); }, 5000);
  updateButtons();
}

/** Opens a link made by copyLink. */
async function openLink(cam, time) {
  const ms = time ? new Date(time).getTime() : NaN;
  if (cam === 'all') { mode = 'together'; chosen.clear(); } else { mode = 'single'; single = cam; }
  applyCameras();
  if (Number.isNaN(ms)) return openLatest();
  await clips.ensure(ms, ms);
  timeline.setView(ms - 3 * 3600e3, 6 * 3600e3);
  goTo(ms, { play: false });
}

export const playbackView = {
  show(cam, time) {
    active = true;
    if (cam) { positioned = true; return attempt(() => openLink(cam, time)); }
    applyCameras();
    if (positioned) return attempt(() => clips.ensure(timeline.start, timeline.end)).then(() => player.refresh());
    positioned = true;
    return attempt(openLatest);
  },
  hide() { active = false; player.destroyMedia(); keepAwake(false); },
  relabel() { if (day) $('pb-day').lastElementChild.textContent = dayName(day); if (active) applyCameras(); },
  camerasChanged() {
    const ids = current().map(c => c.id + c.name).join();
    if (active && ids !== player.tiles.map(x => x.cam.id + x.name.textContent).join()) applyCameras();
    else if (active) renderToolbar();
  },
  recordingSaved(rec) { rec ? clips.add(toClip(rec)) : reload(); },
  reload,
};

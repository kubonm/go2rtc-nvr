// Recordings view: day navigation, camera choice, synchronized player,
// timeline and clip list.
import {
  $, addDays, api, attempt, bytes, clock, copyText, dayName, dayStart, debounce, duration, h, icon, iconButton,
  keepAwake, outdated, parseDay, pref, redraw, pressed, saveBlob, setIcon, stamp, thumbURL, toast, toClip, url, videoURL,
} from './util.js';
import { linkTo } from './ha.js';
import { openMenu } from './menu.js';
import { openCalendar } from './calendar.js';
import { t } from './i18n.js';
import { confirmDialog, openDialog } from './dialogs.js';
import { can, hasTapo, state } from './state.js';
import { clips, groupEvents } from './clips.js';
import { SyncPlayer } from './syncplayer.js';
import { SeekBar } from './seekbar.js';
import { Timeline } from './timeline.js';
import { oneColumn, Stage } from './stage.js';
import { sound } from './sound.js';
import { markFalse } from './tuning.js';

const TRIGGERS = () => ['motion', 'manual', 'continuous', ...(hasTapo() ? ['tapo'] : [])];
const SPANS = [['24h', 24 * 3600e3], ['6h', 6 * 3600e3], ['1h', 3600e3], ['10m', 600e3]];
const RATES = [.5, 1, 2, 4, 8, 16];

const player = new SyncPlayer($('pb-stage'), clips);
const timeline = new Timeline($('pb-timeline'), clips, {
  seek: (ms, lane) => attempt(() => playAt(ms, lane)),
  scrub: (ms, done) => scrub(ms, done),
  view: () => { loadView(); updateSpans(); },
  range: (edge, ms) => setEdge(edge, ms),
});

// The second one is for a phone, in the picture while the player is scrolled away.
const seekBars = [
  new SeekBar($('pb-seek'), clips, (ms, done) => scrub(ms, done)),
  new SeekBar($('cl-seek'), clips, (ms, done) => scrub(ms, done), { pictures: false }),
];

let mode = pref.get('pb.mode', 'single');
let single = pref.get('pb.cam', '');
let chosen = new Set(pref.get('pb.cams', [])); // empty = all cameras
let hidden = new Set(pref.get('pb.hidden', [])); // kinds of clips that are not shown
let day = 0;
let active = false, positioned = false, resume = false;
let selecting = false;
const opened = new Set(); // events shown with all their clips, by the id of the first one
const selected = new Set();

// Cameras in use, plus disabled and removed ones as long as they have clips.
const cameras = () => {
  const recorded = new Set(state.recorded.map(c => c.id));
  const known = new Set(state.cameras.map(c => c.id));
  return [...state.cameras.filter(c => can('view', c.id) && (c.enabled || recorded.has(c.id))), ...state.recorded.filter(c => !known.has(c.id)).map(c => ({ ...c, removed: !c.external }))];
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
const matches = clip => !hidden.has(clip.trigger);

// --- Position ---

let lastClick = 0;
/** A click on the timeline plays that moment, or the closest clip when there is none. */
async function playAt(ms, lane) {
  const click = ++lastClick, ids = current().map(c => c.id);
  const slack = timeline.span / 150; // short clips are easy to miss
  let hit = lane && clips.nearest([lane], ms, matches);
  if (!(hit?.distance < slack)) {
    hit = clips.nearest(ids, ms, matches);
    if (hit?.distance !== 0) { // days not loaded yet may have a closer one
      const reach = Math.min(hit?.distance ?? Infinity, 7 * SPANS[0][1]);
      await clips.ensure(ms - reach, ms + reach);
      if (click !== lastClick || !active) return;
      hit = clips.nearest(ids, ms, matches);
    }
  }
  scrubSeek(null);
  resumeAfterScrub = false;
  if (!hit) return toast(t('no_recordings'));
  goTo(hit.distance ? hit.clip.start : ms, { play: true });
}

function goTo(ms, { play = player.playing } = {}) {
  listAway = false;
  listTouched = -Infinity;
  player.seek(ms);
  if (play) player.play();
  reveal(ms);
}
function reveal(ms) {
  if (!timeline.shows(ms)) timeline.setView(ms - timeline.span / 2);
}

let resumeAfterScrub = false;
const scrubSeek = (() => { // one seek at a time, so that every one shows its picture
  let pending = null, busy = false;
  const run = () => {
    if (pending === null) return;
    busy = true;
    player.seek(pending);
    pending = null;
    const since = performance.now();
    const next = () => {
      if (player.visible.some(x => x.clip && !x.failed && x.video.seeking) && performance.now() - since < 600) return setTimeout(next, 30);
      busy = false;
      run();
    };
    setTimeout(next, 60);
  };
  return ms => { pending = ms; if (!busy) run(); };
})();
function scrub(ms, done) {
  if (player.playing) { resumeAfterScrub = true; player.pause(); }
  scrubSeek(ms);
  if (!done) return;
  reveal(ms);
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
  goTo(first.length ? first[0].start : start, { play: first.length > 0 });
  if (!first.length) player.pause();
}

async function openLatest() {
  const query = new URLSearchParams({ limit: 1 });
  for (const cam of current()) query.append('camera', cam.id);
  const { recordings } = await api.get('api/recordings?' + query);
  const start = recordings.length ? Date.parse(recordings[0].start_time) : Date.now();
  await clips.ensure(dayStart(start), start);
  timeline.setView(dayStart(start), 24 * 3600e3);
  goTo(start, { play: recordings.length > 0 });
}

/** Opens one or more cameras at a given moment; used by the other views. */
export async function openRecording(cameraIds, ms) {
  const ids = [cameraIds].flat(), shown = ids.every(id => current().some(c => c.id === id));
  if (ids.length > 1) {
    if (mode === 'single' || !shown) chosen = new Set(ids);
    mode = 'together';
  } else if (mode === 'single' || !shown) {
    mode = 'single'; single = ids[0];
  }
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
  // Going back starts at the beginning of what plays now, not in its middle.
  const now = direction > 0 ? player.cursor : Math.min(player.cursor, ...player.visible.map(x => x.clip?.start ?? Infinity));
  let target = null;
  for (const { cam } of player.visible) {
    const list = clips.of(cam.id).filter(matches);
    const hit = direction > 0 ? list.find(c => c.start > now + 50) : list.findLast(c => c.start < now - 50);
    if (hit && (!target || (hit.start - target.start) * direction < 0)) target = hit;
  }
  if (target) goTo(target.start, { play: true });
}

/** Leaves the recordings for the live picture of the same camera. */
function goLive() {
  const cams = player.visible.map(x => x.cam).filter(c => c.enabled);
  if (cams.length) location.hash = 'live/' + (cams.length === 1 ? encodeURIComponent(cams[0].id) : 'all');
}

// --- Rendering ---

function applyCameras() {
  const cams = current();
  player.focus = null;
  player.setCameras(cams);
  timeline.setLanes(cams);
  $('pb-name').textContent = player.visible.length === 1 ? player.visible[0].cam.name : '';
  $('pb-live').disabled = !player.visible.some(x => x.cam.enabled);
  view.fit();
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
  if (!outdated($('pb-cams'), mode, t('all'), [...shown], [...chosen], [...hidden], TRIGGERS(), all.map(c => [c.id, c.name, c.removed]))) return;
  $('pb-cams').replaceChildren(...[
    mode === 'together' && all.length > 1 && chip(t('all'), !all.some(c => chosen.has(c.id)), () => choose(null)),
    ...all.map(cam => chip(cam.name, shown.has(cam.id), () => choose(cam.id), cam.removed)),
  ].filter(Boolean));
  $('pb-triggers').replaceChildren(...TRIGGERS().map(name =>
    h('button', { type: 'button', class: `chip t-${name}`, 'aria-pressed': String(!hidden.has(name)), onclick: () => toggleTrigger(name) },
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
  if (!hidden.delete(name)) hidden.add(name);
  if (TRIGGERS().every(kind => hidden.has(kind))) hidden.clear(); // never hide everything
  pref.set('pb.hidden', [...hidden]);
  timeline.setFilter(matches);
  renderToolbar();
  renderList();
}

let shownClip;
function renderTime() {
  const ms = player.cursor;
  $('pb-time').textContent = clock(ms);
  timeline.setCursor(ms, player.playing);
  for (const bar of seekBars) bar.show(player.visible.map(x => x.cam.id), ms);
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
  $('pb-lock').hidden = !can('control', clip?.camera_id) || !!clip?.external;
  $('pb-lock').disabled = !clip;
  pressed($('pb-lock'), clip?.locked);
  setIcon($('pb-lock'), clip?.locked ? 'lock' : 'lock-open');
  $('pb-lock').title = t(clip?.locked ? 'unlock' : 'lock');
}

let rows = [], listed = [], marked = '';
let shownFor = '';
let listAway = false, listTouched = -Infinity; // scrolled by hand, away from what plays
function renderList() {
  if (!day) return;
  const cams = current();
  listed = clips.range(cams.map(c => c.id), day, addDays(day, 1)).filter(c => matches(c) && c.start >= day);
  for (const id of selected) if (!listed.some(c => c.id === id)) selected.delete(id);
  const names = new Map(cams.map(c => [c.id, c.name]));
  const what = [day, ...hidden, ...cams.map(c => c.id)].join();
  if (what !== shownFor) { shownFor = what; listAway = false; }
  $('clips-title').textContent = t('clips_n', { n: listed.length });
  if (outdated($('clips-list'), what, t('motion'), selecting, [...opened], [...names.values()], listed.map(c => [c.id, c.locked, c.false_alarm]))) drawList(names);
  markCurrent();
  renderSelection();
}

function drawList(names) {
  rows = [];
  const nodes = [];
  let hour = null;
  for (const event of groupEvents(listed)) {
    const [first] = event, at = new Date(first.start).getHours();
    if (at !== hour) { hour = at; nodes.push(h('div', { class: 'hour' }, `${String(at).padStart(2, '0')}:00`)); }
    const row = list => clipRow(list, names, names.size > 1);
    if (event.length === 1) { nodes.push(row(event)); continue; }
    const open = opened.has(first.id);
    const toggle = iconButton(open ? 'up' : 'down', t(open ? 'collapse_event' : 'expand_event'), () => {
      if (!opened.delete(first.id)) opened.add(first.id);
      renderList();
    });
    toggle.setAttribute('aria-expanded', String(open));
    nodes.push(h('div', { class: 'clip-event' + (open ? ' open' : '') }, row(event), toggle));
    if (open) nodes.push(h('div', { class: 'event-clips' }, event.toReversed().map(clip => row([clip]))));
  }
  if (!listed.length) nodes.push(h('div', { class: 'empty' }, t('no_recordings')));
  redraw($('clips-list'), nodes);
  marked = '';
}

/** One clip, or an event made of several. */
function clipRow(list, names, named) {
  const first = list[0], end = Math.max(...list.map(c => c.end)), many = list.length > 1;
  const cameras = [...new Set(list.map(c => names.get(c.camera_id)))];
  const el = h('button', { type: 'button', class: 'clip' + (named ? ' named' : ''), data: { clip: (many ? 'event ' : '') + first.id }, onclick: () => clickClip(list, el) },
    selecting && h('input', { type: 'checkbox', tabIndex: -1 }),
    h('span', { class: 'shot' + (many ? ' stack' : '') }, first.has_thumb && h('img', { src: thumbURL(first), loading: 'lazy', alt: '' }),
      h('span', { class: 'shot-state' }, icon('play'), icon('pause')),
      h('span', { class: 'len' }, duration((end - first.start) / 1000))),
    h('span', { class: 'clip-info' }, h('strong', {}, many ? `${clock(first.start)} – ${clock(end)}` : clock(first.start)),
      named && h('div', { title: cameras.join(', ') }, cameras.join(', ')),
      h('span', { class: `tag t-${first.trigger}` }, many ? t('clips_n', { n: list.length }) : t(first.trigger)), ' · ', bytes(list.reduce((sum, c) => sum + c.size_bytes, 0))),
    list.every(c => c.false_alarm) && h('span', { class: 'lock-mark', title: t('false_alarm') }, icon('false-alarm')),
    list.some(c => c.locked) && h('span', { class: 'lock-mark', title: t('locked') }, icon('lock')));
  rows.push([list, el]);
  return el;
}

/** The row of what plays; in an open event the clip, not the event. */
function currentRow() {
  const now = rows.filter(([, row]) => row.classList.contains('now'));
  return (now.find(([list]) => list.length === 1) || now[0])?.[1];
}

function markCurrent() {
  const playing = new Set(player.visible.map(x => x.clip?.id).filter(Boolean));
  const key = [...playing].join();
  if (key === marked) return;
  marked = key;
  for (const [list, row] of rows) row.classList.toggle('now', list.some(clip => playing.has(clip.id)));
  const row = currentRow();
  if (row && !selecting && !listAway) { // scroll only the list, never the page
    const box = $('clips-list'), HOUR_ROW = 28;
    const top = row.getBoundingClientRect().top - box.getBoundingClientRect().top - HOUR_ROW, bottom = top + HOUR_ROW + row.offsetHeight - box.clientHeight;
    if (top >= 0 && bottom <= 0) return;
    if (performance.now() - listTouched < 15e3) { listAway = true; return; }
    if (top < -row.offsetHeight || bottom > row.offsetHeight) box.scrollTop += top - box.clientHeight / 3;
    else box.scrollTop += top < 0 ? top : bottom;
  }
}

function clickClip(list, row) {
  if (!selecting) return row.classList.contains('now') ? player.toggle() : goTo(list[0].start, { play: true });
  const all = list.every(c => selected.has(c.id));
  for (const clip of list) all ? selected.delete(clip.id) : selected.add(clip.id);
  renderSelection();
}

function renderSelection() {
  pressed($('clips-select'), selecting);
  $('clips-select').hidden = !can('control');
  const chosenClips = listed.filter(c => selected.has(c.id)), allowed = need => chosenClips.every(c => can(need, c.camera_id) && !c.external);
  $('clips-all').hidden = !selecting;
  $('clips-delete').hidden = !selecting || !selected.size || !allowed('delete');
  $('clips-false').hidden = !selecting || !selected.size || !allowed('control');
  $('clips-delete').textContent = t('delete_n', { n: selected.size });
  if (!selecting) return;
  for (const [list, row] of rows) {
    const n = list.filter(c => selected.has(c.id)).length, box = row.querySelector('input');
    box.checked = n === list.length;
    box.indeterminate = n > 0 && n < list.length;
  }
}

/** Marks as false alarms; when all of them are marked already, takes it back. */
const toggleFalse = list => markFalse(list, !list.every(c => c.false_alarm));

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
    clip?.trigger === 'motion' && can('control', clip.camera_id) && { icon: 'false-alarm', label: t('false_alarm') + ' (X)', checked: !!clip.false_alarm, run: () => toggleFalse([clip]) },
    '-',
    can('delete', clip?.camera_id) && !clip?.external && { icon: 'delete', label: t('delete'), danger: true, disabled: !clip || clip.locked, run: () => deleteClips([clip.id]) },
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
  for (const id of ['pb-play', 'cl-play']) setIcon($(id), player.playing ? 'pause' : 'play');
  $('clips-list').classList.toggle('playing', player.playing);
  $('pb-rate').textContent = `${player.rate}×`;
  keepAwake(active && player.playing);
  setIcon($('pb-mute'), sound.audible && !player.silent ? 'volume-on' : 'volume-off');
  $('pb-mute').title = t(player.silent ? 'no_sound' : 'sound');
}

const view = new Stage($('tab-playback'), {
  button: $('pb-full'),
  size: (W, H) => (player.visible.length ? player.arrange(W, H) : null),
  onScale: k => timeline.setScale(k),
  running: () => player.playing,
  busy: () => seekBars.some(bar => bar.dragging),
});
/** On a phone the picture stays at the top. Once half of the play button is under it, the controls move into the picture. */
function placeControls() {
  const button = $('pb-play').getBoundingClientRect();
  const under = oneColumn() && !view.full && (button.top + button.bottom) / 2 < $('pb-stage').getBoundingClientRect().bottom;
  const { classList } = $('tab-playback');
  if (under === classList.contains('scrolled')) return;
  classList.toggle('scrolled', under);
  view.wake();
}
player.controlsHidden = () => view.asleep;
player.onFullscreen = () => view.toggleFull();

// --- Wiring ---

const KEYS = {
  ' ': () => player.toggle(),
  arrowleft: () => goTo(player.cursor - 10e3), arrowright: () => goTo(player.cursor + 10e3),
  j: () => KEYS.arrowleft(), l: () => KEYS.arrowright(),
  ',': () => { player.pause(); player.seek(player.cursor - 1000 / 15); },
  '.': () => { player.pause(); player.seek(player.cursor + 1000 / 15); },
  // The list has the newest clip at the top.
  arrowup: () => step(1), arrowdown: () => step(-1), n: goLive,
  x: () => { const clip = player.currentClip; if (clip?.trigger === 'motion' && can('control', clip.camera_id)) toggleFalse([clip]); },
  '+': () => timeline.zoom(.5), '=': () => timeline.zoom(.5), '-': () => timeline.zoom(2),
  i: () => setEdge('from', player.cursor), o: () => setEdge('to', player.cursor),
  escape: () => view.leaveFull(), f: () => view.toggleFull(), m: () => $('pb-mute').click(), s: () => savePicture(),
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
  for (const place of ['pb', 'cl']) {
    $(place + '-play').onclick = () => player.toggle();
    $(place + '-back').onclick = KEYS.j;
    $(place + '-fwd').onclick = KEYS.l;
    $(place + '-prev').onclick = () => step(-1);
    $(place + '-next').onclick = () => step(1);
  }
  $('pb-live').onclick = goLive;
  $('pb-rate').onclick = showRates;
  $('pb-more').onclick = showMenu;
  $('pb-mute').onclick = () => (player.silent ? toast(t('no_sound')) : sound.toggle());
  $('pb-zoom-in').onclick = KEYS['+'];
  $('pb-zoom-out').onclick = KEYS['-'];
  $('pb-lock').onclick = () => toggleLock(player.currentClip);
  $('pb-export').onclick = () => setRange(timeline.range ? null : startRange());
  $('range-from').onclick = KEYS.i;
  $('range-to').onclick = KEYS.o;
  $('range-save').onclick = () => attempt(exportRange);
  $('range-close').onclick = () => setRange(null);
  for (const name of ['wheel', 'pointerdown', 'touchmove']) $('clips-list').addEventListener(name, () => { listTouched = performance.now(); }, { passive: true });
  $('clips-list').addEventListener('scroll', () => {
    const row = currentRow();
    if (!row) return;
    const box = $('clips-list').getBoundingClientRect(), at = row.getBoundingClientRect();
    listAway = at.bottom < box.top || at.top > box.bottom;
  }, { passive: true });
  addEventListener('scroll', () => { if (active) placeControls(); }, { passive: true });
  addEventListener('resize', () => { if (active) placeControls(); });
  $('clips-select').onclick = () => { selecting = !selecting; selected.clear(); renderList(); };
  $('clips-all').onclick = () => {
    const all = selected.size < listed.length;
    selected.clear();
    if (all) listed.forEach(clip => selected.add(clip.id));
    renderSelection();
  };
  $('clips-delete').onclick = () => deleteClips([...selected]);
  $('clips-false').onclick = () => toggleFalse(listed.filter(c => selected.has(c.id) && c.trigger === 'motion'));

  document.addEventListener('keydown', e => {
    if (!active || e.ctrlKey || e.metaKey || e.altKey || document.querySelector('dialog[open], .popover')) return;
    if (e.target.matches?.('input:not([type=range]), select, textarea')) return;
    const action = /^\d$/.test(e.key) ? () => pickCamera(Number(e.key)) : KEYS[e.key.toLowerCase()];
    if (!action) return;
    view.wake();
    e.preventDefault(); // also keeps Space from pressing the focused button
    action();
  });

  player.skipGaps = pref.get('pb.gaps', true);
  player.addEventListener('time', renderTime);
  player.addEventListener('state', updateButtons);
  player.addEventListener('sound', updateButtons);
  sound.addEventListener('change', updateButtons);
  player.addEventListener('focus', () => { timeline.setLanes(player.visible.map(x => x.cam)); $('pb-name').textContent = player.visible.length === 1 ? player.visible[0].cam.name : ''; view.fit(); renderTime(); });
  clips.addEventListener('change', () => { if (active) { player.refresh(false); renderList(); } });
  player.addEventListener('state', () => view.wake());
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
  // A message about motion comes before its clip is finished.
  const live = state.cameras.find(c => c.id === cam);
  if (live?.recording && !clips.at(cam, ms)) location.hash = 'live/' + encodeURIComponent(cam);
  else goTo(ms, { play: true });
}

export const playbackView = {
  show(cam, time) {
    active = true;
    if (cam) { positioned = true; return attempt(() => openLink(cam, time)); }
    applyCameras();
    if (positioned) return attempt(() => clips.ensure(timeline.start, timeline.end)).then(() => { player.refresh(); if (resume && active) player.play(); });
    positioned = true;
    return attempt(openLatest);
  },
  hide() {
    active = false;
    resume = player.playing; // coming back continues
    player.destroyMedia();
    keepAwake(false);
    view.leaveFull();
  },
  relabel() { if (day) $('pb-day').lastElementChild.textContent = dayName(day); if (active) applyCameras(); },
  camerasChanged() {
    const ids = current().map(c => c.id + c.name).join();
    if (active && ids !== player.tiles.map(x => x.cam.id + x.name.textContent).join()) applyCameras();
    else if (active) renderToolbar();
  },
  recordingSaved(rec) { rec ? clips.add(toClip(rec)) : reload(); },
  reload,
};

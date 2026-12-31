// Recordings view: day navigation, camera choice, synchronized player,
// timeline and clip list.
import { hold, openView } from './back.js';
import { clipsItem, fastItem, hasTimelapse, openTimelapse, timelapseItem } from './timelapse.js';
import {
  $, addDays, api, attempt, bytes, clipPath, clock, copyText, dateShort, dayName, dayStart, debounce, duration, h, icon, iconButton, keepAwake, outdated, pref, pressed, redraw, saveBlob, setIcon, stamp, toast, toClip, videoURL,
} from './util.js';
import { linkTo } from './ha.js';
import { openMenu, rightClick } from './menu.js';
import { openCalendar } from './calendar.js';
import { lang, t } from './i18n.js';
import { binItem, deleteClips as moveToBin } from './bin.js';
import { can, inUse, state } from './state.js';
import { allColors, cameraChip, tint } from './colors.js';
import { corrections, drawKinds, isKind, kindsOf, shot, tagOf } from './kinds.js';
import { similarItem } from './similar.js';
import { clips, groupEvents } from './clips.js';
import { SyncPlayer } from './syncplayer.js';
import { SeekBar } from './seekbar.js';
import { Timeline } from './timeline.js';
import { oneColumn, scrollerOf, Stage } from './stage.js';
import { sound } from './sound.js';
import { cutter } from './export.js';
import { exportsItem } from './exports.js';
import { storeClips } from './jobs.js';
import { openJump } from './jump.js';
import { markFalse } from './tuning.js';
import { touchRows } from './rowtouch.js';

const SPANS = [['24h', 24 * 3600e3], ['6h', 6 * 3600e3], ['1h', 3600e3], ['10m', 600e3]];
const RATES = [.25, .5, 1, 1.5, 2, 4, 8, 16];
const rateName = rate => `${rate.toLocaleString(lang())}×`;
const SWEEP = 60e3; // of recordings, from one side of the picture to the other

const player = new SyncPlayer($('pb-stage'), clips);
const timeline = new Timeline($('pb-timeline'), clips, {
  seek: (ms, lane) => attempt(() => playAt(ms, lane)),
  scrub: (ms, done) => scrub(ms, done),
  view: () => { loadView(); updateSpans(); },
  range: (edge, ms) => { setEdge(edge, ms); lookAt(edge); },
  shift: from => { const { range } = timeline, start = Math.min(from, Date.now() - (range.to - range.from)); setRange({ from: start, to: start + range.to - range.from }); lookAt('from'); },
});

// The second one is for a phone, in the picture while the player is scrolled away.
const seekBars = [
  new SeekBar($('pb-seek'), clips, (ms, done) => scrub(ms, done)),
  new SeekBar($('cl-seek'), clips, (ms, done) => scrub(ms, done), { pictures: false }),
];

let mode = pref.get('pb.mode', 'single'); // or 'together': several cameras at the same moment
let single = pref.get('pb.cam', '');
let chosen = new Set(pref.get('pb.cams', [])); // empty = all cameras
let picking = false; // several cameras are being chosen
let kind = pref.get('pb.kind', ''); // of clips that are shown, '' = all
let day = 0;
/**
 * The time the list covers. Whoever looks at the present sees the last 24 hours, so
 * the evening does not disappear at midnight. Older moments show their whole day.
 */
let listFrom = 0, listTo = 0, listRecent = false;
function coverTime(ms) {
  const last = Math.floor((Date.now() - 24 * 3600e3) / 3600e3) * 3600e3, today = dayStart(Date.now());
  coverDay(ms >= last ? today : dayStart(ms), ms >= last ? last : undefined);
  listRecent = ms >= last;
}
function coverDay(start, from = start) {
  listRecent = false;
  listFrom = from;
  listTo = addDays(start, 1);
  attempt(() => clips.ensure(listFrom, listTo - 1));
}
let active = false, positioned = false, resume = false;
let selecting = false;
const opened = new Set(); // events shown with all their clips, by the id of the first one
const selected = new Set();

const cameras = () => inUse('view');
const current = () => {
  const all = cameras();
  if (mode === 'together') {
    const some = all.filter(c => chosen.has(c.id));
    if (some.length) return some;
    return all;
  }
  return [all.find(c => c.id === single) || all[0]].filter(Boolean);
};
const matches = clip => !kind || isKind(clip, kind);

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
  return hit;
}

/** Asks for a time and plays it. Says so when nothing was recorded in that minute. */
const jump = () => openJump(player.cursor, ms => attempt(async () => {
  await clips.ensure(ms, ms);
  // What was recorded at that moment is shown whatever the list is limited to.
  const hits = current().map(c => clips.at(c.id, ms)).filter(Boolean);
  if (hits.length && !hits.some(matches)) showKind('');
  const hit = await playAt(ms);
  if (hit?.distance && !(hit.clip.start > ms && hit.distance < 60e3)) toast(t('jump_near', { time: `${dayName(hit.clip.start)} ${clock(hit.clip.start)}` }), { ms: 7000 });
}));

function goTo(ms, { play = player.playing } = {}) {
  listAway = false;
  listTouched = -Infinity;
  player.seek(ms, play);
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

let dragged = null; // where the picture was when moving it aside began
/** Moving the picture aside goes through the recordings, the gaps between them only when they are played, too. */
player.onDrag = (part, done, tile) => {
  dragged ??= player.cursor;
  const by = part * SWEEP, ids = player.visible.map(x => x.cam.id);
  const ms = Math.min(player.skipGaps ? clips.along(ids, dragged, by) : dragged + by, Date.now());
  scrub(ms, done);
  tile.note(done ? '' : `${clock(ms)}  ${by < 0 ? '−' : '+'}${duration(Math.abs(by) / 1000)}`);
  if (done) dragged = null;
};

const loadView = debounce(() => {
  if (active) attempt(() => clips.ensure(timeline.start, timeline.end));
}, 120);

async function openDay(ms) {
  const start = dayStart(ms);
  await clips.ensure(start, addDays(start, 1) - 1);
  const first = clips.range(current().map(c => c.id), start, addDays(start, 1)).filter(matches), today = start === dayStart(Date.now());
  if (today && !first.length) return openLatest(); // shortly after midnight
  timeline.setView(today ? Date.now() - 23 * 3600e3 : start, 24 * 3600e3);
  if (today) coverTime(Date.now()); else coverDay(start);
  renderList();
  // A day is usually reviewed from its beginning.
  goTo(first.length ? first[0].start : start, { play: first.length > 0 });
  if (!first.length) player.pause();
}

/** The latest clip of the shown cameras, with "listed" of the kind that is shown. */
async function openLatest({ listed = false } = {}) {
  const query = new URLSearchParams({ limit: 1 }), shown = shownKey(), only = listed ? kind : '';
  for (const cam of current()) query.append('camera', cam.id);
  if (only) query.set('trigger', only);
  const { recordings } = await api.get('api/recordings?' + query);
  if (shown !== shownKey()) return; // another camera was chosen meanwhile
  const start = recordings.length ? Date.parse(recordings[0].start_time) : Date.now();
  if (!only) newestOf.set(shown, start);
  // The last 24 hours, or the last day on which something was recorded.
  const recent = Date.now() - 23 * 3600e3, from = start > recent ? recent : dayStart(start);
  await clips.ensure(from, start);
  if (shown !== shownKey()) return;
  timeline.setView(from, 24 * 3600e3);
  coverTime(start);
  renderList();
  goTo(start, { play: recordings.length > 0 });
}

const newestOf = new Map(); // shown cameras -> start of their latest recording, as far as somebody asked
const shownKey = () => current().map(c => c.id).join();
let arrived = []; // clips saved while the page is open
/** Those that are still ahead of what plays, the oldest first. */
const fresh = () => {
  const ids = new Set(current().map(c => c.id));
  return arrived.filter(c => c.start > player.cursor && ids.has(c.camera_id) && clips.get(c.id)).sort((a, b) => a.start - b.start);
};

/** The button at the top is there only when it leads somewhere: to new clips, or to the latest one. */
function renderLatest() {
  const n = fresh().length, asked = newestOf.get(shownKey());
  const newest = Math.max(asked ?? -Infinity, ...current().map(c => clips.of(c.id).at(-1)?.start ?? -Infinity));
  // Of a day in the past nobody knows whether something came after it.
  const more = newest > player.cursor || (asked === undefined && day < dayStart(Date.now()));
  const button = $('pb-latest'), text = n ? t('new_n', { n }) : t('latest');
  if (button.hidden === (n > 0 || more)) button.hidden = !(n || more);
  if (button.textContent !== text) button.textContent = text;
}
function showLatest() {
  const [next] = fresh();
  return next ? goTo(next.start, { play: true }) : openLatest();
}

/** Opens one or more cameras at a given moment; used by the other views. */
export async function openRecording(cameraIds, ms) {
  const ids = [cameraIds].flat();
  // Just these cameras, whatever was shown before.
  if (ids.length > 1) { mode = 'together'; chosen = new Set(ids); } else { mode = 'single'; single = ids[0]; }
  positioned = true;
  openView('playback');
  await attempt(async () => {
    await clips.ensure(ms, ms);
    // It has to be in the list and on the timeline, too.
    if (!ids.some(id => { const clip = clips.at(id, ms); return clip && matches(clip); })) { kind = ''; timeline.setFilter(matches); }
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
  if (cams.length) openView('live/' + (cams.length === 1 ? encodeURIComponent(cams[0].id) : 'all'));
}

// --- Rendering ---

function applyCameras() {
  const cams = current();
  // What none of these cameras has would leave the timeline empty.
  if (kind && !kindsOf(cams.map(c => c.id)).includes(kind)) { kind = ''; timeline.setFilter(matches); }
  outdated($('pb-stage'), allColors());
  player.focus = null;
  player.setCameras(cams);
  timeline.setLanes(cams);
  $('pb-name').textContent = player.visible.length === 1 ? player.visible[0].cam.name : '';
  $('pb-live').disabled = !player.visible.some(x => x.cam.enabled);
  view.fit();
  $('pb-none').hidden = cams.length > 0;
  renderToolbar();
  renderList();
  if (timeline.range) cut().show(timeline.range); // of other cameras
}

function renderToolbar() {
  const shown = new Set(current().map(c => c.id));
  const all = cameras(), every = mode === 'together' && !all.some(c => chosen.has(c.id));
  drawKinds($('pb-triggers'), kind, [...shown], [], showKind);
  $('pb-choice').hidden = all.length < 2;
  $('pb-pick').hidden = all.length < 3 || !!timeline.range;
  $('pb-pick').setAttribute('aria-pressed', String(picking));
  $('pb-cut').hidden = !picking || !!timeline.range;
  if (!outdated($('pb-cams'), every, picking, t('all'), [...shown], all.map(c => [c.id, c.name]), allColors())) return;
  $('pb-cams').replaceChildren(cameraChip(t('all'), every, () => choose(null)),
    ...all.map(cam => cameraChip(cam.name, (picking || !every) && shown.has(cam.id), e => (picking || e.ctrlKey || e.metaKey ? add(cam.id) : choose(cam.id)), cam.id)));
}

/**
 * Shows one camera, or all of them for null. Another camera starts with its latest clip,
 * as it rarely has one of the moment that was shown. All cameras keep that moment,
 * and so does choosing a section, which often goes over several of them.
 */
function choose(id) {
  const other = id !== null && shownKey() !== id;
  if (id === null) { mode = 'together'; chosen.clear(); } else { mode = 'single'; single = id; }
  saveChoice();
  applyCameras();
  if (other && !timeline.range && !picking) attempt(() => openLatest({ listed: true }));
}
/** Shows several cameras; one of them alone is the same as choosing it. */
function chooseSome(ids) {
  if (ids.length < 2) return choose(ids[0] ?? null);
  mode = 'together';
  chosen = new Set(ids.length < cameras().length ? ids : []);
  saveChoice();
  applyCameras();
}
/** Adds a camera to the shown ones or takes it away. */
function add(id) {
  const ids = new Set(current().map(c => c.id));
  if (!ids.delete(id)) ids.add(id);
  if (ids.size) chooseSome([...ids]);
}
/** While several are being chosen, a click adds a camera or takes it away. */
function setPicking(on) {
  picking = on;
  renderToolbar();
}
function saveChoice() {
  pref.set('pb.mode', mode); pref.set('pb.cam', single); pref.set('pb.cams', [...chosen]);
}

function showKind(name) {
  kind = name;
  pref.set('pb.kind', kind);
  timeline.setFilter(matches);
  renderToolbar();
  renderList();
}

/** On a phone the day is in the header instead of the name, which leaves more room for the picture. */
function placeDay() {
  const top = active && document.documentElement.classList.contains('narrow'), nav = $('pb-days');
  if (top !== (nav.parentElement !== $('pb-choice').parentElement)) {
    if (top) document.querySelector('.top-start').append(nav); else $('pb-choice').before(nav);
  }
  $('app-name').hidden = top;
  showDay();
}
function showDay() {
  if (!day) return;
  const name = dayName(day), short = $('app-name').hidden && ![t('today'), t('yesterday')].includes(name);
  $('pb-day').lastElementChild.textContent = short ? dateShort(day) : name;
}

let shownClip;
function renderTime() {
  showFrames();
  const ms = player.cursor;
  const time = clock(ms);
  if ($('pb-time').textContent !== time) $('pb-time').textContent = time;
  timeline.setCursor(ms, player.playing);
  for (const bar of seekBars) bar.show(player.visible.map(x => x.cam.id), ms);
  if (dayStart(ms) !== day) {
    day = dayStart(ms);
    showDay();
    $('pb-day-next').disabled = day >= dayStart(Date.now());
  }
  if (ms < listFrom || ms >= listTo) {
    coverTime(ms);
    renderList();
  }
  const clip = player.currentClip;
  if (clip !== shownClip) {
    shownClip = clip;
    renderLock();
  }
  renderLatest();
  markCurrent();
}

function renderLock() {
  const clip = player.currentClip;
  $('pb-lock').hidden = !can('control', clip?.camera_id);
  $('pb-lock').disabled = !clip;
  pressed($('pb-lock'), clip?.locked);
  setIcon($('pb-lock'), clip?.locked ? 'lock' : 'lock-open');
  $('pb-lock').title = t(clip?.external ? 'keep' : clip?.locked ? 'unlock' : 'lock');
}

let rows = [], listed = [], marked = '';
let shownFor = '';
let listAway = false, listTouched = -Infinity; // scrolled by hand, away from what plays
function renderList() {
  if (!listTo) return;
  const cams = current();
  listed = clips.range(cams.map(c => c.id), listFrom, listTo).filter(c => matches(c) && c.start >= listFrom);
  for (const id of selected) if (!listed.some(c => c.id === id)) selected.delete(id);
  const names = new Map(cams.map(c => [c.id, c.name]));
  const what = [listFrom, listTo, kind, ...cams.map(c => c.id)].join();
  if (what !== shownFor) { shownFor = what; listAway = false; }
  $('clips-title').textContent = t('clips_n', { n: listed.length });
  if (outdated($('clips-list'), what, t('motion'), [...opened], [...names.values()], allColors(), listed.map(c => [c.id, c.locked, c.false_alarm, c.things, c.vehicle_color, c.within]))) drawList(names);
  markCurrent();
  renderSelection();
}

function drawList(names) {
  rows = [];
  const nodes = [];
  let hour = null;
  for (const event of groupEvents(listed)) {
    const [first] = event, at = new Date(first.start).setMinutes(0, 0, 0);
    if (at !== hour) {
      hour = at;
      const other = dayStart(at) !== dayStart(listTo - 1); // the evening before
      nodes.push(h('div', { class: 'hour' }, `${other ? dayName(dayStart(at)) + ' ' : ''}${String(new Date(at).getHours()).padStart(2, '0')}:00`));
    }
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
  redraw($('clips-list'), nodes, scrollerOf($('clips-list')));
  marked = '';
}

/** One clip, or an event made of several. */
function clipRow(list, names, named) {
  const first = list[0], end = Math.max(...list.map(c => c.end)), many = list.length > 1;
  const cameras = [...new Set(list.map(c => c.camera_id))], title = cameras.map(id => names.get(id)).join(', ');
  const el = h('button', { type: 'button', class: 'clip' + (named ? ' named tinted' : ''), style: named && tint(cameras), data: { clip: (many ? 'event ' : '') + first.id }, onclick: () => clickClip(list, el) },
    shot(list, h('span', { class: 'shot-state' }, icon('play'), icon('pause'))),
    h('span', { class: 'clip-info' }, h('strong', {}, many ? `${clock(first.start)} – ${clock(end)}` : clock(first.start)),
      named && h('div', { title }, title),
      tagOf(list), ' · ', bytes(list.reduce((sum, c) => sum + c.size_bytes, 0))),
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

let anchor = '', before = new Set(); // where the finger began to choose, and what had been chosen until then
/** Chooses the rows between the one that was held and the given one. */
function chooseTo(row) {
  const at = id => rows.findIndex(([, el]) => el.dataset.clip === id);
  const ends = [at(anchor), at(row.dataset.clip)].sort((a, b) => a - b);
  if (ends[0] < 0) return;
  selected.clear();
  for (const id of before) selected.add(id);
  for (const [list] of rows.slice(ends[0], ends[1] + 1)) for (const clip of list) selected.add(clip.id);
  renderSelection();
}
function startChoosing(row) {
  anchor = row.dataset.clip;
  before = new Set(selected);
  selecting = true;
  renderList();
  chooseTo(row);
}

/** What moving clips aside does: to the left into the bin, to the right locks. */
export function sides(list, done) {
  const all = need => list.every(c => can(need, c.camera_id)), locked = list.every(c => c.locked);
  return {
    left: all('delete') && !list.some(c => c.external) && { icon: 'delete', run: () => deleteList(list) },
    right: all('control') && { icon: locked ? 'lock-open' : 'lock', run: async () => { for (const clip of list.filter(c => !!c.locked === locked)) await toggleLock(clip); done?.(); } },
  };
}

const stopSelecting = () => { selecting = false; selected.clear(); renderList(); };

function renderSelection() {
  hold('selecting', active && selecting, stopSelecting);
  $('clips-list').parentElement.classList.toggle('selecting', selecting);
  pressed($('clips-select'), selecting);
  $('clips-select').hidden = !can('control');
  const chosenClips = listed.filter(c => selected.has(c.id)), allowed = need => chosenClips.every(c => can(need, c.camera_id) && !c.external);
  $('clips-all').hidden = !selecting;
  $('clips-delete').hidden = !selecting || !selected.size || !allowed('delete');
  $('clips-false').hidden = !selecting || !selected.size || !allowed('control');
  $('clips-delete').textContent = t('delete_n', { n: selected.size });
  for (const [list, row] of rows) {
    // The rows stay the same ones: a finger that has just held one goes on choosing.
    let box = row.querySelector('input');
    if (!selecting) { box?.remove(); continue; }
    if (!box) row.prepend(box = h('input', { type: 'checkbox', tabIndex: -1 }));
    const n = list.filter(c => selected.has(c.id)).length;
    box.checked = n === list.length;
    box.indeterminate = n > 0 && n < list.length;
  }
}

/** Marks as false alarms; when all of them are marked already, takes it back. */
const toggleFalse = list => markFalse(list, !list.every(c => c.false_alarm));

/** Protects a clip from deleting or releases it. Returns the new state. */
export async function toggleLock(clip) {
  return await attempt(async () => {
    const { id } = clip;
    if (clip.external) toast(t('keeping'), { ms: 0 });
    const rec = await api.put(clipPath(id), { locked: !clip.locked });
    if (clip.external) toast(t('kept'));
    // The clip of another view may be a different object.
    Object.assign(clip, { id: rec.id, locked: !!rec.locked, external: !!rec.external });
    clips.update(clip, id);
    renderLock();
    return clip.locked;
  });
}

// --- Export of a section ---

const LAST = 40; // ms, the end shows the last picture before that moment
let panel = null; // made when it is needed for the first time
const cut = () => panel ??= cutter($('pb-cutter'), {
  cameras, shown: current,
  set: (edge, ms) => { setEdge(edge, ms); lookAt(edge); },
  here: edge => setEdge(edge, player.cursor),
  look: edge => lookAt(edge),
  close: () => setRange(null),
  lock: clip => toggleLock(clip), remove: list => deleteList(list),
});

/** The section to export, or null. While there is one, its settings are where the list was, and a click on a camera adds it. */
function setRange(range) {
  const begins = range && !timeline.range;
  if (!range && timeline.range) lastRange = timeline.range;
  timeline.range = range;
  hold('range', active && !!range, () => setRange(null));
  timeline.draw();
  $('tab-playback').classList.toggle('cutting', !!range);
  if (begins || !range) view.fit();
  pressed($('pb-export'), range);
  if (range || panel) cut().show(range);
  if (begins || !range) setPicking(!!range && cameras().length > 1);
  if (begins && oneColumn()) document.querySelector('#tab-playback .deck').scrollIntoView();
}
let lastRange = null; // so that closing it by mistake loses nothing

/** Moves one end of the section; the other end keeps at least a second away. */
function setEdge(edge, ms) {
  const range = { ...(timeline.range || startRange()) };
  range[edge] = Math.min(ms, Date.now());
  if (range.to - range.from < 1000) range[edge === 'from' ? 'to' : 'from'] = range[edge] + (edge === 'from' ? 1000 : -1000);
  setRange(range);
}
/** The picture at one end, of all cameras. */
function lookAt(edge) {
  player.pause();
  scrubSeek(edge === 'to' ? timeline.range.to - LAST : timeline.range.from);
}

/** The current clips, or a part of the visible timeline. */
function startRange() {
  const now = player.visible.map(x => x.clip).filter(Boolean);
  if (now.length) return { from: Math.min(...now.map(clip => clip.start)), to: Math.max(...now.map(clip => clip.end)) };
  return { from: player.cursor, to: Math.min(player.cursor + timeline.span / 10, Date.now()) };
}

/** Begins to cut a section out, the last one when the player is still in it. */
function exportRange() {
  if (timeline.range) return;
  player.pause();
  if (player.focus) player.setFocus(null); // what is exported is all to be seen
  const again = lastRange && player.cursor >= lastRange.from - 1000 && player.cursor <= lastRange.to + 1000, range = again ? lastRange : startRange(), length = range.to - range.from;
  timeline.show(range.from - length * .4, length * 1.8);
  setRange(range);
}

// --- Deleting ---

export const deleteClips = ids => moveToBin(ids, releaseFiles);
/** The same for clips of any list. */
export const deleteList = list => moveToBin(list.map(c => c.id), releaseFiles, list.filter(c => c.locked).map(c => c.id));

/** Windows cannot move a file that is being streamed. */
function releaseFiles(ids) {
  if (player.tiles.some(x => ids.includes(x.clip?.id))) player.destroyMedia();
}

// --- More actions ---

/** Items of a menu for a clip or an event made of several. changed() draws the list again. */
export function clipItems(event, changed = () => {}) {
  const [clip] = event, one = event.length === 1, motion = event.filter(c => c.trigger === 'motion');
  const all = need => event.every(c => can(need, c.camera_id)), foreign = event.some(c => c.external);
  const marked = motion.length > 0 && motion.every(c => c.false_alarm), locked = event.every(c => c.locked);
  return [
    one && { icon: 'download', label: t('download'), href: videoURL(clip, true) },
    all('control') && { icon: 'folder', label: t('export_store'), run: () => storeClips(event) },
    all('control') && { icon: locked ? 'lock-open' : 'lock', label: t(locked ? 'unlock' : foreign ? 'keep' : 'lock'), run: async () => {
      for (const c of event) if (!!c.locked === locked) await toggleLock(c);
      changed();
    } },
    motion.length > 0 && all('control') && { icon: 'false-alarm', label: t('false_alarm'), checked: marked, run: async () => { await markFalse(motion, !marked); changed(); } },
    similarItem(event.find(c => c.things?.includes('animal'))),
    ...corrections(event),
    '-',
    all('delete') && !foreign && { icon: 'delete', label: t('delete'), danger: true, disabled: locked, run: () => deleteList(event) },
  ];
}

/** A right click on the timeline, over a clip or beside it. */
function timelineItems(ms, clip) {
  return [
    { icon: 'play', label: `${t('play')} ${clock(clip ? Math.max(ms, clip.start) : ms)}`, run: () => attempt(() => playAt(clip ? Math.max(ms, clip.start) : ms, clip?.camera_id)) },
    { icon: 'cut', label: t('range_from'), run: () => { setEdge('from', ms); lookAt('from'); } },
    { icon: 'cut', label: t('range_to'), run: () => { setEdge('to', ms); lookAt('to'); } },
    '-',
    ...(clip ? clipItems([clip], renderList) : []),
  ];
}

function showMenu(anchor = $('pb-more'), clip = player.currentClip) {
  const picture = player.visible.some(x => x.clip && x.video.readyState >= 2);
  openMenu(anchor, [
    { icon: 'clock', label: t('jump') + '… (G)', run: jump },
    { icon: 'download', label: t('download'), disabled: !clip, href: clip && videoURL(clip, true) },
    can('control', clip?.camera_id) && { icon: 'folder', label: t('export_store'), disabled: !clip, run: () => storeClips([clip]) },
    { icon: 'image', label: t('save_picture'), disabled: !picture, run: savePicture },
    { icon: 'link', label: t('copy_link'), run: copyLink },
    { icon: 'cut', label: t('export_range'), run: exportRange },
    player.visible.length === 1 && hasTimelapse(player.visible[0].cam) && { icon: 'timelapse', label: t('timelapse'), run: () => openTimelapse(player.visible[0].cam) },
    player.visible.length === 1 && clipsItem(player.visible[0].cam, kind),
    document.pictureInPictureEnabled && player.visible.length === 1 && { icon: 'pip', label: t('pip'), disabled: !picture, run: () => player.visible[0].video.requestPictureInPicture().catch(() => toast(t('pip_failed'), true)) },
    '-',
    { icon: 'jump', label: t('skip_gaps'), checked: player.skipGaps, run: () => { player.skipGaps = !player.skipGaps; pref.set('pb.gaps', player.skipGaps); } },
    clip?.trigger === 'motion' && can('control', clip.camera_id) && { icon: 'false-alarm', label: t('false_alarm') + ' (X)', checked: !!clip.false_alarm, run: () => toggleFalse([clip]) },
    similarItem(clip),
    ...corrections(clip ? [clip] : []),
    '-',
    can('delete', clip?.camera_id) && !clip?.external && { icon: 'delete', label: t('delete'), danger: true, disabled: !clip || clip.locked, run: () => deleteClips([clip.id]) },
  ]);
}

function showRates() {
  openMenu($('pb-rate'), RATES.map(rate => ({ label: rateName(rate), checked: player.rate === rate, run: () => { player.setRate(rate); updateButtons(); } })));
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

let outdatedClips = false;
let stepShown = 0;
function reload() {
  outdatedClips = !active; // whoever comes back sees what was there until the rest comes
  if (active) clips.refresh().catch(() => {});
}

function updateSpans() {
  for (const btn of $('pb-spans').children) pressed(btn, Math.abs(timeline.span / btn.value - 1) < .02);
}

/** The arrows for single frames are there while a picture stands still. */
function showFrames() {
  $('pb-frames').hidden = player.playing || !player.visible.some(x => x.clip && !x.failed);
}

/** A press moves by one frame, holding goes on. */
function frameButton(button, direction) {
  let timer = 0, held = false;
  const end = () => { clearTimeout(timer); timer = 0; };
  const again = async () => { held = true; await player.step(direction); if (timer) timer = setTimeout(again, 120); };
  button.onpointerdown = e => { held = false; if (!e.button) timer = setTimeout(again, 400); };
  for (const name of ['pointerup', 'pointercancel', 'pointerleave']) button.addEventListener(name, end);
  button.oncontextmenu = e => e.preventDefault(); // holding a finger opens it
  button.onclick = () => { if (!held) player.step(direction); held = false; };
}

/** Neighbouring frames often look the same, so the exact time tells that it moved. */
function showStep() {
  const ms = player.cursor, tile = player.visible.find(x => x.clip && !x.failed);
  if (!tile) return;
  tile.note(`${clock(ms)},${String(Math.floor(ms % 1000 / 10)).padStart(2, '0')}`);
  clearTimeout(stepShown);
  stepShown = setTimeout(() => tile.note(''), 1200);
}

function updateButtons() {
  showFrames();
  for (const id of ['pb-play', 'cl-play']) setIcon($(id), player.playing ? 'pause' : 'play');
  $('clips-list').classList.toggle('playing', player.playing);
  $('pb-rate').textContent = rateName(player.rate);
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
  ',': () => player.step(-1), '.': () => player.step(1),
  // The list has the newest clip at the top.
  arrowup: () => step(1), arrowdown: () => step(-1), n: goLive, g: () => jump(),
  x: () => { const clip = player.currentClip; if (clip?.trigger === 'motion' && can('control', clip.camera_id)) toggleFalse([clip]); },
  '+': () => timeline.zoom(.5, undefined, true), '=': () => timeline.zoom(.5, undefined, true), '-': () => timeline.zoom(2, undefined, true),
  i: () => setEdge('from', player.cursor), o: () => setEdge('to', player.cursor),
  escape: () => view.leaveFull(), f: () => view.toggleFull(), m: () => $('pb-mute').click(), s: () => savePicture(),
};
/** Digits choose cameras, 0 all of them. */
const pickCamera = digit => {
  const cam = cameras()[digit - 1];
  if (cam) picking ? add(cam.id) : choose(cam.id);
  else if (!digit) choose(null);
};

export function initPlayback() {
  $('pb-spans').append(...SPANS.map(([label, span]) =>
    h('button', { type: 'button', value: span, onclick: () => timeline.show(player.cursor - span / 2, span) }, label)));

  $('pb-day').onclick = () => attempt(async () => {
    const query = new URLSearchParams({ limit: 1 });
    for (const cam of current()) query.append('camera', cam.id);
    const { dates } = await api.get('api/recordings?' + query);
    openCalendar($('pb-day'), { day: day || Date.now(), dates: new Set(dates), onPick: ms => attempt(() => openDay(ms)) });
  });
  $('pb-day-prev').onclick = () => attempt(() => openDay(addDays(day, -1)));
  $('pb-day-next').onclick = () => attempt(() => openDay(addDays(day, 1)));
  $('pb-latest').onclick = () => attempt(showLatest);
  document.addEventListener('frame', () => { if (active) placeDay(); });
  for (const place of ['pb', 'cl']) {
    $(place + '-play').onclick = () => player.toggle();
    $(place + '-back').onclick = KEYS.j;
    $(place + '-fwd').onclick = KEYS.l;
    $(place + '-prev').onclick = () => step(-1);
    $(place + '-next').onclick = () => step(1);
  }
  frameButton($('pb-frame-back'), -1);
  frameButton($('pb-frame-next'), 1);
  $('pb-time').onclick = jump;
  $('pb-live').onclick = goLive;
  $('pb-rate').onclick = showRates;
  $('pb-more').onclick = () => showMenu();
  rightClick($('pb-stage'), '.tile', (el, anchor) => showMenu(anchor, player.visible.find(x => x.el === el)?.clip));
  rightClick($('clips-list'), '.clip', (el, anchor) => {
    const list = rows.find(([, row]) => row === el)?.[0];
    return !!list && !selecting && openMenu(anchor, [
      { icon: 'play', label: t('play'), run: () => goTo(list[0].start, { play: true }) },
      { icon: 'cut', label: t('export_range'), run: () => { const from = list[0].start, to = Math.max(...list.map(c => c.end)); setRange({ from, to }); timeline.show(from - (to - from) * .4, (to - from) * 1.8); } },
      ...clipItems(list, renderList),
    ]);
  });
  rightClick($('pb-timeline'), 'canvas', (el, anchor, e) => {
    const { ms, clip, beside } = timeline.at(e);
    return !beside && openMenu(anchor, timelineItems(ms, clip));
  });
  $('pb-mute').onclick = () => (player.silent ? toast(t('no_sound')) : sound.toggle());
  $('pb-zoom-in').onclick = KEYS['+'];
  $('pb-zoom-out').onclick = KEYS['-'];
  $('pb-lock').onclick = () => toggleLock(player.currentClip);
  $('pb-export').onclick = () => (timeline.range ? setRange(null) : exportRange());
  $('pb-pick').onclick = () => setPicking(!picking);
  $('pb-cut').onclick = exportRange;
  for (const name of ['wheel', 'pointerdown', 'touchmove']) $('clips-list').addEventListener(name, () => { listTouched = performance.now(); }, { passive: true });
  $('clips-list').addEventListener('scroll', () => {
    const row = currentRow();
    if (!row) return;
    const box = $('clips-list').getBoundingClientRect(), at = row.getBoundingClientRect();
    listAway = at.bottom < box.top || at.top > box.bottom;
  }, { passive: true });
  addEventListener('scroll', () => { if (active) placeControls(); }, { passive: true });
  addEventListener('resize', () => { if (active) placeControls(); });
  touchRows($('clips-list'), { rows: '.clip', side: row => { const list = !selecting && rows.find(([, el]) => el === row)?.[0]; return list ? sides(list) : null; }, canHold: () => can('control'), start: startChoosing, over: chooseTo, scroller: () => (oneColumn() ? document.scrollingElement : $('clips-list')) });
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
  document.addEventListener('watch', e => openRecording(e.detail.ids, e.detail.ms));
  player.addEventListener('time', renderTime);
  player.addEventListener('step', showStep);
  player.addEventListener('state', updateButtons);
  player.addEventListener('sound', updateButtons);
  sound.addEventListener('change', updateButtons);
  player.addEventListener('focus', () => { timeline.setLanes(player.visible.map(x => x.cam)); $('pb-name').textContent = player.visible.length === 1 ? player.visible[0].cam.name : ''; view.fit(); renderTime(); });
  clips.addEventListener('change', () => { if (active) { player.refresh(false); renderList(); } });
  player.addEventListener('state', () => view.wake());
  timeline.setFilter(matches);
  timeline.setLive(id => state.cameras.find(c => c.id === id)?.recording_from);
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
  if (live?.recording && !clips.at(cam, ms)) openView('live/' + encodeURIComponent(cam));
  else goTo(ms, { play: true });
}

export const playbackView = {
  show(cam, time) {
    active = true;
    hold('range', !!timeline.range, () => setRange(null));
    placeDay();
    if (cam) { positioned = true; return attempt(() => openLink(cam, time)); }
    applyCameras();
    if (outdatedClips) reload();
    if (positioned) return attempt(() => clips.ensure(timeline.start, timeline.end)).then(() => { player.refresh(); if (resume && active) player.play(); });
    positioned = true;
    return attempt(openLatest);
  },
  hide() {
    active = false;
    hold('selecting', false);
    hold('range', false);
    placeDay();
    resume = player.playing; // coming back continues
    player.destroyMedia();
    keepAwake(false);
    view.leaveFull();
  },
  relabel() { showDay(); if (active) applyCameras(); },
  camerasChanged() {
    const ids = current().map(c => c.id + c.name).join();
    if (active && outdated($('pb-stage'), allColors())) { applyCameras(); return; }
    if (active && ids !== player.tiles.map(x => x.cam.id + x.name.textContent).join()) applyCameras();
    else if (active) renderToolbar();
  },
  recordingSaved(rec) {
    if (!rec) return reload();
    const clip = toClip(rec);
    if (!clip.section_of) arrived = [...arrived, clip].slice(-200);
    if (listRecent && clip.start >= listTo) coverTime(Math.max(player.cursor, clip.start - 24 * 3600e3)); // midnight has passed
    clips.add(clip);
    if (active) renderLatest();
  },
  recordingsChanged: reload,
  menu: () => [cameras().length > 0 && { icon: 'cut', label: t('export_range'), run: exportRange }, cameras().length > 2 && { icon: 'checklist', label: t('some_cameras'), checked: picking, run: () => setPicking(!picking) }, timelapseItem(), fastItem(), exportsItem(), binItem()].filter(Boolean),
  reload,
};

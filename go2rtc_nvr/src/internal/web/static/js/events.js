// Gallery of all recordings, newest first.
import { $, api, attempt, clock, dayKey, dayName, dayStart, h, icon, iconButton, outdated, parseDay, pref, redraw, toClip, videoURL } from './util.js';
import { t } from './i18n.js';
import { can, hasTapo, state } from './state.js';
import { openMenu } from './menu.js';
import { openCalendar } from './calendar.js';
import { clipCard } from './live.js';
import { clips, groupEvents } from './clips.js';
import { deleteClips, openRecording, toggleLock } from './playback.js';
import { binItem } from './bin.js';
import { peek } from './peek.js';
import { markFalse } from './tuning.js';

const PAGE = 60;
let active = false, trigger = '', date = '', dates = [], list = [], request = 0;
let stale = false; // there is something new, but the list is being read

// --- What happened since the last visit ---

let seen = pref.get('ev.seen', 0); // time of the last visit on this device
let marked = seen; // clips after this moment are marked as new
let fresh = 0;

function setFresh(n) {
  fresh = n;
  document.dispatchEvent(new CustomEvent('fresh', { detail: n }));
}

function markSeen() {
  seen = Date.now();
  pref.set('ev.seen', seen);
  setFresh(0);
}

async function countFresh() {
  if (!seen) return markSeen(); // first visit: nothing to catch up on
  const query = new URLSearchParams({ from: new Date(seen).toISOString(), trigger: 'motion', limit: 100 });
  const { recordings } = await api.get('api/recordings?' + query);
  if (!active) setFresh(recordings.filter(r => Date.parse(r.start_time) > seen).length);
}

// --- List ---

async function load(more) {
  const id = ++request;
  if (!more) stale = false;
  const query = new URLSearchParams({ limit: PAGE + 1 });
  if ($('ev-cam').value) query.set('camera', $('ev-cam').value);
  if (date) query.set('date', date);
  if (trigger === 'locked') query.set('locked', 1);
  else if (trigger === 'false_alarm') query.set('false_alarm', 1);
  else if (trigger) query.set('trigger', trigger);
  if (more && list.length) query.set('to', list.at(-1).start_time);
  const data = await api.get('api/recordings?' + query);
  if (id !== request) return; // the filter changed meanwhile
  const page = data.recordings.map(toClip);
  $('ev-more').hidden = page.length <= PAGE;
  list = [...(more ? list : []), ...page.slice(0, PAGE)];
  dates = data.dates;
  renderFilters();
  render();
}

function renderFilters() {
  // In the order of the cameras; what remains was recorded by removed ones.
  const known = new Set(state.cameras.map(c => c.id));
  const names = new Map([...state.cameras.filter(c => can('view', c.id)), ...state.recorded.filter(c => !known.has(c.id))].map(c => [c.id, c.name]));
  const select = $('ev-cam'), value = select.value;
  if (outdated(select, t('all_cameras'), [...names])) { // an open menu would close
    select.replaceChildren(...[['', t('all_cameras')], ...names].map(([v, text]) => h('option', { value: v }, text)));
    select.value = names.has(value) ? value : '';
  }
  $('ev-date').lastElementChild.textContent = date ? dayName(parseDay(date)) : t('all_days');
  if (outdated($('ev-triggers'), trigger, t('all'), hasTapo())) $('ev-triggers').replaceChildren(...['', 'motion', 'manual', 'continuous', ...(hasTapo() ? ['tapo'] : []), 'locked', 'false_alarm'].map(name =>
    h('button', { type: 'button', class: `chip t-${name}`, 'aria-pressed': String(trigger === name), onclick: () => { trigger = name; attempt(load); } },
      name === 'locked' ? icon('lock') : name === 'false_alarm' ? icon('false-alarm') : name && h('span', { class: 'dot' }), name ? t(name) : t('all'))));
}

function pickDate() {
  const pick = value => { date = value; attempt(load); };
  if (date) return pick(''); // the button works like a filter: a click clears it
  openCalendar($('ev-date'), { day: list[0]?.start || Date.now(), dates: new Set(dates), onPick: ms => pick(dayKey(ms)) });
}

const gone = new Map(); // clips deleted here, by id
const opened = new Set(); // events shown with all their clips, by the id of the first one

function clipMenu(anchor, event) {
  const [clip] = event, one = event.length === 1, motion = event.filter(c => c.trigger === 'motion');
  const all = need => event.every(c => can(need, c.camera_id)), foreign = event.some(c => c.external);
  const marked = motion.length > 0 && motion.every(c => c.false_alarm), locked = event.every(c => c.locked);
  openMenu(anchor, [
    one && { icon: 'download', label: t('download'), href: videoURL(clip, true) },
    all('control') && { icon: locked ? 'lock-open' : 'lock', label: t(locked ? 'unlock' : foreign ? 'keep' : 'lock'), run: async () => {
      for (const c of event) if (!!c.locked === locked) await toggleLock(c);
      render();
    } },
    motion.length > 0 && all('control') && { icon: 'false-alarm', label: t('false_alarm'), checked: marked, run: async () => { await markFalse(motion, !marked); render(); } },
    '-',
    all('delete') && !foreign && { icon: 'delete', label: t('delete'), danger: true, disabled: locked, run: () => deleteClips(event.map(c => c.id)) },
  ]);
}

function render() {
  const names = new Map(state.cameras.map(c => [c.id, c.name]));
  const name = clip => names.get(clip.camera_id) || clip.camera_name;
  const nodes = [];
  let day = null, grid;

  const card = event => {
    const [first] = event, many = event.length > 1, cams = [...new Set(event.map(c => c.camera_id))];
    const shown = !many ? first : { ...first, count: event.length, duration_sec: (Math.max(...event.map(c => c.end)) - first.start) / 1000 };
    const more = iconButton('dots', t('more'), () => clipMenu(more, event));
    const picture = clipCard({ ...shown, camera_name: [...new Set(event.map(name))].join(', ') }, () => openRecording(cams, first.start));
    peek(picture, picture.querySelector('.shot'), event);
    return h('div', { class: 'event', data: { clip: (many ? 'event ' : '') + first.id } },
      picture,
      h('div', { class: 'marks' },
        marked && event.some(c => c.start > marked) && h('span', { class: 'new' }, t('new')),
        event.some(c => c.locked) && icon('lock'),
        event.every(c => c.false_alarm) && icon('false-alarm')),
      many && iconButton('down', t('expand_event'), () => { opened.add(first.id); render(); }, 'expand'),
      (!many || can('control')) && more);
  };

  for (const event of groupEvents(list)) {
    const [first] = event;
    if (dayStart(first.start) !== day) {
      day = dayStart(first.start);
      nodes.push(h('h2', { class: 'day-title' }, dayName(day)), grid = h('div', { class: 'events-grid' }));
    }
    if (event.length === 1 || !opened.has(first.id)) { grid.append(card(event)); continue; }
    grid.append(h('section', { class: 'event-open' },
      h('header', {}, h('strong', {}, `${clock(first.start)} – ${clock(Math.max(...event.map(c => c.end)))}`), h('span', { class: 'spacer' }),
        iconButton('up', t('collapse_event'), () => { opened.delete(first.id); render(); })),
      h('div', { class: 'events-grid' }, event.toReversed().map(clip => card([clip])))));
  }
  if (!nodes.length) nodes.push(h('div', { class: 'empty' }, icon('history'), h('p', {}, t('no_recordings'))));
  redraw($('ev-list'), nodes, document.scrollingElement);
}

/** Loads new recordings, but only at the top: never move the list under the user. */
const catchUp = () => { if (active && stale && scrollY < 200) attempt(load); };
const refresh = () => { stale = true; catchUp(); };

export function initEvents() {
  $('ev-cam').onchange = () => attempt(load);
  $('ev-date').onclick = pickDate;
  $('ev-more').onclick = () => attempt(() => load(true));
  clips.addEventListener('change', () => { if (active) render(); });
  document.addEventListener('deleted', ({ detail: ids }) => {
    for (const clip of list) if (ids.includes(clip.id)) gone.set(clip.id, clip);
    list = list.filter(c => !ids.includes(c.id));
    if (active) render();
  });
  // Brought back right away, a clip returns to its place without moving the list.
  document.addEventListener('restored', ({ detail: ids }) => {
    const back = ids.map(id => gone.get(id)).filter(clip => clip && !list.includes(clip));
    list = [...list, ...back].sort((a, b) => b.start - a.start);
    if (back.length < ids.length) refresh();
    if (active) render();
  });
  addEventListener('scroll', catchUp, { passive: true });
  countFresh().catch(() => {});
}

export const eventsView = {
  show() {
    active = true;
    marked = seen;
    markSeen();
    renderFilters();
    if (!list.length) return attempt(load);
    render(); // whoever comes back from a recording continues where they were
    stale = true;
    requestAnimationFrame(catchUp);
  },
  hide() { active = false; markSeen(); },
  menu: () => [binItem()].filter(Boolean),
  relabel() { renderFilters(); if (active) attempt(load); },
  camerasChanged() { if (active) renderFilters(); },
  recordingSaved(rec) {
    if (active) refresh();
    else if (!rec) countFresh().catch(() => {});
    else if (rec.trigger === 'motion') setFresh(fresh + 1);
  },
  recordingsChanged: refresh,
  reload: refresh,
};

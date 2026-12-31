// Gallery of all recordings, newest first.
import { $, api, attempt, clock, dayKey, dayName, dayStart, h, icon, iconButton, kindOf, outdated, parseDay, pref, redraw, toClip, videoURL } from './util.js';
import { t } from './i18n.js';
import { can, inUse, onlyUsed, state } from './state.js';
import { openView } from './back.js';
import { tint } from './colors.js';
import { drawKinds, shot, tagOf } from './kinds.js';
import { openMenu, rightClick } from './menu.js';
import { openCalendar } from './calendar.js';
import { clips, groupEvents } from './clips.js';
import { clipItems, openRecording, sides } from './playback.js';
import { touchRows } from './rowtouch.js';
import { binItem } from './bin.js';
import { peek } from './peek.js';

const PAGE = 60, MISSED = 300;
let active = false, trigger = '', date = '', dates = [], list = [], request = 0;
let stale = false; // there is something new, but the list is being read

// --- What happened since the last visit ---

let seen = 0; // time of the last visit of the user, on any device
let marked = seen; // clips after this moment are marked as new
let missed = new Map(); // id -> clip with motion since the last visit
let earlier = false; // there are more of them

/** Nobody is in it for sure. Without recognition nobody knows. */
const empty = clip => !!clip.look && !clip.things?.length;

/** The number at the tab: events like those in the list, without the ones in which nobody was recognized. */
function tellMissed() {
  const n = groupEvents([...missed.values()]).filter(event => !event.every(empty)).length;
  document.dispatchEvent(new CustomEvent('fresh', { detail: n > 99 ? '99+' : n && n + (earlier ? '+' : '') }));
}

/** Tells the NVR, which passes it on to the other devices of the user. */
function markSeen(at) {
  missed.clear();
  earlier = false;
  tellMissed();
  api.post('api/seen', at ? { at: new Date(at).toISOString() } : {}).then(({ seen: last }) => takeSeen(last), () => {});
}

/** The time from the NVR. One that was never set is in the year 1. */
function takeSeen(last) {
  const ms = Date.parse(last);
  if (!(ms > seen)) return;
  seen = ms;
  if (!active) countMissed().catch(() => {}); // looked at on another device
}

async function countMissed() {
  if (!seen) return;
  const query = onlyUsed(new URLSearchParams({ from: new Date(seen).toISOString(), trigger: 'motion', limit: MISSED }));
  const { recordings } = await api.get('api/recordings?' + query);
  if (active) return;
  missed = new Map(recordings.map(toClip).filter(clip => clip.start > seen).map(clip => [clip.id, clip]));
  earlier = recordings.length === MISSED;
  tellMissed();
}

// --- List ---

async function load(more) {
  const id = ++request;
  if (!more) stale = false;
  const query = new URLSearchParams({ limit: PAGE + 1 });
  if ($('ev-cam').value) query.set('camera', $('ev-cam').value); else onlyUsed(query);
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
  const names = new Map(inUse('view').map(c => [c.id, c.name]));
  const select = $('ev-cam'), value = select.value;
  if (outdated(select, t('all_cameras'), [...names])) { // an open menu would close
    select.replaceChildren(...[['', t('all_cameras')], ...names].map(([v, text]) => h('option', { value: v }, text)));
    select.value = names.has(value) ? value : '';
  }
  $('ev-date').lastElementChild.textContent = date ? dayName(parseDay(date)) : t('all_days');
  drawKinds($('ev-triggers'), trigger, select.value ? [select.value] : undefined, ['locked', 'false_alarm'], name => { trigger = name; attempt(load); });
}

function pickDate() {
  const pick = value => { date = value; attempt(load); };
  if (date) return pick(''); // the button works like a filter: a click clears it
  openCalendar($('ev-date'), { day: list[0]?.start || Date.now(), dates: new Set(dates), onPick: ms => pick(dayKey(ms)) });
}

const gone = new Map(); // clips deleted here, by id
const shownAs = new WeakMap(); // element -> its clips
const opened = new Set(); // events shown with all their clips, by the id of the first one

function render() {
  const names = new Map(state.cameras.map(c => [c.id, c.name]));
  const name = clip => names.get(clip.camera_id) || clip.camera_name;
  const nodes = [];
  let day = null, grid;

  const card = event => {
    const [first] = event, many = event.length > 1, cams = [...new Set(event.map(c => c.camera_id))];
    const more = iconButton('dots', t('more'), () => openMenu(more, clipItems(event, render)));
    const image = shot(event);
    const picture = h('button', { type: 'button', class: 'clip-card tinted', style: tint(cams), onclick: () => openRecording(cams, first.start) }, image,
      h('span', { class: 'text' }, h('span', { class: 'name' }, [...new Set(event.map(name))].join(', ')),
        h('span', { class: 'row' }, h('span', {}, clock(first.start)), tagOf(event))));
    peek(picture, image, event);
    const el = h('div', { class: 'event', data: { clip: (many ? 'event ' : '') + first.id } },
      picture,
      h('div', { class: 'marks' },
        marked && event.some(c => c.start > marked) && h('span', { class: 'new' }, t('new')),
        event.some(c => c.locked) && icon('lock'),
        event.every(c => c.false_alarm) && icon('false-alarm')),
      many && iconButton('down', t('expand_event'), () => { opened.add(first.id); render(); }, 'expand'),
      (!many || can('control')) && more);
    shownAs.set(el, event);
    return el;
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
    if (ids.filter(id => missed.delete(id)).length) tellMissed();
  });
  // Brought back right away, a clip returns to its place without moving the list.
  document.addEventListener('restored', ({ detail: ids }) => {
    const back = ids.map(id => gone.get(id)).filter(clip => clip && !list.includes(clip));
    list = [...list, ...back].sort((a, b) => b.start - a.start);
    if (back.length < ids.length) refresh();
    if (active) render();
  });
  addEventListener('scroll', catchUp, { passive: true });
  touchRows($('ev-list'), { rows: '.event', side: el => shownAs.has(el) && sides(shownAs.get(el), render) });
  rightClick($('ev-list'), '.event', (el, anchor) => openMenu(anchor, clipItems(shownAs.get(el), render)));
  document.addEventListener('seen', ({ detail }) => takeSeen(detail));
  takeSeen(state.me.seen);
  // Until 2.12 every device remembered it by itself. On the first visit there is nothing to catch up on.
  if (!seen) markSeen(pref.get('ev.seen', 0));
}

export const eventsView = {
  /** Shows the recordings of a camera, a kind and a day, of all without them. */
  open({ cam = '', kind = '', date: day = '' }) {
    [trigger, date] = [kind, day];
    renderFilters();
    $('ev-cam').value = cam;
    if (active) return void attempt(load);
    list = [];
    openView('events');
  },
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
  camerasChanged() { if (active) { renderFilters(); refresh(); } },
  recordingSaved(rec) {
    if (active) refresh();
    else if (!rec) countMissed().catch(() => {});
    else if (kindOf(rec.trigger) === 'motion') {
      missed.set(rec.id, toClip(rec));
      tellMissed();
    }
  },
  recordingChanged(rec) {
    if (missed.has(rec.id)) {
      missed.set(rec.id, toClip(rec));
      tellMissed();
    }
    const at = list.findIndex(c => c.id === rec.id);
    if (at < 0) return;
    list[at] = toClip(rec);
    if (active) render();
  },
  recordingsChanged: refresh,
  reload: refresh,
};

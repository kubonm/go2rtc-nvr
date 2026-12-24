// Gallery of all recordings, newest first.
import { $, api, attempt, dayKey, dayName, dayStart, h, icon, iconButton, parseDay, pref, toClip, videoURL } from './util.js';
import { t } from './i18n.js';
import { state } from './state.js';
import { openMenu } from './menu.js';
import { openCalendar } from './calendar.js';
import { clipCard } from './live.js';
import { clips, deleteClips, openRecording, toggleLock } from './playback.js';

const PAGE = 60;
let active = false, trigger = '', date = '', dates = [], list = [], request = 0;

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
  const query = new URLSearchParams({ limit: PAGE + 1 });
  if ($('ev-cam').value) query.set('camera', $('ev-cam').value);
  if (date) query.set('date', date);
  if (trigger === 'locked') query.set('locked', 1);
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
  const names = new Map([...state.recorded, ...state.cameras].map(c => [c.id, c.name]));
  const select = $('ev-cam'), value = select.value;
  select.replaceChildren(...[['', t('all_cameras')], ...names].map(([v, text]) => h('option', { value: v }, text)));
  select.value = names.has(value) ? value : '';
  $('ev-date').lastElementChild.textContent = date ? dayName(parseDay(date)) : t('all_days');
  $('ev-triggers').replaceChildren(...['', 'motion', 'manual', 'continuous', 'locked'].map(name =>
    h('button', { type: 'button', class: `chip t-${name}`, 'aria-pressed': String(trigger === name), onclick: () => { trigger = name; attempt(load); } },
      name === 'locked' ? icon('lock') : name && h('span', { class: 'dot' }), name ? t(name) : t('all'))));
}

function pickDate() {
  const pick = value => { date = value; attempt(load); };
  if (date) return pick(''); // the button works like a filter: a click clears it
  openCalendar($('ev-date'), { day: list[0]?.start || Date.now(), dates: new Set(dates), onPick: ms => pick(dayKey(ms)) });
}

function clipMenu(anchor, clip) {
  openMenu(anchor, [
    { icon: 'download', label: t('download'), href: videoURL(clip, true) },
    { icon: clip.locked ? 'lock-open' : 'lock', label: t(clip.locked ? 'unlock' : 'lock'), run: async () => { await toggleLock(clip); render(); } },
    '-',
    { icon: 'delete', label: t('delete'), danger: true, disabled: clip.locked, run: () => deleteClips([clip.id]) },
  ]);
}

function render() {
  const names = new Map(state.cameras.map(c => [c.id, c.name]));
  const nodes = [];
  let day = null, grid;
  for (const clip of list) {
    if (clips.hidden.has(clip.id)) continue;
    if (dayStart(clip.start) !== day) {
      day = dayStart(clip.start);
      nodes.push(h('h2', { class: 'day-title' }, dayName(day)), grid = h('div', { class: 'events-grid' }));
    }
    const more = iconButton('dots', t('more'), () => clipMenu(more, clip));
    grid.append(h('div', { class: 'event' },
      clipCard({ ...clip, camera_name: names.get(clip.camera_id) || clip.camera_name }, () => openRecording(clip.camera_id, clip.start)),
      h('div', { class: 'marks' },
        marked && clip.start > marked && h('span', { class: 'new' }, t('new')),
        clip.locked && icon('lock')),
      more));
  }
  if (!nodes.length) nodes.push(h('div', { class: 'empty' }, icon('history'), h('p', {}, t('no_recordings'))));
  $('ev-list').replaceChildren(...nodes);
}

const refresh = () => { if (active && scrollY < 200) attempt(load); }; // never move the list under the user

export function initEvents() {
  $('ev-cam').onchange = () => attempt(load);
  $('ev-date').onclick = pickDate;
  $('ev-more').onclick = () => attempt(() => load(true));
  clips.addEventListener('change', () => { if (active) render(); });
  countFresh().catch(() => {});
}

export const eventsView = {
  show() { active = true; marked = seen; markSeen(); renderFilters(); return attempt(load); },
  hide() { active = false; markSeen(); },
  relabel() { renderFilters(); if (active) attempt(load); },
  camerasChanged() { if (active) renderFilters(); },
  recordingSaved(rec) {
    if (active) refresh();
    else if (!rec) countFresh().catch(() => {});
    else if (rec.trigger === 'motion') setFresh(fresh + 1);
  },
  reload: refresh,
};

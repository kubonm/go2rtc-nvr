// One field for everything: cameras, recordings by day, time and what is in them, exports,
// settings and the guide. Only what the page knows anyway is searched, so it costs the NVR nothing.
import { addDays, api, clockShort, dateShort, dayKey, dayName, dayStart, h, icon, plain } from './util.js';
import { lang, t } from './i18n.js';
import { openDialog } from './dialogs.js';
import { openView } from './back.js';
import { can, inUse, state } from './state.js';
import { colorOf } from './colors.js';
import { openRecording } from './playback.js';
import { eventsView } from './events.js';
import { settingsView } from './settings.js';
import { guide, openHelp } from './help.js';
import { exportsItem, openExports } from './exports.js';
import { binItem } from './bin.js';
import { fastItem, timelapseItem } from './timelapse.js';
import { openOrder } from './order.js';

const KINDS = { person: 'person', animal: 'paw', vehicle: 'car', motion: 'run', manual: 'record', locked: 'lock', false_alarm: 'false-alarm' };
const SHORT = 3; // letters from which on the beginning of a word is enough
const begins = (text, word) => word.length >= SHORT && plain(text).split(/\s+/).some(part => part.startsWith(word));

/** The day that a word means, as the ms of its beginning, or nothing. */
function dayOf(word) {
  const today = dayStart(Date.now());
  for (const back of [0, 1]) if (begins(t(back ? 'yesterday' : 'today'), word)) return addDays(today, -back);
  const [, day, month, year] = /^(\d{1,2})\.(\d{1,2})\.?(\d{4})?$/.exec(word) || [];
  if (day) {
    const now = new Date(), at = new Date(Number(year) || now.getFullYear(), month - 1, day);
    if (at.getDate() !== Number(day)) return undefined;
    if (!year && at > now) at.setFullYear(at.getFullYear() - 1);
    return at <= now ? at.getTime() : undefined;
  }
  if (/^\d{4}-\d{2}-\d{2}$/.test(word)) return new Date(word + 'T00:00:00').getTime() || undefined;
  const name = new Intl.DateTimeFormat(lang(), { weekday: 'long' });
  for (let back = 1; back <= 7; back++) if (begins(name.format(addDays(today, -back)), word)) return addDays(today, -back);
  return undefined;
}

/** What the words say about recordings: a day, a time, a kind, cameras, and what nobody understands. */
function understand(words) {
  const found = { day: undefined, time: undefined, kind: '', cams: null, rest: 0 };
  const cams = inUse('view');
  for (const word of words) {
    const [, hour, minute] = /^(\d{1,2}):(\d{2})$/.exec(word) || [], day = found.day === undefined ? dayOf(word) : undefined;
    const kind = Object.keys(KINDS).find(key => begins(t(key), word)), named = (found.cams || cams).filter(cam => plain(cam.name).includes(word));
    if (hour < 24 && minute < 60) found.time = (hour * 60 + Number(minute)) * 60e3;
    else if (day !== undefined) found.day = day;
    else if (named.length) found.cams = named;
    else if (kind && !found.kind) found.kind = kind;
    else found.rest++;
  }
  return found;
}

/** Results for the words, each {icon, title, hint, run, color}. */
function find(query, known) {
  const words = plain(query).split(/\s+/).filter(Boolean), out = [];
  if (!words.length) return out;
  const matches = text => { const all = plain(text); return words.every(word => all.includes(word)); };
  if (can('view')) {
    const { day, time, kind, cams, rest } = understand(words), few = (cams || []).slice(0, 4);
    if (!rest && time !== undefined) {
      let ms = (day ?? dayStart(Date.now())) + time;
      if (day === undefined && ms > Date.now()) ms = addDays(ms, -1);
      if (ms <= Date.now()) out.push({ icon: 'clock', title: `${t('jump')}: ${dayName(ms)} ${clockShort(ms)}`, hint: (cams || []).map(cam => cam.name).join(', ') || t('all_cameras'), run: () => openRecording((cams || inUse('view')).map(cam => cam.id), ms) });
    } else if (!rest && (kind || day !== undefined)) {
      for (const cam of few.length ? few : [null]) {
        out.push({
          icon: KINDS[kind] || 'calendar', title: [kind && t(kind), day !== undefined && dayName(day)].filter(Boolean).join(' · '), hint: `${t('nav_events')} · ${cam?.name || t('all_cameras')}`, color: cam && colorOf(cam.id),
          run: () => eventsView.open({ cam: cam?.id, kind, date: day === undefined ? '' : dayKey(day) }),
        });
      }
    }
  }
  for (const cam of state.cameras.filter(x => matches(x.name)).slice(0, 4)) {
    out.push({ icon: 'live', title: cam.name, hint: t('nav_live'), color: colorOf(cam.id), run: () => openView('live/' + encodeURIComponent(cam.id)) });
    if (can('view', cam.id)) out.push({ icon: 'playback', title: cam.name, hint: t('nav_playback'), color: colorOf(cam.id), run: () => openView('playback/' + encodeURIComponent(cam.id)) });
  }
  const tools = [
    ...(can('view') ? [exportsItem(), timelapseItem(), fastItem()] : []), binItem(),
    state.me.admin && state.cameras.length > 1 && { icon: 'sort', label: t('order'), run: openOrder },
  ];
  for (const item of tools) if (item && matches(item.label)) out.push({ icon: item.icon, title: item.label, run: item.run });
  for (const file of known.exports.filter(x => matches(x.title)).slice(0, 5)) {
    out.push({ icon: file.id.endsWith('.gif') ? 'timelapse' : 'video', title: file.title, hint: `${t('exports')} · ${dateShort(Date.parse(file.created))}`, run: () => openExports(file.id) });
  }
  const cards = new Set();
  for (const line of known.settings) {
    if (cards.size > 5 || cards.has(line.card) || !matches(line.text)) continue;
    cards.add(line.card);
    out.push({ icon: 'cog', title: line.card, hint: line.name === line.card ? t('nav_settings') : `${t('nav_settings')} · ${line.name}`, run: () => settingsView.find(query) });
  }
  const topics = guide().filter(topic => matches(topic.text)).sort((a, b) => matches(b.title) - matches(a.title));
  for (const topic of topics.slice(0, 3)) out.push({ icon: 'help', title: topic.title, hint: t('help'), run: () => openHelp('', query) });
  return out;
}

let open = false;
const known = { exports: [], settings: [] }; // from the last time until there is something newer
export function openSearch() {
  if (open) return;
  open = true;
  const list = h('div', { class: 'list results', role: 'listbox' }), hint = h('p', { class: 'hint' }), rows = () => [...list.children];
  const input = h('input', { type: 'search', placeholder: t('search'), 'aria-label': t('search'), autocomplete: 'off', enterkeyhint: 'go' });
  let at = 0;
  const mark = next => {
    const all = rows();
    at = all.length ? (next + all.length) % all.length : 0;
    all.forEach((row, i) => row.setAttribute('aria-selected', String(i === at)));
    all[at]?.scrollIntoView({ block: 'nearest' });
  };
  const show = () => {
    const found = find(input.value, known);
    list.replaceChildren(...found.map(({ icon: name, title, hint: more, color, run }) => h('button', {
      type: 'button', class: 'list-row', role: 'option', style: color && `--c:${color}`, onclick: () => { dialog.close(); run(); },
    }, icon(name), h('span', { class: 'list-main' }, h('strong', {}, title), more && h('small', {}, more)))));
    hint.hidden = found.length > 0;
    hint.textContent = t(input.value.trim() ? 'search_none' : 'search_hint');
    mark(0);
  };
  input.oninput = show;
  const dialog = openDialog({
    title: t('search'), cls: 'searching', body: [h('label', { class: 'search' }, icon('search'), input), hint, list], onClose: () => { open = false; },
  });
  dialog.addEventListener('keydown', e => {
    const by = { ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (by) { e.preventDefault(); mark(at + by); }
    else if (e.key === 'Enter' && e.target === input) { e.preventDefault(); rows()[at]?.click(); }
  }, true);
  show();
  input.focus();
  // What the page does not have yet comes while somebody is typing.
  if (can('view')) api.get('api/exports').then(answer => { known.exports = answer.exports; if (input.value) show(); }, () => {});
  if (state.me.admin) settingsView.lines().then(lines => { known.settings = lines; if (input.value) show(); }, () => {});
}

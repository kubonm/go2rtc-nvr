// Small DOM, formatting and API helpers shared by all views.
import { lang, t } from './i18n.js';

export const $ = id => document.getElementById(id);

/** Without a poster the app of Home Assistant on Android draws a large play symbol into every empty video. */
export const BLANK = 'data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7';

/** Creates an element. Text children are escaped by the DOM itself. */
export function h(tag, props = {}, ...children) {
  const el = document.createElement(tag);
  if (tag === 'video') el.poster = BLANK;
  for (const [k, v] of Object.entries(props)) {
    if (v === undefined || v === null || v === false) continue;
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
    else if (k === 'class') el.className = v;
    else if (k === 'data') Object.assign(el.dataset, v);
    else if (k in el && k !== 'list' && k !== 'href') el[k] = v;
    else el.setAttribute(k, v === true ? '' : v);
  }
  el.append(...children.flat(9).filter(c => c !== null && c !== undefined && c !== false));
  return el;
}

export function icon(name) {
  const NS = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(NS, 'svg');
  svg.setAttribute('class', 'icon');
  const use = document.createElementNS(NS, 'use');
  use.setAttribute('href', '#i-' + name);
  svg.append(use);
  return svg;
}

export const setIcon = (btn, name) => {
  const use = btn.querySelector('use'), href = '#i-' + name;
  if (use.getAttribute('href') !== href) use.setAttribute('href', href);
};

export const iconButton = (name, title, onclick, cls = '') =>
  h('button', { type: 'button', class: 'icon-btn ' + cls, title, 'aria-label': title, onclick }, icon(name));

export const pressed = (el, on) => el.setAttribute('aria-pressed', String(!!on));

export function debounce(fn, ms) {
  let timer;
  return (...args) => { clearTimeout(timer); timer = setTimeout(fn, ms, ...args); };
}

// --- API. All URLs are relative, which Home Assistant ingress requires. ---

export const url = path => new URL(path, document.baseURI).href;
export const wsURL = path => url(path).replace(/^http/, 'ws');
/** An address of the API below a camera or another thing with an ID. */
export const below = (kind, id, rest = '') => `api/${kind}/${encodeURIComponent(id)}${rest}`;
export const cameraPath = (id, rest) => below('cameras', id, rest);
export const clipPath = (id, rest) => below('recordings', id, rest);
/** A picture from inside of the clip, found later, has an address of its own: browsers keep the first one for a day. */
export const thumbURL = clip => url(clipPath(clip.id, '/thumb.jpg' + (clip.within ? '?within=1' : '')));
export const videoURL = (clip, download) => url(clipPath(clip.id, '/video.mp4' + (download ? '?download=1' : '')));
/** The same clip with keyframes only, for a fast playback, or with every second one and so on, and from a second on. */
export const lightURL = (clip, every = 1, from = 0) => url(clipPath(clip.id, `/video.mp4?light=${every}${from > 0 ? '&from=' + from.toFixed(2) : ''}`));

/**
 * Draws a list again without moving what somebody is looking at: new rows may
 * come above it. Rows are recognized by data-clip, loaded pictures are reused.
 */
export function redraw(box, nodes, scroller = box) {
  const top = () => (scroller === document.scrollingElement ? 0 : scroller.getBoundingClientRect().top);
  const place = el => el.getBoundingClientRect().top - top();
  const scroll = scroller.scrollTop;
  const seen = scroll > 0 && [...box.querySelectorAll('[data-clip]')].find(el => place(el) + el.offsetHeight > 0);
  const offset = seen && place(seen);
  const pictures = new Map([...box.querySelectorAll('img')].filter(img => img.complete).map(img => [img.src, img]));
  box.replaceChildren(...nodes);
  for (const img of box.querySelectorAll('img')) {
    const loaded = pictures.get(img.src);
    if (loaded && !loaded.isConnected) img.replaceWith(loaded);
  }
  scroller.scrollTop = scroll;
  const same = seen && box.querySelector(`[data-clip="${CSS.escape(seen.dataset.clip)}"]`);
  if (same) scroller.scrollTop += place(same) - offset;
}

/** Whether what el shows has changed. Drawing it for nothing would take buttons away under a finger. */
export function outdated(el, ...what) {
  const key = JSON.stringify(what);
  if (el.shownKey === key) return false;
  el.shownKey = key;
  return true;
}

// Home Assistant lets the page of an add-on in for 15 minutes and prolongs it
// while it is open. After a phone has slept it has to do so again, which takes
// a moment. A page that reloaded meanwhile would only show the error 401.
const ingress = () => url('.').includes('/hassio_ingress/');
let admission = null;

/** Waits until Home Assistant lets the page in, for a minute at most. */
const admitted = () => admission ??= (async () => {
  for (let i = 0; i < 50; i++) {
    const status = await fetch(url('api/ping'), { cache: 'no-store' }).then(res => res.status, () => 0);
    if (status && status !== 401) return true;
    await new Promise(resolve => { setTimeout(resolve, i < 10 ? 500 : 1300); });
  }
  return false;
})().finally(() => { admission = null; });

/** fetch() that survives the end of the access from Home Assistant. */
export async function request(path, options) {
  const res = await fetch(url(path), options);
  return res.status === 401 && ingress() && await admitted() ? fetch(url(path), options) : res;
}

/** Loads the page again, but never into an error of Home Assistant. */
export async function reload() {
  if (ingress()) await admitted();
  location.reload();
}

const retried = new WeakMap();
/** Whether to load a picture or a video once more, because it could have failed for this reason. */
export async function again(el, src = el.src) {
  if (!ingress() || retried.get(el) === src) return false;
  retried.set(el, src);
  return await admitted() && el.src === src;
}
document.addEventListener('error', async ({ target }) => {
  if (target.tagName === 'IMG' && await again(target)) target.src = target.src;
}, true);

async function call(method, path, body) {
  const res = await request(path, {
    method,
    headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (res.status === 401) {
    if (ingress()) throw Object.assign(new Error(t('err_session')), { status: 401 });
    location.reload(); // the session ended: the server answers with the login
  }
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw Object.assign(new Error(data.error || `HTTP ${res.status}`), { status: res.status });
  return data;
}
export const api = {
  get: path => call('GET', path),
  post: (path, body = {}) => call('POST', path, body),
  put: (path, body) => call('PUT', path, body),
  del: path => call('DELETE', path),
};

// Kept here because it moves between containers that may be emptied meanwhile.
export const toastBar = $('toast');
let toastTimer;
/** Options: true for an error, or {action: {label, run}, ms}; ms 0 stays until hideToast(). */
export function toast(message, options = {}) {
  const { action, ms } = options === true ? { ms: 7000 } : options;
  const el = toastBar;
  el.replaceChildren(h('span', {}, message),
    action && h('button', { type: 'button', class: 'btn plain small', onclick: () => { hideToast(); action.run(); } }, action.label) || '');
  el.hidden = false;
  // A modal dialog covers everything else, so show the message inside it.
  (document.querySelector('dialog[open]') || document.fullscreenElement || document.body).append(el);
  clearTimeout(toastTimer);
  if (ms !== 0) toastTimer = setTimeout(hideToast, ms || 4000);
}
export function hideToast() {
  clearTimeout(toastTimer);
  toastBar.hidden = true;
}

/** Offers data made in the browser as a file. */
export function saveBlob(blob, name) {
  const link = h('a', { href: URL.createObjectURL(blob), download: name });
  link.click();
  setTimeout(() => URL.revokeObjectURL(link.href), 60000);
}

export async function copyText(text) {
  // Home Assistant often runs over plain http, where the clipboard is missing.
  if (await navigator.clipboard?.writeText(text).then(() => true, () => false)) return;
  const area = h('textarea', { value: text, style: 'position:fixed;opacity:0' });
  (document.querySelector('dialog[open]') || document.body).append(area); // nothing behind a dialog can be selected
  area.select();
  const ok = document.execCommand('copy');
  area.remove();
  if (!ok) throw new Error(text);
}

/** Keeps the screen on while the condition is met; needs https. */
let wakeLock = null, awake = false;
export async function keepAwake(on) {
  awake = on;
  if (!on) { wakeLock?.release(); wakeLock = null; return; }
  if (document.hidden || (wakeLock && !wakeLock.released)) return;
  const lock = await navigator.wakeLock?.request('screen').catch(() => null);
  if (awake) wakeLock = lock; else lock?.release();
}
// The browser takes the lock away from a hidden page.
document.addEventListener('visibilitychange', () => { if (awake) keepAwake(true); });

/** Runs an async action and shows its error instead of failing silently. */
export async function attempt(fn) {
  try {
    return await fn();
  } catch (err) {
    toast(err.message || t('error'), true);
    return undefined;
  }
}

// --- Formatting ---

const pad = n => String(n).padStart(2, '0');

export function bytes(n) {
  if (!n) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(units.length - 1, Math.floor(Math.log2(n) / 10));
  return `${(n / 1024 ** i).toFixed(i > 1 ? 1 : 0)} ${units[i]}`;
}
export function duration(sec) {
  sec = Math.max(0, Math.round(sec || 0));
  const m = Math.floor(sec / 60) % 60, hrs = Math.floor(sec / 3600);
  return hrs ? `${hrs}:${pad(m)}:${pad(sec % 60)}` : `${m}:${pad(sec % 60)}`;
}
export const clock = ms => { const d = new Date(ms); return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`; };
export const clockShort = ms => clock(ms).slice(0, 5);
/** Without accents and capitals, so that nobody has to type them in a search. */
export const plain = text => text.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase();

/** "5 min ago", for the last twelve hours. */
export function ago(ms) {
  const minutes = Math.floor((Date.now() - ms) / 60e3);
  if (minutes < 0 || minutes >= 720) return '';
  if (minutes < 1) return t('just_now');
  if (relative?.language !== lang()) relative = { language: lang(), format: new Intl.RelativeTimeFormat(lang(), { style: 'short' }) };
  return minutes < 60 ? relative.format.format(-minutes, 'minute') : relative.format.format(-Math.floor(minutes / 60), 'hour');
}
let relative = null;
export const dayKey = ms => { const d = new Date(ms); return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`; };
export const dayStart = ms => new Date(ms).setHours(0, 0, 0, 0);
export const addDays = (ms, n) => { const d = new Date(ms); return d.setDate(d.getDate() + n); };
export const parseDay = key => new Date(key + 'T00:00:00').getTime();
/** Writes dates in the language of the page. To prepare that takes much longer than the writing. */
const dates = options => {
  let format, language;
  return ms => {
    if (language !== lang()) format = new Intl.DateTimeFormat(language = lang(), options);
    return format.format(ms);
  };
};
export const dateLong = dates({ weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' });
export const dateShort = dates({ weekday: 'short', day: 'numeric', month: 'numeric' });
const dateName = dates({ weekday: 'long', day: 'numeric', month: 'long' });
/** "Today", "Yesterday" or the date, as in the logbook of Home Assistant. */
export function dayName(ms) {
  const today = dayStart(Date.now());
  if (dayStart(ms) === today) return t('today');
  if (dayStart(ms) === dayStart(addDays(today, -1))) return t('yesterday');
  return dateName(ms);
}
/** Time for file names and links: 2026-12-24T10-30-00 with the given separator. */
export const stamp = (ms, colon = '-') => `${dayKey(ms)}T${clock(ms).replaceAll(':', colon)}`;

// --- Saving mobile data, chosen for each device ---

const network = navigator.connection;
export const saverMode = () => pref.get('saver', 'auto');
export const setSaver = mode => { pref.set('saver', mode); document.dispatchEvent(new Event('saver')); };
/** Whether to do without what needs much data. iPhones do not tell the kind of connection. */
export const saving = () => saverMode() === 'on' || (saverMode() === 'auto' && !!network && (network.saveData || network.type === 'cellular'));
network?.addEventListener?.('change', () => document.dispatchEvent(new Event('saver')));

/** What a recording is shown as. Clips of a Tapo camera are its motion, too. */
export const kindOf = trigger => (trigger === 'tapo' ? 'motion' : trigger);

/** Adds numeric start/end and the shown kind to a recording received from the API. */
export function toClip(rec) {
  const start = Date.parse(rec.start_time);
  return { ...rec, kind: kindOf(rec.trigger), start, end: start + rec.duration_sec * 1000 };
}

export const pref = {
  get(key, fallback) {
    try { return JSON.parse(localStorage.getItem('nvr.' + key)) ?? fallback; } catch { return fallback; }
  },
  set(key, value) {
    try { localStorage.setItem('nvr.' + key, JSON.stringify(value)); } catch { /* private mode */ }
  },
};

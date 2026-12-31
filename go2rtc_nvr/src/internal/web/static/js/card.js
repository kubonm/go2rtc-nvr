// The page inside the dashboard card: one live camera and its latest events. A
// tap opens the camera or the recording in the panel of the NVR.
import './ha.js';
import { $, api, clockShort, dayName, dayStart, duration, h, outdated, pref, saving, stamp, thumbURL, toClip } from './util.js';
import { t } from './i18n.js';
import { LivePlayer } from './liveplayer.js';
import { cover, groupEvents } from './clips.js';

const REFRESH = 30e3;
const query = new URLSearchParams(location.search);
const fixed = query.get('camera') || '', count = Math.min(12, Math.max(0, Number(query.get('events')) || 0));
const video = document.querySelector('video');
let cameras = [], current = null, player = null, near = false, timer = 0, request = 0;

const open = path => frameElement?.dispatchEvent(new CustomEvent('nvr-open', { detail: path }));
const note = text => { $('note').textContent = text; $('note').hidden = !text; };

function play() {
  const seen = near && !document.hidden && current?.enabled;
  const sd = current?.detect_stream && current.detect_stream !== current.stream;
  const key = seen ? `${current.id} ${sd && (saving() || innerWidth * devicePixelRatio < 900) ? 'sd' : 'hd'}` : '';
  if ((player?.key || '') === key) return;
  player?.stop();
  player = null;
  if (!key) return;
  const [id, quality] = key.split(' ');
  player = new LivePlayer(video, id, quality, (status, message) => note(status === 'playing' ? '' : message || t('connecting')));
  player.key = key;
}

function render() {
  $('name').textContent = current?.name || '';
  $('view').ariaLabel = current?.name || '';
  const badges = [current?.recording && ['--c:var(--error-color,#db4437)', 'REC'], current?.motion_active && ['--c:var(--warning-color,#ffa600)', t('motion')]].filter(Boolean);
  $('badges').replaceChildren(...badges.map(([style, text]) => h('span', { style }, text)));
  $('cams').hidden = !!fixed || cameras.length < 2;
  if (outdated($('cams'), current?.id, cameras.map(c => [c.id, c.name]))) {
    $('cams').replaceChildren(...cameras.map(c => h('button', { type: 'button', 'aria-pressed': String(c === current), onclick: () => { pref.set('card.camera', c.id); refresh(c.id); } }, c.name)));
  }
  if (!current) note(t(fixed ? 'card_gone' : 'no_access'));
  else if (!current.enabled) note(t('cam_disabled'));
  play();
}

async function loadEvents(id) {
  const { recordings } = await api.get(`api/recordings?limit=${count * 5}&camera=${encodeURIComponent(id)}`);
  if (id !== current?.id) return;
  const events = groupEvents(recordings.map(toClip)).slice(0, count), today = dayStart(Date.now());
  $('events').hidden = !events.length;
  if (!outdated($('events'), events.map(e => [e[0].id, e.length, e.some(c => c.within)]))) return;
  $('events').replaceChildren(...events.map(event => [cover(event), ...event]).map(([picture, first, ...rest]) => h('button', {
    type: 'button', title: duration((Math.max(first.end, ...rest.map(c => c.end)) - first.start) / 1000), onclick: () => open(`/playback/${encodeURIComponent(id)}/${stamp(first.start, ':')}`),
  }, h('span', { class: 'shot' }, picture.has_thumb && h('img', { src: thumbURL(picture), alt: '' })),
  h('span', { class: 'when' }, clockShort(first.start), first.start < today && ` · ${dayName(first.start)}`))));
}

async function refresh(id = current?.id) {
  clearTimeout(timer);
  const mine = ++request;
  try {
    const all = await api.get('api/cameras');
    if (mine !== request) return;
    cameras = fixed ? all.cameras : all.cameras.filter(c => c.enabled);
    const wanted = fixed || id || pref.get('card.camera', '');
    current = cameras.find(c => c.id === wanted) || (fixed ? null : cameras[0]) || null;
    render();
    if (count && current) await loadEvents(current.id).catch(() => { $('events').hidden = true; }); // no right to watch them
  } catch {
    if (!player) note(t('connecting')); // the add-on starts, or the session is being renewed
  }
  if (mine === request) timer = setTimeout(() => refresh(), near && !document.hidden ? REFRESH : 4 * REFRESH);
}

$('view').onclick = () => { if (current) open('/live/' + encodeURIComponent(current.id)); };
new ResizeObserver(() => { if (frameElement) Object.assign(frameElement.style, { aspectRatio: 'auto', height: document.body.offsetHeight + 'px' }); }).observe(document.body);
new IntersectionObserver(([entry]) => { near = entry.isIntersecting; if (near) refresh(); else play(); }, { rootMargin: '50px' }).observe($('view'));
document.addEventListener('visibilitychange', () => { if (document.hidden) play(); else setTimeout(refresh, 300); });
document.addEventListener('saver', play);
addEventListener('pagehide', () => player?.stop());

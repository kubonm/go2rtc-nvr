// Plays the pictures that the NVR takes every hour, one after another.
import { api, attempt, clockShort, dateLong, dayKey, h, iconButton, pref, saveBlob, setIcon, toast, url } from './util.js';
import { lang, t } from './i18n.js';
import { can } from './state.js';
import { openDialog, select } from './dialogs.js';
import { openRecording } from './playback.js';
import { makeVideo } from './video.js';

const DAY = 864e5, AHEAD = 24, LOADS = 4;
const RANGES = { week: 7, month: 31, year: 366, all: Infinity };
const time = name => new Date(name + ':00').getTime();

export const openTimelapse = cam => attempt(async () => {
  const path = `api/cameras/${encodeURIComponent(cam.id)}/timelapse`;
  const { pictures } = await api.get(path);
  if (!pictures.length) return toast(t('tl_none'));

  const canvas = h('canvas', { width: 1280, height: 720 }), g = canvas.getContext('2d');
  const label = h('strong', { class: 'clock' }), seek = h('input', { type: 'range', min: 0, step: 1, 'aria-label': t('tl_when') });
  const play = h('button', { type: 'button', class: 'play-btn', onclick: () => run(!playing) }, iconButton('play', '').firstChild);
  // Over a longer time the same hour of every day is calmer than day and night in turns.
  const days = (time(pictures.at(-1)) - time(pictures[0])) / DAY;
  const range = select(Object.keys(RANGES).map(r => [r, t('tl_' + r)]), days > 31 ? 'year' : days > 7 ? 'month' : 'week', { class: 'field-box', title: t('tl_range') });
  const hour = select([['', t('tl_all_day')], ...[0, 3, 6, 9, 12, 15, 18, 21].map(n => [String(n).padStart(2, '0'), `${n}:00`])], days > 7 ? '12' : '', { class: 'field-box', title: t('tl_hour') });
  const speed = select([[4, t('tl_slow')], [10, t('tl_normal')], [25, t('tl_fast')]], pref.get('tl.speed', 10), { class: 'field-box', title: t('tl_speed') });

  let shown = [], at = 0, playing = false, timer = 0, loading = 0, closed = false;
  const loaded = new Map(); // name -> image, or null while it loads

  function draw() {
    const name = shown[at];
    label.textContent = name ? `${dateLong(time(name))} ${clockShort(time(name))}` : '';
    seek.value = at;
    seek.style.setProperty('--p', shown.length > 1 ? at / (shown.length - 1) : 0);
    const image = loaded.get(name);
    if (image) {
      if (canvas.width !== image.naturalWidth) { canvas.width = image.naturalWidth; canvas.height = image.naturalHeight; }
      g.drawImage(image, 0, 0);
    }
    fill();
  }

  /** Loads what comes next and forgets what is far away. */
  function fill() {
    const near = shown.slice(Math.max(0, at - 4), at + AHEAD), wanted = [shown[at], ...shown.slice(at + 1, at + AHEAD), ...near];
    for (const [name, image] of loaded) if (image && !near.includes(name)) loaded.delete(name);
    for (const name of wanted) {
      if (closed || loading >= LOADS) return;
      if (!name || loaded.has(name)) continue;
      loading++;
      loaded.set(name, null);
      const image = new Image();
      image.src = url(`${path}/${name}.jpg`);
      image.decode().then(() => { loaded.set(name, image); }, () => { // removed meanwhile
        const i = shown.indexOf(name);
        if (i >= 0) { shown.splice(i, 1); if (at > i) at--; seek.max = Math.max(0, shown.length - 1); at = Math.min(at, seek.max); }
      }).finally(() => { loading--; if (name === shown[at]) draw(); else fill(); });
    }
  }

  function tick() {
    if (!playing || closed) return;
    timer = setTimeout(tick, 1000 / speed.value);
    if (!loaded.get(shown[at + 1])) { if (at >= shown.length - 1) run(false); return; } // waits for the picture
    at++;
    draw();
  }

  function run(on) {
    clearTimeout(timer);
    if (on && at >= shown.length - 1) { at = 0; draw(); }
    playing = on && shown.length > 1;
    setIcon(play, playing ? 'pause' : 'play');
    play.title = t(playing ? 'pause' : 'play');
    if (playing) tick();
  }

  function choose() {
    const from = time(pictures.at(-1)) - RANGES[range.value] * DAY;
    shown = pictures.filter(name => time(name) >= from && (!hour.value || name.endsWith('T' + hour.value)));
    seek.max = Math.max(0, shown.length - 1);
    seek.disabled = shown.length < 2;
    at = 0;
    if (!shown.length) g.clearRect(0, 0, canvas.width, canvas.height);
    draw();
    if (!shown.length) label.textContent = t('tl_nothing');
    run(true);
  }
  range.onchange = hour.onchange = choose;
  speed.onchange = () => { pref.set('tl.speed', Number(speed.value)); };
  seek.oninput = () => { run(false); at = Number(seek.value); draw(); };

  const dialog = openDialog({
    title: t('timelapse'), subtitle: cam.name, cls: 'timelapse',
    actions: [iconButton('download', t('tl_save'), () => { run(false); saveVideo(cam, path, shown, Number(speed.value)); }), can('view', cam.id) && iconButton('history', t('open_recordings'), () => { const name = shown[at]; dialog.close(); if (name) openRecording(cam.id, time(name)); })].filter(Boolean),
    body: [
      h('div', { class: 'tl-picture' }, canvas),
      h('div', { class: 'seek' }, h('div', {}, seek)),
      h('div', { class: 'tl-row' }, play, label),
      h('div', { class: 'tl-row' }, range, hour, speed),
    ],
    onClose: () => { closed = true; clearTimeout(timer); loaded.clear(); },
  });
  dialog.addEventListener('keydown', e => { if (e.key === ' ' && !e.target.matches('select, button')) { e.preventDefault(); run(!playing); } });
  choose();
});

/** Puts the chosen pictures into one video file, with their time in the corner. */
function saveVideo(cam, path, names, fps) {
  if (names.length < 2) return toast(t('tl_nothing'));
  const canvas = h('canvas'), g = canvas.getContext('2d');
  const bar = h('i', { style: '--c:var(--primary-color)' }), state = h('p', { class: 'muted' });
  let closed = false;
  const next = new Map(); // the pictures after the current one load meanwhile
  const load = i => {
    if (i >= names.length) return null;
    if (!next.has(i)) next.set(i, fetch(url(`${path}/${names[i]}.jpg`)).then(res => (res.ok ? res.blob() : null)).then(blob => blob && createImageBitmap(blob)).catch(() => null));
    return next.get(i);
  };
  const draw = async i => {
    for (let n = 1; n <= LOADS; n++) load(i + n);
    const image = await load(i);
    next.delete(i);
    if (!image) return; // removed meanwhile, the one before stays
    const scale = Math.min(canvas.width / image.width, canvas.height / image.height), w = image.width * scale, tall = image.height * scale;
    g.fillStyle = '#000';
    g.fillRect(0, 0, canvas.width, canvas.height);
    g.drawImage(image, (canvas.width - w) / 2, (canvas.height - tall) / 2, w, tall);
    image.close();
    const ms = time(names[i]), size = Math.round(canvas.height / 24), label = `${new Date(ms).toLocaleDateString(lang())} ${clockShort(ms)}`;
    g.font = `500 ${size}px Roboto, sans-serif`;
    g.fillStyle = 'rgba(0, 0, 0, .5)';
    g.fillRect(size * .6, canvas.height - size * 2.1, g.measureText(label).width + size, size * 1.5);
    g.fillStyle = '#fff';
    g.fillText(label, size * 1.1, canvas.height - size);
  };
  const progress = n => { bar.style.width = `${n / names.length * 100}%`; state.textContent = t('tl_saving', { n, all: names.length }); };
  progress(0);
  const dialog = openDialog({ title: t('tl_save'), cls: 'confirm', body: [h('div', { class: 'bar' }, bar), state], onClose: () => { closed = true; } });
  attempt(async () => {
    const first = await load(0);
    if (!first) throw new Error(t('tl_nothing'));
    // The encoder wants even numbers.
    canvas.width = first.width & ~1;
    canvas.height = first.height & ~1;
    const video = await makeVideo({ canvas, count: names.length, fps, draw, progress, stopped: () => closed });
    if (video) saveBlob(video.blob, `${cam.id}_${dayKey(time(names[0]))}_${dayKey(time(names.at(-1)))}.${video.ext}`);
    else if (!closed) toast(t('tl_cannot'), true);
  }).finally(() => dialog.close());
}

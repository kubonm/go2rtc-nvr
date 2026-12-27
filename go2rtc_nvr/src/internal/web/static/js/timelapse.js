// Plays the pictures that the NVR takes regularly, one after another: of one
// camera or of all of them side by side, for any period, time and days.
import { addDays, api, attempt, bytes, clockShort, dateLong, dateShort, dayKey, duration, h, icon, iconButton, parseDay, pref, pressed, setIcon, toast, url } from './util.js';
import { lang, t } from './i18n.js';
import { can, inUse } from './state.js';
import { confirmDialog, openDialog, select, toggle } from './dialogs.js';
import { openFast } from './fast.js';
import { openRecording } from './playback.js';
import { clockOf, openExport, SPEEDS, time } from './tlexport.js';

const DAY = 864e5, AHEAD = 24, LOADS = 4, DARK = 30, GROW = 3000;
const RANGES = { day: 1, week: 7, month: 31, quarter: 92, year: 366, all: Infinity };
const PARTS = { '': [0, 23], light: [7, 18], dark: [19, 6] }; // hours, both included

/** One without the usual pictures can still take a fast timelapse. */
export const hasTimelapse = c => can('view', c.id) && (c.timelapse || can('control', c.id));
const cameras = () => inUse('view').filter(hasTimelapse);

/** For the menu at the top. The camera can be changed in the dialog. */
export const timelapseItem = () => cameras().length > 0 && { icon: 'timelapse', label: t('timelapse'), run: () => openTimelapse(cameras().find(c => c.timelapse) || cameras()[0]) };

/**
 * Chooses pictures by {from, to, hours: [first, last], days, step in minutes}. The same hour as
 * first and last takes the closest picture of each day, since older days keep
 * only every third one. days: '', 'work', 'weekend', 'first' or a day of the week.
 */
export function pick(names, { from = -Infinity, to = Infinity, hours: [first, last], days = '', step = 0 }) {
  const day = { '': () => true, work: d => d.getDay() % 6 > 0, weekend: d => d.getDay() % 6 === 0, first: d => d.getDate() === 1 }[days] || (d => d.getDay() === Number(days));
  const whole = name => !step || (Number(name.slice(11, 13)) * 60 + Number(name.slice(14))) % step === 0;
  const list = names.filter(name => time(name) >= from && time(name) < to && day(new Date(time(name))));
  const hour = name => Number(name.slice(11, 13));
  if (first !== last) return list.filter(name => whole(name) && (first < last ? hour(name) >= first && hour(name) <= last : hour(name) >= first || hour(name) <= last));
  const best = new Map();
  for (const name of list) {
    const key = name.slice(0, 10), off = Math.abs(hour(name) - first);
    if (off <= 1 && !(Math.abs(hour(best.get(key) || '2000-01-01T99') - first) <= off)) best.set(key, name);
  }
  return [...best.values()];
}

/** Pictures of one or more cameras, taken at the same time, as one frame. */
export class Frames {
  /** run is the ID of a fast timelapse. */
  constructor(cams, lists, run = '') {
    this.cams = cams;
    this.path = run ? 'fast/' + run : 'timelapse';
    this.sets = lists.map(list => new Set(list));
    this.names = [...new Set(lists.flat())].sort();
  }

  /** Images of all cameras, null where there is none. */
  load(name) {
    return Promise.all(this.cams.map(async (cam, i) => {
      // A camera with a longer interval keeps the picture of that hour.
      const own = [name, name.slice(0, 13)].find(n => this.sets[i].has(n));
      if (!own) return null;
      const image = new Image();
      image.src = url(`api/cameras/${encodeURIComponent(cam.id)}/${this.path}/${own}.jpg`);
      return image.decode().then(() => image, () => null); // removed meanwhile
    }));
  }

  /** Size of the whole picture; several cameras have 640 × 360 each. */
  size(images) {
    const n = this.cams.length, [image] = images.filter(Boolean);
    if (n === 1) return { width: image?.width || 1280, height: image?.height || 720, cols: 1 };
    const cols = Math.ceil(Math.sqrt(n));
    return { width: cols * 640, height: Math.ceil(n / cols) * 360, cols };
  }

  /** Paints them on a canvas of any size, with their time when stamp is set. */
  paint(canvas, images, cols, stamp) {
    const g = canvas.getContext('2d'), rows = Math.ceil(this.cams.length / cols), W = canvas.width / cols, H = canvas.height / rows;
    g.fillStyle = '#000';
    g.fillRect(0, 0, canvas.width, canvas.height);
    g.imageSmoothingQuality = 'high';
    images.forEach((image, i) => {
      const x = (i % cols) * W, y = Math.floor(i / cols) * H;
      if (image) {
        const scale = Math.min(W / image.width, H / image.height), w = image.width * scale, tall = image.height * scale;
        g.drawImage(image, x + (W - w) / 2, y + (H - tall) / 2, w, tall);
      }
      if (this.cams.length > 1) tag(g, this.cams[i].name, x, y, H, false);
    });
    if (stamp) tag(g, stamp, 0, canvas.height, canvas.height, true);
  }
}

const probe = h('canvas', { width: 32, height: 18 }).getContext('2d', { willReadFrequently: true }), lights = new WeakMap();
/** Average brightness of a picture, 0 to 255. */
function light(image) {
  if (!lights.has(image)) {
    probe.drawImage(image, 0, 0, 32, 18);
    const { data } = probe.getImageData(0, 0, 32, 18);
    let sum = 0;
    for (let i = 0; i < data.length; i += 4) sum += data[i] * .299 + data[i + 1] * .587 + data[i + 2] * .114;
    lights.set(image, sum / (data.length / 4));
  }
  return lights.get(image);
}
/** Nothing can be seen on any of them. Night vision is much brighter than this. */
export const isDark = images => images.every(image => !image || light(image) < DARK);

/** A dark label in a corner, at the top or above the bottom edge. */
function tag(g, text, x, y, height, up) {
  const size = Math.max(11, Math.round(height / 24));
  g.font = `500 ${size}px Roboto, sans-serif`;
  const top = up ? y - size * 2.1 : y + size * .6;
  g.fillStyle = 'rgba(0, 0, 0, .5)';
  g.fillRect(x + size * .6, top, g.measureText(text).width + size, size * 1.5);
  g.fillStyle = '#fff';
  g.fillText(text, x + size * 1.1, top + size * 1.1);
}

export const openTimelapse = first => attempt(async () => {
  const all = cameras(), known = new Map(); // camera id -> {pictures, fast}
  if (!all.some(c => c.id === first.id)) all.unshift(first);
  const read = async cams => {
    await Promise.all(cams.filter(c => !known.has(c.id)).map(async c => known.set(c.id, await api.get(`api/cameras/${encodeURIComponent(c.id)}/timelapse`))));
    const some = cams.filter(c => known.get(c.id).pictures.length); // no empty places among them
    return new Frames(some.length ? some : cams.slice(0, 1), (some.length ? some : cams.slice(0, 1)).map(c => known.get(c.id).pictures));
  };
  const readRun = async (cam, run) => new Frames([cam], [(await api.get(`api/cameras/${encodeURIComponent(cam.id)}/fast/${run}`)).pictures], run);
  let frames = await read([first]);
  const runsOf = id => known.get(id)?.fast || [];
  if (!frames.names.length && !runsOf(first.id).length && all.length < 2 && !can('control', first.id)) return toast(t('tl_none'));

  const canvas = h('canvas', { width: 1280, height: 720 }), g = canvas.getContext('2d');
  const label = h('strong', { class: 'clock' }), sum = h('small', { class: 'muted' }), seek = h('input', { type: 'range', min: 0, step: 1, 'aria-label': t('tl_when') });
  const play = h('button', { type: 'button', class: 'play-btn', onclick: () => run(!playing) }, iconButton('play', '').firstChild);
  const loop = iconButton('repeat', t('tl_loop'), () => { pref.set('tl.loop', !pref.get('tl.loop', false)); pressed(loop, pref.get('tl.loop', false)); });
  pressed(loop, pref.get('tl.loop', false));

  // Over a longer time the same hour of every day is calmer than day and night in turns.
  const age = frames.names.length ? (time(frames.names.at(-1)) - time(frames.names[0])) / DAY : 0;
  const box = (title, options, value) => select(options, value, { class: 'field-box', title: t(title), 'aria-label': t(title), onchange: () => choose() });
  const clock = n => `${n}:00`, hours = Array.from({ length: 24 }, (_, n) => [String(n), clock(n)]);
  const camera = box('camera', [...all.map(c => [c.id, c.name]), ...(all.length > 1 ? [['', t('all_cameras')]] : [])], first.id);
  const range = box('tl_range', [...Object.keys(RANGES), 'own'].map(r => [r, t('tl_' + r)]), age > 31 ? 'year' : age > 7 ? 'month' : 'week');
  const part = box('tl_hour', [['', t('tl_all_day')], ['light', t('tl_light')], ['dark', t('tl_dark')], ...hours.map(([n, text]) => [n, t('tl_at', { time: text })]), ['own', t('tl_own_hours')]], age > 7 ? '12' : '');
  const weekday = n => new Date(2024, 0, 7 + n).toLocaleDateString(lang(), { weekday: 'long' }); // a Sunday
  const days = box('tl_days', [['', t('tl_every_day')], ['work', t('tl_work')], ['weekend', t('tl_weekend')], ...[1, 2, 3, 4, 5, 6, 0].map(n => [String(n), weekday(n)]), ['first', t('tl_first')]], '');
  const runs = h('optgroup', { label: t('fast') });
  /** Offers the fast ones of the chosen camera. */
  const offer = () => {
    runs.replaceChildren(...runsOf(camera.value).map(r => h('option', { value: r.id }, `${dateShort(Date.parse(r.from))} ${clockShort(Date.parse(r.from))} – ${clockShort(Date.parse(r.to))}${r.running ? ' · ' + t('fast_on') : ''}`)));
    if (runs.children.length) range.append(runs); else runs.remove();
  };
  offer();
  if (!frames.names.length && runs.children.length) range.value = runs.children[0].value;
  const run1 = () => runsOf(camera.value).find(r => r.id === range.value);
  const step = box('tl_step', ['', '30', '60', '180'].map(n => [n, t('tl_step_' + (n || 'all'))]), '');
  const speed = select(SPEEDS.map(n => [n, t('tl_per_second', { n })]), SPEEDS.includes(pref.get('tl.speed', 10)) ? pref.get('tl.speed', 10) : 10, { class: 'field-box', title: t('tl_speed'), 'aria-label': t('tl_speed') });
  const date = value => h('input', { type: 'date', class: 'field-box', value, max: dayKey(Date.now()), onchange: () => choose() });
  const from = date(dayKey(frames.names.length ? time(frames.names[0]) : Date.now())), to = date(dayKey(Date.now()));
  const since = box('tl_from', hours, '6'), until = box('tl_to', hours, '20');
  const span = (...inputs) => h('div', { class: 'tl-span' }, inputs[0], '–', inputs[1]);
  const ownDates = span(from, to), ownHours = span(since, until);

  const skip = toggle(t('tl_skip_dark'), { checked: pref.get('tl.skipdark', true), onchange: e => { pref.set('tl.skipdark', e.target.checked); choose(); } });
  const skips = () => skip.firstChild.checked;
  const fastState = h('span', {}), fastStop = h('button', { type: 'button', class: 'btn plain', onclick: () => endFast() }, t('fast_stop')), fastDelete = h('button', { type: 'button', class: 'btn plain danger', onclick: () => deleteFast() }, t('delete'));
  const fastLine = h('div', { class: 'tl-fast', hidden: true }, fastState, fastStop, fastDelete);

  let shown = [], left = new Set(), at = 0, playing = false, timer = 0, loading = 0, closed = false, turn = 0, batch = 0;
  const loaded = new Map(); // name -> images, or null while they load

  function draw() {
    const name = shown[at];
    label.textContent = name ? `${dateLong(time(name))} ${clockOf(name)}` : '';
    seek.value = at;
    seek.style.setProperty('--p', shown.length > 1 ? at / (shown.length - 1) : 0);
    const images = loaded.get(name);
    if (images) {
      const { width, height, cols } = frames.size(images);
      if (canvas.width !== width || canvas.height !== height) { canvas.width = width; canvas.height = height; }
      frames.paint(canvas, images, cols);
    }
    fill();
  }

  /** Loads what comes next and forgets what is far away. */
  function fill() {
    const ahead = Math.max(6, Math.ceil(AHEAD / frames.cams.length)), mine = batch;
    const near = shown.slice(Math.max(0, at - 4), at + ahead), wanted = [shown[at], ...shown.slice(at + 1, at + ahead), ...near];
    for (const [name, images] of loaded) if (images && !near.includes(name)) loaded.delete(name);
    for (const name of wanted) {
      if (closed || loading >= LOADS) return;
      if (!name || loaded.has(name)) continue;
      loading++;
      loaded.set(name, null);
      frames.load(name).then(images => {
        loading--;
        if (closed || mine !== batch) return fill();
        const current = shown[at];
        const dark = images.some(Boolean) && skips() && isDark(images);
        if (images.some(Boolean) && !dark) loaded.set(name, images);
        else {
          if (dark) left.add(name);
          const i = shown.indexOf(name);
          if (i >= 0) { shown.splice(i, 1); if (at > i) at--; seek.max = Math.max(0, shown.length - 1); at = Math.min(at, seek.max); }
          summary();
          if (!shown.length) { run(false); label.textContent = t('tl_all_dark'); return; }
        }
        // Also when the current one was left out and the next is loaded already.
        if (name === current || shown[at] !== current) draw(); else fill();
      });
    }
  }

  function tick() {
    if (!playing || closed) return;
    timer = setTimeout(tick, 1000 / speed.value);
    const last = at >= shown.length - 1;
    if (last && !loop.matches('[aria-pressed=true]')) return run(false);
    const next = last ? 0 : at + 1;
    if (last && !loaded.get(shown[0])) { at = 0; return draw(); } // it was forgotten meanwhile
    if (!loaded.get(shown[next])) return; // waits for the picture
    at = next;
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

  const summary = () => { sum.textContent = shown.length ? t('tl_sum', { n: shown.length, time: duration(shown.length / speed.value) }) + (left.size ? ' · ' + t('tl_skipped', { n: left.size }) : '') : ''; };

  const choose = () => attempt(async () => {
    run(false);
    const mine = ++turn, cams = camera.value ? all.filter(c => c.id === camera.value) : all;
    ownDates.hidden = range.value !== 'own';
    ownHours.hidden = part.value !== 'own';
    const fast = run1(), key = fast ? fast.id : cams.map(c => c.id).join();
    if (key !== source) {
      const other = fast ? await readRun(cams[0], fast.id) : await read(cams);
      if (closed || mine !== turn) return; // another choice was faster
      frames = other;
      source = key;
    }
    part.hidden = days.hidden = step.hidden = !!fast;
    if (fast) ownHours.hidden = true;
    range.classList.toggle('wide', !!fast);
    showFast();
    loaded.clear();
    left = new Set();
    batch++; // what is still loading belongs to the choice before
    // Counted from the latest picture: a camera may have been off for a while.
    const end = frames.names.length ? time(frames.names.at(-1)) : 0;
    const own = range.value === 'own';
    shown = fast ? [...frames.names] : pick(frames.names, {
      from: own ? parseDay(from.value) || -Infinity : end - RANGES[range.value] * DAY,
      to: own && to.value ? addDays(parseDay(to.value), 1) : Infinity,
      hours: part.value === 'own' ? [Number(since.value), Number(until.value)] : PARTS[part.value] || [Number(part.value), Number(part.value)],
      days: days.value, step: Number(step.value),
    });
    seek.max = Math.max(0, shown.length - 1);
    seek.disabled = shown.length < 2;
    at = 0;
    if (!shown.length) g.clearRect(0, 0, canvas.width, canvas.height);
    draw();
    summary();
    run(true);
    if (!shown.length) label.textContent = t(fast?.running ? 'fast_wait' : 'tl_nothing');
  });

  // The part for fast timelapses.
  let source = first.id;
  const fastURL = () => `api/cameras/${encodeURIComponent(camera.value)}/fast/${run1().id}`;
  function showFast() {
    const f = run1();
    fastLine.hidden = !f;
    if (!f) return;
    fastState.textContent = t(f.running ? 'fast_until' : 'fast_every', { time: clockShort(Date.parse(f.to)), n: f.seconds }) + (f.bytes ? ' · ' + bytes(f.bytes) : '');
    fastStop.hidden = !f.running || !can('control', camera.value);
    fastDelete.hidden = !can('delete', camera.value);
  }
  /** Reads the list of the camera again and opens one of its fast timelapses, or the usual one. */
  const reread = async (id, chosen) => {
    known.delete(id);
    await read([all.find(c => c.id === id)]);
    camera.value = id;
    source = '';
    offer();
    range.value = chosen || 'week';
    await choose();
  };
  const begin = () => openFast({ cams: all.filter(c => can('control', c.id)), cam: camera.value || first.id, started: (id, f) => reread(id, f.id) });
  const endFast = () => attempt(async () => { await api.post(fastURL() + '/stop'); await reread(camera.value, range.value); });
  const deleteFast = () => attempt(async () => {
    const f = run1();
    if (!await confirmDialog(t('fast_delete'), t('fast_delete_text', { n: f.pictures }), t('delete'))) return;
    await api.del(fastURL());
    await reread(camera.value);
  });
  /** One that is still running gets longer while it is open. */
  let looked = 0;
  const grow = setInterval(() => {
    const f = run1(), mine = turn;
    if (!f?.running || document.hidden || (shown.length && Date.now() - looked < 3 * GROW)) return;
    looked = Date.now();
    if (Date.now() > Date.parse(f.to)) { f.running = false; showFast(); offer(); range.value = f.id; }
    readRun(all.find(c => c.id === camera.value), f.id).then(now => {
      if (closed || mine !== turn) return;
      const had = new Set(frames.names), more = now.names.filter(name => !had.has(name));
      frames = now;
      shown.push(...more);
      seek.max = Math.max(0, shown.length - 1);
      seek.disabled = shown.length < 2;
      summary();
      draw();
    }, () => {});
  }, GROW);

  camera.onchange = () => { offer(); if (!range.value) range.value = 'week'; choose(); };
  speed.onchange = () => { pref.set('tl.speed', Number(speed.value)); summary(); };
  seek.oninput = () => { run(false); at = Number(seek.value); draw(); };

  const save = () => { run(false); if (shown.length) openExport({ frames, names: [...shown], now: shown[at], fps: Number(speed.value), dark: images => skips() && isDark(images) }); else toast(t('tl_nothing')); };
  const dialog = openDialog({
    title: t('timelapse'), subtitle: all.length === 1 && first.name, cls: 'timelapse',
    actions: [iconButton('download', t('tl_save'), save),
      iconButton('history', t('open_recordings'), () => { const name = shown[at], ids = frames.cams.map(c => c.id); dialog.close(); if (name) openRecording(ids, time(name)); })],
    body: [
      h('div', { class: 'tl-picture' }, canvas),
      h('div', { class: 'seek' }, h('div', {}, seek)),
      h('div', { class: 'tl-row' }, play, loop, h('div', { class: 'tl-now' }, label, sum)),
      h('div', { class: 'tl-options' }, all.length > 1 && camera, range, part, days, step, speed, ownDates, ownHours),
      fastLine,
      h('div', { class: 'tl-foot' }, skip, all.some(c => can('control', c.id)) && h('button', { type: 'button', class: 'btn plain', onclick: begin }, icon('timelapse'), t('fast') + '…')),
    ],
    onClose: () => { closed = true; clearTimeout(timer); clearInterval(grow); loaded.clear(); },
  });
  dialog.addEventListener('keydown', e => { if (e.key === ' ' && !e.target.matches('select, button, input[type=date]')) { e.preventDefault(); run(!playing); } });
  await choose();
});

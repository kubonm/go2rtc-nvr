// The pictures of a timelapse: which of them to show, and how to paint those of
// one or more cameras as one frame.
import { api, attempt, cameraPath, clock, clockShort, h, url } from './util.js';
import { t } from './i18n.js';
import { select } from './dialogs.js';

/** Names of pictures are 2026-12-24T10, 2026-12-24T10-30 between the hours, or 2026-12-24T10-30-05 of a fast one. */
export const time = name => {
  const [hour, minute = '00', second = '00'] = name.slice(11).split('-');
  return new Date(`${name.slice(0, 10)}T${hour}:${minute}:${second}`).getTime();
};
/** Seconds are shown only where pictures are seconds apart. */
export const clockOf = name => (name.length > 16 ? clock : clockShort)(time(name));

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

const PATIENCE = 30e3;
/** Does something with a video and waits for the event that tells it is done. stop() gives up. */
export function until(video, event, begin) {
  let stop;
  const done = new Promise((resolve, reject) => {
    const end = finish => () => { clearTimeout(timer); video.removeEventListener(event, good); video.removeEventListener('error', stop); finish(); };
    const good = end(resolve);
    stop = end(() => reject(new Error(event)));
    const timer = setTimeout(stop, PATIENCE);
    video.addEventListener(event, good);
    video.addEventListener('error', stop);
    begin();
  });
  return { done, stop };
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
      image.src = url(cameraPath(cam.id, `/${this.path}/${own}.jpg`));
      return image.decode().then(() => image, () => null); // removed meanwhile
    }));
  }

  cols = 0; // of more cameras, 0 = about as many as rows
  get columns() { return this.cams.length === 1 ? 1 : this.cols || Math.ceil(Math.sqrt(this.cams.length)); }

  /** The same pictures for somebody who needs them longer than this one is open. */
  fork() { return this; }

  /** Images that nobody needs any more, and all of them. */
  release() {}
  close() {}

  /** Size of the whole picture; several cameras have 640 × 360 each. */
  size(images) {
    const n = this.cams.length, [image] = images.filter(Boolean), cols = this.columns;
    if (n === 1) return { width: image?.width || 1280, height: image?.height || 720, cols };
    return { width: cols * 640, height: Math.ceil(n / cols) * 360, cols };
  }

  /**
   * Paints them on a canvas of any size, with their time when stamp is set. Of the pictures
   * that come after them, a part (0 to 1) can already be seen.
   */
  paint(canvas, images, cols, stamp, after, part = 0) {
    const g = canvas.getContext('2d'), rows = Math.ceil(this.cams.length / cols), W = canvas.width / cols, H = canvas.height / rows;
    g.fillStyle = '#000';
    g.fillRect(0, 0, canvas.width, canvas.height);
    g.imageSmoothingQuality = 'high';
    const put = (image, i) => {
      if (!image) return;
      const scale = Math.min(W / image.width, H / image.height), w = image.width * scale, tall = image.height * scale;
      g.drawImage(image, (i % cols) * W + (W - w) / 2, Math.floor(i / cols) * H + (H - tall) / 2, w, tall);
    };
    images.forEach(put);
    if (after && part > 0) {
      g.globalAlpha = part;
      after.forEach(put);
      g.globalAlpha = 1;
    }
    if (this.cams.length > 1) this.cams.forEach((cam, i) => tag(g, cam.name, (i % cols) * W, Math.floor(i / cols) * H, H, false));
    if (stamp) tag(g, stamp, 0, canvas.height, canvas.height, true);
  }
}

const DARK = 30; // of 255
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

/** The picture closest to the hour of the day, or null. */
export function closest(names, day, hour) {
  const [y, m, d] = day.split('-').map(Number), at = new Date(y, m - 1, d, hour).getTime();
  let best = null;
  for (const name of names) if (!best || Math.abs(time(name) - at) < Math.abs(time(best) - at)) best = name;
  return best;
}

/** Asks for the usual pictures of a camera only once: read(cameraId) resolves to their names. */
export function pictureNames() {
  const known = new Map();
  return async id => {
    if (!known.has(id)) known.set(id, (await api.get(cameraPath(id, '/timelapse'))).pictures);
    return known.get(id);
  };
}

/**
 * The camera and the hour of the day that pictures are chosen by. onNames gets the
 * pictures of the camera, after load() and whenever another one is chosen.
 */
export function chooser(cams, id, { onNames, onHour }) {
  const read = pictureNames(), props = key => ({ class: 'field-box', title: t(key), 'aria-label': t(key) });
  let turn = 0;
  const load = async () => {
    const mine = ++turn, found = await read(camera.value);
    if (mine === turn) onNames(found); // otherwise another camera was chosen meanwhile
  };
  const camera = select(cams.map(c => [c.id, c.name]), id, { ...props('camera'), onchange: () => attempt(load) });
  const hour = select(Array.from({ length: 24 }, (_, n) => [String(n), t('tl_at', { time: `${n}:00` })]), '12', { ...props('tl_hour'), onchange: onHour });
  return { camera, hour, load };
}

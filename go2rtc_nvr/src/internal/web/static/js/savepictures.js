// Makes a video or a GIF of pictures: those of a timelapse, and a section of the recordings.
// The browser does it in the background, so the NVR only hands over the pictures.
import { h } from './util.js';
import { lang, t } from './i18n.js';
import { clockOf, time } from './frames.js';
import { gifFrame, makeGif } from './gif.js';
import { makeVideo } from './video.js';
import { addJob } from './jobs.js';

const AHEAD = 4;
export const TOO_LARGE = 400 * 2 ** 20;
/** What the file is called after: the camera, or the NVR for more of them. */
export const owner = cams => (cams.length === 1 ? cams[0].id : 'nvr');
export const label = name => `${new Date(time(name)).toLocaleDateString(lang())} ${clockOf(name)}`;
/** How many frames a picture gets when the pictures melt into each other. The eye does not see it in fast ones. */
export const between = (fps, target = 24) => Math.ceil(target / fps);

/** The sizes to choose from, for the images of all cameras. The encoder of videos wants even numbers. */
export function sizesOf(frames, images) {
  const { width, height } = frames.size(images);
  return [1, 2 / 3, 3 / 8].map(k => [Math.round(width * k / 2) * 2, Math.round(height * k / 2) * 2]);
}
export function canvasOf([width, height], kind) {
  const canvas = h('canvas', { width, height });
  canvas.getContext('2d', { willReadFrequently: kind === 'gif' });
  return canvas;
}
/** Paints images of a moment with their date, if wanted. */
export const paint = (frames, canvas, images, name, dated, after, part) => frames.paint(canvas, images, frames.columns, dated && label(name), after, part);

/** About how large a GIF of n pictures will be, measured on one of them. */
export function weigh({ frames, images, name, size, dated, n }) {
  const canvas = canvasOf(size, 'gif');
  paint(frames, canvas, images, name, dated);
  return n * gifFrame(canvas.getContext('2d').getImageData(0, 0, ...size), 10).reduce((sum, part) => sum + part.length, 0);
}

/**
 * Makes the file of the pictures in names and saves it as name. kind is video or gif, fps pictures a second,
 * parts how many frames each gets, dark(images) says which to leave out. frames may be closed meanwhile.
 */
export function savePictures({ title, frames: given, names, fps, name, kind, size, dated, parts = 1, dark = () => false }) {
  const frames = given.fork();
  addJob({ title, name, cams: [...frames.cams], run: async job => {
    try {
      return await write({ job, frames, names, fps, make: kind === 'gif' ? makeGif : makeVideo, canvas: canvasOf(size, kind), dated, parts, dark });
    } finally {
      if (frames !== given) frames.close();
    }
  } });
}

async function write({ job, frames, names, fps, make, canvas, dated, parts, dark }) {
  let painted = 0, held = null; // the picture that can be seen, {i, images, after}
  const next = new Map(); // the pictures after the current one load meanwhile
  const load = i => {
    if (i < names.length && !next.has(i)) next.set(i, frames.load(names[i], true));
    return next.get(i);
  };
  /** The first picture from i on that is not left out: {i, images}. */
  const find = async i => {
    for (; i < names.length && !job.stopped; i++) {
      for (let n = 1; n <= AHEAD; n++) load(i + n);
      const images = await load(i);
      next.delete(i);
      if (images.some(Boolean) && !dark(images)) return { i, images };
      frames.release(images);
    }
    return null;
  };
  const draw = async frame => {
    const i = Math.floor(frame / parts), part = frame % parts;
    if (!part) {
      if (!held) held = await find(i);
      else if (held.after && held.i < i) { frames.release(held.images); held = held.after; }
      if (held?.i === i) { held.after = await find(i + 1); painted++; }
    }
    if (held?.i !== i) return false; // left out
    paint(frames, canvas, held.images, names[i], dated, held.after?.images, part / parts);
    return true;
  };
  const progress = frame => {
    const n = Math.ceil(frame / parts);
    job.progress(n / names.length, t('tl_saving', { n, all: names.length }));
  };
  progress(0);
  const file = await make({ canvas, count: names.length * parts, fps: fps * parts, draw, progress, stopped: () => job.stopped });
  if (!painted && !job.stopped) throw new Error(t('tl_nothing'));
  return file;
}

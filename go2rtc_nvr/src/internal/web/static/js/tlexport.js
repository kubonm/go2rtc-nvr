// Saves the chosen pictures of a timelapse as a video, a GIF or one picture. The
// browser makes the file, so the NVR only hands over the pictures.
import { attempt, bytes, dayKey, duration, h, pref, saveBlob, stamp, toast } from './util.js';
import { lang, t } from './i18n.js';
import { field, openDialog, select, toggle } from './dialogs.js';
import { clockOf, time } from './frames.js';
import { gifFrame, makeGif } from './gif.js';
import { makeVideo } from './video.js';

const AHEAD = 4, TOO_LARGE = 400 * 2 ** 20;
const label = name => `${new Date(time(name)).toLocaleDateString(lang())} ${clockOf(name)}`;
export const SPEEDS = [1, 2, 4, 10, 25, 50]; // pictures a second
/** How many frames a picture gets when the pictures melt into each other. The eye does not see it in fast ones. */
export const between = (fps, target = 24) => Math.ceil(target / fps);

/**
 * frames of timelapse.js, the names to save, the one on the screen and pictures a second. dark(images) says which
 * to leave out. copy(fps) is the address of a video that the NVR has ready.
 */
export const openExport = ({ frames, names, now, fps, dark = () => false, copy }) => attempt(async () => {
  const sample = await frames.load(now, true), { width, height, cols } = frames.size(sample);
  // The encoder of videos wants even numbers.
  const sizes = [1, 2 / 3, 3 / 8].map(k => [Math.round(width * k / 2) * 2, Math.round(height * k / 2) * 2]);
  const kinds = [...(frames.failed ? [] : [...(names.length > 1 ? ['video', 'gif'] : []), 'jpg']), ...(copy ? ['copy'] : [])], last = pref.get('tl.save', {});
  const kind = select(kinds.map(k => [k, t('tl_as_' + k)]), kinds.includes(last.kind) ? last.kind : kinds[0]);
  const size = select(sizes.map(([w, tall], i) => [i, `${w} × ${tall}`]), 0);
  const speed = select(SPEEDS.map(n => [n, t('tl_per_second', { n })]), fps);
  const dated = toggle(t('tl_stamp'), { checked: last.dated ?? true });
  const smooth = toggle(t('tl_smooth'), { checked: pref.get('tl.smooth', false) });
  /** A GIF would grow too much with as many frames as a video. */
  const parts = () => (smooth.firstChild.checked && kind.value !== 'jpg' ? between(speed.value, kind.value === 'gif' ? 12 : 24) : 1);
  const pace = field(t('tl_speed'), speed), large = field(t('tl_size'), size), hint = h('p', { class: 'muted', role: 'status' });
  // A GIF is many times larger than a video of the same size.
  const suits = () => { size.value = last['size_' + kind.value] ?? (kind.value === 'gif' ? 2 : 0); };

  const canvasFor = () => {
    const [w, tall] = sizes[size.value], canvas = h('canvas', { width: w, height: tall });
    canvas.getContext('2d', { willReadFrequently: kind.value === 'gif' });
    return canvas;
  };
  const paint = (canvas, images, name, after, part) => frames.paint(canvas, images, cols, dated.firstChild.checked && label(name), after, part);

  let dialog;
  const check = () => {
    pace.hidden = kind.value === 'jpg';
    smooth.hidden = pace.hidden || kind.value === 'copy';
    large.hidden = dated.hidden = kind.value === 'copy';
    let tooLarge = false;
    if (kind.value === 'jpg') hint.textContent = label(now);
    else if (kind.value === 'copy') hint.textContent = `${t('tl_copy_hint')} ${t('tl_about', { size: bytes(frames.found.size_bytes) })}`;
    else {
      const about = [t('tl_sum', { n: names.length, time: duration(names.length / speed.value) })];
      if (kind.value === 'gif') { // measured on the picture that is on the screen
        const canvas = canvasFor();
        paint(canvas, sample, now);
        const all = names.length * parts() * gifFrame(canvas.getContext('2d').getImageData(0, 0, canvas.width, canvas.height), 10).reduce((sum, part) => sum + part.length, 0);
        tooLarge = all > TOO_LARGE;
        about.push(t(tooLarge ? 'tl_too_large' : 'tl_about', { size: bytes(all) }));
      }
      hint.textContent = about.join(' · ');
    }
    const ok = dialog?.querySelector('footer [type=submit]');
    if (ok) ok.disabled = tooLarge;
  };
  kind.onchange = () => { suits(); check(); };
  size.onchange = speed.onchange = dated.onchange = smooth.onchange = check;
  suits();
  check();
  dialog = openDialog({
    title: t('tl_save'), submit: t('save'), cls: 'confirm',
    body: h('div', { class: 'form' }, field(t('tl_format'), kind), large, pace, h('div', { class: 'full' }, dated, smooth, hint)),
    onSubmit: () => {
      pref.set('tl.save', { ...last, kind: kind.value, dated: dated.firstChild.checked, ['size_' + kind.value]: Number(size.value) });
      if (kind.value === 'copy') return void h('a', { href: copy(Number(speed.value)), download: '' }).click();
      const canvas = canvasFor(), id = frames.cams.length === 1 ? frames.cams[0].id : 'nvr';
      if (kind.value === 'jpg') {
        paint(canvas, sample, now);
        canvas.toBlob(blob => { if (blob) saveBlob(blob, `${id}_${stamp(time(now))}.jpg`); }, 'image/jpeg', .92);
      } else {
        const make = kind.value === 'gif' ? makeGif : makeVideo;
        write({ frames, names, dark, canvas, paint, make, parts: parts(), fps: Number(speed.value), name: `${id}_${dayKey(time(names[0]))}_${dayKey(time(names.at(-1)))}` });
      }
    },
  });
  check();
});

/** Makes the file and shows how far it is. Closing the dialog stops it. Every picture gets as many frames as parts says. */
function write({ frames, names, dark, canvas, paint, make, parts, fps, name }) {
  const bar = h('i', { style: '--c:var(--primary-color)' }), state = h('p', { class: 'muted' });
  let closed = false, painted = 0, held = null; // the picture that can be seen, {i, images, after}
  const next = new Map(); // the pictures after the current one load meanwhile
  const load = i => {
    if (i < names.length && !next.has(i)) next.set(i, frames.load(names[i], true));
    return next.get(i);
  };
  /** The first picture from i on that is not left out: {i, images}. */
  const find = async i => {
    for (; i < names.length && !closed; i++) {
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
    paint(canvas, held.images, names[i], held.after?.images, part / parts);
    return true;
  };
  const progress = frame => {
    const n = Math.ceil(frame / parts);
    bar.style.width = `${n / names.length * 100}%`;
    state.textContent = t('tl_saving', { n, all: names.length });
  };
  progress(0);
  const dialog = openDialog({ title: t('tl_save'), cls: 'confirm', body: [h('div', { class: 'bar' }, bar), state], onClose: () => { closed = true; } });
  attempt(async () => {
    const file = await make({ canvas, count: names.length * parts, fps: fps * parts, draw, progress, stopped: () => closed });
    if (!painted && !closed) toast(t('tl_nothing'), true);
    else if (file) { saveBlob(file.blob, `${name}.${file.ext}`); toast(t('tl_saved', { size: bytes(file.blob.size) })); }
    else if (!closed) toast(t('tl_cannot'), true);
  }).finally(() => dialog.close());
}

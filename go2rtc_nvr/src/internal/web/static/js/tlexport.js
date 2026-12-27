// Saves the chosen pictures of a timelapse as a video, a GIF or one picture. The
// browser makes the file, so the NVR only hands over the pictures.
import { attempt, bytes, clock, clockShort, dayKey, duration, h, pref, saveBlob, stamp, toast } from './util.js';
import { lang, t } from './i18n.js';
import { field, openDialog, select, toggle } from './dialogs.js';
import { gifFrame, makeGif } from './gif.js';
import { makeVideo } from './video.js';

const AHEAD = 4, TOO_LARGE = 400 * 2 ** 20;
/** Names of pictures are 2026-12-24T10, 2026-12-24T10-30 between the hours, or 2026-12-24T10-30-05 of a fast one. */
export const time = name => {
  const [hour, minute = '00', second = '00'] = name.slice(11).split('-');
  return new Date(`${name.slice(0, 10)}T${hour}:${minute}:${second}`).getTime();
};
/** Seconds are shown only where pictures are seconds apart. */
export const clockOf = name => (name.length > 16 ? clock : clockShort)(time(name));
const label = name => `${new Date(time(name)).toLocaleDateString(lang())} ${clockOf(name)}`;
export const SPEEDS = [1, 2, 4, 10, 25, 50]; // pictures a second

/** frames of timelapse.js, the names to save, the one on the screen and pictures a second. dark(images) says which to leave out. */
export const openExport = ({ frames, names, now, fps, dark = () => false }) => attempt(async () => {
  const sample = await frames.load(now), { width, height, cols } = frames.size(sample);
  // The encoder of videos wants even numbers.
  const sizes = [1, 2 / 3, 3 / 8].map(k => [Math.round(width * k / 2) * 2, Math.round(height * k / 2) * 2]);
  const kinds = [...(names.length > 1 ? ['video', 'gif'] : []), 'jpg'], last = pref.get('tl.save', {});
  const kind = select(kinds.map(k => [k, t('tl_as_' + k)]), kinds.includes(last.kind) ? last.kind : kinds[0]);
  const size = select(sizes.map(([w, tall], i) => [i, `${w} × ${tall}`]), 0);
  const speed = select(SPEEDS.map(n => [n, t('tl_per_second', { n })]), fps);
  const dated = toggle(t('tl_stamp'), { checked: last.dated ?? true });
  const pace = field(t('tl_speed'), speed), hint = h('p', { class: 'muted', role: 'status' });
  // A GIF is many times larger than a video of the same size.
  const suits = () => { size.value = last['size_' + kind.value] ?? (kind.value === 'gif' ? 2 : 0); };

  const canvasFor = () => {
    const [w, tall] = sizes[size.value], canvas = h('canvas', { width: w, height: tall });
    canvas.getContext('2d', { willReadFrequently: kind.value === 'gif' });
    return canvas;
  };
  const paint = (canvas, images, name) => frames.paint(canvas, images, cols, dated.firstChild.checked && label(name));

  let dialog;
  const check = () => {
    pace.hidden = kind.value === 'jpg';
    let large = false;
    if (kind.value === 'jpg') hint.textContent = label(now);
    else {
      const parts = [t('tl_sum', { n: names.length, time: duration(names.length / speed.value) })];
      if (kind.value === 'gif') { // measured on the picture that is on the screen
        const canvas = canvasFor();
        paint(canvas, sample, now);
        const all = names.length * gifFrame(canvas.getContext('2d').getImageData(0, 0, canvas.width, canvas.height), 10).reduce((sum, part) => sum + part.length, 0);
        large = all > TOO_LARGE;
        parts.push(t(large ? 'tl_too_large' : 'tl_about', { size: bytes(all) }));
      }
      hint.textContent = parts.join(' · ');
    }
    const ok = dialog?.querySelector('footer [type=submit]');
    if (ok) ok.disabled = large;
  };
  kind.onchange = () => { suits(); check(); };
  size.onchange = speed.onchange = dated.onchange = check;
  suits();
  check();
  dialog = openDialog({
    title: t('tl_save'), submit: t('save'), cls: 'confirm',
    body: h('div', { class: 'form' }, field(t('tl_format'), kind), field(t('tl_size'), size), pace, h('div', { class: 'full' }, dated, hint)),
    onSubmit: () => {
      pref.set('tl.save', { ...last, kind: kind.value, dated: dated.firstChild.checked, ['size_' + kind.value]: Number(size.value) });
      const canvas = canvasFor(), id = frames.cams.length === 1 ? frames.cams[0].id : 'nvr';
      if (kind.value === 'jpg') {
        paint(canvas, sample, now);
        canvas.toBlob(blob => { if (blob) saveBlob(blob, `${id}_${stamp(time(now))}.jpg`); }, 'image/jpeg', .92);
      } else {
        const make = kind.value === 'gif' ? makeGif : makeVideo;
        write({ frames, names, dark, canvas, paint, make, fps: Number(speed.value), name: `${id}_${dayKey(time(names[0]))}_${dayKey(time(names.at(-1)))}` });
      }
    },
  });
  check();
});

/** Makes the file and shows how far it is. Closing the dialog stops it. */
function write({ frames, names, dark, canvas, paint, make, fps, name }) {
  const bar = h('i', { style: '--c:var(--primary-color)' }), state = h('p', { class: 'muted' });
  let closed = false, painted = 0;
  const next = new Map(); // the pictures after the current one load meanwhile
  const load = i => {
    if (i < names.length && !next.has(i)) next.set(i, frames.load(names[i]));
    return next.get(i);
  };
  const draw = async i => {
    for (let n = 1; n <= AHEAD; n++) load(i + n);
    const images = await load(i);
    next.delete(i);
    if (!images.some(Boolean) || dark(images)) return false; // left out
    paint(canvas, images, names[i]);
    painted++;
    return true;
  };
  const progress = n => { bar.style.width = `${n / names.length * 100}%`; state.textContent = t('tl_saving', { n, all: names.length }); };
  progress(0);
  const dialog = openDialog({ title: t('tl_save'), cls: 'confirm', body: [h('div', { class: 'bar' }, bar), state], onClose: () => { closed = true; } });
  attempt(async () => {
    const file = await make({ canvas, count: names.length, fps, draw, progress, stopped: () => closed });
    if (!painted && !closed) toast(t('tl_nothing'), true);
    else if (file) { saveBlob(file.blob, `${name}.${file.ext}`); toast(t('tl_saved', { size: bytes(file.blob.size) })); }
    else if (!closed) toast(t('tl_cannot'), true);
  }).finally(() => dialog.close());
}

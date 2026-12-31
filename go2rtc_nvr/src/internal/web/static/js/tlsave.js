// The window that saves a timelapse as a video, a GIF or one picture.
import { attempt, bytes, duration, h, pref, saveBlob, stamp } from './util.js';
import { t } from './i18n.js';
import { field, openDialog, select, toggle } from './dialogs.js';
import { time } from './frames.js';
import { openExports } from './exports.js';
import { between, canvasOf, label, owner, paint, savePictures, sizesOf, TOO_LARGE, weigh } from './savepictures.js';

export const SPEEDS = [1, 2, 4, 10, 25, 50]; // pictures a second

/**
 * frames of timelapse.js, the names to save, the one on the screen and pictures a second. name is that of the file,
 * dark(images) says which to leave out. copy(fps) is the address of a video that the NVR has ready.
 */
export const openSave = ({ frames, names, now, fps, name, dark, copy }) => attempt(async () => {
  const sample = await frames.load(now, true), sizes = sizesOf(frames, sample);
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
      if (kind.value === 'gif') {
        const all = weigh({ frames, images: sample, name: now, size: sizes[size.value], dated: dated.firstChild.checked, n: names.length * parts() });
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
      const stamped = dated.firstChild.checked;
      pref.set('tl.save', { ...last, kind: kind.value, dated: stamped, ['size_' + kind.value]: Number(size.value) });
      if (kind.value === 'copy') return void h('a', { href: copy(Number(speed.value)), download: '' }).click();
      if (kind.value === 'jpg') {
        const canvas = canvasOf(sizes[size.value]);
        paint(frames, canvas, sample, now, stamped);
        return void canvas.toBlob(blob => { if (blob) saveBlob(blob, `${owner(frames.cams)}_${stamp(time(now))}.jpg`); }, 'image/jpeg', .92);
      }
      savePictures({ title: `${t('timelapse')} · ${t('tl_as_' + kind.value)}`, frames, names, fps: Number(speed.value), name, kind: kind.value, size: sizes[size.value], dated: stamped, parts: parts(), dark });
      openExports();
    },
  });
  check();
});

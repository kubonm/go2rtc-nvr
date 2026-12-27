// The dialog that starts a fast timelapse: a picture every few seconds for some
// hours, of a storm or of building work. The NVR ends it by itself.
import { api, attempt, bytes, clockShort, dayName, h, pref, toast } from './util.js';
import { t } from './i18n.js';
import { field, openDialog, select } from './dialogs.js';

const EVERY = [5, 10, 20, 30, 60, 300], HOURS = [1, 2, 4, 8, 12, 24, 48, 72], PICTURE = 120 * 1024; // a usual one

/** Offers the cameras and starts at the given one; started(id, run) comes after. */
export function openFast({ cams, cam, started }) {
  const last = pref.get('tl.fast', {});
  const camera = select(cams.map(c => [c.id, c.name]), cams.some(c => c.id === cam) ? cam : cams[0].id);
  const every = select(EVERY.map(n => [n, n < 60 ? t('fast_seconds', { n }) : t('fast_minutes', { n: n / 60 })]), EVERY.includes(last.every) ? last.every : 10);
  const hours = select(HOURS.map(n => [n, t('fast_hours', { n })]), HOURS.includes(last.hours) ? last.hours : 4);
  const sum = h('p', { class: 'muted', role: 'status' });
  const check = () => {
    // The server allows 20 000 pictures.
    for (const option of hours.options) option.disabled = option.value * 3600 / every.value > 20000;
    if (hours.selectedOptions[0].disabled) hours.value = [...hours.options].filter(o => !o.disabled).at(-1).value;
    const n = Math.round(hours.value * 3600 / every.value), end = Date.now() + hours.value * 36e5;
    sum.textContent = t('fast_sum', { n, size: bytes(n * PICTURE), end: `${dayName(end)} ${clockShort(end)}` });
  };
  every.onchange = hours.onchange = check;
  check();
  openDialog({
    title: t('fast'), submit: t('fast_start'), cls: 'confirm',
    body: h('div', { class: 'form' }, cams.length > 1 && field(t('camera'), camera), field(t('fast_interval'), every), field(t('fast_length'), hours),
      h('div', { class: 'full' }, sum, h('p', { class: 'hint' }, t('fast_hint')))),
    onSubmit: () => attempt(async () => {
      let run;
      try {
        run = await api.post(`api/cameras/${encodeURIComponent(camera.value)}/fast`, { seconds: Number(every.value), minutes: hours.value * 60 });
      } catch (err) {
        if (err.status === 409) throw new Error(t('fast_busy'));
        throw err;
      }
      pref.set('tl.fast', { every: Number(every.value), hours: Number(hours.value) });
      toast(t('fast_started'));
      started(camera.value, run);
      return true;
    }).then(done => done === true),
  });
}

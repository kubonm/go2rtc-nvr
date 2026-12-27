// The dialogs that start and list fast timelapses: a picture every few seconds for some
// hours, of a storm or of building work, at once or later. The NVR ends it by itself.
import { addDays, api, attempt, bytes, clockShort, dayName, dayStart, h, icon, iconButton, pref, stamp, toast, url } from './util.js';
import { t } from './i18n.js';
import { can } from './state.js';
import { confirmDialog, field, openDialog, select } from './dialogs.js';

const EVERY = [5, 10, 20, 30, 60, 300], HOURS = [1, 2, 4, 8, 12, 24, 48, 72], PICTURE = 120 * 1024; // a usual one
const LATEST = 30 * 864e5; // the server does not plan further ahead

/** The beginning and the end, such as "Tomorrow 6:00". */
export const when = ms => `${dayStart(ms) === addDays(dayStart(Date.now()), 1) ? t('tomorrow') : dayName(ms)} ${clockShort(ms)}`;
const local = ms => stamp(ms, ':').slice(0, 16);

/** Offers the cameras and starts at the given one; started(id, run) comes after. */
export function openFast({ cams, cam, started }) {
  const last = pref.get('tl.fast', {});
  const camera = select(cams.map(c => [c.id, c.name]), cams.some(c => c.id === cam) ? cam : cams[0].id);
  const every = select(EVERY.map(n => [n, n < 60 ? t('fast_seconds', { n }) : t('fast_minutes', { n: n / 60 })]), EVERY.includes(last.every) ? last.every : 10);
  const hours = select(HOURS.map(n => [n, t('fast_hours', { n })]), HOURS.includes(last.hours) ? last.hours : 4);
  const later = select([['', t('fast_now')], ['later', t('fast_later')]], '');
  // Six o'clock in the morning is a guess: whoever plans one often waits for the sunrise.
  const morning = [0, 1].map(n => addDays(dayStart(Date.now()), n) + 6 * 36e5).find(ms => ms > Date.now());
  const start = h('input', { type: 'datetime-local', required: true, disabled: true, value: local(morning), min: local(Date.now()), max: local(Date.now() + LATEST) });
  const at = field(t('fast_begin'), start);
  const begin = () => (later.value && new Date(start.value).getTime()) || Date.now();
  const sum = h('p', { class: 'muted', role: 'status' });
  const check = () => {
    at.hidden = start.disabled = !later.value; // a disabled one is not checked
    // The server allows 20 000 pictures.
    for (const option of hours.options) option.disabled = option.value * 3600 / every.value > 20000;
    if (hours.selectedOptions[0].disabled) hours.value = [...hours.options].filter(o => !o.disabled).at(-1).value;
    const n = Math.round(hours.value * 3600 / every.value), end = begin() + hours.value * 36e5;
    sum.textContent = t('fast_sum', { n, size: bytes(n * PICTURE), end: when(end) });
  };
  every.onchange = hours.onchange = later.onchange = start.oninput = check;
  check();
  openDialog({
    title: t('fast'), submit: t('fast_start'), cls: 'confirm',
    body: h('div', { class: 'form' }, cams.length > 1 && field(t('camera'), camera), field(t('fast_interval'), every), field(t('fast_length'), hours), field(t('fast_begins'), later), at,
      h('div', { class: 'full' }, sum, h('p', { class: 'hint' }, t('fast_hint')))),
    onSubmit: () => attempt(async () => {
      let run;
      try {
        run = await api.post(`api/cameras/${encodeURIComponent(camera.value)}/fast`, { from: later.value ? new Date(start.value).toISOString() : undefined, seconds: Number(every.value), minutes: hours.value * 60 });
      } catch (err) {
        if (err.status === 409) throw new Error(t('fast_busy'));
        throw err;
      }
      pref.set('tl.fast', { every: Number(every.value), hours: Number(hours.value) });
      toast(run.planned ? t('fast_planned', { time: when(Date.parse(run.from)) }) : t('fast_started'));
      started(camera.value, run);
      return true;
    }).then(done => done === true),
  });
}

/**
 * Lists those of all cameras, finished or not. open(cam, id) shows one, total(run) is how many
 * pictures it will have, gone(cameraId, id) comes after one was deleted.
 */
export const openRuns = ({ cams, open, total, gone = () => {} }) => attempt(async () => {
  const names = new Map(cams.map(c => [c.id, c]));
  let runs = (await api.get('api/fast')).runs.filter(r => names.has(r.camera_id));
  const path = r => `api/cameras/${encodeURIComponent(r.camera_id)}/fast/${r.id}`;
  const box = h('div', { class: 'list bin runs' });
  const remove = r => attempt(async () => {
    if (!await confirmDialog(t('fast_delete'), t('fast_delete_text', { n: r.pictures }), t('delete'))) return;
    await api.del(path(r));
    runs = runs.filter(other => other !== r);
    draw();
    gone(r.camera_id, r.id);
  });
  const row = r => {
    const cam = names.get(r.camera_id);
    const state = r.running ? `${t('fast_on')} · ${r.pictures}/${total(r)}` : r.planned ? t('fast_waits') : `${t('fast_pictures', { n: r.pictures })} · ${bytes(r.bytes)}`;
    return h('div', { class: 'list-row' },
      h('button', { type: 'button', class: 'run', onclick: () => { dialog.close(); open(cam, r.id); } },
        h('span', { class: 'shot' }, r.picture ? h('img', { src: url(`${path(r)}/${r.picture}.jpg`), loading: 'lazy', alt: '' }) : icon('timelapse')),
        h('span', { class: 'list-main' }, h('strong', {}, cam.name), h('small', {}, `${when(Date.parse(r.from))} – ${clockShort(Date.parse(r.to))}`), h('small', { class: r.running ? 'on' : '' }, state))),
      !r.running && !r.planned && can('delete', cam.id) && iconButton('delete', t('delete'), () => remove(r)));
  };
  const draw = () => box.replaceChildren(...(runs.length ? runs.map(row) : [h('div', { class: 'empty' }, icon('timelapse'), h('p', {}, t('fast_none')))]));
  draw();
  const able = cams.filter(c => can('control', c.id));
  const dialog = openDialog({
    title: t('fast_all'), body: [box, able.length > 0 && h('div', { class: 'tl-foot' }, h('button', { type: 'button', class: 'btn tonal', onclick: () => {
      openFast({ cams: able, cam: able[0].id, started: (id, r) => { dialog.close(); open(names.get(id), r.id); } });
    } }, icon('plus'), t('fast') + '…'))],
  });
});

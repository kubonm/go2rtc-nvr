// Then and now: two pictures of the timelapse of one camera over each other,
// with an edge between them that can be moved.
import { api, attempt, clockShort, dateLong, dayKey, h, icon, url } from './util.js';
import { t } from './i18n.js';
import { openDialog, select } from './dialogs.js';
import { time } from './tlexport.js';

/** The picture closest to the hour of the day, or null. */
export function closest(names, day, hour) {
  const [y, m, d] = day.split('-').map(Number), at = new Date(y, m - 1, d, hour).getTime();
  let best = null;
  for (const name of names) if (!best || Math.abs(time(name) - at) < Math.abs(time(best) - at)) best = name;
  return best;
}

/** cams can be chosen from, id is the one to begin with. */
export const openCompare = (cams, id) => attempt(async () => {
  const known = new Map(); // camera id -> names of pictures
  const read = async cam => { if (!known.has(cam)) known.set(cam, (await api.get(`api/cameras/${encodeURIComponent(cam)}/timelapse`)).pictures); return known.get(cam); };
  let names = await read(id), turn = 0;

  const side = name => ({
    img: h('img', { class: name, alt: '', draggable: false }), label: h('span', { class: `cmp-label ${name}` }),
    date: h('input', { type: 'date', class: 'field-box', required: true, title: t('cmp_' + name), 'aria-label': t('cmp_' + name), onchange: () => show() }),
  });
  const then = side('then'), now = side('now');
  const camera = select(cams.map(c => [c.id, c.name]), id, { class: 'field-box', title: t('camera'), 'aria-label': t('camera'), onchange: () => attempt(async () => {
    const mine = ++turn, other = await read(camera.value);
    if (mine === turn) { names = other; begin(); }
  }) });
  const hour = select(Array.from({ length: 24 }, (_, n) => [String(n), t('tl_at', { time: `${n}:00` })]), '12', { class: 'field-box', title: t('tl_hour'), 'aria-label': t('tl_hour'), onchange: () => show() });
  const edge = h('input', { type: 'range', min: 0, max: 100, step: .5, value: 50, 'aria-label': t('cmp_edge'), oninput: () => move() });
  const box = h('div', { class: 'cmp' }, now.img, then.img, h('span', { class: 'cmp-edge' }, icon('compare')), then.label, now.label, edge);
  const note = h('p', { class: 'muted', hidden: true });
  const move = () => box.style.setProperty('--at', `${edge.value}%`);

  function show() {
    const both = [then, now].map(s => names.length && s.date.value ? closest(names, s.date.value, Number(hour.value)) : null);
    [then, now].forEach((s, i) => {
      const name = both[i];
      s.img.hidden = s.label.hidden = !name;
      if (!name) return;
      const src = url(`api/cameras/${encodeURIComponent(camera.value)}/timelapse/${name}.jpg`);
      if (s.img.getAttribute('src') !== src) s.img.src = src;
      s.label.textContent = `${dateLong(time(name))} ${clockShort(time(name))}`;
    });
    // There is nothing to compare in the first days.
    note.hidden = !!both[0] && both[0] !== both[1];
    note.textContent = t(both[0] ? 'cmp_same' : 'tl_none');
  }

  /** The oldest picture of the camera and the latest one. */
  function begin() {
    const days = names.length ? [names[0], names.at(-1)].map(name => dayKey(time(name))) : ['', ''];
    [then, now].forEach((s, i) => { s.date.value = days[i]; [s.date.min, s.date.max] = days; });
    show();
  }

  begin();
  move();
  openDialog({
    title: t('cmp'), subtitle: cams.length === 1 && cams[0].name, cls: 'timelapse',
    body: [box, note, h('div', { class: 'tl-options' }, cams.length > 1 && camera, hour), h('div', { class: 'cmp-dates' }, then.date, now.date)],
  });
});

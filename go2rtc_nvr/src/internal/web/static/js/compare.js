// Then and now: two pictures of the timelapse of one camera over each other,
// with an edge between them that can be moved.
import { attempt, cameraPath, clockShort, dateLong, dayKey, h, icon, url } from './util.js';
import { t } from './i18n.js';
import { openDialog } from './dialogs.js';
import { chooser, closest, time } from './frames.js';

/** cams can be chosen from, id is the one to begin with. */
export const openCompare = (cams, id) => attempt(async () => {
  let names = [];
  const side = name => ({
    img: h('img', { class: name, alt: '', draggable: false }), label: h('span', { class: `cmp-label ${name}` }),
    date: h('input', { type: 'date', class: 'field-box', required: true, title: t('cmp_' + name), 'aria-label': t('cmp_' + name), onchange: () => show() }),
  });
  const then = side('then'), now = side('now');
  const { camera, hour, load } = chooser(cams, id, { onNames: list => { names = list; begin(); }, onHour: () => show() });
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
      const src = url(cameraPath(camera.value, `/timelapse/${name}.jpg`));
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

  await load();
  move();
  openDialog({
    title: t('cmp'), subtitle: cams.length === 1 && cams[0].name, cls: 'timelapse',
    body: [box, note, h('div', { class: 'tl-options' }, cams.length > 1 && camera, hour), h('div', { class: 'cmp-dates' }, then.date, now.date)],
  });
});

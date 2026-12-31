// Which part of the picture of a camera gets in an export, and what nobody may recognize in it.
// An edit is {crop: {x, y, size}, covers: [{x, y, w, h}], shape}, all in parts of the picture from
// 0 to 1. The crop has the proportions of the picture, shape is its width by its height.
import { h, icon } from './util.js';
import { t } from './i18n.js';
import { openDialog } from './dialogs.js';

const MOST = 8, LEAST = .02; // enlarged, size of what is covered
const LOW = 320; // pixels, a small part is not made smaller than this
const clamp = (v, min = 0, max = 1) => Math.min(max, Math.max(min, v));

/** What is covered, in parts of the picture that is left. */
export function coversOf({ crop, covers = [] }) {
  const { x, y, size } = crop || { x: 0, y: 0, size: 1 };
  return covers.map(c => {
    const left = clamp((c.x - x) / size), top = clamp((c.y - y) / size);
    return { x: left, y: top, w: clamp((c.x + c.w - x) / size) - left, h: clamp((c.y + c.h - y) / size) - top };
  }).filter(c => c.w > 0 && c.h > 0);
}

/** A canvas with the picture (of the size width × height) as the edit wants it, at most "most" pixels wide. */
export function edited(source, width, height, edit, most = Infinity) {
  const { x, y, size } = edit?.crop || { x: 0, y: 0, size: 1 }, wide = Math.min(most, Math.max(width * size, Math.min(width, LOW)));
  const canvas = h('canvas', { width: Math.round(wide), height: Math.round(wide * height / width) }), g = canvas.getContext('2d');
  g.drawImage(source, x * width, y * height, size * width, size * height, 0, 0, canvas.width, canvas.height);
  for (const c of edit ? coversOf(edit) : []) cover(g, canvas, c);
  return canvas;
}

/** Leaves only a few large squares of a part, like the NVR in render/picture.go. */
function cover(g, { width, height }, c) {
  const x = Math.floor(c.x * width), y = Math.floor(c.y * height), w = Math.min(width - x, Math.ceil(c.w * width) + 1), tall = Math.min(height - y, Math.ceil(c.h * height) + 1);
  const side = Math.max(16, Math.min(w, tall) / 2), small = h('canvas', { width: Math.ceil(w / side), height: Math.ceil(tall / side) });
  small.getContext('2d').drawImage(g.canvas, x, y, w, tall, 0, 0, small.width, small.height);
  g.imageSmoothingEnabled = false;
  g.drawImage(small, 0, 0, small.width, small.height, x, y, w, tall);
  g.imageSmoothingEnabled = true;
}

/** An edit for the NVR: the picture of the camera is in the middle of w × tall pixels. */
export function editFor(edit, w, tall) {
  if (!edit) return { crop: null, covers: [] };
  const scale = Math.min(w / edit.shape, tall), iw = scale * edit.shape, x = (w - iw) / 2, y = (tall - scale) / 2;
  const span = (from, size, most) => { const a = clamp(Math.floor(from) - 2, 0, most - 1); return [a, Math.min(most, Math.ceil(from + size) + 2) - a]; };
  return {
    crop: edit.crop,
    covers: coversOf(edit).map(c => {
      const [left, cw] = span(x + c.x * iw, c.w * iw, w), [top, ch] = span(y + c.y * scale, c.h * scale, tall);
      return { x: left, y: top, w: cw, h: ch };
    }),
  };
}

/** Lets the user edit the picture of a camera, a canvas; done(edit) gets the result, or null for the whole picture. */
export function editPicture({ name, image, edit, done }) {
  let crop = edit?.crop ? { ...edit.crop } : { x: 0, y: 0, size: 1 }, covers = (edit?.covers || []).map(c => ({ ...c })), mode = 'crop';
  const picture = h('canvas', { width: image.width, height: image.height });
  picture.getContext('2d').drawImage(image, 0, 0);
  const frame = h('div', { class: 'edit-crop' }), box = h('div', { class: 'edit-box', tabindex: 0, role: 'group', 'aria-label': t('edit_picture') }, picture, frame);
  box.style.setProperty('--shape', image.width / image.height);
  const zoom = h('input', { type: 'range', min: 1, max: MOST, step: .1, value: 1 / crop.size, 'aria-label': t('edit_zoom') }), much = h('span');
  const row = h('label', { class: 'size-range' }, h('span', {}, t('edit_zoom')), zoom, much), hint = h('p', { class: 'muted' });
  const modes = h('div', { class: 'segmented', role: 'group', 'aria-label': t('edit_picture') }, ['crop', 'cover'].map(value => h('button', { type: 'button', value, onclick: () => { mode = value; draw(); } }, t('edit_' + value))));

  const at = (el, z) => Object.assign(el.style, { left: z.x * 100 + '%', top: z.y * 100 + '%', width: z.w * 100 + '%', height: z.h * 100 + '%' });
  const move = (x, y, size = crop.size) => { crop = { size, x: clamp(x, 0, 1 - size), y: clamp(y, 0, 1 - size) }; draw(); };
  function draw() {
    for (const button of modes.children) button.setAttribute('aria-pressed', String(button.value === mode));
    box.dataset.mode = mode;
    row.hidden = mode !== 'crop';
    hint.textContent = t(`edit_${mode}_hint`);
    much.textContent = crop.size === 1 ? t('edit_whole') : `${(1 / crop.size).toFixed(1)}×`;
    frame.hidden = crop.size === 1;
    at(frame, { x: crop.x, y: crop.y, w: crop.size, h: crop.size });
    for (const el of box.querySelectorAll('.edit-cover')) el.remove();
    box.append(...covers.map(c => {
      const el = h('div', { class: 'edit-cover' }, h('button', { type: 'button', title: t('delete'), 'aria-label': t('delete'), onclick: () => { covers = covers.filter(other => other !== c); draw(); } }, icon('close')));
      at(el, c);
      return el;
    }));
  }
  /** Changes the size around the middle of what is seen. */
  const resize = size => { size = clamp(size, 1 / MOST, 1); move(crop.x + (crop.size - size) / 2, crop.y + (crop.size - size) / 2, size > .99 ? 1 : size); };
  zoom.oninput = () => resize(1 / Number(zoom.value));
  const steps = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
  box.onkeydown = e => {
    if (e.target !== box || mode !== 'crop') return;
    if (steps[e.key]) move(crop.x + steps[e.key][0] * .02, crop.y + steps[e.key][1] * .02);
    else if (e.key === '+' || e.key === '-') { resize(crop.size * (e.key === '+' ? .9 : 1 / .9)); zoom.value = 1 / crop.size; }
    else return;
    e.preventDefault();
  };
  box.addEventListener('wheel', e => { if (mode === 'crop') { e.preventDefault(); resize(crop.size * 1.1 ** Math.sign(e.deltaY)); zoom.value = 1 / crop.size; } }, { passive: false });
  box.addEventListener('pointerdown', e => {
    if (e.target.closest('button') || e.button) return;
    e.preventDefault();
    box.focus({ preventScroll: true });
    const r = box.getBoundingClientRect(), where = ev => [clamp((ev.clientX - r.left) / r.width), clamp((ev.clientY - r.top) / r.height)];
    const [x0, y0] = where(e), begin = { ...crop };
    let drag;
    if (mode === 'crop') {
      if (crop.size === 1) return;
      // Outside of the frame, its middle jumps there first.
      if (x0 < crop.x || x0 > crop.x + crop.size || y0 < crop.y || y0 > crop.y + crop.size) { move(x0 - crop.size / 2, y0 - crop.size / 2); Object.assign(begin, crop); }
      drag = (x, y) => move(begin.x + x - x0, begin.y + y - y0);
    } else {
      const made = { x: x0, y: y0, w: 0, h: 0 };
      covers.push(made);
      drag = (x, y) => { Object.assign(made, { x: Math.min(x, x0), y: Math.min(y, y0), w: Math.abs(x - x0), h: Math.abs(y - y0) }); draw(); };
    }
    const go = ev => drag(...where(ev));
    box.setPointerCapture(e.pointerId);
    box.addEventListener('pointermove', go);
    box.addEventListener('lostpointercapture', () => { box.removeEventListener('pointermove', go); covers = covers.filter(c => c.w >= LEAST && c.h >= LEAST).slice(-50); draw(); }, { once: true });
  });
  draw();
  openDialog({
    title: t('edit_picture'), subtitle: name, submit: t('done'), cls: 'picture-edit', body: [modes, box, row, hint],
    extra: h('button', { type: 'button', class: 'btn plain', onclick: () => { crop = { x: 0, y: 0, size: 1 }; covers = []; zoom.value = 1; draw(); } }, t('edit_reset')),
    onSubmit: () => done(crop.size < 1 || covers.length ? { crop: crop.size < 1 ? crop : null, covers, shape: image.width / image.height } : null),
  });
}

// Editor of detection zones: rectangles in relative picture coordinates.
import { h, icon, url } from './util.js';
import { t } from './i18n.js';

/** Returns {el, value()}; draws into the given list of zones. */
export function zoneEditor(cameraId, initial) {
  let zones = (initial || []).map(z => ({ ...z }));
  const box = h('div', { class: 'zones' });
  const img = h('img', { alt: '', src: url(`api/cameras/${encodeURIComponent(cameraId)}/snapshot.jpg`) });
  img.onerror = () => { img.replaceWith(h('div', { class: 'empty' }, t('zones_no_image'))); };
  box.append(img);

  const place = (el, z) => Object.assign(el.style, { left: z.x * 100 + '%', top: z.y * 100 + '%', width: z.w * 100 + '%', height: z.h * 100 + '%' });
  const add = zone => {
    const el = h('div', { class: 'zone' }, h('button', {
      type: 'button', title: t('delete'), onclick: () => { zones = zones.filter(z => z !== zone); el.remove(); },
    }, icon('close')));
    place(el, zone);
    box.append(el);
    return el;
  };
  zones.forEach(add);

  const clamp = v => Math.min(1, Math.max(0, v));
  box.addEventListener('pointerdown', e => {
    if (e.target.closest('button') || e.button) return;
    e.preventDefault();
    const r = box.getBoundingClientRect();
    const at = ev => [clamp((ev.clientX - r.left) / r.width), clamp((ev.clientY - r.top) / r.height)];
    const [x0, y0] = at(e);
    const zone = { x: x0, y: y0, w: 0, h: 0 }, el = add(zone);
    const move = ev => {
      const [x, y] = at(ev);
      Object.assign(zone, { x: Math.min(x, x0), y: Math.min(y, y0), w: Math.abs(x - x0), h: Math.abs(y - y0) });
      place(el, zone);
    };
    const up = () => {
      box.removeEventListener('pointermove', move);
      if (zone.w < .02 || zone.h < .02) el.remove(); else zones.push(zone);
    };
    box.setPointerCapture(e.pointerId);
    box.addEventListener('pointermove', move);
    box.addEventListener('lostpointercapture', up, { once: true });
  });
  return { el: box, value: () => zones };
}

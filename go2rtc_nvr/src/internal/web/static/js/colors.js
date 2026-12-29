// Every camera has a colour of its own on the timeline and in the lists. The one
// from its settings, or the next free one. None of them looks like the colour of a
// kind of recording (red, blue), which is next to it on the timeline.
import { api, cameraPath, h, icon, toast } from './util.js';
import { inUse, loadCameras, state } from './state.js';
import { t } from './i18n.js';
import { openDialog } from './dialogs.js';

export const COLORS = ['#43a047', '#ec407a', '#4dd0e1', '#afb42b', '#8d6e63', '#90a4ae', '#00796b'];

/** Camera id -> colour. Choosing one for a camera leaves those of the others, unless one of them has it. */
function assign() {
  const all = inUse('live').map(c => state.available.find(x => x.id === c.id) || c);
  const out = new Map(all.filter(c => c.color).map(c => [c.id, c.color])), taken = new Set(out.values());
  const give = (c, color) => { out.set(c.id, color); taken.add(color); };
  all.forEach((c, i) => { const usual = COLORS[i % COLORS.length]; if (!out.has(c.id) && !taken.has(usual)) give(c, usual); });
  all.forEach((c, i) => { if (!out.has(c.id)) give(c, COLORS.find(color => !taken.has(color)) || COLORS[i % COLORS.length]); });
  return out;
}

export const colorOf = id => assign().get(id) || COLORS[0];
export const allColors = () => [...assign().values()];

/** The style of something that belongs to these cameras: a very light background, from one colour to the next. */
export function tint(ids) {
  const light = ids.map(id => `color-mix(in srgb, ${colorOf(id)} 10%, transparent)`);
  return `--tint: linear-gradient(90deg, ${[light[0], ...light].join(', ')})`;
}

/** A button that chooses a camera, tinted in its colour, or something else without an id. */
export const cameraChip = (label, on, onclick, id) => h('button', { type: 'button', class: id ? 'chip cam' : 'chip', style: id && `--c:${colorOf(id)}`, 'aria-pressed': String(on), onclick }, !id && on && icon('check'), label);

/** The choice of a colour for a camera: by itself, one of the usual ones or any other. */
export function colorChoice(cam) {
  const name = `color-${cam.id || 'new'}`, own = cam.color && !COLORS.includes(cam.color) ? cam.color : '';
  const option = (value, ...content) => h('label', { class: value ? 'chip swatch' : 'chip', style: value && `--c:${value}` },
    h('input', { type: 'radio', name, value, checked: value === (cam.color || ''), 'aria-label': value || t('auto') }), content);
  const other = h('input', { type: 'radio', name, value: own, checked: !!own, tabIndex: -1, 'aria-hidden': 'true' });
  const picker = h('input', { type: 'color', value: own || colorOf(cam.id), title: t('color_other'), 'aria-label': t('color_other') });
  const box = h('label', { class: 'chip swatch other', style: own && `--c:${own}` }, other, icon('palette'), picker);
  picker.oninput = () => {
    other.value = picker.value;
    other.checked = true;
    box.style.setProperty('--c', picker.value);
  };
  const el = h('div', { class: 'swatches', role: 'radiogroup', 'aria-label': `${t('cam_color')}: ${cam.name || ''}` }, option('', t('auto')), COLORS.map(value => option(value)), box);
  return { el, value: () => el.querySelector('input[type=radio]:checked').value };
}

/** The colours of all cameras in one place. */
export function openColors(onSaved) {
  const all = state.available.filter(c => c.enabled).map(cam => ({ cam, choice: colorChoice(cam) }));
  openDialog({
    title: t('colors'), submit: t('save'),
    body: [h('p', { class: 'muted', style: 'padding-bottom:8px' }, t('colors_hint')),
      ...all.map(({ cam, choice }) => h('div', {}, h('strong', {}, cam.name), choice.el))],
    onSubmit: async () => {
      for (const { cam, choice } of all) if (choice.value() !== (cam.color || '')) await api.put(cameraPath(cam.id), { color: choice.value() });
      await loadCameras();
      toast(t('saved'));
      await onSaved?.();
    },
  });
}

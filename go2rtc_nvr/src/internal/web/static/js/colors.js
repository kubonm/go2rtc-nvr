// Every camera has a colour of its own on the timeline and in the lists. The one
// from its settings, or the next free one. None of them looks like the colour of a
// kind of recording (red, blue), which is next to it on the timeline.
import { h, icon } from './util.js';
import { inUse, state } from './state.js';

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

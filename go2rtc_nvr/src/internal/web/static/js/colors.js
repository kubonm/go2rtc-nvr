// Every camera has a colour of its own on the timeline and in the lists. The one
// from its settings, or the next free one.
import { h } from './util.js';
import { inUse, state } from './state.js';

export const COLORS = ['#1e88e5', '#43a047', '#fb8c00', '#8e24aa', '#e53935', '#00acc1', '#c0a000', '#6d4c41'];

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

export const dot = id => h('span', { class: 'dot', style: `--c:${colorOf(id)}` });

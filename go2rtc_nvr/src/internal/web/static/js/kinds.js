// The filter by what a recording was started by, the same in the recordings and
// the events: all, or one of them.
import { h, icon, outdated } from './util.js';
import { t } from './i18n.js';
import { inUse, state } from './state.js';

const ORDER = ['motion', 'manual', 'continuous', 'tapo'];

/** Kinds that the recordings of these cameras have, of all that are shown without ids. */
export function kindsOf(ids = inUse('view').map(c => c.id)) {
  const found = new Set(state.recorded.filter(c => ids.includes(c.id)).flatMap(c => c.kinds || []));
  return ORDER.filter(kind => found.has(kind));
}

/** Draws the chips. With one kind there is nothing to choose from, except for the marks. */
export function drawKinds(box, chosen, ids, marks, pick) {
  const kinds = kindsOf(ids), some = kinds.length > 1 || kinds.includes(chosen) ? kinds : [];
  const names = ['', ...some, ...marks];
  box.hidden = names.length < 2;
  if (!outdated(box, names, chosen, t('all'))) return;
  box.replaceChildren(...names.map(name =>
    h('button', { type: 'button', class: `chip t-${name}`, 'aria-pressed': String(chosen === name), onclick: () => pick(name) },
      name === 'locked' ? icon('lock') : name === 'false_alarm' ? icon('false-alarm') : name && h('span', { class: 'dot' }), name ? t(name) : t('all'))));
}

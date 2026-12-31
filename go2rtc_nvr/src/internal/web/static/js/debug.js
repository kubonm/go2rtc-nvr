// The card that lets one computer of the own network read what was recorded and
// recognized, to look for mistakes. Of all there is it can change only wrong marks.
// Some taps on the version at the end of the settings open it, too.
import { api, attempt, dateShort, h, hideToast, icon, outdated, toast } from './util.js';
import { t } from './i18n.js';
import { button, section, toggle } from './dialogs.js';

const TAPS = 3, PAUSE = 1500; // ms between two taps
let taps = 0, last = 0;

/** Counts the taps on the version and opens the NVR for a computer that wants to ask. */
export async function tapVersion(onChange) {
  taps = Date.now() - last < PAUSE ? taps + 1 : 1;
  last = Date.now();
  if (taps < TAPS) return void toast(t('debug_taps', { n: TAPS - taps }), { ms: PAUSE });
  taps = 0;
  hideToast();
  await api.put('api/debug', { open: true });
  await onChange();
  const card = document.querySelector('#tab-settings .debugging');
  if (card) { card.open = true; card.scrollIntoView({ block: 'center' }); }
}

/** The card for administrators. onChange redraws the settings. */
export async function debugCard(onChange) {
  const now = await api.get('api/debug');
  const list = h('div', { class: 'list' });
  const save = body => attempt(async () => { await api.put('api/debug', body); await onChange(); });
  const row = (title, note, action) => h('div', { class: 'list-row' }, icon('search'), h('div', { class: 'list-main' }, h('strong', {}, title), h('small', {}, note)), action);
  // What it may do besides reading. It can be chosen before a computer is allowed, too.
  const may = ['frames', 'correct'].map(name => {
    const el = toggle(t('debug_' + name), { name, checked: now.address ? now[name] : true, onchange: () => { if (now.address) save({ may: chosen() }); } });
    return h('div', { class: 'full' }, el, h('small', { class: 'hint beside' }, t(`debug_${name}_hint`)));
  });
  const chosen = () => Object.fromEntries(may.map(el => { const { name, checked } = el.querySelector('input'); return [name, checked]; }));
  const more = h('div', { class: 'card-content form debug-may' }, may);
  const fill = ({ address, until, asked, open }) => {
    if (!outdated(list, address, until, asked, open)) return;
    more.hidden = !address && !open;
    const stop = button(t(address ? 'debug_stop' : 'cancel'), () => save({}), 'plain');
    list.replaceChildren(...[
      address && row(address, t('debug_until', { date: dateShort(Date.parse(until)) }), h('div', { class: 'setting-actions' }, button(t('debug_more'), () => save({ more: true }), 'plain'), stop)),
      ...asked.map(a => row(a.address, t('debug_code', { code: a.code }), button(t('debug_allow'), () => save({ code: a.code, may: chosen() }), 'plain'))),
      open && !asked.length && h('p', { class: 'card-content muted' }, t('debug_wait')),
      !address && h('div', { class: 'card-actions' }, open ? stop : button(t('debug_open'), () => save({ open: true }), 'plain')),
    ].filter(Boolean));
  };
  fill(now);
  const card = section('debug', 'search', t('debug'), now.address ? t('debug_on', { address: now.address }) : '', h('p', { class: 'card-content muted' }, t('debug_hint')), list, more);
  card.classList.add('debugging');
  if (now.open) card.update = () => api.get('api/debug').then(fill, () => {});
  return card;
}

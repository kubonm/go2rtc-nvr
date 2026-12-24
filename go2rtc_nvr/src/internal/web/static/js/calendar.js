// Month calendar that marks the days with recordings.
import { addDays, dayKey, dayStart, h, iconButton } from './util.js';
import { lang, t } from './i18n.js';
import { openPopover } from './menu.js';

/** dates: Set of YYYY-MM-DD with recordings. onPick gets the start of the day. */
export function openCalendar(anchor, { day, dates, onPick }) {
  const box = h('div', { class: 'calendar' });
  const today = dayStart(Date.now());
  let month = new Date(day);
  let close = () => {};

  const render = () => {
    const first = new Date(month.getFullYear(), month.getMonth(), 1);
    const last = new Date(month.getFullYear(), month.getMonth() + 1, 0);
    const offset = (first.getDay() + 6) % 7; // weeks start on Monday
    const move = n => () => { month = new Date(month.getFullYear(), month.getMonth() + n, 1); render(); };
    const next = iconButton('right', t('month_next'), move(1));
    next.disabled = last.getTime() >= today;
    const name = d => d.toLocaleDateString(lang(), { weekday: 'narrow' });
    const cells = Array.from({ length: 7 }, (_, i) => h('span', {}, name(new Date(2024, 0, 1 + i)))); // a Monday
    for (let i = 0; i < offset; i++) cells.push(h('i'));
    for (let ms = first.getTime(); ms <= last.getTime(); ms = addDays(ms, 1)) {
      cells.push(h('button', {
        type: 'button', disabled: ms > today,
        class: [ms === dayStart(day) && 'selected', ms === today && 'today', dates.has(dayKey(ms)) && 'has'].filter(Boolean).join(' '),
        onclick: () => { close(); onPick(ms); },
      }, new Date(ms).getDate()));
    }
    box.replaceChildren(
      h('header', {}, iconButton('left', t('month_prev'), move(-1)),
        h('strong', {}, first.toLocaleDateString(lang(), { month: 'long', year: 'numeric' })), next),
      h('div', { class: 'calendar-grid' }, cells));
  };
  render();
  close = openPopover(anchor, box);
}

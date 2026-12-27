// The dialog that goes to an exact moment of the recordings.
import { addDays, clockShort, dayKey, dayStart, h, toast } from './util.js';
import { t } from './i18n.js';
import { field, openDialog } from './dialogs.js';

/** Starts at the shown moment. go(ms) is awaited, false keeps the dialog open. */
export function openJump(ms, go) {
  const now = Date.now(), today = dayStart(now);
  const date = h('input', { type: 'date', required: true, value: dayKey(ms || now), max: dayKey(now) });
  const time = h('input', { type: 'time', required: true, value: clockShort(ms || now) });
  const days = [['today', today], ['yesterday', addDays(today, -1)]].map(([key, day]) =>
    h('button', { type: 'button', class: 'chip', onclick: () => { date.value = dayKey(day); mark(); } }, t(key)));
  const mark = () => days.forEach((chip, i) => chip.setAttribute('aria-pressed', String(date.value === dayKey(addDays(today, -i)))));
  date.oninput = mark;
  mark();
  const dialog = openDialog({
    title: t('jump'), submit: t('show'), cls: 'confirm',
    body: h('div', { class: 'form' }, h('div', { class: 'chips full' }, days), field(t('day'), date), field(t('jump_time'), time)),
    onSubmit: () => {
      const at = new Date(`${date.value}T${time.value}`).getTime();
      if (at > Date.now()) { toast(t('jump_future'), true); return false; }
      return go(at);
    },
  });
  // The time is what changes most often. On a phone it would open the keyboard at once.
  if (matchMedia('(hover: hover)').matches) time.focus();
  return dialog;
}

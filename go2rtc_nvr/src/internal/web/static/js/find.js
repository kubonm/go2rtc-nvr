// Finds a setting by its name: other cards are hidden, and the found lines stand out.
import { h, icon, plain, pref } from './util.js';
import { t } from './i18n.js';

/** Other words for what is in a card, which somebody may look for. */
const also = id => ({ record: t('also_record'), storage: t('also_storage'), notify: t('also_notify'), look: t('also_look'), recognition: t('also_recognition'), users: t('also_users'), backup: t('also_backup') }[id] || '');
const nameOf = card => card.querySelector('h2').textContent;
const LINES = '.setting, .field, .switch, .hint, .btn, .list strong, .takes, summary, p, li';

/** root holds the cards, see section() in dialogs.js. apply() has to be called after they were drawn again. */
export function finder(root) {
  const input = h('input', { type: 'search', placeholder: t('find_setting'), 'aria-label': t('find_setting'), oninput: () => apply() });
  const none = h('p', { class: 'empty', hidden: true }, t('find_none'));
  const opened = new Set(); // parts of cards that were opened by the search
  const el = h('div', { class: 'finder' }, h('label', { class: 'search' }, icon('search'), input), none);

  function apply() {
    const words = plain(input.value).split(/\s+/).filter(Boolean), found = words.length > 0;
    const matches = x => { const text = plain(x.textContent); return words.every(word => text.includes(word)); };
    const cards = [...root.querySelectorAll(':scope > .section')], was = new Set(pref.get('settings.open', ['cameras']));
    for (const line of root.querySelectorAll('.found')) line.classList.remove('found');
    if (!found && !root.classList.contains('finding')) return;
    root.classList.toggle('finding', found);
    let any = false;
    for (const part of opened) part.open = false;
    opened.clear();
    for (const card of cards) {
      const hit = found && (matches(card) || matches({ textContent: `${nameOf(card)} ${also(card.dataset.id)}` }));
      any ||= hit;
      card.hidden = found && !hit;
      card.open = found ? hit : was.has(card.dataset.id);
      if (!hit) continue;
      const lines = [...card.querySelectorAll(LINES)].filter(matches);
      for (const line of lines) {
        if (lines.some(x => x !== line && line.contains(x))) continue; // the smallest one
        line.classList.add('found');
        for (let part = line.parentElement.closest('details'); part && part !== card; part = part.parentElement.closest('details')) {
          if (!part.open) { part.open = true; opened.add(part); }
        }
      }
    }
    none.hidden = !found || any;
  }
  input.addEventListener('keydown', e => { if (e.key === 'Escape' && input.value) { e.stopPropagation(); input.value = ''; apply(); } });
  const cards = () => [...root.querySelectorAll(':scope > .section')];
  return {
    el, apply,
    find(query) { input.value = query; apply(); root.querySelector('.found')?.scrollIntoView({ block: 'center' }); },
    /** Everything that can be found, as {card, name, text}. */
    lines: () => cards().flatMap(card => [
      { card: nameOf(card), name: nameOf(card), text: `${nameOf(card)} ${also(card.dataset.id)}` },
      ...[...card.querySelectorAll('.setting, .field, .switch, .btn, .list strong')].map(line => ({ card: nameOf(card), name: (line.querySelector('span') || line).firstChild?.textContent || '', text: line.textContent })),
    ]),
  };
}

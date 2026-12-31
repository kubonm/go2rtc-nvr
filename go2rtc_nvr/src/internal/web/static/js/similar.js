// Clips with an animal that looks like the one in a clip, for example the same cat.
import { api, attempt, clipPath, clock, dateShort, dayName, dayStart, h, toast, toClip } from './util.js';
import { t } from './i18n.js';
import { state } from './state.js';
import { openDialog } from './dialogs.js';
import { shot } from './kinds.js';
import { tint } from './colors.js';

const openSimilar = clip => attempt(async () => {
  const list = (await api.get(clipPath(clip.id, '/similar'))).recordings.map(toClip);
  if (!list.length) return toast(t('similar_none'));
  const names = new Map(state.cameras.map(c => [c.id, c.name]));
  const when = ms => `${dayStart(ms) === dayStart(Date.now()) ? dayName(ms) : dateShort(ms)} ${clock(ms)}`;
  const dialog = openDialog({
    title: t('similar'), subtitle: t('clips_n', { n: list.length }),
    body: [h('p', { class: 'muted' }, t('similar_hint')), h('div', { class: 'similar' }, list.map(c => h('button', {
      type: 'button', class: 'clip-card tinted', style: tint([c.camera_id]),
      onclick: () => { dialog.close(); document.dispatchEvent(new CustomEvent('watch', { detail: { ids: [c.camera_id], ms: c.start } })); },
    }, shot([c]), h('span', { class: 'text' }, h('span', { class: 'name' }, names.get(c.camera_id) || c.camera_name), h('span', { class: 'row' }, when(c.start))))))],
  });
});

/** The item of the menu of a clip. */
export const similarItem = clip => !!clip?.things?.includes('animal') && { icon: 'search', label: t('similar') + '…', run: () => openSimilar(clip) };

// The order in which all users see the cameras, in the live view and in playback.
import { api, attempt, h, icon, toast } from './util.js';
import { t } from './i18n.js';
import { loadCameras, state } from './state.js';
import { openDialog } from './dialogs.js';

export function openOrder() {
  // Cameras that are off always come last, so only the others are sorted.
  const on = state.cameras.filter(c => c.enabled), off = state.cameras.filter(c => !c.enabled);
  const list = h('div', { class: 'list sortable' });
  let dragged = null;

  const row = cam => {
    const el = h('div', { class: 'list-row', data: { id: cam.id } },
      h('button', {
        type: 'button', class: 'icon-btn grip', title: t('order_grip'), 'aria-label': `${t('order_grip')}: ${cam.name}`,
        onkeydown: e => {
          const other = { ArrowUp: el.previousElementSibling, ArrowDown: el.nextElementSibling }[e.key];
          if (!e.key.startsWith('Arrow')) return;
          e.preventDefault();
          // The other row moves, this one would lose the focus.
          if (other) e.key === 'ArrowUp' ? el.after(other) : el.before(other);
        },
      }, icon('grip')),
      h('div', { class: 'list-main' }, h('strong', {}, cam.name), h('small', {}, cam.stream)));
    return el;
  };
  list.append(...on.map(row));

  list.onpointerdown = e => {
    if (e.button || !e.target.closest('.grip')) return;
    dragged = e.target.closest('.list-row');
    dragged.classList.add('dragged');
    list.setPointerCapture(e.pointerId);
  };
  list.onpointermove = e => {
    if (!dragged) return;
    const middle = el => { const r = el.getBoundingClientRect(); return r.top + r.height / 2; };
    for (let other; (other = dragged.previousElementSibling) && e.clientY < middle(other);) dragged.after(other);
    for (let other; (other = dragged.nextElementSibling) && e.clientY > middle(other);) dragged.before(other);
  };
  list.onpointerup = list.onpointercancel = () => {
    dragged?.classList.remove('dragged');
    dragged = null;
  };

  const byName = () => list.append(...[...list.children].sort((a, b) => a.textContent.localeCompare(b.textContent, undefined, { numeric: true })));
  openDialog({
    title: t('order'), submit: t('save'),
    extra: h('button', { type: 'button', class: 'btn plain', onclick: byName }, t('order_name')),
    body: [h('p', { class: 'muted', style: 'padding-bottom:8px' }, t('order_hint')), list],
    onSubmit: () => attempt(async () => {
      await api.post('api/cameras/order', { ids: [...[...list.children].map(el => el.dataset.id), ...off.map(c => c.id)] });
      await loadCameras();
      toast(t('saved'));
      return true;
    }).then(done => done === true),
  });
}

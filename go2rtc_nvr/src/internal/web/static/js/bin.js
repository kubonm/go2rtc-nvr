// Deleting recordings. They wait in a bin of the NVR for a day, so it takes no
// question, and one tap brings them back.
import { api, attempt, bytes, clock, dateShort, dayName, dayStart, h, hideToast, icon, iconButton, thumbURL, toast, toClip } from './util.js';
import { t } from './i18n.js';
import { can, state } from './state.js';
import { clips } from './clips.js';
import { buzz } from './haptic.js';
import { confirmDialog, openDialog } from './dialogs.js';

const KEEPS = 24 * 3600e3, UNDO_MS = 8000;
const tell = (name, ids) => document.dispatchEvent(new CustomEvent(name, { detail: ids }));

/** Moves clips to the bin; locked ones stay, also those a list knows by itself. "before" is called with those that go. */
export const deleteClips = (all, before = () => {}, kept = []) => attempt(async () => {
  const ids = all.filter(id => !clips.get(id)?.locked && !kept.includes(id)), locked = all.length - ids.length;
  if (!ids.length) return toast(t('is_locked'), true);
  buzz();
  before(ids);
  const res = await api.post('api/recordings/bulk-delete', { ids });
  if (res.deleted === ids.length) tell('deleted', ids);
  else document.dispatchEvent(new Event('recordings')); // the rest has to be found out
  if (res.error) return toast(res.error, true);
  const text = [res.deleted === 1 ? t('deleted_one') : t('deleted_n', { n: res.deleted }), locked && t('locked_kept', { n: locked })].filter(Boolean).join(' · ');
  toast(text, { ms: UNDO_MS, action: { label: t('undo'), run: () => attempt(() => restore(ids)) } });
});

export async function restore(ids) {
  const res = await api.post('api/bin/restore', { ids });
  tell('restored', ids);
  if (res.error) toast(res.error, true);
  else toast(t('restored_n', { n: res.restored }));
}

export const openBin = () => attempt(async () => {
  let list = (await api.get('api/bin')).recordings.map(toClip);
  if (!list.length) return toast(t('bin_empty'));
  hideToast(); // its button would change the list behind the dialog
  const names = new Map(state.cameras.map(c => [c.id, c.name]));
  const box = h('div', { class: 'list bin' }), size = h('small', { class: 'muted' });
  const bring = ids => attempt(async () => {
    await restore(ids);
    list = list.filter(c => !ids.includes(c.id));
    if (list.length) draw(); else dialog.close();
  });
  const when = ms => `${dayStart(ms) === dayStart(Date.now()) ? dayName(ms) : dateShort(ms)} ${clock(ms)}`;
  const draw = () => {
    size.textContent = `${t('clips_n', { n: list.length })} · ${bytes(list.reduce((sum, c) => sum + c.size_bytes, 0))}`;
    box.replaceChildren(...list.map(clip => h('div', { class: 'list-row' },
      h('span', { class: 'shot' }, clip.has_thumb && h('img', { src: thumbURL(clip).replace('/recordings/', '/bin/'), loading: 'lazy', alt: '' })),
      h('div', { class: 'list-main' }, h('strong', {}, names.get(clip.camera_id) || clip.camera_name),
        h('small', {}, `${when(clip.start)} · ${t('bin_left', { n: Math.max(1, Math.ceil((Date.parse(clip.deleted_at) + KEEPS - Date.now()) / 3600e3)) })}`)),
      iconButton('undo', t('restore'), () => bring([clip.id])))));
  };
  draw();
  const dialog = openDialog({
    title: t('bin'), subtitle: size, submit: t('bin_clear'), danger: true,
    body: [h('p', { class: 'muted' }, t('bin_hint')), box],
    extra: h('button', { type: 'button', class: 'btn tonal', onclick: () => bring(list.map(c => c.id)) }, icon('undo'), t('restore_all')),
    onSubmit: () => attempt(async () => {
      if (!await confirmDialog(t('bin_clear'), t('bin_clear_text'))) return false;
      const res = await api.post('api/bin/empty');
      toast(t('bin_cleared', { size: bytes(res.freed_bytes) }));
      return true;
    }).then(done => done === true),
  });
});

export const binItem = () => can('delete') && { icon: 'delete', label: t('bin'), run: openBin };

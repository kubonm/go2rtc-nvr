// Recordings that the Home Assistant integration "Tapo: Cameras Control" copies
// from SD cards. Each folder is mapped to a camera of go2rtc for the live view.
import { api, attempt, bytes, clockShort, copyText, dateShort, h, icon, iconButton, toast } from './util.js';
import { t } from './i18n.js';
import { openMenu } from './menu.js';
import { state } from './state.js';
import { confirmDialog, field, openDialog, select, section } from './dialogs.js';

const button = (label, onclick, cls = '') => h('button', { type: 'button', class: 'btn ' + cls, onclick }, label);
const path = id => 'api/folders/' + encodeURIComponent(id);
const when = time => { const ms = Date.parse(time); return `${dateShort(ms)} ${clockShort(ms)}`; };
const base = dir => dir.split(/[\\/]/).filter(Boolean).pop() || dir;

const plain = text => text.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
const slug = text => plain(text).replace(/^camera\./, '').replace(/[^a-z0-9]+/g, '_').replace(/(_(hd|sd|mic|stream))+$/, '');
const COMMON = ['tapo', 'tb', 'camera', 'cam', 'kamera'];
const words = text => slug(text).split('_').filter(w => w.length > 1 && !COMMON.includes(w));

/**
 * The camera a folder belongs to, or '': the one whose stream has the same name,
 * else the one that shares most words with it.
 */
export function guessCamera(folder, cameras) {
  const same = cameras.find(c => slug(c.stream) === slug(folder));
  if (same) return same.id;
  const wanted = words(folder);
  let best = '', most = 0, tie = false;
  for (const cam of cameras) {
    const known = words(cam.stream), shared = wanted.filter(w => known.includes(w)).length;
    const score = shared / Math.max(1, new Set([...wanted, ...known]).size);
    if (score > most) [best, most, tie] = [cam.id, score, false];
    else if (score === most) tie = true;
  }
  return most >= .5 && !tie ? best : '';
}

/**
 * Cameras to choose from: those of the NVR and, marked as fresh, those that are
 * only in go2rtc so far. The name of the stream tells cameras in one room apart.
 */
async function choices(taken) {
  const { cameras } = await api.get('api/go2rtc/new').catch(() => ({ cameras: [] }));
  return [...state.available.filter(c => !taken.has(c.id)), ...cameras.map(c => ({ ...c, id: 'new:' + c.id, fresh: c }))];
}

const cameraSelect = (value, cameras) => select(
  [['', t('tapo_own')], ...cameras.map(c => [c.id, `${c.name} · ${c.stream.replace(/^camera\./, '')}`])],
  cameras.some(c => c.id === value) ? value : '');

/** The ID of the chosen camera. One that is only in go2rtc is added, for watching. */
async function chosen(cam, cameras) {
  const choice = cameras.find(c => c.id === cam.value);
  if (!choice?.fresh) return cam.value;
  const { fresh } = choice;
  const name = state.available.some(c => c.name === fresh.name) ? `${fresh.name} (Tapo)` : fresh.name;
  const { id } = await api.post('api/cameras', { ...fresh, name, enabled: true, motion_mode: 'live' });
  delete choice.fresh; // done, should a later step fail
  choice.id = id;
  cam.selectedOptions[0].value = id;
  return id;
}

/** Searches the folders and shows how it goes. Null when it was closed meanwhile. */
async function search(taken) {
  const count = h('p', { class: 'muted', role: 'status' }, t('tapo_searching'));
  let closed = false;
  const dialog = openDialog({ title: t('tapo_title'), body: h('div', { class: 'searching' }, h('div', { class: 'bar' }), count), onClose: () => { closed = true; } });
  const timer = setInterval(async () => {
    const { searched } = await api.get('api/folders/find').catch(() => ({}));
    if (searched) count.textContent = `${t('tapo_searching')} ${t('tapo_searched', { n: searched })}`;
  }, 700);
  try {
    const [{ found, complete }, cameras] = await Promise.all([api.post('api/folders/find'), choices(taken)]);
    return closed ? null : { found, complete, cameras };
  } finally {
    clearInterval(timer);
    if (!closed) dialog.close();
  }
}

/** The card for administrators. onChange redraws the settings. */
export async function tapoCard(onChange) {
  const { folders } = await api.get('api/folders');
  const taken = new Set(folders.map(f => f.id));

  const remove = folder => attempt(async () => {
    if (!await confirmDialog(t('tapo_remove'), t('tapo_remove_text', { name: folder.name }), t('tapo_remove'))) return;
    await api.del(path(folder.id));
    await onChange();
  });

  const edit = folder => attempt(async () => {
    const cameras = await choices(new Set([...taken].filter(id => id !== folder?.id)));
    const dir = h('input', { type: 'text', value: folder?.path || '/media/tapo_control/', required: true, autocomplete: 'off', spellcheck: false });
    const cam = cameraSelect(folder?.id || '', cameras);
    const name = h('input', { type: 'text', value: folder?.name || '', maxLength: 64, autocomplete: 'off', placeholder: base(folder?.path || '') });
    const named = field(t('name'), name);
    const describe = () => { named.hidden = !!cam.value; };
    cam.onchange = describe;
    describe();
    openDialog({
      title: folder?.name || t('tapo_add'), submit: t('save'),
      body: h('div', { class: 'form' },
        h('div', { class: 'full' }, field(t('tapo_path'), dir, t('tapo_path_hint'))),
        h('div', { class: 'full' }, field(t('tapo_camera'), cam, t('tapo_camera_hint'))), named),
      onSubmit: () => attempt(async () => {
        const own = folder && !state.available.some(c => c.id === folder.id) ? folder.id : '';
        const id = await chosen(cam, cameras);
        const body = { id: id || own, name: id ? '' : name.value, path: dir.value, child: folder?.child || '' };
        if (folder) await api.put(path(folder.id), body); else await api.post('api/folders', body);
        toast(t('saved'));
        await onChange();
        return true;
      }).then(done => done === true),
    });
  });

  /** Creates the folder that the integration wants to have before it saves to it. */
  const prepare = (nothing = false) => {
    const name = h('input', { type: 'text', required: true, maxLength: 64, autocomplete: 'off', spellcheck: false, placeholder: 'garden' });
    const made = h('div', { class: 'list' });
    const dialog = openDialog({
      title: t('tapo_make'), submit: t('tapo_make_do'),
      extra: button(t('tapo_by_hand'), () => { dialog.close(); edit(null); }, 'plain'),
      body: [nothing && h('p', { style: 'padding-bottom:12px' }, t('tapo_none')),
        h('ol', { class: 'steps' }, [1, 2, 3].map(n => h('li', {}, t('tapo_step' + n)))),
        h('div', { style: 'padding-top:16px' }, field(t('tapo_make_name'), name, t('tapo_make_hint'))), made],
      onSubmit: () => attempt(async () => {
        const { path: dir } = await api.post('api/folders/make', { name: plain(name.value) });
        const copy = () => attempt(async () => { await copyText(dir); toast(t('tapo_copied')); });
        made.prepend(h('div', { class: 'list-row' }, icon('check'), h('button', { type: 'button', class: 'list-main', onclick: copy }, h('strong', {}, dir), h('small', {}, t('tapo_copy')))));
        name.value = '';
      }).then(() => false), // stays open for the next camera
    });
  };

  /** All folders that were found at once, each with the camera it probably belongs to. */
  const find = () => attempt(async () => {
    const result = await search(taken);
    if (!result) return;
    const { found, complete, cameras } = result;
    if (!found.length) return prepare(true);
    const used = new Set();
    const rows = found.map(f => {
      const guess = guessCamera(base(f.path), cameras.filter(c => !used.has(c.id)));
      if (guess) used.add(guess);
      const on = h('input', { type: 'checkbox', checked: true, 'aria-label': f.path });
      return { f, on, cam: cameraSelect(guess, cameras) };
    });
    openDialog({
      title: t('tapo_title'), submit: t('save'),
      body: [h('p', { class: 'muted', style: 'padding-bottom:16px' }, t('tapo_map_hint')), !complete && h('p', { class: 'hint' }, t('tapo_incomplete')),
        ...rows.map(({ f, on, cam }) => h('div', { class: 'tapo-row' },
          h('label', {}, on, h('span', {}, h('strong', {}, base(f.path)), h('small', {}, [f.path, f.child, f.clips ? t('clips_n', { n: f.clips }) : t('tapo_empty'), f.clips > 0 && when(f.newest)].filter(Boolean).join(' · ')))),
          field(t('tapo_camera'), cam)))],
      onSubmit: () => attempt(async () => {
        const picked = rows.filter(r => r.on.checked), cams = picked.map(r => r.cam.value).filter(Boolean);
        if (new Set(cams).size < cams.length) throw new Error(t('tapo_twice'));
        for (const { f, on, cam } of picked) {
          await api.post('api/folders', { id: await chosen(cam, cameras), path: f.path, child: f.child || '' });
          on.checked = false; // done, should a later one fail
          on.disabled = true;
        }
        toast(t('saved'));
        await onChange();
        return true;
      }).then(done => done === true),
    });
  });

  const row = f => {
    const more = iconButton('dots', t('more'), () => openMenu(more, [
      { icon: 'delete', label: t('tapo_remove'), danger: true, run: () => remove(f) },
    ]));
    const live = state.cameras.some(c => c.id === f.id);
    const text = f.error ? f.error : [f.clips ? t('clips_n', { n: f.clips }) : t('tapo_empty'), f.clips > 0 && bytes(f.bytes), f.clips > 0 && t('tapo_since', { time: when(f.oldest) }), !live && t('tapo_no_live')].filter(Boolean).join(' · ');
    return h('div', { class: 'list-row' + (f.error ? ' problem' : '') }, icon(f.error ? 'alert' : 'video'),
      h('button', { type: 'button', class: 'list-main', onclick: () => edit(f) }, h('strong', {}, f.name), h('small', {}, text), h('small', {}, f.path)), more);
  };
  const broken = folders.find(f => f.error);
  return section('tapo', 'video', t('tapo_title'), broken ? `${broken.name}: ${broken.error}` : folders.map(f => f.name).join(', ') || t('tapo_off'),
    h('p', { class: 'card-content muted' }, t('tapo_hint')),
    folders.length > 0 && h('div', { class: 'list' }, folders.map(row)),
    h('div', { class: 'card-actions' }, button(t('tapo_make') + '…', () => prepare(), 'plain'), button(t('tapo_find'), find, 'plain')));
}

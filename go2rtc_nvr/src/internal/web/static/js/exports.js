// The folder with exports in the NVR: videos and GIFs that are finished, to be played right
// here, and above them those that are still being made.
import { api, attempt, bytes, clockShort, dateShort, dayName, dayStart, h, icon, iconButton, url } from './util.js';
import { t } from './i18n.js';
import { confirmDialog, field, openDialog } from './dialogs.js';
import { openMenu, rightClick } from './menu.js';
import { forget, heard, jobsView } from './jobs.js';

const path = file => 'api/exports/' + encodeURIComponent(file.id);
const key = file => file.id + file.created;
const drawn = file => key(file) + file.title;
const isGIF = file => file.id.endsWith('.gif');
const when = ms => `${Date.now() - dayStart(ms) < 6 * 864e5 ? dayName(ms) : dateShort(ms)} ${clockShort(ms)}`;
const about = file => `${when(Date.parse(file.created))} · ${bytes(file.size_bytes)}`;
const link = file => h('a', { class: 'icon-btn', href: url(path(file)), download: '', title: t('export_get'), 'aria-label': `${t('export_get')}: ${file.title}` }, icon('download'));

// --- Pictures of the files ---

const WIDTH = 480, PATIENCE = 8000; // ms
const pictures = new Map(); // key of a video -> {src, length} or null, as long as the page is open
let turn = Promise.resolve();

/** One moment from the beginning of a video. The browser loads only that part of the file. */
async function firstPicture(file) {
  const video = h('video', { muted: true, playsInline: true, preload: 'metadata' });
  video.muted = true;
  const heardOf = name => new Promise((resolve, reject) => {
    video.addEventListener(name, resolve, { once: true });
    video.addEventListener('error', reject, { once: true });
    setTimeout(reject, PATIENCE);
  });
  try {
    const known = heardOf('loadedmetadata');
    video.src = url(path(file));
    await known;
    const there = heardOf('seeked');
    video.currentTime = Math.min(1, video.duration / 2);
    await there;
    const { videoWidth: w, videoHeight: high, duration } = video, part = Math.min(1, WIDTH / w);
    const canvas = h('canvas', { width: Math.round(w * part), height: Math.round(high * part) });
    canvas.getContext('2d').drawImage(video, 0, 0, canvas.width, canvas.height);
    return { src: canvas.toDataURL('image/jpeg', .75), length: duration };
  } catch {
    return null; // the symbol stays
  } finally {
    video.removeAttribute('src');
    video.load(); // lets the connection and the decoder go
  }
}

/** One after another, and only those that somebody can see. */
const picture = (file, wanted) => (turn = turn.then(async () => {
  if (!pictures.has(key(file)) && wanted()) pictures.set(key(file), await firstPicture(file));
  return pictures.get(key(file));
}));

function shotOf(file) {
  const img = h('img', { alt: '', hidden: true, onload: () => { img.hidden = false; } }), len = h('span', { class: 'len' }, isGIF(file) ? 'GIF' : t('tl_as_video'));
  const shot = h('span', { class: 'shot' }, icon(isGIF(file) ? 'timelapse' : 'video'), img, len);
  const seen = new IntersectionObserver(async ([entry]) => {
    if (!entry.isIntersecting) return;
    seen.disconnect();
    if (isGIF(file)) { img.src = url(`${path(file)}/thumb.jpg?v=${Date.parse(file.created)}`); return; }
    const found = await picture(file, () => shot.isConnected);
    if (!found) return;
    img.src = found.src;
    len.textContent = clockLength(found.length);
  });
  seen.observe(shot);
  return shot;
}
const clockLength = sec => `${Math.floor(sec / 60)}:${String(Math.round(sec) % 60).padStart(2, '0')}`;

// --- Windows ---

let files = [], open = null, reload = () => {};

async function remove(file) {
  if (!await confirmDialog(t('export_delete'), t('export_delete_text', { name: file.title }), t('delete'))) return false;
  await api.del(path(file));
  reload(); // nobody has to wait for the list
  return true;
}

function rename(file, done) {
  const input = h('input', { value: file.title, maxlength: 100, required: true });
  openDialog({ title: t('export_rename'), submit: t('save'), body: field(t('name'), input), onSubmit: async () => {
    await api.post(path(file) + '/title', { title: input.value });
    await reload();
    done?.(input.value.trim());
  } });
  input.select();
}

/** What can be done with a file, beside downloading it. */
const items = (file, { renamed, removed } = {}) => (file.deletable ? [
  { icon: 'pencil', label: t('export_rename'), run: () => rename(file, renamed) },
  { icon: 'delete', label: t('delete'), danger: true, run: () => attempt(async () => { if (await remove(file)) removed?.(); }) },
] : []);
const more = (file, then) => file.deletable && iconButton('dots', t('more'), e => openMenu(e.currentTarget, items(file, then)));

/** Plays one of them, and with the arrows also the others. */
function openPlayer(file) {
  const subtitle = h('small'), stage = h('div', { class: 'export-stage' }), buttons = h('div', { class: 'export-buttons' });
  const step = (name, label, by) => iconButton(name, t(label), () => show(files[at() + by]));
  const newer = step('left', 'export_newer', -1), older = step('right', 'export_older', 1);
  const at = () => files.findIndex(x => x.id === file.id);
  const clear = () => {
    const video = stage.querySelector('video');
    video?.pause();
    video?.removeAttribute('src');
    video?.load();
  };
  const show = next => {
    file = next;
    clear();
    const failed = () => media.replaceWith(h('div', { class: 'empty' }, icon('video-off'), h('p', {}, t('export_cannot'))));
    const ready = () => stage.classList.remove('waits');
    const media = isGIF(file)
      ? h('img', { alt: file.title, onload: ready })
      : h('video', { controls: true, autoplay: true, loop: true, playsInline: true, onloadeddata: ready });
    media.addEventListener('error', () => { if (media.getAttribute('src')) { ready(); failed(); } });
    media.src = url(path(file));
    stage.classList.add('waits');
    stage.replaceChildren(media, h('span', { class: 'spinner' }), newer, older);
    newer.hidden = at() <= 0;
    older.hidden = at() < 0 || at() === files.length - 1;
    buttons.replaceChildren(link(file), more(file, { removed: () => dialog.close(), renamed: title => { file = { ...file, title }; name(); } }) || '');
    subtitle.textContent = about(file);
    if (dialog) name();
  };
  const name = () => { dialog.querySelector('h2').textContent = file.title; dialog.setAttribute('aria-label', file.title); };
  let dialog = null;
  show(file);
  dialog = openDialog({ title: file.title, subtitle, cls: 'export-player', body: stage, actions: [buttons], onClose: clear });
}

/** Opens the folder; with the ID of a file it plays that one. */
export async function openExports(id) {
  if (!open) {
    const cards = new Map(); // drawn once, so that nothing blinks when another file comes
    const box = h('div', { class: 'exports' }), size = h('small');
    const card = file => h('div', { class: 'export-card', data: { id: file.id } },
      h('button', { type: 'button', class: 'clip-card', 'aria-label': `${t('play')}: ${file.title}`, onclick: () => openPlayer(file) },
        shotOf(file), h('span', { class: 'text' }, h('span', { class: 'name' }, file.title), h('span', { class: 'row' }, about(file)))),
      h('div', { class: 'export-buttons' }, link(file), more(file)));
    reload = () => attempt(async () => {
      const answer = await api.get('api/exports');
      files = answer.exports;
      heard(answer);
      size.textContent = files.length ? bytes(files.reduce((sum, file) => sum + file.size_bytes, 0)) : '';
      for (const file of files) if (!cards.has(drawn(file))) cards.set(drawn(file), card(file));
      box.replaceChildren(...(files.length ? files.map(file => cards.get(drawn(file))) : [h('div', { class: 'empty' }, icon('folder'), h('p', {}, t('exports_none')))]));
    });
    const close = () => { open = null; document.removeEventListener('exported', reload); reload = () => {}; forget(); };
    open = openDialog({ title: t('exports'), subtitle: size, cls: 'exports-list', body: [jobsView({ stored: false }), box], onClose: close });
    rightClick(box, '.export-card', (el, anchor) => {
      const file = files.find(x => x.id === el.dataset.id);
      return !!file && openMenu(anchor, [
        { icon: 'play', label: t('play'), run: () => openPlayer(file) },
        { icon: 'download', label: t('export_get'), href: url(path(file)) },
        ...items(file),
      ]);
    });
    document.addEventListener('exported', reload);
    await reload();
  }
  if (!id) return;
  const find = () => files.find(x => x.id === id);
  if (!find()) await reload();
  if (find()) openPlayer(find());
}
document.addEventListener('exports', e => openExports(e.detail));
export const exportsItem = () => ({ icon: 'folder', label: t('exports'), run: () => openExports() });

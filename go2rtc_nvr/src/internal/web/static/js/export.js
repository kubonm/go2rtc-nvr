// Export of recordings between two moments: exact times, a picture of both ends
// and one file for each camera.
import { api, attempt, bytes, clock, debounce, duration, h, icon, stamp, toast, toClip, url, videoURL } from './util.js';
import { t } from './i18n.js';
import { openDialog, toggle } from './dialogs.js';
import { clips } from './clips.js';
import { can } from './state.js';

const FRAME = 40; // ms, the end is the last picture before that moment
const WHOLE = 1000; // less than this around a section is not worth a copy

/** range: {from, to} in ms, cameras: all that can be chosen, chosen: ids, onRange tells about changes, lock and remove work with clips. */
export function openExport({ range, cameras, chosen, onRange, lock, remove }) {
  const now = { ...range };
  let request = 0;
  const result = h('div', { class: 'export-files', role: 'status' });
  const rows = cameras.map(cam => [cam, toggle(cam.name, { checked: chosen.includes(cam.id) })]);
  const picked = () => rows.filter(([, row]) => row.firstChild.checked).map(([cam]) => cam);

  /** One end: its time, which can be typed or moved by seconds, and its picture. */
  const end = edge => {
    const input = h('input', { type: 'datetime-local', step: 1, required: true, 'aria-label': t('export_' + edge) });
    const video = h('video', { muted: true, playsInline: true, preload: 'auto' }), none = h('span', {}, t('no_recordings'));
    const show = () => {
      input.value = stamp(now[edge], ':');
      const ms = edge === 'to' ? now.to - FRAME : now.from, cam = picked().find(c => clips.at(c.id, ms)), clip = cam && clips.at(cam.id, ms);
      none.hidden = !!clip;
      video.hidden = !clip;
      if (!clip) return video.removeAttribute('src');
      const src = videoURL(clip);
      if (video.src !== src) video.src = src;
      video.currentTime = Math.max(0, (ms - clip.start) / 1000);
    };
    const set = ms => {
      if (Number.isNaN(ms)) return;
      now[edge] = Math.min(ms, Date.now());
      // The other end keeps its distance rather than being passed.
      if (now.to - now.from < 1000) now[edge === 'from' ? 'to' : 'from'] = now[edge] + (edge === 'from' ? 1000 : -1000);
      changed();
    };
    input.onchange = () => set(new Date(input.value).getTime());
    const step = n => h('button', { type: 'button', class: 'btn tonal small', onclick: () => set(now[edge] + n * 1000) }, t('export_step', { n: n > 0 ? '+' + n : '−' + -n }));
    return { show, video, el: h('div', { class: 'export-end' }, h('div', { class: 'export-shot' }, video, none), h('div', {}, h('strong', {}, t('export_' + edge)), input, h('div', { class: 'chips' }, step(-10), step(-1), step(1), step(10)))) };
  };
  const ends = [end('from'), end('to')];

  const link = (cam, part) => {
    const query = new URLSearchParams({ camera: cam.id, from: new Date(now.from).toISOString(), to: new Date(now.to).toISOString() });
    if (part === undefined) return 'api/export?' + query;
    query.set('part', part);
    return url('api/export/video.mp4?' + query);
  };

  const look = debounce(async () => {
    const mine = ++request, cams = picked();
    const answers = await Promise.all(cams.map(cam => api.get(link(cam)).then(res => ({ cam, files: res.files }), err => ({ cam, err }))));
    if (mine !== request) return;
    const found = answers.filter(x => x.files), length = found.flatMap(x => x.files);
    // Cameras without a recording in the section are expected, other errors are not.
    const failed = answers.find(x => x.err && x.err.status !== 404);
    result.replaceChildren(
      h('p', { class: 'muted' }, failed ? (failed.err.status === 400 ? t('export_too_long') : failed.err.message) : !length.length ? t('export_none') : t('export_hint')),
      ...found.flatMap(({ cam, files }) => files.map((file, part) => h('div', { class: 'list-row' },
        h('div', { class: 'list-main' }, h('strong', {}, cam.name),
          h('small', {}, `${clock(Date.parse(file.start_time))} · ${duration(file.duration_sec)} · ${bytes(file.size_bytes)}`)),
        h('a', { class: 'btn tonal small', href: link(cam, part), download: '' }, icon('download'), t('download'))))));
    keep.hidden = !found.some(({ cam }) => can('control', cam.id));
    rest.hidden = !parts().some(({ clip, whole }) => !whole && removable(clip));
  }, 250);

  /** Clips of the section that can be kept, and whether they are in it as a whole. */
  const parts = () => clips.range(picked().filter(cam => can('control', cam.id)).map(cam => cam.id), now.from, now.to)
    .filter(clip => Math.min(clip.end, now.to) - Math.max(clip.start, now.from) > FRAME && !clips.get(clip.section_of))
    .map(clip => ({ clip, whole: clip.start > now.from - WHOLE && clip.end < now.to + WHOLE }));
  const removable = clip => can('delete', clip.camera_id) && !clip.external && !clip.locked;
  const rest = toggle(t('section_rest'), { checked: false });
  /** Whole clips are locked, of the others only the section is copied. */
  const keep = h('button', { type: 'button', class: 'btn tonal', onclick: () => attempt(async () => {
    const list = parts(), cut = [];
    keep.disabled = true;
    try {
      for (const { clip, whole } of list) {
        if (!whole) {
          const rec = await api.post(`api/recordings/${encodeURIComponent(clip.id)}/section`, { from: new Date(now.from).toISOString(), to: new Date(now.to).toISOString() });
          clips.add(toClip(rec));
          if (removable(clip)) cut.push(clip);
        } else if (!clip.locked && await lock(clip) === undefined) return; // it has said why
      }
    } finally {
      keep.disabled = false;
    }
    toast(t('section_kept', { n: list.length }));
    if (rest.firstChild.checked && !rest.hidden && cut.length) await remove(cut);
  }) }, icon('lock'), t('section_keep'));

  function changed() {
    const total = (now.to - now.from) / 1000;
    length.textContent = t('export_length', { time: duration(total) });
    for (const x of ends) x.show();
    // What was offered belongs to other times.
    result.replaceChildren(h('div', { class: 'spinner' }));
    keep.hidden = rest.hidden = true;
    onRange({ ...now });
    attempt(() => clips.ensure(now.from, now.to));
    look();
  }
  const length = h('p', { class: 'export-length' });
  const redraw = () => { for (const x of ends) x.show(); }; // days that were loaded meanwhile
  clips.addEventListener('change', redraw);
  const cams = rows.length > 1 && h('div', { class: 'export-cams', onchange: changed }, rows.map(([, row]) => row));
  openDialog({
    title: t('export_range'), cls: 'export', body: [h('div', { class: 'export-ends' }, ends.map(x => x.el)), length, cams, result, h('div', { class: 'export-keep' }, keep, rest)],
    onClose: () => { request++; clips.removeEventListener('change', redraw); for (const { video } of ends) { video.removeAttribute('src'); video.load(); } },
  });
  changed();
}

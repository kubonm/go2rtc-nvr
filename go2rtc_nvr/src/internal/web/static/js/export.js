// Exports a section of the recordings, which is chosen on the timeline: the original files
// of the cameras that are shown, or all of them in one quick video or GIF.
import { api, attempt, bytes, clipPath, clockShort, dateShort, debounce, duration, h, icon, iconButton, pref, stamp, toast, toClip, url } from './util.js';
import { lang, t } from './i18n.js';
import { field, openDialog, select, toggle } from './dialogs.js';
import { clips } from './clips.js';
import { can } from './state.js';
import { ClipFrames } from './clipframes.js';
import { openExports } from './exports.js';
import { copyInNVR, forget, heard, jobsView, makeInNVR } from './jobs.js';
import { nameLabels, timeStamp } from './labels.js';
import { editFor, edited, editPicture } from './picedit.js';
import { owner, paint, savePictures, sizesOf, TOO_LARGE, weigh } from './savepictures.js';

const FRAME = 40; // ms, the end is the last picture before that moment
const WHOLE = 1000; // less than this around a section is not worth a copy
const SPEEDS = [.25, .5, 1, 2, 4, 8, 16, 32, 64], FPS = { gif: 10, video: 25 }, MOST = 90000; // pictures in a video, an hour
const audible = speed => speed >= .5 && speed <= 2; // people can still be understood, see render/sound.go
const times = n => `${n.toLocaleString(lang())}×`;
const KINDS = ['original', 'video', 'gif'];
/** Every camera gets a whole and even number of pixels. */
const fit = ([width, height], columns, rows) => [Math.round(width / columns / 2) * 2 * columns, Math.round(height / rows / 2) * 2 * rows];

/**
 * The settings beside the timeline, on which the section itself is chosen. cameras: all that there are, shown():
 * those that are exported, which are also in the player. set(end, ms) moves an end of the section, here(end) to the
 * moment that plays, look(end) shows it, close() ends it all. lock and remove work with clips.
 */
export function cutter(root, { cameras, shown, set, here, look, close, lock, remove }) {
  let now = null; // the section, {from, to} in ms, or nothing while this is closed
  const last = { kind: 'original', speed: 16, layout: '', sound: 'all', dated: true, order: [], sizes: {}, ...pref.get('export', {}) };
  const remember = change => pref.set('export', Object.assign(last, change));

  // --- Cameras, in the order the user has put them ---
  const rank = cam => (last.order.indexOf(cam.id) + 1) || Infinity;
  const ordered = list => list.map((cam, i) => [cam, i]).sort((a, b) => (rank(a[0]) === rank(b[0]) ? a[1] - b[1] : rank(a[0]) - rank(b[0]))).map(([cam]) => cam);
  const picked = () => ordered(shown());

  // --- Both ends ---
  const end = name => {
    const input = h('input', { type: 'datetime-local', step: 1, required: true, onfocus: () => look(name) });
    input.onchange = () => { const ms = new Date(input.value).getTime(); if (!Number.isNaN(ms)) set(name, ms); };
    const move = by => () => set(name, now[name] + by);
    return {
      el: h('div', { class: 'export-end' }, iconButton('minus', `${t('export_' + name)} −1 s`, move(-1000)), field(t('export_' + name), input), iconButton('plus', `${t('export_' + name)} +1 s`, move(1000))),
      show() { input.value = stamp(now[name], ':'); },
    };
  };
  const ends = [end('from'), end('to')];
  const heres = h('div', { class: 'export-here' }, ['from', 'to'].map(name => h('button', { type: 'button', class: 'btn plain small', onclick: () => here(name) }, t('range_' + name))));

  // --- The preview of a quick video: the cameras as they will be. Two that are chosen in it change places. ---
  let loader = null;
  const pictures = new Map(); // of the beginning, by the ID of the camera
  const shot = h('canvas'), spots = h('div', { class: 'save-spots' }), view = h('div', { class: 'save-shot' }, shot, spots);
  let taken = null;
  const edits = new Map(); // how the pictures are changed, until the page is closed
  const edit = cam => {
    const image = pictures.get(cam.id)?.image;
    if (image) editPicture({ name: cam.name, image, edit: edits.get(cam.id), done: made => { if (made) edits.set(cam.id, made); else edits.delete(cam.id); draw(); } });
  };
  /** The beginning, or the first moment of the section where this camera has a recording. */
  const momentOf = cam => (clips.at(cam.id, now.from) ? now.from : clips.range([cam.id], now.from, now.to)[0]?.start ?? null);
  const takePictures = debounce(async () => {
    const mine = ++turn;
    if (!now || last.kind === 'original') return;
    loader ??= new ClipFrames(cameras(), { brief: true });
    view.classList.add('busy');
    await Promise.all(picked().map(async cam => {
      const ms = momentOf(cam), known = pictures.get(cam.id);
      if (known?.ms === ms) return;
      const image = ms === null ? null : await loader.picture(cam.id, ms);
      if (mine === turn && now) { pictures.set(cam.id, { ms, image }); draw(); }
    }));
    if (mine === turn && now) { view.classList.remove('busy'); draw(); }
  }, 300);
  let turn = 0;
  const swap = id => {
    if (taken && taken !== id) {
      const order = ordered(cameras()).map(cam => cam.id), a = order.indexOf(taken), b = order.indexOf(id);
      [order[a], order[b]] = [order[b], order[a]];
      remember({ order });
      taken = null;
    } else taken = taken ? null : id;
    draw();
    spots.querySelector(`[data-id="${CSS.escape(id)}"]`)?.focus();
  };

  // --- What comes out ---
  const kinds = h('div', { class: 'segmented', role: 'group', 'aria-label': t('tl_format') }, KINDS.map(kind => h('button', { type: 'button', value: kind, onclick: () => { remember({ kind }); taken = null; draw(); takePictures(); } }, t('export_as_' + kind))));
  const speed = select(SPEEDS.map(n => [n, times(n)]), last.speed, { onchange: () => { remember({ speed: Number(speed.value) }); draw(); } });
  const layout = select([], '', { onchange: () => { remember({ layout: layout.value }); draw(); } });
  const size = select([], 0, { onchange: () => { remember({ sizes: { ...last.sizes, [last.kind]: Number(size.value) } }); draw(); } });
  const dated = toggle(t('tl_stamp'), { checked: last.dated, onchange: e => { remember({ dated: e.target.checked }); draw(); } });
  const sound = select([], '', { onchange: () => remember({ sound: sound.value }) });
  const place = field(t('save_layout'), layout), voice = field(t('sound'), sound), options = h('div', { class: 'export-options' }, field(t('tl_speed'), speed), place, field(t('tl_size'), size), voice);
  const hint = h('p', { class: 'muted' }), sum = h('p', { class: 'export-sum', role: 'status' });
  const jobs = jobsView();

  /** The cameras side by side as they will be, {frames, images, sizes}. */
  const arrange = () => {
    const frames = new ClipFrames(picked()), n = frames.cams.length, quick = last.kind !== 'original';
    const layouts = [['row', t('save_row')], ['column', t('save_column')], ...(n > 2 ? [['grid', t('save_grid')]] : [])];
    const wanted = layouts.some(([value]) => value === last.layout) ? last.layout : n > 3 ? 'grid' : 'row';
    layout.replaceChildren(...layouts.map(([value, text]) => h('option', { value }, text)));
    layout.value = wanted;
    frames.cols = quick ? { row: n, column: 1, grid: 0 }[wanted] : 0;
    frames.edits = edits;
    const images = frames.cams.map(cam => {
      const image = pictures.get(cam.id)?.image, change = edits.get(cam.id);
      return image && change ? edited(image, image.width, image.height, change) : image || null;
    });
    return { frames, images, sizes: sizesOf(frames, images) };
  };
  /** Pictures for the file. Time without a recording is left out. */
  const plan = (frames, kind) => [last.speed * 1000 / FPS[kind], now.from, now.to];

  let makes = false; // whether the NVR can do it, which takes much less time than in a browser
  const inNVR = cams => makes && cams.every(cam => can('control', cam.id));
  /** Lets choose which of the cameras is heard. Only the NVR can do that. */
  const showSound = cams => {
    const heard = last.kind === 'video' && audible(last.speed) && inNVR(cams) ? cams.filter(cam => clips.range([cam.id], now.from, now.to).some(clip => !clip.no_audio)) : [];
    voice.hidden = !heard.length;
    if (!heard.length) return;
    const list = [['all', heard.length > 1 ? t('sound_all') : heard[0].name], ...(heard.length > 1 ? heard.map(cam => [cam.id, cam.name]) : []), ['none', t('sound_none')]];
    sound.replaceChildren(...list.map(([value, text]) => h('option', { value }, text)));
    sound.value = list.some(([value]) => value === last.sound) ? last.sound : 'all';
  };
  /** Makes one file of all cameras, in the NVR or here. size is [width, height]. */
  const make = (frames, size, title) => {
    const { kind, speed: rate, dated: stamped } = last, { cams, columns } = frames, name = `${owner(cams)}_${stamp(now.from)}_${rate}x`;
    if (!inNVR(cams)) return savePictures({ title, frames, names: frames.every(...plan(frames, kind)), fps: FPS[kind], name, kind, size, dated: stamped });
    const rows = Math.ceil(cams.length / columns), [width, height] = fit(size, columns, rows);
    return attempt(() => makeInNVR({
      name: `${name}.${kind === 'gif' ? 'gif' : 'mp4'}`, title, gif: kind === 'gif', cameras: cams.map(cam => cam.id), from: new Date(now.from).toISOString(), to: new Date(now.to).toISOString(),
      speed: rate, fps: FPS[kind], columns, width, height, sound: voice.hidden || sound.value === 'none' ? [] : sound.value === 'all' ? cams.map(cam => cam.id) : [sound.value],
      edits: cams.some(cam => edits.has(cam.id)) ? cams.map(cam => editFor(edits.get(cam.id), width / columns, height / rows)) : [],
      labels: cams.length > 1 ? nameLabels(cams.map(cam => cam.name), height / rows) : [], stamp: stamped ? timeStamp(height) : null,
    }));
  };

  let current = null, copy = null; // what the buttons would save, copy into the folder with exports
  function draw() {
    if (!now) return;
    const { kind } = last, quick = kind !== 'original', { frames, images, sizes } = arrange(), n = frames.cams.length;
    for (const x of ends) x.show();
    for (const button of kinds.children) button.setAttribute('aria-pressed', String(button.value === kind));
    view.hidden = options.hidden = dated.hidden = !quick;
    place.hidden = n < 2;
    const at = stamp(now.from), time = duration((now.to - now.from) / 1000);
    current = copy = null;
    if (quick) {
      const [w, tall] = sizes[0], scale = Math.min(1, 960 / Math.max(w, tall));
      Object.assign(shot, { width: w * scale, height: tall * scale });
      paint(frames, shot, images, at, last.dated);
      view.style.setProperty('--shape', w / tall);
      spots.style.gridTemplateColumns = `repeat(${frames.columns}, 1fr)`;
      spots.style.gridTemplateRows = `repeat(${Math.ceil(n / frames.columns)}, 1fr)`;
      spots.replaceChildren(...frames.cams.map(cam => h('div', {},
        n > 1 && h('button', { type: 'button', class: 'swap', data: { id: cam.id }, title: t('save_order'), 'aria-label': `${cam.name}: ${t('save_order')}`, 'aria-pressed': String(taken === cam.id), onclick: () => swap(cam.id) }),
        pictures.get(cam.id)?.image && h('button', { type: 'button', class: 'edit', title: t('edit_picture'), 'aria-label': `${cam.name}: ${t('edit_picture')}`, 'aria-pressed': String(edits.has(cam.id)), onclick: () => edit(cam) }, icon('crop')))));
      showSound(frames.cams);
      size.replaceChildren(...sizes.map(([a, b], i) => h('option', { value: i }, `${a} × ${b}`)));
      size.value = last.sizes[kind] ?? (kind === 'gif' ? (n > 1 ? 1 : 2) : 0); // a GIF is many times larger than a video
      const count = frames.count(...plan(frames, kind), MOST), about = [t('tl_sum', { n: count, time: duration(count / FPS[kind]) })];
      let fits = count > 0 && count <= MOST;
      if (fits && kind === 'gif' && images.some(Boolean)) {
        const all = weigh({ frames, images, name: at, size: sizes[size.value], dated: last.dated, n: count });
        fits = all < TOO_LARGE;
        about.push(t(fits ? 'tl_about' : 'tl_too_large', { size: bytes(all) }));
      }
      sum.textContent = !count ? t('export_none') : count > MOST ? t('export_max') : about.join(' · ');
      hint.textContent = n > 1 ? t('save_order') : '';
      if (fits) current = () => make(frames, sizes[size.value], `${t('export_as_' + kind)} ${times(last.speed)} · ${frames.cams.map(cam => cam.name).join(', ')}`);
    } else {
      const found = files.filter(x => x.files).flatMap(x => x.files.map((file, part) => ({ ...file, href: link(x.cam, part) })));
      // Cameras without a recording in the section are expected, other errors are not.
      const failed = files.find(x => x.err && x.err.status !== 404)?.err;
      sum.textContent = asking ? t('export_length', { time }) : failed ? (failed.status === 400 ? t('export_too_long') : failed.message) : !found.length ? t('export_none')
        : `${t('export_length', { time })} · ${t('export_files', { n: found.length })} · ${bytes(found.reduce((all, file) => all + file.size_bytes, 0))}`;
      hint.textContent = t('export_hint');
      // Browsers drop downloads that begin at the same time.
      const mine = files.filter(x => x.files && can('control', x.cam.id)).map(x => x.cam), section = { from: new Date(now.from).toISOString(), to: new Date(now.to).toISOString() }, begins = `${dateShort(now.from)} ${clockShort(now.from)}`;
      if (!asking && mine.length) copy = () => attempt(async () => { for (const cam of mine) await copyInNVR({ camera: cam.id, title: `${t('export_as_original')} · ${cam.name} · ${begins}`, ...section }); });
      if (!asking && found.length) current = () => found.forEach(({ href }, i) => setTimeout(() => h('a', { href, download: '' }).click(), i * 1000));
    }
    hint.hidden = !hint.textContent;
    go.disabled = !current;
    go.textContent = t(quick ? 'export_make' : 'export_get');
    keep.hidden = !parts().length;
    store.hidden = quick || !copy;
  }

  // --- The original files ---
  const link = (cam, part) => {
    const query = new URLSearchParams({ camera: cam.id, from: new Date(now.from).toISOString(), to: new Date(now.to).toISOString() });
    if (part === undefined) return 'api/export?' + query;
    query.set('part', part);
    return url('api/export/video.mp4?' + query);
  };
  let request = 0, asking = true, files = []; // files: what the NVR has for each camera, {cam, files} or {cam, err}
  const ask = debounce(async () => {
    const mine = ++request;
    if (!now) return;
    const answers = await Promise.all(picked().map(cam => api.get(link(cam)).then(res => ({ cam, files: res.files }), err => ({ cam, err }))));
    if (mine !== request || !now) return;
    files = answers;
    asking = false;
    draw();
  }, 250);

  // --- Keeping the section in the NVR ---
  /** Clips of the section that can be kept, and whether they are in it as a whole. */
  const parts = () => clips.range(picked().filter(cam => can('control', cam.id)).map(cam => cam.id), now.from, now.to)
    .filter(clip => Math.min(clip.end, now.to) - Math.max(clip.start, now.from) > FRAME && !clips.get(clip.section_of))
    .map(clip => ({ clip, whole: clip.start > now.from - WHOLE && clip.end < now.to + WHOLE }));
  const removable = clip => can('delete', clip.camera_id) && !clip.external && !clip.locked;
  const keep = h('button', { type: 'button', class: 'btn plain', onclick: () => {
    const list = parts(), rest = toggle(t('section_rest'), { checked: false });
    rest.hidden = !list.some(({ clip, whole }) => !whole && removable(clip));
    openDialog({ title: t('section_keep'), submit: t('section_keep_go'), cls: 'confirm', body: [h('p', {}, t('section_keep_text')), rest], onSubmit: () => keepSection(list, rest.firstChild.checked) });
  } }, icon('lock'), h('span', {}, t('section_keep')));
  /** Whole clips are locked, of the others only the section is copied. */
  async function keepSection(list, drop) {
    const cut = [];
    for (const { clip, whole } of list) {
      if (!whole) {
        const rec = await api.post(clipPath(clip.id, '/section'), { from: new Date(now.from).toISOString(), to: new Date(now.to).toISOString() });
        clips.add(toClip(rec));
        if (removable(clip)) cut.push(clip);
      } else if (!clip.locked && await lock(clip) === undefined) return; // it has said why
    }
    toast(t('section_kept', { n: list.length }));
    if (drop && cut.length) await remove(cut);
  }

  // --- The panel ---
  const store = h('button', { type: 'button', class: 'btn tonal', title: t('export_store_hint'), onclick: () => copy?.() }, t('export_store'));
  const go = h('button', { type: 'button', class: 'btn', onclick: () => current?.() });
  root.append(
    h('div', { class: 'clips-head' }, h('strong', {}, t('export')), h('span', { class: 'spacer' }), iconButton('folder', t('exports'), () => openExports()), iconButton('close', t('close'), close)),
    h('div', { class: 'body' }, h('div', { class: 'export-ends' }, ends.map(x => x.el), heres), kinds, view, options, dated, h('div', {}, sum, hint)),
    jobs, h('footer', {}, keep, h('span', { class: 'spacer' }), store, go));
  const later = debounce(draw, 120); // an end that is dragged moves many times a second
  clips.addEventListener('change', () => { if (now) { later(); takePictures(); } }); // days that were loaded meanwhile

  return {
    /** Shows the section, or nothing for null. Called again whenever it or the cameras change. */
    show(range) {
      const begins = range && !now;
      now = range && { ...range };
      root.hidden = !now;
      if (!now) {
        loader?.close();
        loader = null;
        pictures.clear();
        return forget();
      }
      asking = true;
      taken = null;
      go.disabled = true; // until it is known what there is
      for (const x of ends) x.show();
      if (begins) {
        draw();
        attempt(async () => { const answer = await api.get('api/exports'); makes = answer.makes; heard(answer); draw(); });
      } else later();
      attempt(() => clips.ensure(now.from, now.to));
      ask();
      takePictures();
    },
  };
}

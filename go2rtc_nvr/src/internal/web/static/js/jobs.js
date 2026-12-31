// Files that are made in the background. The NVR makes those of recordings, and this browser
// the others, one after another. All of them end up in the folder with exports. While there
// are any, a small button shows how far they are and opens that folder.
import { api, attempt, bytes, clockShort, dateShort, h, icon, iconButton, request, saveBlob, toast, url } from './util.js';
import { t } from './i18n.js';
import { can, state } from './state.js';

const LEAST = 16e3;
let size = 900e3; // bytes sent at once: proxies usually refuse more than 1 MB, some already less
const jobs = [], views = new Set();
const pill = h('button', { type: 'button', class: 'jobs-pill', onclick: () => document.dispatchEvent(new Event('exports')) });
let busy = false;

/**
 * run(job) makes the file {blob, ext}, or returns null when job.stopped says so. It tells how
 * far it is with job.progress(part from 0 to 1, text). name is that of the file, without the end,
 * cams are the cameras in it.
 */
export function addJob({ title, name, cams, run }) {
  const job = {
    title, name, cams, run, state: 'waits', part: 0, text: t('job_waits'), file: null,
    get stopped() { return this.state === 'stopped'; },
    progress(part, text) { this.part = part; this.text = text; draw(); },
  };
  jobs.push(job);
  draw();
  next();
}

const ASK = 1500; // ms between questions how far the NVR is
let asking = 0;
/** Asks the NVR to make a file, see makeExport in api_exports.go. */
export async function makeInNVR(order) {
  const { id } = await api.post('api/exports/make', order);
  began([id], order.title);
}
/** Asks the NVR to put the original section of a camera in the folder: {camera, title, from, to}. */
export async function copyInNVR(order) {
  const { ids } = await api.post('api/exports/original', order);
  began(ids, order.title);
}
/** The originals of clips, one file for each camera, from the beginning of its first clip to the end of the last one. */
export const storeClips = list => attempt(async () => {
  for (const id of new Set(list.map(clip => clip.camera_id))) {
    const mine = list.filter(clip => clip.camera_id === id), from = Math.min(...mine.map(clip => clip.start)), to = Math.max(...mine.map(clip => clip.end));
    const name = state.cameras.find(cam => cam.id === id)?.name || mine[0].camera_name;
    await copyInNVR({ camera: id, title: `${t('export_as_original')} · ${name} · ${dateShort(from)} ${clockShort(from)}`, from: new Date(from).toISOString(), to: new Date(to).toISOString() });
  }
});
function began(ids, title) {
  for (const id of ids) jobs.push({ remote: id, title, state: 'waits', part: 0, text: t('job_waits') });
  draw();
  follow();
}
/** Compares the list with what the NVR says: {exports, jobs}. Also those that somebody has begun elsewhere get in it. */
export function heard({ exports, jobs: made }) {
  for (const { id, title, state, part, error } of made) {
    let job = jobs.find(x => x.remote === id);
    if (!job && state !== 'failed') jobs.push(job = { remote: id, title });
    if (job) Object.assign(job, { state, part, text: { waits: t('job_waits'), runs: t('job_runs', { n: Math.floor(part * 100) }), failed: error }[state] });
  }
  for (const job of jobs.filter(x => x.remote && busyStates.includes(x.state) && !made.some(m => m.id === x.remote))) {
    const file = exports.find(x => x.id === job.remote);
    if (!file) { jobs.splice(jobs.indexOf(job), 1); continue; } // somebody has stopped it
    Object.assign(job, { state: 'done', stored: true, id: file.id, text: t('job_stored', { size: bytes(file.size_bytes) }) });
    tellStored(job);
  }
  draw();
  if (jobs.some(job => job.remote && busyStates.includes(job.state))) follow();
}
function follow() {
  clearTimeout(asking);
  asking = setTimeout(async () => {
    if (document.hidden) return follow();
    try { heard(await api.get('api/exports')); } catch { follow(); } // the network may come back
  }, ASK);
}
function tellStored(job) {
  toast(job.text, { ms: 10000, action: { label: t('play'), run: () => play(job) } });
  document.dispatchEvent(new Event('exported'));
}

async function next() {
  const job = !busy && jobs.find(x => !x.remote && x.state === 'waits');
  if (!job) return;
  busy = true;
  job.state = 'runs';
  draw();
  try {
    await attempt(async () => {
      const file = await job.run(job);
      if (job.stopped) return;
      if (!file) throw new Error(t('tl_cannot'));
      job.file = file;
      const stored = await store(job);
      if (job.stopped) return;
      job.stored = stored;
      job.state = 'done';
      job.text = t(stored ? 'job_stored' : 'tl_saved', { size: bytes(file.blob.size) });
      if (!stored) save(job);
      else tellStored(job);
    });
  } finally {
    if (job.state === 'runs') { job.state = 'failed'; job.text = t('error'); }
    busy = false;
    draw();
    next();
  }
}
/** Sends the file to the NVR. Whoever may not write there, or cannot, gets it only here. */
async function store(job) {
  const { blob, ext } = job.file;
  if (!job.cams.every(cam => can('control', cam.id))) return false;
  try {
    const { id } = await api.post('api/exports', { name: `${job.name}.${ext}`, title: job.title, cameras: job.cams.map(cam => cam.id), size: blob.size });
    for (let at = 0; at < blob.size && !job.stopped;) {
      job.progress(at / blob.size, t('job_sends'));
      const part = blob.slice(at, at + size), res = await request(`api/exports/${encodeURIComponent(id)}?offset=${at}`, { method: 'PUT', body: part });
      if (res.ok) at += part.size;
      else if (res.status === 413 && size > LEAST) size /= 4;
      else throw new Error((await res.json().catch(() => ({}))).error || `HTTP ${res.status}`);
    }
    job.id = id;
    return true;
  } catch (err) {
    toast(t('job_not_stored', { error: err.message }), true);
    return false;
  }
}
const save = job => (job.remote ? h('a', { href: url('api/exports/' + encodeURIComponent(job.remote)), download: '' }).click() : saveBlob(job.file.blob, `${job.name}.${job.file.ext}`));
const play = job => document.dispatchEvent(new CustomEvent('exports', { detail: job.id }));
const busyStates = ['waits', 'runs'];
const active = () => jobs.filter(job => busyStates.includes(job.state));

/** Stops one that is not finished, and takes it off the list. */
function drop(job) {
  if (job.remote && job.state !== 'done') attempt(() => api.del('api/exports/' + encodeURIComponent(job.remote)));
  if (job.state !== 'done') job.state = 'stopped';
  jobs.splice(jobs.indexOf(job), 1);
  draw();
}

const row = job => {
  const bar = h('i', { style: '--c:var(--primary-color)' }), text = h('small');
  const watch = iconButton('play', t('play'), () => play(job)), again = iconButton('download', t('export_get'), () => save(job));
  const el = h('div', { class: 'job' }, h('div', { class: 'list-main' }, h('strong', {}, job.title), text), watch, again, iconButton('close', t('job_remove'), () => drop(job)), h('div', { class: 'bar' }, bar));
  return { el, update() {
    bar.style.width = `${job.part * 100}%`;
    bar.parentElement.hidden = !busyStates.includes(job.state);
    text.textContent = job.text;
    again.hidden = job.state !== 'done';
    watch.hidden = again.hidden || !job.stored;
  } };
};

/**
 * The list of them, which draws itself as long as it is on the page. Empty, it is hidden.
 * stored: also those that are in the folder with exports already.
 */
export function jobsView({ stored = true } = {}) {
  const rows = new Map(), wanted = () => jobs.filter(job => stored || !job.stored), list = h('div'), hint = h('p', { class: 'muted' }), el = h('div', { class: 'jobs', role: 'status' }, list, hint);
  views.add({ el, update() {
    for (const job of jobs) if (!rows.has(job)) rows.set(job, row(job));
    for (const job of rows.keys()) if (!jobs.includes(job)) rows.delete(job);
    const shown = wanted().map(job => rows.get(job).el);
    if (shown.length !== list.children.length || shown.some((x, i) => x !== list.children[i])) list.replaceChildren(...shown);
    for (const x of rows.values()) x.update();
    el.hidden = !shown.length;
    hint.hidden = !active().length;
    hint.textContent = t(active().every(job => job.remote) ? 'job_hint_nvr' : 'job_hint');
  } });
  draw();
  return el;
}

/** Whoever has seen what is finished needs no button for it. */
export function forget() {
  for (const job of jobs.filter(x => x.state === 'done' || x.state === 'failed')) jobs.splice(jobs.indexOf(job), 1);
  draw();
}

let clean = 0;
function draw() {
  // A new view is drawn before it gets on the page, so an old one is forgotten a little later.
  for (const view of views) view.update();
  clearTimeout(clean);
  clean = setTimeout(() => { for (const view of views) if (!view.el.isConnected) views.delete(view); place(); }, 50);
  place();
}

/** The button has to be in the topmost dialog, as everything behind it cannot be reached. */
function place() {
  const host = [...document.querySelectorAll('dialog[open]')].at(-1) || document.body, left = active();
  const folder = !left.length && document.querySelector('dialog.exports-list[open]'); // they are in it
  const seen = folder || [...views].some(view => host.contains(view.el) && view.el.checkVisibility?.());
  if (!jobs.length || seen) return pill.remove();
  const text = left.length ? `${Math.floor((left.find(job => job.state === 'runs')?.part || 0) * 100)} %${left.length > 1 ? ` · ${left.length}` : ''}` : t('job_done');
  pill.replaceChildren(icon(left.length ? 'download' : 'check'), text);
  pill.title = t('exports');
  pill.style.setProperty('--part', left.length ? left[0].part : 1);
  if (pill.parentElement !== host) host.append(pill);
}
// Dialogs open and close without telling, and take the button with them.
setInterval(() => { if (jobs.length) place(); }, 500);
addEventListener('beforeunload', e => { if (active().some(job => !job.remote)) e.preventDefault(); });

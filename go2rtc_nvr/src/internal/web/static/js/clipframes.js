// Pictures of a section of the recordings, so that it can be shown and saved with the
// same code as a timelapse. The browser takes them out of the clips one by one.
import { h, request, stamp, videoURL } from './util.js';
import { clips } from './clips.js';
import { Frames, until } from './frames.js';
import { edited } from './picedit.js';

const WIDE = 640; // among more cameras, see Frames.size
const LARGE = 60e6; // bytes, a longer clip is not loaded into memory as a whole

export class ClipFrames extends Frames {
  #at = new Map(); // name of a picture -> its moment
  #sources;
  edits = new Map(); // ID of a camera -> how its picture is changed, see picedit.js

  /** brief: only some pictures are wanted, for which a whole clip would be too much to load. */
  constructor(cams, { brief = false } = {}) {
    super([...cams], cams.map(() => []));
    this.brief = brief;
    this.#sources = cams.map(cam => ({ id: cam.id, clip: null, video: null, blob: '', broken: false, stop: () => {}, queue: Promise.resolve() }));
  }

  /** Names of the pictures from – to, step ms apart. Time without a recording is left out. */
  every(step, from, to) {
    const out = [];
    for (const ms of this.#moments(step, from, to)) {
      const name = `${stamp(ms)}.${String(Math.floor(ms % 1000)).padStart(3, '0')}`;
      this.#at.set(name, ms);
      out.push(name);
    }
    return out;
  }

  /** How many there are, counted only to the first one over most. */
  count(step, from, to, most) {
    let n = 0;
    for (const moments = this.#moments(step, from, to); n <= most && !moments.next().done;) n++;
    return n;
  }

  * #moments(step, from, to) {
    for (let ms = Math.round(from); ms < to;) {
      if (this.cams.some(cam => clips.at(cam.id, ms))) {
        yield ms;
        ms += step;
      } else {
        const next = Math.min(...this.cams.map(cam => clips.next(cam.id, ms)?.start ?? Infinity));
        if (!(next > ms && next < to)) break;
        ms = next;
      }
    }
  }

  fork() {
    const other = new ClipFrames(this.cams);
    other.cols = this.cols;
    other.edits = new Map(this.edits);
    other.#at = this.#at;
    return other;
  }

  /** The picture of one camera at a moment, or null. */
  picture(id, ms) { return this.#next(this.#sources.find(source => source.id === id), ms); }

  /** All cameras at once, but each has a single video, which goes from one picture to the next. */
  load(name) {
    const ms = this.#at.get(name);
    return Promise.all(this.#sources.map(source => this.#next(source, ms)));
  }

  #next(source, ms) {
    return source.queue = source.queue.then(() => this.#take(source, ms)).catch(() => {
      source.broken = true; // the rest of this clip, too
      return null;
    });
  }

  async #take(source, ms) {
    const clip = !this.closed && clips.at(source.id, ms);
    if (!clip) return null;
    if (source.clip?.id !== clip.id) await this.#open(source, clip);
    if (source.broken || this.closed) return null;
    const { video } = source;
    await this.#wait(source, 'seeked', () => { video.currentTime = Math.max(0, Math.min((ms - clip.start) / 1000, video.duration - .05)); });
    if (this.closed) return null;
    return edited(video, video.videoWidth, video.videoHeight, this.edits.get(source.id), this.cams.length > 1 && !this.brief ? WIDE : Infinity);
  }

  async #open(source, clip) {
    this.#forget(source);
    source.clip = clip;
    source.broken = false;
    source.video = h('video', { muted: true, playsInline: true, preload: 'auto' });
    let src = videoURL(clip);
    if (!this.brief && clip.size_bytes < LARGE) { // hundreds of moves in it need no network then
      const res = await request(src);
      if (!res.ok) throw new Error(res.status);
      src = source.blob = URL.createObjectURL(await res.blob());
    }
    if (this.closed) return this.#forget(source);
    await this.#wait(source, 'loadeddata', () => { source.video.src = src; source.video.load(); });
  }

  #wait(source, event, begin) {
    const { done, stop } = until(source.video, event, begin);
    source.stop = stop;
    return done;
  }

  #forget(source) {
    source.video?.removeAttribute('src');
    source.video?.load();
    if (source.blob) URL.revokeObjectURL(source.blob);
    source.video = null;
    source.blob = '';
  }

  release(images) { for (const picture of images || []) if (picture) picture.width = 0; }

  close() {
    this.closed = true;
    for (const source of this.#sources) { source.stop(); this.#forget(source); }
  }
}

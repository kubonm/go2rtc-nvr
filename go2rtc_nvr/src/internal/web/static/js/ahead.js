// Which clips playback needs next, and those of them that are kept in memory.
//
// The next clip is loaded as a whole while the current one plays, so a network that
// falters is not seen. At 16× a clip of half a minute is over in two seconds, so the
// faster it plays, the more of them are loaded ahead.
import { lightURL, pref, request, saving, videoURL } from './util.js';

const AHEAD = 45000; // of real time, enough to bridge some seconds of a bad network
const AHEAD_QUICK = 25000; // at a high speed that is a lot of data already
const PER_CAMERA = 40;
const FAST = 4; // from this speed on
const SAVING = 2; // clips in memory while saving data, only at a high speed
const LOADS = 2; // at once: browsers open only six connections to a server
const LANES = 4; // at once at a high speed, where clips are small and the way to the server and back takes as long as they do
const QUEUE = 400; // ms that a line needs for what is on the way, from which more at once would only delay what is needed first
const PIECE = 2 << 20; // bytes asked for at once, so that a loading can give way to what plays now
const LARGE = 60e6; // a longer clip begins to play before it is loaded, at any speed
const MEMORY = (navigator.deviceMemory || 8) > 4 ? 240e6 : 100e6;

/**
 * The next clips of the cameras in the order they will be played, as far as
 * playback gets in some seconds. Time without a recording costs nothing when it
 * is skipped.
 */
export function upcoming(clips, cameraIds, ms, { rate, skipGaps }) {
  const queue = cameraIds.map(id => {
    const list = [];
    let clip = clips.next(id, clips.at(id, ms)?.start ?? ms);
    for (; clip && list.length < PER_CAMERA; clip = clips.next(id, clip.start)) list.push(clip);
    return list;
  }).flat().sort((a, b) => a.start - b.start);
  let left = (quick(rate) ? AHEAD_QUICK : AHEAD) * Math.max(1, rate);
  let reached = Math.max(ms, ...cameraIds.map(id => clips.at(id, ms)?.end ?? 0));
  left -= reached - ms;
  const out = [];
  for (const clip of queue) {
    if (clip.start > reached) {
      if (!skipGaps) left -= clip.start - reached;
      reached = clip.start;
    }
    if (left <= 0) break;
    out.push(clip);
    if (clip.end > reached) { left -= clip.end - reached; reached = clip.end; }
  }
  return out;
}

/** At a high speed the clips are over too soon to load them only when needed. */
export const fast = rate => rate >= FAST;

/**
 * From some speed on a clip is over before it could come piece by piece. So it plays
 * from memory: smoothly as a whole where that is possible, and otherwise, or until it is
 * there, from its light version, which has only keyframes and comes at once.
 */
export const quick = rate => rate >= 8;
const SPARES = 2; // light clips of each camera that are ready in case the whole ones do not come in time
const WORTH = 1500; // ms that have to be left of a clip to load it as a whole
const ENOUGH = 1e6; // bytes that tell how fast the line is
const UNKNOWN = 3000; // bytes a ms of a line that nobody has measured yet, about 25 Mbit/s
const RESERVE = 1.5; // a line is hardly ever as fast as it was a moment ago
const SHORT = 6000, LONG = 12000; // ms of watching that are loaded, see thin
const TRY = 2000; // ms until the next change to more keyframes
const THINNEST = 4; // every fourth keyframe is the least that is played
const SHARE = .4; // of the size of a clip that keyframes usually are

/** A clip and its light version are two different videos. */
export const keyOf = (clip, light) => clip.id + (light ? '#' : '');
export const addressOf = (clip, light, every, from) => (light ? lightURL(clip, every, from) : videoURL(clip));

/** Whole clips in memory. A video element reads the first one of a camera on its own. */
export class ClipCache {
  #items = new Map(); // key of a clip -> {blob, failed, stop, done}
  #hurry = true; // nothing that plays now needs the network, or it plays too fast to wait
  get speed() { return this.#speed; }
  #speed = pref.get('line', 0); // of the line in bytes a ms, 0 = not known yet
  busy = false; // a video is loading something on its own, so a line is faster than it seems
  every = 1; // keyframe that the line can bring in time, see thin
  #share = new Map(Object.entries(pref.get('keyframes', {}))); // of a camera: which part of its clips the keyframes are
  #since = 0; #got = 0; // when the loadings that go on now have begun, and what has come since

  /**
   * What to load for a quick playback, as [clip, light]: some light clips to be safe, then
   * the current ones, {clip, left in ms}, and all that come, as a whole at the cameras in
   * fluid. While a camera is waiting for its picture, no whole clip begins to load.
   */
  plan(next, current, rate, fluid, waiting) {
    if (saving()) return next.map(clip => [clip, true]);
    const count = new Map(), first = [], rest = [];
    const add = clip => { if (!waiting || this.#items.has(keyOf(clip))) rest.push([clip, false]); };
    for (const { clip, left } of current) {
      if (fluid.has(clip.camera_id) && (this.loading(keyOf(clip)) || this.get(keyOf(clip)) || (left > WORTH && (!this.#speed || clip.size_bytes / this.#speed < left - WORTH / 2)))) add(clip);
    }
    for (const clip of next) {
      const n = (count.get(clip.camera_id) || 0) + 1, whole = fluid.has(clip.camera_id) && this.#keepsUp(clip, rate);
      count.set(clip.camera_id, n);
      if (n <= SPARES && !this.get(keyOf(clip))) first.push([clip, true]);
      else if (!whole) rest.push([clip, true]);
      if (whole) add(clip);
    }
    return [...first, ...rest];
  }

  /**
   * The cameras of these clips whose whole clips the line and this device can play at a
   * high speed, those with the least work first: some send only ten small pictures a
   * second. Between keyframes there would be too long a time at them, too. work is the
   * pictures a second that may be decoded, was the present choice. It tells also
   * how many pictures that makes, and with the next camera.
   */
  fluid(clips, rate, work, was) {
    const length = clip => Math.max(1, clip.end - clip.start), chosen = new Set();
    let pictures = 0, more = 0, bytes = clips.reduce((sum, clip) => sum + this.#lightSize(clip) * rate / length(clip), 0);
    if (saving()) return { chosen, pictures, more };
    const speed = this.#speed || UNKNOWN, effort = clip => this.#pictures.get(clip.camera_id) / work + clip.size_bytes / length(clip) / speed;
    const known = clips.filter(clip => this.#pictures.has(clip.camera_id) && clip.size_bytes < LARGE).sort((a, b) => effort(a) - effort(b));
    for (const clip of known) {
      const cost = this.#pictures.get(clip.camera_id) * rate, add = (clip.size_bytes - this.#lightSize(clip)) * rate / length(clip);
      if ((bytes + add) * (was.has(clip.camera_id) ? .8 : 1.1) > speed) continue;
      if (pictures + cost > work * (was.has(clip.camera_id) ? 1.1 : 1)) { more ||= pictures + cost; continue; }
      pictures += cost;
      bytes += add;
      chosen.add(clip.camera_id);
    }
    return { chosen, pictures, more };
  }
  #pictures = new Map(Object.entries(pref.get('pictures', {}))); // of a camera in a second

  /** Whether the line can bring clips as fast as they are played. What was measured is less than what it can do. */
  #keepsUp(clip, rate) { return !this.#speed || this.#speed * 1.5 > clip.size_bytes / ((clip.end - clip.start) / rate); }

  #lightSize(clip) { return clip.size_bytes * (this.#share.get(clip.camera_id) ?? SHARE); }

  /**
   * Leaves out keyframes when the line cannot bring all of them as fast as they are
   * played. runway is for how many ms of watching everything is there. While it is long,
   * nothing is missing, so there is time to try more of them. anew tells that playback begins
   * somewhere else, where everything is needed at the same time.
   */
  thin(next, rate, runway, anew) {
    if (!next.length) return;
    // Clips of several cameras play at the same time, so it is the time from the first to the last that counts.
    let bytes = 0, time = 0, reached = -Infinity;
    for (const clip of next) {
      bytes += this.#lightSize(clip);
      time += Math.max(0, clip.end - Math.max(clip.start, reached));
      reached = Math.max(reached, clip.end);
    }
    const now = performance.now(), need = RESERVE * bytes / (time / rate) / (this.#speed || UNKNOWN);
    const every = Math.min(THINNEST, Math.max(1, Math.ceil(anew ? 2 * need : need)));
    if (anew || (every > this.every && runway < SHORT)) {
      this.every = every;
    } else if (this.every > 1 && (runway > LONG || (every < this.every && runway > SHORT / 2)) && now - this.#changed > TRY) {
      this.every--;
    } else return;
    this.#changed = now;
  }
  #changed = 0;

  /** How many ms before it is needed the first of these has to begin, so that all come in time. */
  ahead(missing) {
    const bytes = missing.slice(0, LANES).reduce((sum, [clip, light]) => sum + (light ? this.#lightSize(clip) / this.every : clip.size_bytes), 0);
    return 500 + (this.#speed ? 1.5 * bytes / this.#speed : 1500);
  }

  /** Learns the speed of the line from what it brings while something is always on the way. */
  #measure(size) {
    this.#got += size;
    const now = performance.now(), took = now - this.#since;
    if (this.#got > ENOUGH && took > 60) { // sooner it came out of some memory on the way
      const speed = this.#got / took;
      if (!this.#speed || !this.busy || speed > this.#speed) this.#speed = this.#speed ? this.#speed * .5 + speed * .5 : speed;
      pref.set('line', Math.round(this.#speed));
      this.#since = now;
      this.#got = 0;
    }
  }

  /**
   * Keeps these clips, each as [clip, light] and the most urgent first, and forgets all
   * others. New ones are only loaded when the network has nothing more important to do. At
   * a high speed nothing is: a clip played from its address comes in small pieces, each
   * of which costs a journey to the server and back, so it would never catch up.
   */
  want(list, idle, rate = 1) {
    if (saving()) list = list.slice(0, fast(rate) ? SAVING : 1);
    let room = MEMORY;
    const size = ([clip, light]) => (light ? this.#lightSize(clip) : clip.size_bytes);
    const keep = list.filter(one => size(one) < LARGE && (room -= size(one)) > 0), keys = new Set(keep.map(([clip, light]) => keyOf(clip, light)));
    for (const [key, item] of this.#items) if (!keys.has(key)) this.#drop(key, item);
    this.#hurry = idle || (fast(rate) && !quick(rate));
    if (!this.#hurry) return;
    const most = quick(rate) ? LANES : fast(rate) ? LOADS : 1;
    for (const [clip, light] of keep) {
      // Large clips must not stand in the way of light ones, which are needed sooner.
      const all = [...this.#items.values()].filter(item => !item.blob && !item.failed), loading = light ? all.filter(item => item.light) : all;
      if (loading.length >= most || all.length > LANES) break;
      if (loading.length >= LOADS && this.#speed && loading.reduce((sum, item) => sum + Math.max(0, item.size - item.got), 0) / this.#speed > QUEUE) break;
      if (!this.#items.has(keyOf(clip, light))) this.#load(clip, light, !fast(rate));
    }
  }

  #drop(key, item) {
    this.#items.delete(key);
    if (!item.blob) item.stop.abort();
  }

  /** Gets a clip piece by piece and waits whenever the player needs the network. */
  async #pieces(clip, signal) {
    const all = [];
    for (let at = 0; at < clip.size_bytes;) {
      while (!this.#hurry && !signal.aborted) await new Promise(resolve => setTimeout(resolve, 50));
      const res = await request(videoURL(clip), { signal, headers: { Range: `bytes=${at}-${at + PIECE - 1}` } });
      if (!res.ok) throw new Error(res.status);
      const piece = await res.blob();
      if (res.status !== 206) return piece; // something on the way sends all of it
      all.push(piece);
      at += piece.size;
      const whole = +res.headers.get('Content-Range')?.split('/')[1];
      if (!piece.size || at >= whole) break;
    }
    return new Blob(all, { type: 'video/mp4' });
  }

  /** What is known about a camera helps right at the beginning the next time. */
  #remember(name, map, clip, value) {
    const old = map.get(clip.camera_id);
    map.set(clip.camera_id, Math.round((old ? (old + value) / 2 : value) * 1000) / 1000);
    if (!old || Math.abs(old - value) > old / 5) pref.set(name, Object.fromEntries(map));
  }

  /** Gets a clip at once and watches how fast it comes. */
  async #whole(clip, light, item) {
    const every = this.every, res = await request(addressOf(clip, light, every), { signal: item.stop.signal });
    if (!res.ok) throw new Error(res.status);
    item.size = +res.headers.get('Content-Length') || item.size;
    const pictures = +res.headers.get('X-Pictures');
    if (pictures) this.#remember('pictures', this.#pictures, clip, pictures * 1000 / Math.max(1, clip.end - clip.start));
    if (!res.body) return res.blob();
    const parts = [], reader = res.body.getReader();
    for (let part = await reader.read(); !part.done; part = await reader.read()) {
      parts.push(part.value);
      item.got += part.value.length;
      this.#measure(part.value.length);
    }
    if (light && item.got < clip.size_bytes) this.#remember('keyframes', this.#share, clip, Math.min(1, every * item.got / clip.size_bytes));
    return new Blob(parts, { type: 'video/mp4' });
  }

  #load(clip, light, gently) {
    const item = { light, size: light ? this.#lightSize(clip) / this.every : clip.size_bytes, got: 0, blob: null, failed: false, stop: new AbortController(), done: null };
    this.#items.set(keyOf(clip, light), item);
    const { signal } = item.stop;
    if (![...this.#items.values()].some(one => one !== item && !one.blob && !one.failed)) { this.#since = performance.now(); this.#got = 0; }
    item.done = (gently ? this.#pieces(clip, signal) : this.#whole(clip, light, item))
      .then(blob => { item.blob = blob; })
      .catch(() => { item.failed = true; }); // the video element tries it again and tells why
  }

  /** Whether a clip is worth waiting for: it comes into memory as a whole. */
  takes(clip, light) { return (light ? this.#lightSize(clip) : clip.size_bytes) < LARGE && !this.#items.get(keyOf(clip, light))?.failed; }
  get(key) { return this.#items.get(key)?.blob; }
  /** The clip once it is loaded, or nothing when that failed. */
  async whole(key) { const item = this.#items.get(key); await item?.done; return item?.blob; }
  loading(key) { const item = this.#items.get(key); return !!item && !item.blob && !item.failed; }
  clear() { this.want([]); }
}

// Which clips playback needs next, and those of them that are kept in memory.
//
// At 16× a clip of half a minute is over in two seconds, too soon to open the
// next one. So the faster it plays, the more clips are loaded ahead.
import { request, saving, videoURL } from './util.js';

const AHEAD = 20000, FAST_AHEAD = 45000; // of real time, enough to bridge some seconds of a bad network
const PER_CAMERA = 40;
const FAST = 4; // from this speed on
const SAVING = 2; // clips in memory while saving data, only at a high speed
const LOADS = 2; // at once: browsers open only six connections to a server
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
  let left = (fast(rate) ? FAST_AHEAD : AHEAD) * Math.max(1, rate);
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

/** Whole clips in memory. A video element reads the first one of a camera on its own. */
export class ClipCache {
  #items = new Map(); // clip id -> {blob, size, stop}

  /**
   * Keeps these clips, the most urgent first, and forgets all others. New ones
   * are only loaded when the network has nothing more important to do. At a high
   * speed nothing is: a clip played from its address comes in small pieces, each
   * of which costs a journey to the server and back, so it would never catch up.
   */
  want(list, idle, rate = 1) {
    // The clip that follows is still opened by the player.
    if (saving()) list = list.slice(0, fast(rate) ? SAVING : 0);
    let room = MEMORY;
    const keep = list.filter(clip => clip.size_bytes < LARGE && (room -= clip.size_bytes) > 0), ids = new Set(keep.map(clip => clip.id));
    for (const [id, item] of this.#items) if (!ids.has(id)) this.#drop(id, item);
    if (!idle && !fast(rate)) return;
    for (const clip of keep) {
      const loading = [...this.#items.values()].filter(item => !item.blob && !item.failed).length;
      if (loading >= LOADS) break;
      if (!this.#items.has(clip.id)) this.#load(clip);
    }
  }

  #drop(id, item) {
    this.#items.delete(id);
    if (!item.blob) item.stop.abort();
  }

  #load(clip) {
    const item = { blob: null, failed: false, stop: new AbortController(), done: null };
    this.#items.set(clip.id, item);
    item.done = request(videoURL(clip), { signal: item.stop.signal })
      .then(res => (res.ok ? res.blob() : Promise.reject(new Error(res.status))))
      .then(blob => { item.blob = blob; })
      .catch(() => { item.failed = true; }); // the video element tries it again and tells why
  }

  get(id) { return this.#items.get(id)?.blob; }
  /** The clip once it is loaded, or nothing when that failed. */
  async whole(id) { const item = this.#items.get(id); await item?.done; return item?.blob; }
  loading(id) { const item = this.#items.get(id); return !!item && !item.blob && !item.failed; }
  clear() { this.want([]); }
}

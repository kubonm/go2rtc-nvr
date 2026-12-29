// Client-side index of recordings: loads whole days on demand and answers
// "which clip covers this moment" without asking the server again.
import { addDays, api, dayKey, dayStart, toClip } from './util.js';

const byStart = (a, b) => a.start - b.start;

/** Index of the last clip starting at or before ms, or -1. */
function lastBefore(list, ms) {
  let lo = 0, hi = list.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (list[mid].start <= ms) lo = mid + 1; else hi = mid;
  }
  return lo - 1;
}

const EVENT_GAP = 60e3, LONG = 2 * 60e3, DAY = 864e5;

/**
 * Joins clips that follow each other closely, also of several cameras, into
 * events. Returns the newest event first, and each one as its clips from the
 * oldest. Continuous recording has no events, also not the one of a Tapo camera.
 */
export function groupEvents(list) {
  const events = [];
  let open = null, end = 0;
  for (const clip of list.toSorted(byStart)) {
    if (clip.trigger === 'continuous' || (clip.trigger === 'tapo' && clip.end - clip.start > LONG)) {
      events.push([clip]);
    } else if (open && clip.start - end <= EVENT_GAP) {
      open.push(clip);
      end = Math.max(end, clip.end);
    } else {
      events.push(open = [clip]);
      end = clip.end;
    }
  }
  return events.reverse();
}

/** The clip whose picture stands for the event: the one with the largest motion, otherwise the first. */
export function cover(event) {
  const shown = event.filter(c => c.has_thumb);
  return shown.reduce((best, c) => ((c.motion_size || 0) > (best.motion_size || 0) ? c : best), shown[0] || event[0]);
}

const fetchDays = (from, to) => api.get('api/recordings?' + new URLSearchParams({ from: new Date(from).toISOString(), to: new Date(to).toISOString(), limit: 0 }));

export class ClipIndex extends EventTarget {
  #days = new Map(); // day key -> { day, request }
  #cams = new Map(); // camera id -> clips sorted by start
  #ids = new Map();

  /** Loads all days touching [from, to]. */
  async ensure(from, to) {
    to = Math.min(to, Date.now());
    const waits = [];
    let missing = null; // first day of a run that has to be fetched
    for (let day = dayStart(from); ; day = addDays(day, 1)) {
      const known = day > to || this.#days.has(dayKey(day));
      if (!known) missing ??= day;
      if (known && missing !== null) {
        waits.push(this.#load(missing, day));
        missing = null;
      }
      if (day > to) break;
      if (this.#days.has(dayKey(day))) waits.push(this.#days.get(dayKey(day)).request);
    }
    await Promise.all(waits);
  }

  #load(from, to) {
    const days = [];
    for (let day = from; day < to; day = addDays(day, 1)) days.push(day);
    const request = fetchDays(from, to).then(data => {
      for (const rec of data.recordings) this.#insert(toClip(rec));
      this.#changed();
    });
    for (const day of days) this.#days.set(dayKey(day), { day, request });
    request.catch(() => days.forEach(day => this.#days.delete(dayKey(day)))); // retry later
    return request;
  }

  #refreshing = null; #again = false;

  /**
   * Loads everything again that is there. Until it comes nothing disappears, and
   * then only what is different changes, so lists stay under the finger.
   */
  refresh() {
    if (this.#refreshing) { this.#again = true; return this.#refreshing; }
    this.#refreshing = this.#renew().finally(() => {
      this.#refreshing = null;
      if (this.#again) { this.#again = false; this.refresh().catch(() => {}); }
    });
    return this.#refreshing;
  }

  async #renew() {
    // What is on its way comes first, so that nothing older arrives afterwards.
    await Promise.allSettled([...this.#days.values()].map(d => d.request));
    const before = [...this.#ids.keys()]; // a clip saved meanwhile may be missing in the answer
    const days = [...this.#days.values()].map(d => d.day).sort((a, b) => a - b), loads = [];
    for (let i = 0; i < days.length;) {
      const from = days[i];
      let to = from;
      while (days[i] === to) { to = addDays(to, 1); i++; }
      loads.push(fetchDays(from, to));
    }
    const recordings = (await Promise.all(loads)).flatMap(data => data.recordings);
    const fresh = new Set(recordings.map(rec => rec.id)), keys = new Set(days.map(dayKey));
    for (const id of before) {
      const clip = this.#ids.get(id);
      if (clip && !fresh.has(id) && keys.has(dayKey(clip.start))) this.#forget(id);
    }
    for (const rec of recordings) if (!this.#replace(rec)) this.#insert(toClip(rec));
    this.#changed();
  }

  /** The clip stays the same object, because a player may be showing it. */
  #replace(rec) {
    const clip = this.#ids.get(rec.id);
    if (!clip) return false;
    const now = toClip(rec);
    for (const key of Object.keys(clip)) if (!(key in now)) delete clip[key];
    Object.assign(clip, now);
    return true;
  }

  #forget(id) {
    const clip = this.#ids.get(id);
    if (!clip) return;
    this.#ids.delete(id);
    const list = this.#cams.get(clip.camera_id);
    list.splice(list.indexOf(clip), 1);
  }

  /** Something else was found out about a clip. */
  change(rec) { if (this.#replace(rec)) this.#changed(); }

  #insert(clip) {
    if (this.#ids.has(clip.id)) return;
    this.#ids.set(clip.id, clip);
    if (!this.#cams.has(clip.camera_id)) this.#cams.set(clip.camera_id, []);
    const list = this.#cams.get(clip.camera_id);
    list.splice(lastBefore(list, clip.start) + 1, 0, clip);
  }

  #changed() { this.dispatchEvent(new Event('change')); }

  add(clip) { this.#insert(clip); this.#changed(); }

  /** Takes over changed marks. A kept Tapo clip becomes a copy with another id. */
  update(rec, id = rec.id) {
    const clip = this.#ids.get(id);
    if (!clip) return;
    if (id !== rec.id) {
      this.#ids.delete(id);
      this.#ids.set(rec.id, clip);
      clip.id = rec.id;
      clip.external = false;
    }
    clip.locked = rec.locked;
    clip.false_alarm = rec.false_alarm;
    this.#changed();
  }

  get(id) { return this.#ids.get(id); }

  remove(ids) {
    for (const id of ids) this.#forget(id);
    this.#changed();
  }

  of(cameraId) { return this.#cams.get(cameraId) || []; }

  /** A kept section would only interrupt the clip it was taken from. */
  #copied(clip) { return !!clip.section_of && this.#ids.has(clip.section_of); }

  /** The clip covering ms. When a pre-buffer makes two overlap, the later wins. */
  at(cameraId, ms) {
    const list = this.of(cameraId);
    for (let i = lastBefore(list, ms), n = 0; i >= 0 && n < 4; i--, n++) {
      if (ms < list[i].end && !this.#copied(list[i])) return list[i];
    }
    return null;
  }

  /** {clip, distance in ms} of the clip closest to ms that passes the test, or null. */
  nearest(cameraIds, ms, test) {
    let best = null;
    for (const clip of cameraIds.flatMap(id => this.of(id))) {
      const distance = Math.max(clip.start - ms, ms - clip.end, 0);
      if ((!best || distance < best.distance) && test(clip)) best = { clip, distance };
    }
    return best;
  }

  next(cameraId, ms) {
    const list = this.of(cameraId);
    let i = lastBefore(list, ms) + 1;
    while (list[i] && this.#copied(list[i])) i++;
    return list[i] || null;
  }

  /** The moment that is delta ms of recordings away from ms, without the time between them. */
  along(cameraIds, ms, delta) {
    const parts = [];
    for (const { start, end } of this.range(cameraIds, ms - DAY, ms + DAY)) {
      const last = parts.at(-1);
      if (last && start <= last.end) last.end = Math.max(last.end, end); else parts.push({ start, end });
    }
    if (!parts.length) return ms + delta;
    let i = parts.findIndex(part => part.end > ms);
    if (i < 0) i = parts.length - 1;
    let to = Math.min(parts[i].end, Math.max(parts[i].start, ms)) + delta;
    for (; to >= parts[i].end && parts[i + 1]; i++) to += parts[i + 1].start - parts[i].end;
    for (; to < parts[i].start && parts[i - 1]; i--) to -= parts[i].start - parts[i - 1].end;
    return Math.min(parts[i].end - 100, Math.max(parts[i].start, to));
  }

  /**
   * {start, end} of the recording around ms, or null. Overlapping clips of
   * several cameras count as one event, unless it would be longer than max.
   */
  around(cameraIds, ms, max) {
    const hits = cameraIds.map(id => {
      const clip = this.at(id, ms);
      if (!clip) return null;
      const next = this.next(id, clip.start); // its pre-buffer may start earlier
      return { start: clip.start, end: next ? Math.min(clip.end, next.start) : clip.end };
    }).filter(clip => clip && clip.end > ms);
    if (!hits.length) return null;
    const longest = hits.reduce((a, b) => (b.end - b.start > a.end - a.start ? b : a));
    if (cameraIds.length === 1) return longest;
    for (let { start, end } = longest; ;) {
      const list = this.range(cameraIds, start, end);
      const from = Math.min(start, list[0].start), to = Math.max(...list.map(clip => clip.end));
      if (to - from > max) return longest;
      if (from === start && to === end) return { start, end };
      start = from; end = to;
    }
  }

  /** Clips of several cameras overlapping [from, to), oldest first. */
  range(cameraIds, from, to) {
    const out = [];
    for (const id of cameraIds) {
      for (const clip of this.of(id)) {
        if (clip.start >= to) break;
        if (clip.end > from) out.push(clip);
      }
    }
    return out.sort(byStart);
  }
}

/** Shared by all views. */
export const clips = new ClipIndex();

// How well playback goes on this device. It is told to the NVR only while access
// for debugging is allowed, which shows whether the line or the computer is slow.
import { api } from './util.js';
import { state } from './state.js';

const EVERY = 15000, SHORT = 2000; // ms
const FAST = 4, HARDLY = 300; // slower than that, only a playback that had to wait is worth telling

export class PlayStats {
  #now = null;

  /** One turn of the clock: what every camera does, and why it waits. */
  add(dt, rate, tiles, { speed: line, every }, held, whole, still) {
    if (!state.me?.debugging) return;
    const now = this.#now ??= { rate, cameras: tiles.map(x => x.cam.id), ms: 0, waiting_ms: 0, held_ms: 0, still_ms: 0, waits: 0, why: {}, light_ms: 0, pictures: 0, dropped: 0, waited: false, counts: new Map() };
    now.ms += dt;
    now.line_mbit = Math.round(line * 8 / 100) / 10; // from bytes a ms
    now.every = every;
    now.whole = whole;
    now.still_ms = Math.max(now.still_ms, still); // the longest time a whole clip showed no new picture
    let waits = false;
    for (const { video: v, clip, ready } of tiles) {
      if (!clip) continue;
      const light = v.dataset.clip !== clip.id;
      if (light) now.light_ms += dt / tiles.length;
      const { totalVideoFrames: all, droppedVideoFrames: dropped } = v.getVideoPlaybackQuality(), [a, d] = now.counts.get(v) || [all, dropped];
      if (all > a) { now.pictures += all - a; now.dropped += Math.max(0, dropped - d); }
      now.counts.set(v, [all, dropped]);
      now.size = `${v.videoWidth}x${v.videoHeight}`;
      if (ready) continue;
      waits = true;
      const why = [v.getAttribute('src') ? (v.blobURL ? 'memory' : 'line') : 'loading', v.currentTime > 1 ? 'middle' : 'start', light ? 'light' : 'whole'].join(' ');
      now.why[why] = Math.round((now.why[why] || 0) + dt);
    }
    if (waits) now.waiting_ms += dt;
    if (held) now.held_ms += dt; // all cameras stand still
    if (waits && !now.waited) now.waits++;
    now.waited = waits;
    if (now.ms > EVERY) this.send();
  }

  send() {
    const now = this.#now;
    this.#now = null;
    if (!now || now.ms < SHORT || (now.rate < FAST && now.waiting_ms < HARDLY && now.still_ms < HARDLY)) return;
    const { rate, cameras, ms, waiting_ms, held_ms, still_ms, waits, why, light_ms, pictures, dropped, line_mbit, size, every, whole } = now;
    api.post('api/playback', {
      rate, cameras, ms: Math.round(ms), waiting_ms: Math.round(waiting_ms), held_ms: Math.round(held_ms), still_ms: Math.round(still_ms), waits, why, light_ms: Math.round(light_ms), pictures, dropped, line_mbit, size, every, whole,
      cores: navigator.hardwareConcurrency || 0, browser: navigator.userAgent.match(/(Firefox|Edg|Chrome|Safari)\/\d+/)?.[0] || '',
    }).catch(() => {});
  }
}

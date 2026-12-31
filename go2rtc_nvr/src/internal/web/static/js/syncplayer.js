// Plays the recordings of one or more cameras against a common wall clock.
//
// The first tile with a clip is the master: the clock follows its video, so a
// slow network holds the clock instead of tearing the cameras apart. The other
// tiles are nudged to it. Without any clip the clock runs by itself or jumps to
// the next recording.
import { again, clockShort, h, icon, iconButton, pref, setIcon } from './util.js';
import { t } from './i18n.js';
import { arrange, place } from './stage.js';
import { Zoom } from './zoom.js';
import { gestures } from './gestures.js';
import { colorOf } from './colors.js';
import { sound, unlock } from './sound.js';
import { Melt } from './melt.js';
import { PlayStats } from './playstats.js';
import { addressOf, ClipCache, fast, keyOf, quick, upcoming } from './ahead.js';

const MAX_WAIT = 4000; // a broken clip must not block the other cameras forever
const LOOK_AHEAD = 300; // ms between looks at what comes next
const TELL = 50; // ms between changes of the clock and the timeline; a wall tablet has better things to do
const LATE = 5000; // ms before the end of a clip from which the next one is opened, loaded or not
const GRACE = 600; // ms that the other cameras play on at a high speed while one has no picture
const SOON = 15000; // ms of watching: a clip that begins within them is loaded even while a camera waits
const BEHIND = 1.5, CATCH_UP = 5000; // seconds a camera may be off before it jumps, and ms until it may do that again
const BEHIND_LIGHT = .15, BEHIND_WHOLE = .3, CATCH_UP_QUICK = 1000; // the same for a clip in memory at a high speed, where nobody can catch up by playing faster
const NEAR_END = 1000; // ms of watching: so close to its end a clip stays in the version that plays
const STUCK = 300; // ms without a new picture after which fewer cameras are played as a whole
const UNEVEN = 100, ROUGH = 500; // ms without one from which on it does not go well, and for how long in all that is no better than keyframes
const RELIEF = 2000; // ms until that has helped
const LEARNED = 7 * 86400e3; // ms for which it is remembered what the decoder can do
const WORK = 400; // pictures a second that nearly every device can decode
const PROVEN = 8000; // ms without waiting, after which more is tried
const STEP = 1000 / 15; // a frame of a usual camera, where the browser does not tell

/** Goes to a moment of a video and returns the time of the frame that is shown then, or null when it is not known. */
let told = false; // not every phone tells about frames while the video stands still
const present = (video, at) => new Promise(resolve => {
  let timer = setTimeout(() => done(null), 2000);
  const call = video.requestVideoFrameCallback((_, { mediaTime }) => done(mediaTime));
  const seeked = () => { clearTimeout(timer); timer = setTimeout(() => done(null), 150); }; // the same frame may not be told again
  function done(time) {
    told ||= time !== null;
    clearTimeout(timer);
    video.cancelVideoFrameCallback(call);
    video.removeEventListener('seeked', seeked);
    resolve(time);
  }
  video.addEventListener('seeked', seeked);
  video.currentTime = at;
});

let lead = 150; // ms from the start of a video to its first picture on this device
let opening = 250; // ms from opening a video in its middle to the picture there

class Tile {
  clip = null; failed = false; stepping = false;
  #begun = null; // the clip that already plays behind the current one, see begin
  #ms = 0; #shown = null; #length = 0; #jumped = 0;
  #other = null; // the other version of the current clip behind it, see #exchange

  constructor(player, cam) {
    this.player = player; this.cam = cam;
    const video = () => h('video', { playsInline: true, muted: true, preload: 'auto' });
    this.video = video(); this.spare = video(); this.spare.className = 'spare';
    this.melt = new Melt();
    this.spinner = h('div', { class: 'spinner', hidden: true });
    this.gapText = h('span'); this.gapNext = h('b');
    this.gap = h('button', { type: 'button', class: 'tile-gap', hidden: true, onclick: () => player.jumpToNext(cam.id) }, this.gapText, this.gapNext);
    this.name = h('strong', { class: 'tile-name' }, cam.name);
    this.focusBtn = iconButton('expand', '', () => player.setFocus(player.focus ? null : cam.id));
    let touch = false, asleep = false, toggled = false, timer = 0;
    const toggle = () => { toggled = true; player.toggle(); this.#flash(player.playing ? 'play' : 'pause'); };
    this.el = h('div', {
      class: 'tile',
      onpointerdown: e => { touch = e.pointerType === 'touch'; asleep = touch && player.controlsHidden(); },
      onclick: e => {
        // The first touch only brings the hidden controls back.
        if (e.target.closest('button') || e.detail > 1 || asleep) return;
        clearTimeout(timer);
        toggled = false;
        // A finger gets its answer at once. Among more cameras a double click of
        // the mouse chooses one, so wait whether it comes.
        if (!touch && player.tiles.length > 1) timer = setTimeout(toggle, 250);
        else toggle();
      },
      // A finger skips on the sides, like in other video apps.
      ondblclick: e => {
        if (e.target.closest('button')) return;
        clearTimeout(timer);
        if (toggled) { toggled = false; player.toggle(); } // take back what the first click did
        const box = this.el.getBoundingClientRect(), x = (e.clientX - box.left) / box.width;
        if (touch && (x < .35 || x > .65)) return this.#skip(x < .5 ? -1 : 1);
        if (player.tiles.length > 1) return player.setFocus(player.focus ? null : cam.id);
        player.onFullscreen();
      },
    },
      this.video, this.spare, ...this.melt.layers, this.gap, this.spinner,
      this.name, this.focusBtn);
    this.zoom = new Zoom(this.el, [this.video, this.spare, ...this.melt.layers]);
    gestures(this.el, { zoomed: () => this.zoom.scale > 1, hold: on => player.hold(on, this), drag: (part, done) => player.onDrag(part, done, this) });
    for (const v of [this.video, this.spare]) {
      v.addEventListener('error', async () => {
        const src = v.getAttribute('src'), shown = v === this.video && this.clip;
        if (!src) return;
        if (shown) { this.failed = true; this.#overlay(); }
        if (!await again(v, src) || v !== this.video || this.clip !== shown) return;
        release(v);
        this.clip = null; // the next refresh opens it again at the same place
        player.refresh();
      });
      for (const name of ['canplay', 'seeked', 'seeking', 'waiting']) v.addEventListener(name, () => {
        if (v === this.video) this.#overlay();
        else if (this.exchanging) player.refresh(false);
      });
    }
  }

  /** Tells what a gesture does while it lasts, '' ends it. */
  note(text) {
    this.sign ??= h('div', { class: 'tile-note', role: 'status' });
    this.sign.textContent = text;
    if (text) this.el.append(this.sign); else this.sign.remove();
  }

  #flash(name) {
    this.el.querySelector('.flash')?.remove();
    const mark = h('div', { class: 'flash', onanimationend: () => mark.remove() }, icon(name));
    this.el.append(mark);
  }

  #skip(direction) {
    this.player.seek(this.player.cursor + direction * 10e3);
    const mark = h('div', { class: 'skip' + (direction > 0 ? ' next' : ''), onanimationend: () => mark.remove() }, direction > 0 ? '+10 s' : '−10 s');
    this.el.append(mark);
  }

  /** The video is over. That may be sooner than the clip says: Tapo cameras name files by the event. */
  get over() { return !!this.clip && this.video.ended; }
  get ready() { return !this.clip || this.failed || (!this.video.seeking && this.video.readyState >= 3) || this.video.ended; }
  /** Wall-clock position of the video. */
  get time() { return this.video.ended ? this.clip.end : this.clip.start + this.video.currentTime * 1000; }

  /** Brings the tile to the moment ms. */
  sync(ms, { play, rate, exact, master }) {
    if (exact || !play) { this.#takeBack(); this.#seen = null; }
    const clip = this.player.clips.at(this.cam.id, ms);
    const changed = clip?.id !== this.clip?.id;
    if (changed) this.#show(clip, ms);
    else if (this.exchanging) this.#exchange(play ? rate : 0);
    this.#ms = ms;
    // Keyframes alone would jump from one to the next.
    if (clip && play && !this.failed && this.video.dataset.clip === keyOf(clip, true)) this.melt.follow(this.video); else this.melt.stop();
    if (!clip) return this.#overlay();
    if (+this.video.dataset.from > (ms - clip.start) / 1000 + .5) load(this.video, clip, true, null, this.player.cache.every, (ms - clip.start) / 1000); // it was loaded from a later moment

    const v = this.video, want = Math.min((ms - clip.start) / 1000, v.duration || Infinity), drift = v.currentTime - want;
    if (play && this.yields) { v.pause(); return this.#overlay(); }
    // A jump makes the camera load anew, and all others wait for it. So a small
    // difference goes away by playing faster or slower, and a jump is not repeated soon.
    const now = performance.now();
    // In memory it costs little, among keyframes nothing.
    const cheap = quick(rate) && v.blobURL, most = !cheap ? BEHIND : this.whole ? BEHIND_WHOLE : BEHIND_LIGHT;
    const far = !master && !v.seeking && !v.ended && v.readyState > 0 && Math.abs(drift) > most * Math.max(1, rate) && now - this.#jumped > (cheap ? CATCH_UP_QUICK : CATCH_UP);
    if ((exact || changed || far) && Math.abs(drift) > (exact ? .02 : cheap ? most * rate : .5)) {
      v.currentTime = far && this.whole ? Math.min(want + rate * lead / 1000, v.duration) : want; // until it is there the others have gone on
      if (far) this.#jumped = now;
    }
    const speed = master ? rate : rate * Math.min(1.3, Math.max(.7, 1 - drift));
    if (Math.abs(v.playbackRate - speed) > .01) v.playbackRate = Math.min(16, speed);
    if (play && v.paused && !v.ended && !this.failed) sound.play(v);
    else if (!play && !v.paused) v.pause();
    this.#overlay();
  }

  #show(clip, ms) {
    this.failed = false;
    this.#length = 0;
    this.clip = clip;
    this.video.pause();
    const begun = this.#begun?.id === clip?.id;
    if (!begun) this.#takeBack();
    this.#begun = null;
    if (!clip) return;
    const { cache, rate } = this.player, light = this.#light(clip), key = keyOf(clip, light);
    if (this.#holds(this.spare, clip)) this.#swap(); // already preloaded: seamless change
    else if (this.video.dataset.clip !== key) {
      if (fast(rate) && cache.loading(key)) this.#await(clip, light);
      else load(this.video, clip, light, cache.get(key), cache.every, (ms - clip.start) / 1000);
    }
    if (this.video.currentTime && !begun) this.video.currentTime = 0;
  }

  /** Whether a video has this clip, whole or light. A light one is of no use for playing slowly. */
  #holds(video, clip) {
    const key = video.dataset.clip;
    return key === keyOf(clip) || (this.player.light && key === keyOf(clip, true));
  }

  /** Whether to play the light version of a clip: at a high speed, as long as the whole one is not in memory. */
  #light(clip, fast = this.player.light) {
    if (!fast) return false;
    if (!this.player.fluid.has(clip.camera_id)) return true;
    const whole = keyOf(clip);
    return !this.player.cache.get(whole) && ![this.video, this.spare].some(v => v.dataset.clip === whole && v.blobURL);
  }

  #swap() {
    this.#other = null;
    [this.video, this.spare] = [this.spare, this.video];
    this.video.className = ''; this.spare.className = 'spare';
    this.video.muted = this.spare.muted; this.spare.muted = true;
    release(this.spare);
  }

  /** Whether the light version plays although the whole clip should, or the other way round. */
  get exchanging() {
    const { clip, player } = this;
    if (!clip || this.failed) return false;
    const light = this.#light(clip);
    if (this.video.dataset.clip === keyOf(clip, light)) return false;
    return light || !player.light || this.left > NEAR_END;
  }
  /** How long the clip will still play, in ms of watching. */
  get left() { return this.clip ? (this.clip.end - this.#ms) / this.player.rate : 0; }

  /** The other version of the same clip opens behind the one that is seen, and takes its place at the same moment. */
  #exchange(rate) {
    const { video: v, spare, clip } = this, { cache } = this.player, light = this.#light(clip), key = keyOf(clip, light);
    const hurry = this.yields;
    if (!v.getAttribute('src') || v.readyState < 2) { // nothing to see yet
      load(v, clip, light, cache.get(key));
      v.currentTime = Math.max(0, (this.#ms - clip.start) / 1000);
      return;
    }
    if (this.#other?.key !== key || spare.dataset.clip !== key) {
      this.#takeBack();
      this.#other = { key, since: 0, plays: false, shown: false };
      return load(spare, clip, light, cache.get(key));
    }
    const other = this.#other, now = performance.now();
    if (!spare.readyState || spare.seeking) return;
    if (!other.since) { // it opens where the current one will be by then
      other.since = now;
      spare.currentTime = Math.min((hurry ? (this.#ms - clip.start) / 1000 : v.currentTime) + rate * opening / 1000, spare.duration || Infinity);
      return;
    }
    if (spare.readyState < 2) return;
    if (!rate || hurry) return this.#swap();
    if (!other.ready) { other.ready = true; opening = Math.min(1000, Math.max(100, opening * .5 + (now - other.since) * .6)); }
    if (other.shown) return this.#swap();
    if (other.plays || spare.currentTime - v.currentTime > rate * lead / 1000) return;
    other.plays = true;
    const shown = () => { other.shown = true; };
    if (spare.requestVideoFrameCallback) spare.requestVideoFrameCallback(shown); else spare.addEventListener('playing', shown, { once: true });
    spare.playbackRate = Math.min(16, rate);
    sound.play(spare);
  }

  /**
   * A video needs a moment until it shows its first picture. So the next clip begins
   * to play behind the current one just before that ends, and changes places with it
   * once it has a picture. Returns the time to go on from when that has happened.
   */
  begin(next, rate) {
    const { video: v, spare } = this;
    if (this.#begun) {
      if (this.#begun.id !== next.id || (!this.#begun.shown && !v.ended)) return null;
      return next.start + spare.currentTime * 1000;
    }
    // Where two overlap the later one wins, see ClipIndex.at.
    const length = Math.min(v.duration || Infinity, (Math.min(this.clip.end, next.start) - this.clip.start) / 1000);
    if (!this.#holds(spare, next) || spare.readyState < 3 || spare.seeking || (length - v.currentTime) * 1000 / rate > lead) return null;
    const begun = this.#begun = { id: next.id, shown: false }, start = performance.now();
    const shown = () => {
      begun.shown = true;
      lead = Math.min(400, Math.max(50, lead * .6 + (performance.now() - start) * .4));
    };
    if (spare.requestVideoFrameCallback) spare.requestVideoFrameCallback(shown); else spare.addEventListener('playing', shown, { once: true });
    spare.playbackRate = Math.min(16, rate);
    sound.play(spare);
    return null;
  }

  #takeBack() {
    if (!this.#begun) return;
    this.#begun = null;
    this.spare.pause();
    this.spare.currentTime = 0;
  }

  /** Whether the whole clip plays from memory, and whether the device is too slow for that. */
  get whole() { return !!this.clip && this.video.dataset.clip === keyOf(this.clip) && !!this.video.blobURL; }
  /** The device cannot decode all whole clips and this one is to be played light: it stops at once to help the others. */
  get yields() { return this.player.strained && this.whole && this.exchanging; }
  /**
   * For how many ms a whole clip has shown no new picture. The browser says only after
   * seconds that it waits: until then the time of the clip goes on without a picture.
   * Keyframes are rare anyway, so there it counts how long the browser waits for one.
   */
  stuck(now) {
    const v = this.video, { totalVideoFrames: all, droppedVideoFrames: dropped } = v.getVideoPlaybackQuality(), shown = all - dropped;
    const goes = this.whole ? v.paused || v.ended || v.duration - v.currentTime < this.player.rate * STUCK / 1000 || this.#seen?.shown !== shown : !this.clip || !v.blobURL || this.ready;
    if (goes || this.#seen?.v !== v) this.#seen = { v, shown, at: now };
    return now - this.#seen.at;
  }
  #seen = null;
  /** Whether the clip that should play is still being loaded into memory. */
  get awaited() { return !!this.clip && !this.video.getAttribute('src') && this.player.cache.loading(this.video.dataset.clip); }

  /** A clip that is nearly there comes sooner than one that is opened again. */
  async #await(clip, light) {
    const { video } = this, key = keyOf(clip, light);
    release(video);
    video.dataset.clip = key;
    const blob = await this.player.cache.whole(key);
    if (video.dataset.clip !== key || video.getAttribute('src')) return; // no longer wanted
    load(video, clip, light, blob);
    if (this.video === video) video.currentTime = Math.max(0, (this.#ms - clip.start) / 1000);
  }

  /** Shows the next or previous frame of the clip. Returns false when there is none. */
  async step(direction) {
    const v = this.video;
    const blind = async () => {
      const at = v.currentTime + direction * STEP / 1000;
      if (at < 0 || at > v.duration) return false;
      if (v.requestVideoFrameCallback) await present(v, at); else v.currentTime = at;
      return true;
    };
    if (!v.requestVideoFrameCallback) return blind();
    const known = this.#shown?.video === v && this.#shown.src === v.src && this.#shown.at === v.currentTime;
    // The browser tells the frame only after a move, however small.
    const beside = v.currentTime + (v.currentTime + .001 < v.duration ? .001 : -.001);
    const now = known ? this.#shown.frame : await present(v, beside) ?? v.currentTime;
    if (!told) return blind();
    let frame = null;
    if (direction < 0) {
      if (now < .004) return false;
      frame = await present(v, now - .003);
      if (frame === null || frame >= now) return false;
    } else {
      // Cameras do not keep the same time between frames. So it goes a little over
      // the shortest one seen, and on in small steps until the picture changes.
      const length = this.#length || 1 / 30;
      for (let n = 0; n < 40 && !(frame > now + .0005); n++) {
        const at = now + length * (1.2 + n * .25);
        if (at >= v.duration) break;
        frame = await present(v, at);
      }
      if (!(frame > now + .0005)) { v.currentTime = now; return false; }
      this.#length = Math.min(this.#length || 1, frame - now);
    }
    this.#shown = { video: v, src: v.src, at: v.currentTime, frame };
    return true;
  }

  /** Opens the clip that follows, so that the change to it is not visible. */
  prepare(clip, rate) {
    const { cache } = this.player, light = this.#light(clip, quick(rate)), key = keyOf(clip, light), { spare } = this;
    if (spare.dataset.clip === key || clip.id === this.clip?.id || this.exchanging || this.#begun) return;
    // The whole clip has come after the light one was opened. Close to the change there is no time for it.
    if (spare.dataset.clip === keyOf(clip, true) && this.clip && this.left < NEAR_END) return;
    const blob = cache.get(key);
    // It comes into memory as a whole, unless it is needed right now.
    const early = this.clip && Math.min(this.clip.end, clip.start) - this.#ms > LATE * rate;
    // Even then it is opened late: every open video takes a decoder, and phones have few.
    // At a high speed it always comes through the memory: loaded twice it would only take longer.
    if (early ? blob || cache.takes(clip, light) : !blob && (quick(rate) ? cache.takes(clip, light) : fast(rate) && cache.loading(key))) return;
    load(spare, clip, light, blob);
  }

  #overlay() {
    const none = !this.clip || this.failed;
    this.gap.hidden = !none;
    this.spinner.hidden = none || this.ready || this.stepping;
    if (!none) return;
    this.gapText.textContent = this.failed ? t('playback_failed') : t('gap');
    const next = this.player.clips.next(this.cam.id, this.#ms);
    this.gapNext.textContent = next ? t('gap_next', { time: clockShort(next.start) }) : '';
  }

  /** Whether what plays now and next is loaded far enough to leave the network to others. */
  supplied(rate) {
    // What plays from memory needs no network, even while the decoder cannot keep up.
    if (this.spare.dataset.clip && !this.spare.blobURL && this.spare.readyState < 4 && !this.spare.error) return false;
    const v = this.video;
    if (!this.clip || this.failed || v.ended || v.blobURL) return true;
    if (v.seeking || v.readyState < 3) return false;
    const { buffered } = v, end = buffered.length ? buffered.end(buffered.length - 1) : 0;
    return end >= Math.min(v.duration - .5, v.currentTime + 1.5 * rate);
  }

  /** Whether a video still gets something from its address. */
  get streams() {
    return [this.video, this.spare].some(v => {
      if (!v.getAttribute('src') || v.blobURL || v.error) return false;
      const { buffered } = v;
      return !buffered.length || buffered.end(buffered.length - 1) < v.duration - .5;
    });
  }

  unlock() { unlock(this.video); unlock(this.spare); }
  destroy() { this.melt.stop(); release(this.video); release(this.spare); this.el.remove(); }
}

function load(video, clip, light, blob, every, from = 0) {
  forget(video);
  video.dataset.clip = keyOf(clip, light);
  if (blob) video.blobURL = URL.createObjectURL(blob);
  video.dataset.from = light && !blob && from > 0 ? from : 0;
  video.src = video.blobURL || addressOf(clip, light, every, from);
}
function forget(video) {
  if (video.blobURL) URL.revokeObjectURL(video.blobURL);
  video.blobURL = null;
}
function release(video) {
  forget(video);
  delete video.dataset.clip;
  video.removeAttribute('src');
  video.load(); // frees the decoder and the connection
}

export class SyncPlayer extends EventTarget {
  cursor = 0; playing = false; rate = 1; skipGaps = true; focus = null;
  silent = false; // nothing that plays now was recorded with sound
  tiles = [];
  cache = new ClipCache();
  controlsHidden = () => false;
  onFullscreen = () => {};
  onDrag = () => {}; // (part of the width, done, tile) while a picture is moved aside
  #frame = 0; #last = 0; #waited = 0; #looked = 0; #told = 0; #starting = false;

  constructor(stage, clips) {
    super();
    this.stage = stage; this.clips = clips;
    new ResizeObserver(() => this.layout()).observe(stage, { box: 'border-box' }); // layout() changes the inner one
    document.addEventListener('visibilitychange', () => { this.#last = performance.now(); });
    document.addEventListener('click', () => this.tiles.forEach(tile => tile.unlock()), true);
    sound.addEventListener('change', () => this.#applySound());
    // A pause is the best time to load what a fast playback will need.
    setInterval(() => {
      if (!this.playing && fast(this.rate) && !document.hidden && this.visible.some(x => x.clip)) this.#lookAhead(performance.now());
    }, LOOK_AHEAD * 2);
  }

  #emit(name) { this.dispatchEvent(new Event(name)); }
  get visible() { return this.focus ? this.tiles.filter(x => x.cam.id === this.focus) : this.tiles; }
  // A video that is over cannot lead while others play on.
  get #master() {
    const all = this.visible.filter(x => x.clip && !x.failed), leads = x => !x.over && x.ready && !x.yields;
    // It stays the same as long as it can, as no two of them are at exactly the same moment.
    // Keyframes come reliably, so the others follow them, and of those the closest one.
    const off = x => (x.whole ? 1e9 : 0) + Math.abs(x.time - this.cursor);
    if (!all.includes(this.#leader) || !leads(this.#leader)) this.#leader = all.filter(leads).sort((a, b) => off(a) - off(b))[0] || all.find(x => !x.over) || all[0];
    return this.#leader;
  }
  #leader = null;
  #settled = false; // all cameras have had a picture since playback began here
  /** Whether light clips may stand in for whole ones. A picture that stands still is always of the whole clip. */
  get light() { return (this.playing || this.#starting) && quick(this.rate); }
  /** Cameras whose whole clips are played at a high speed. Of the others there are only keyframes. */
  fluid = new Set();
  #work = pref.get('decoder.at', 0) > Date.now() - LEARNED ? { can: WORK, most: Infinity, ...pref.get('decoder', {}) } : { can: WORK, most: Infinity }; // pictures a second that this device decodes, and what was too much
  #decoding = 0; #smooth = 0; // pictures a second at the moment, and for how long that has gone well

  #chooseFluid(next) {
    const clips = this.visible.map(x => x.clip || next.find(clip => clip.camera_id === x.cam.id)).filter(Boolean);
    const { chosen, pictures, more } = this.cache.fluid(clips, this.rate, this.#work.can, this.fluid);
    this.fluid = chosen;
    this.#decoding = pictures;
    // It can do that easily, so perhaps one camera more.
    if (more && this.#smooth > PROVEN && more <= this.#work.most) { this.#work.can = Math.min(more, this.#work.can * 1.5); this.#smooth = 0; this.#learned(); }
  }
  #learned() { pref.set('decoder.at', Date.now()); pref.set('decoder', { can: Math.round(this.#work.can), most: this.#work.most === Infinity ? undefined : Math.round(this.#work.most) }); }

  stats = new PlayStats();
  #still = 0; // ms without a new picture
  #rough = 0; // ms in which it did not go well
  #relief = 0; // when it will be seen whether fewer whole clips have helped
  /** Whether the decoder has just turned out to be too slow. */
  get strained() { return performance.now() < this.#relief; }

  /** Watches whether the decoder keeps up with the whole clips, and gives it less to do at once when it does not. */
  #watchDecoder(now, dt) {
    this.#still = 0;
    if (!this.light || !this.#decoding) return;
    const stuck = this.#still = Math.max(...this.visible.map(x => x.stuck(now)));
    const uneven = stuck > UNEVEN || this.visible.some(x => x.clip && x.video.blobURL && !x.ready); // many short stops are no better than a long one
    this.#smooth = uneven ? 0 : this.#smooth + dt;
    if (this.strained) { this.#rough = 0; return; }
    this.#rough = uneven ? this.#rough + dt : Math.max(0, this.#rough - dt / 10);
    if (stuck < STUCK && this.#rough < ROUGH) return;
    this.#work = { can: this.#decoding * .5, most: this.#decoding * .8 }; // at once by a lot, as every further attempt would be seen
    this.#relief = now + RELIEF;
    this.#smooth = this.#looked = 0;
    this.#learned();
  }

  /** The clip the per-clip actions refer to, if it is unambiguous. */
  get currentClip() { return this.visible.length === 1 ? this.visible[0].clip : null; }

  setCameras(cams) {
    const old = new Map(this.tiles.map(x => [x.cam.id, x]));
    this.tiles = cams.map(cam => {
      const tile = old.get(cam.id) || new Tile(this, cam);
      old.delete(cam.id);
      tile.name.textContent = cam.name;
      tile.name.style.setProperty('--c', colorOf(cam.id));
      return tile;
    });
    for (const tile of old.values()) tile.destroy();
    if (this.focus && !this.tiles.some(x => x.cam.id === this.focus)) this.focus = null;
    this.stage.replaceChildren(...this.tiles.map(x => x.el));
    this.#refocus();
    this.tiles.forEach(tile => tile.unlock());
  }

  setFocus(id) {
    if (this.tiles.length < 2) return;
    this.focus = id;
    this.#refocus();
    this.#emit('focus');
  }

  #refocus() {
    const many = this.tiles.length > 1;
    for (const tile of this.tiles) {
      const shown = this.visible.includes(tile);
      tile.el.hidden = !shown;
      if (!shown) tile.video.pause();
      tile.focusBtn.hidden = !many;
      tile.name.hidden = this.visible.length === 1; // shown next to the clock
      tile.focusBtn.title = t(this.focus ? 'unfocus' : 'focus');
      setIcon(tile.focusBtn, this.focus ? 'collapse' : 'expand');
    }
    this.layout();
    this.refresh();
  }

  /** Several cameras at once would only make noise: the first one with sound at this moment is heard. */
  #applySound() {
    const playing = this.visible.filter(x => x.clip && !x.failed), heard = playing.find(x => !x.clip.no_audio);
    for (const tile of this.tiles) {
      const muted = !sound.audible || tile !== heard;
      if (tile.video.muted !== muted) tile.video.muted = muted;
    }
    const silent = playing.length > 0 && !heard;
    if (silent === this.silent) return;
    this.silent = silent;
    this.#emit('sound');
  }

  setRate(rate) { this.stats.send(); this.rate = rate; this.refresh(); }

  #held = null;
  /** Plays faster as long as a picture is held. */
  hold(on, tile) {
    if (on) {
      this.#held = { rate: this.rate, playing: this.playing };
      this.setRate(this.rate < 2 ? 2 : Math.min(16, this.rate * 2));
      this.play();
      tile.note(`${this.rate}×`);
    } else if (this.#held) {
      const { rate, playing } = this.#held;
      this.#held = null;
      this.setRate(rate);
      if (!playing) this.pause();
      tile.note('');
    }
    this.#emit('state');
  }

  /** Best arrangement of the shown cameras in W x H. */
  arrange(W, H) { return arrange(this.visible.length, W, H); }

  layout() {
    const W = this.stage.clientWidth, H = this.stage.clientHeight;
    if (!this.visible.length || !W || !H) return;
    place(this.stage, this.visible.map(x => x.el), this.arrange(W, H));
  }

  /** Applies the current state to all tiles without moving the clock. */
  refresh(exact = true) {
    const options = { play: this.playing, rate: this.rate, exact };
    for (const tile of this.visible) tile.sync(this.cursor, { ...options, master: exact });
    this.#applySound();
    this.#emit('time');
  }

  /** Goes to a moment, and plays from there when "play" says so. */
  seek(ms, play = false) {
    this.cursor = Math.min(ms, Date.now());
    this.#waited = 0;
    this.#settled = false;
    this.#starting = play; // so that no video is opened which playing would not use
    if (this.light) this.#thin(upcoming(this.clips, this.visible.map(x => x.cam.id), this.cursor, this), true);
    this.refresh();
    if (play) this.play();
    this.#starting = false;
  }

  /** Gets the next clips ready: one per camera in its player, more in memory. */
  #lookAhead(now) {
    if (now - this.#looked < LOOK_AHEAD) return;
    this.#looked = now;
    const next = upcoming(this.clips, this.visible.map(x => x.cam.id), this.cursor, this);
    const opened = new Set(this.visible.map(x => x.spare.dataset.clip));
    let more;
    if (quick(this.rate)) {
      const current = this.visible.filter(x => x.clip && !x.failed && !x.whole).map(x => ({ clip: x.clip, left: x.left }));
      this.#chooseFluid(next);
      more = this.cache.plan(next, current, this.rate, this.fluid, this.visible.some(x => !x.ready));
    } else {
      // What the player has opened from its address needs no second copy.
      more = next.filter(clip => !opened.has(clip.id) || this.cache.get(clip.id)).map(clip => [clip, false]);
    }
    const awaited = this.visible.filter(x => x.awaited).map(x => [x.clip, x.video.dataset.clip !== x.clip.id]);
    // One camera on a bad connection must not leave the others without their next clip.
    this.cache.busy = this.visible.some(x => x.streams);
    if (quick(this.rate)) this.#thin(next);
    const missing = more.filter(([clip, light]) => !this.cache.get(keyOf(clip, light)));
    const soon = quick(this.rate) ? awaited.length > 0 || (missing.length > 0 && (this.#settled || !this.playing) && this.#until(missing[0][0], next) < this.cache.ahead(missing) * this.rate) : more.length > 0 && more[0][0].start - this.cursor < SOON * this.rate;
    this.cache.want([...awaited, ...more], soon || this.visible.every(x => x.supplied(this.rate)), this.rate);
    for (const tile of this.visible) {
      const clip = next.find(c => c.camera_id === tile.cam.id);
      if (clip) tile.prepare(clip, this.rate);
    }
  }

  /** Decides how many keyframes the line gets, by what is already there. */
  #thin(next, anew) {
    const missing = next.find(clip => !this.cache.get(keyOf(clip)) && !this.cache.get(keyOf(clip, true)));
    this.cache.thin(next, this.rate, missing ? this.#until(missing, next) / this.rate : Infinity, anew);
  }

  /** How much is played before a clip, without the time that is skipped. */
  #until(clip, next) {
    if (!this.skipGaps) return clip.start - this.cursor;
    let time = 0, reached = this.cursor;
    for (const one of [...this.visible.map(x => x.clip).filter(Boolean), ...next]) {
      if (one.start >= clip.start) break;
      time += Math.max(0, Math.min(one.end, clip.start) - Math.max(one.start, reached));
      reached = Math.max(reached, one.end);
    }
    return time;
  }

  play() {
    if (this.playing) return;
    this.playing = true;
    this.#last = performance.now();
    this.#waited = 0;
    this.#settled = false;
    this.refresh(false);
    this.#emit('state');
    this.#frame = requestAnimationFrame(now => this.#tick(now));
  }

  pause() {
    if (!this.playing) return;
    this.playing = false;
    cancelAnimationFrame(this.#frame);
    this.stats.send();
    this.refresh(false);
    this.#emit('state');
  }

  toggle() { this.playing ? this.pause() : this.play(); }

  /** Stops and moves by a single frame of the leading camera, also into the clip next to this one. */
  async step(direction) {
    this.pause();
    const tile = this.#master;
    if (!tile || tile.stepping || tile.video.seeking) return;
    const { clip } = tile;
    tile.stepping = true;
    for (let n = 0; n < 40 && tile.exchanging; n++) await new Promise(resolve => setTimeout(resolve, 50)); // frames are only in the whole clip
    const moved = await tile.step(direction).finally(() => { tile.stepping = false; });
    if (this.playing || tile !== this.#master || tile.clip !== clip) return; // something else was chosen meanwhile
    if (moved) {
      this.cursor = tile.time;
      this.#emit('step');
      return this.refresh();
    }
    const beside = direction < 0 ? clip.start - STEP : clip.end + STEP;
    if ((this.clips.at(tile.cam.id, beside) || clip).id !== clip.id) return this.seek(beside);
    const next = direction > 0 && this.skipGaps && this.clips.next(tile.cam.id, this.cursor);
    if (next) this.seek(next.start);
  }

  jumpToNext(cameraId) {
    const next = this.clips.next(cameraId, this.cursor);
    if (!next) return;
    this.seek(next.start, true);
  }

  #tick(now) {
    if (!this.playing) return;
    this.#frame = requestAnimationFrame(next => this.#tick(next));
    const dt = Math.min(1000, now - this.#last);
    this.#last = now;

    this.#watchDecoder(now, dt);
    this.#lookAhead(now);
    // Hold everything until all cameras have a picture. At a high speed one that is late
    // for a moment keeps its last one, and goes on where the others are. Who waits for the
    // decoder is no reason to stop at all, as that would not make it faster.
    const waiting = this.visible.filter(x => !x.ready), late = waiting.length > 0, others = this.light && this.#settled && this.visible.some(x => x.clip && x.ready && !x.over);
    if (late) this.#waited += dt;
    const held = late && this.#waited < MAX_WAIT && !(others && (this.#waited < GRACE || waiting.every(x => x.video.blobURL)));
    this.stats.add(dt, this.rate, this.visible, this.cache, held, [...this.fluid], this.#still);
    if (held) {
      for (const tile of this.visible) tile.sync(this.cursor, { play: !tile.ready, rate: this.rate, master: true });
      return;
    }
    if (!late) this.#waited = 0;
    this.#settled = true;

    const master = this.#master, smoothly = this.light && this.visible.length > 1, behind = !!master && smoothly && this.cursor - master.time > BEHIND_WHOLE * this.rate * 1000, alone = master && this.visible.length === 1;
    const next = alone && this.clips.next(master.cam.id, master.clip.start);
    const changed = next && (this.skipGaps || next.start - master.clip.end < 100) ? master.begin(next, this.rate) : null; // the moment in it
    if (changed) {
      this.cursor = changed;
    } else if (behind) { // it has to come to the others, not they back to it
      this.cursor += dt * this.rate;
    } else if (master) {
      const time = master.time;
      // Another tile may take over as master with a slightly different position.
      if (time > this.cursor || (!smoothly && this.cursor - time > 1000)) this.cursor = time;
      else if (smoothly) this.cursor += dt * this.rate / 2; // so the clock goes slower for a moment instead of standing still
    } else if (this.skipGaps) {
      const next = Math.min(...this.visible.map(x => this.clips.next(x.cam.id, this.cursor)?.start ?? Infinity));
      if (next === Infinity) {
        this.pause();
        this.#emit('end');
        return;
      }
      this.cursor = next;
    } else {
      this.cursor += dt * this.rate;
      if (this.cursor >= Date.now()) return this.pause();
    }
    for (const tile of this.visible) tile.sync(this.cursor, { play: true, rate: this.rate, master: tile === master && !behind });
    if (now - this.#told < TELL) return;
    this.#told = now;
    this.#applySound();
    this.#emit('time');
  }

  destroyMedia() {
    this.pause();
    this.cache.clear();
    for (const tile of this.tiles) { tile.clip = null; tile.melt.stop(); release(tile.video); release(tile.spare); }
  }
}

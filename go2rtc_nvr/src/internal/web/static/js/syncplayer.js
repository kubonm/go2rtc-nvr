// Plays the recordings of one or more cameras against a common wall clock.
//
// The first tile with a clip is the master: the clock follows its video, so a
// slow network holds the clock instead of tearing the cameras apart. The other
// tiles are nudged to it. Without any clip the clock runs by itself or jumps to
// the next recording.
import { again, clockShort, h, icon, iconButton, setIcon, videoURL } from './util.js';
import { t } from './i18n.js';
import { arrange } from './stage.js';
import { Zoom } from './zoom.js';
import { gestures } from './gestures.js';
import { colorOf } from './colors.js';
import { sound, unlock } from './sound.js';
import { ClipCache, fast, upcoming } from './ahead.js';

const MAX_WAIT = 4000; // a broken clip must not block the other cameras forever
const LOOK_AHEAD = 300; // ms between looks at what comes next
const TELL = 50; // ms between changes of the clock and the timeline; a wall tablet has better things to do
const LATE = 5000; // ms before the end of a clip from which the next one is opened, loaded or not
const SOON = 15000; // ms of watching: a clip that begins within them is loaded even while a camera waits
const BEHIND = 1.5, CATCH_UP = 5000; // seconds a camera may be off before it jumps, and ms until it may do that again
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

class Tile {
  clip = null; failed = false; stepping = false;
  #begun = null; // the clip that already plays behind the current one, see begin
  #ms = 0; #shown = null; #length = 0; #jumped = 0;

  constructor(player, cam) {
    this.player = player; this.cam = cam;
    const video = () => h('video', { playsInline: true, muted: true, preload: 'auto' });
    this.video = video(); this.spare = video(); this.spare.className = 'spare';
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
      this.video, this.spare, this.gap, this.spinner,
      this.name, this.focusBtn);
    this.zoom = new Zoom(this.el, [this.video, this.spare]);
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
      for (const name of ['canplay', 'seeked', 'seeking', 'waiting']) v.addEventListener(name, () => { if (v === this.video) this.#overlay(); });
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
    if (exact || !play) this.#takeBack();
    const clip = this.player.clips.at(this.cam.id, ms);
    const changed = clip?.id !== this.clip?.id;
    if (changed) this.#show(clip);
    this.#ms = ms;
    if (!clip) return this.#overlay();

    const v = this.video, want = Math.min((ms - clip.start) / 1000, v.duration || Infinity), drift = v.currentTime - want;
    // A jump makes the camera load anew, and all others wait for it. So a small
    // difference goes away by playing faster or slower, and a jump is not repeated soon.
    const now = performance.now();
    const far = !master && !v.seeking && !v.ended && Math.abs(drift) > BEHIND * Math.max(1, rate) && now - this.#jumped > CATCH_UP;
    if ((exact || changed || far) && Math.abs(drift) > (exact ? .02 : .5)) {
      v.currentTime = want;
      if (far) this.#jumped = now;
    }
    const speed = master ? rate : rate * Math.min(1.3, Math.max(.7, 1 - drift));
    if (Math.abs(v.playbackRate - speed) > .01) v.playbackRate = Math.min(16, speed);
    if (play && v.paused && !v.ended && !this.failed) sound.play(v);
    else if (!play && !v.paused) v.pause();
    this.#overlay();
  }

  #show(clip) {
    this.failed = false;
    this.#length = 0;
    this.clip = clip;
    this.video.pause();
    const begun = this.#begun?.id === clip?.id;
    if (!begun) this.#takeBack();
    this.#begun = null;
    if (!clip) return;
    if (this.spare.dataset.clip === clip.id) { // already preloaded: seamless change
      [this.video, this.spare] = [this.spare, this.video];
      this.video.className = ''; this.spare.className = 'spare';
      this.video.muted = this.spare.muted; this.spare.muted = true;
      release(this.spare);
    } else if (this.video.dataset.clip !== clip.id) {
      const { cache, rate } = this.player;
      if (fast(rate) && cache.loading(clip.id)) this.#await(clip);
      else load(this.video, clip, cache.get(clip.id));
    }
    if (this.video.currentTime && !begun) this.video.currentTime = 0;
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
    if (spare.dataset.clip !== next.id || spare.readyState < 3 || spare.seeking || (length - v.currentTime) * 1000 / rate > lead) return null;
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

  /** Whether the clip that should play is still being loaded into memory. */
  get awaited() { return !!this.clip && !this.video.getAttribute('src') && this.player.cache.loading(this.clip.id); }

  /** A clip that is nearly there comes sooner than one that is opened again. */
  async #await(clip) {
    const { video } = this;
    release(video);
    video.dataset.clip = clip.id;
    const blob = await this.player.cache.whole(clip.id);
    if (video.dataset.clip !== clip.id || video.getAttribute('src')) return; // no longer wanted
    load(video, clip, blob);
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
    if (this.spare.dataset.clip === clip.id || clip.id === this.clip?.id) return;
    const { cache } = this.player, blob = cache.get(clip.id);
    // It comes into memory as a whole, unless it is needed right now.
    const early = this.clip && Math.min(this.clip.end, clip.start) - this.#ms > LATE * rate;
    // Even then it is opened late: every open video takes a decoder, and phones have few.
    if (early ? blob || cache.takes(clip) : !blob && fast(rate) && cache.loading(clip.id)) return;
    load(this.spare, clip, blob);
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

  unlock() { unlock(this.video); unlock(this.spare); }
  destroy() { release(this.video); release(this.spare); this.el.remove(); }
}

function load(video, clip, blob) {
  forget(video);
  video.dataset.clip = clip.id;
  if (blob) video.blobURL = URL.createObjectURL(blob);
  video.src = video.blobURL || videoURL(clip);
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
  #frame = 0; #last = 0; #waited = 0; #looked = 0; #told = 0;

  constructor(stage, clips) {
    super();
    this.stage = stage; this.clips = clips;
    new ResizeObserver(() => this.layout()).observe(stage);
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
    const all = this.visible.filter(x => x.clip && !x.failed);
    return all.find(x => !x.over) || all[0];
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

  setRate(rate) { this.rate = rate; this.refresh(); }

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
    const best = this.arrange(W, H);
    this.stage.style.gridTemplateColumns = `repeat(${best.cols}, ${Math.floor(best.w)}px)`;
    this.stage.style.gridAutoRows = `${Math.floor(best.w * 9 / 16)}px`;
  }

  /** Applies the current state to all tiles without moving the clock. */
  refresh(exact = true) {
    const options = { play: this.playing, rate: this.rate, exact };
    for (const tile of this.visible) tile.sync(this.cursor, { ...options, master: exact });
    this.#applySound();
    this.#emit('time');
  }

  seek(ms) {
    this.cursor = Math.min(ms, Date.now());
    this.#waited = 0;
    this.refresh();
  }

  /** Gets the next clips ready: one per camera in its player, more in memory. */
  #lookAhead(now) {
    if (now - this.#looked < LOOK_AHEAD) return;
    this.#looked = now;
    const next = upcoming(this.clips, this.visible.map(x => x.cam.id), this.cursor, this);
    const opened = new Set(this.visible.map(x => x.spare.dataset.clip));
    // What the player has opened from its address needs no second copy.
    const more = next.filter(clip => !opened.has(clip.id) || this.cache.get(clip.id));
    const awaited = this.visible.filter(x => x.awaited).map(x => x.clip);
    // One camera on a bad connection must not leave the others without their next clip.
    const soon = more.length > 0 && more[0].start - this.cursor < SOON * this.rate;
    this.cache.want([...awaited, ...more], soon || this.visible.every(x => x.supplied(this.rate)), this.rate);
    for (const tile of this.visible) {
      const clip = next.find(c => c.camera_id === tile.cam.id);
      if (clip) tile.prepare(clip, this.rate);
    }
  }

  play() {
    if (this.playing) return;
    this.playing = true;
    this.#last = performance.now();
    this.#waited = 0;
    this.refresh(false);
    this.#emit('state');
    this.#frame = requestAnimationFrame(now => this.#tick(now));
  }

  pause() {
    if (!this.playing) return;
    this.playing = false;
    cancelAnimationFrame(this.#frame);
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
    this.seek(next.start);
    this.play();
  }

  #tick(now) {
    if (!this.playing) return;
    this.#frame = requestAnimationFrame(next => this.#tick(next));
    const dt = Math.min(1000, now - this.#last);
    this.#last = now;

    this.#lookAhead(now);
    // Hold everything until all cameras have a picture.
    if (this.visible.some(x => !x.ready) && this.#waited < MAX_WAIT) {
      this.#waited += dt;
      for (const tile of this.visible) tile.sync(this.cursor, { play: !tile.ready, rate: this.rate, master: true });
      return;
    }
    if (this.visible.every(x => x.ready)) this.#waited = 0;

    const master = this.#master, alone = master && this.visible.length === 1;
    const next = alone && this.clips.next(master.cam.id, master.clip.start);
    const changed = next && (this.skipGaps || next.start - master.clip.end < 100) ? master.begin(next, this.rate) : null; // the moment in it
    if (changed) {
      this.cursor = changed;
    } else if (master) {
      const time = master.time;
      // Another tile may take over as master with a slightly different position.
      if (time > this.cursor || this.cursor - time > 1000) this.cursor = time;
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
    for (const tile of this.visible) tile.sync(this.cursor, { play: true, rate: this.rate, master: tile === master });
    if (now - this.#told < TELL) return;
    this.#told = now;
    this.#applySound();
    this.#emit('time');
  }

  destroyMedia() {
    this.pause();
    this.cache.clear();
    for (const tile of this.tiles) { tile.clip = null; release(tile.video); release(tile.spare); }
  }
}

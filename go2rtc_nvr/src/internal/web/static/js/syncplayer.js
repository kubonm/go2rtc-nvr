// Plays the recordings of one or more cameras against a common wall clock.
//
// The first tile with a clip is the master: the clock follows its video, so a
// slow network holds the clock instead of tearing the cameras apart. The other
// tiles are nudged to it. Without any clip the clock runs by itself or jumps to
// the next recording.
import { clockShort, h, icon, iconButton, videoURL } from './util.js';
import { t } from './i18n.js';
import { arrange } from './stage.js';
import { Zoom } from './zoom.js';
import { sound, unlock } from './sound.js';

const MAX_WAIT = 4000; // a broken clip must not block the other cameras forever
const PRELOAD = 6000;

class Tile {
  clip = null; failed = false;
  #ms = 0;

  constructor(player, cam) {
    this.player = player; this.cam = cam;
    const video = () => h('video', { playsInline: true, muted: true, preload: 'auto' });
    this.video = video(); this.spare = video(); this.spare.className = 'spare';
    this.spinner = h('div', { class: 'spinner', hidden: true });
    this.gapText = h('span'); this.gapNext = h('b');
    this.gap = h('button', { type: 'button', class: 'tile-gap', hidden: true, onclick: () => player.jumpToNext(cam.id) }, this.gapText, this.gapNext);
    this.name = h('strong', { class: 'tile-name' }, cam.name);
    this.focusBtn = iconButton('expand', '', () => player.setFocus(player.focus ? null : cam.id));
    let touch = false, asleep = false, timer = 0;
    this.el = h('div', {
      class: 'tile',
      onpointerdown: e => { touch = e.pointerType === 'touch'; asleep = touch && player.controlsHidden(); },
      onclick: e => {
        // The first touch only brings the hidden controls back.
        if (e.target.closest('button') || e.detail > 1 || asleep) return;
        clearTimeout(timer);
        // Where a double click has a meaning of its own, wait whether it comes.
        if (touch || player.tiles.length > 1) timer = setTimeout(() => player.toggle(), 250);
        else player.toggle();
      },
      // A finger skips on the sides, like in other video apps.
      ondblclick: e => {
        if (e.target.closest('button')) return;
        clearTimeout(timer);
        const box = this.el.getBoundingClientRect(), x = (e.clientX - box.left) / box.width;
        if (touch && (x < .35 || x > .65)) return this.#skip(x < .5 ? -1 : 1);
        if (player.tiles.length > 1) return player.setFocus(player.focus ? null : cam.id);
        if (!touch) player.toggle(); // take back what the first click did
        player.onFullscreen();
      },
    },
      this.video, this.spare, this.gap, this.spinner,
      this.name, this.focusBtn);
    this.zoom = new Zoom(this.el, [this.video, this.spare]);
    for (const v of [this.video, this.spare]) {
      v.addEventListener('error', () => { if (v === this.video && this.clip && v.getAttribute('src')) { this.failed = true; this.#overlay(); } });
      for (const name of ['canplay', 'seeked', 'seeking', 'waiting']) v.addEventListener(name, () => { if (v === this.video) this.#overlay(); });
    }
  }

  #skip(direction) {
    this.player.seek(this.player.cursor + direction * 10e3);
    const mark = h('div', { class: 'skip' + (direction > 0 ? ' next' : ''), onanimationend: () => mark.remove() }, direction > 0 ? '+10 s' : '−10 s');
    this.el.append(mark);
  }

  get ready() { return !this.clip || this.failed || (!this.video.seeking && this.video.readyState >= 3) || this.video.ended; }
  /** Wall-clock position of the video. */
  get time() { return this.video.ended ? this.clip.end : this.clip.start + this.video.currentTime * 1000; }

  /** Brings the tile to the moment ms. */
  sync(ms, { play, rate, exact, master }) {
    const clip = this.player.clips.at(this.cam.id, ms);
    const changed = clip?.id !== this.clip?.id;
    if (changed) this.#show(clip);
    this.#ms = ms;
    if (!clip) return this.#overlay();

    const v = this.video, want = (ms - clip.start) / 1000, drift = v.currentTime - want;
    if (exact || changed || (!master && !v.seeking && Math.abs(drift) > .4 * Math.max(1, rate))) {
      if (Math.abs(drift) > .02) v.currentTime = want;
    }
    const speed = master ? rate : rate * Math.min(1.2, Math.max(.8, 1 - drift));
    if (Math.abs(v.playbackRate - speed) > .01) v.playbackRate = Math.min(16, speed);
    if (play && v.paused && !v.ended && !this.failed) sound.play(v);
    else if (!play && !v.paused) v.pause();
    this.#overlay();
    if (play && clip.end - ms < PRELOAD * Math.max(1, rate)) this.#preload(this.player.clips.next(this.cam.id, clip.start));
  }

  #show(clip) {
    this.failed = false;
    this.clip = clip;
    this.video.pause();
    if (!clip) return;
    if (this.spare.dataset.clip === clip.id) { // already preloaded: seamless change
      [this.video, this.spare] = [this.spare, this.video];
      this.video.className = ''; this.spare.className = 'spare';
      this.video.muted = this.spare.muted; this.spare.muted = true;
      release(this.spare);
    } else if (this.video.dataset.clip !== clip.id) {
      load(this.video, clip);
    }
    this.video.currentTime = 0;
  }

  #preload(clip) {
    if (clip && this.spare.dataset.clip !== clip.id && clip.id !== this.clip.id) load(this.spare, clip);
  }

  #overlay() {
    const none = !this.clip || this.failed;
    this.gap.hidden = !none;
    this.spinner.hidden = none || this.ready;
    if (!none) return;
    this.gapText.textContent = this.failed ? t('playback_failed') : t('gap');
    const next = this.player.clips.next(this.cam.id, this.#ms);
    this.gapNext.textContent = next ? t('gap_next', { time: clockShort(next.start) }) : '';
  }

  unlock() { unlock(this.video); unlock(this.spare); }
  destroy() { release(this.video); release(this.spare); this.el.remove(); }
}

function load(video, clip) {
  video.dataset.clip = clip.id;
  video.src = videoURL(clip);
}
function release(video) {
  delete video.dataset.clip;
  video.removeAttribute('src');
  video.load(); // frees the decoder and the connection
}

export class SyncPlayer extends EventTarget {
  cursor = 0; playing = false; rate = 1; skipGaps = true; focus = null;
  silent = false; // nothing that plays now was recorded with sound
  tiles = [];
  controlsHidden = () => false;
  onFullscreen = () => {};
  #frame = 0; #last = 0; #waited = 0;

  constructor(stage, clips) {
    super();
    this.stage = stage; this.clips = clips;
    new ResizeObserver(() => this.layout()).observe(stage);
    document.addEventListener('visibilitychange', () => { this.#last = performance.now(); });
    document.addEventListener('click', () => this.tiles.forEach(tile => tile.unlock()), true);
    sound.addEventListener('change', () => this.#applySound());
  }

  #emit(name) { this.dispatchEvent(new Event(name)); }
  get visible() { return this.focus ? this.tiles.filter(x => x.cam.id === this.focus) : this.tiles; }
  get #master() { return this.visible.find(x => x.clip && !x.failed); }
  /** The clip the per-clip actions refer to, if it is unambiguous. */
  get currentClip() { return this.visible.length === 1 ? this.visible[0].clip : null; }

  setCameras(cams) {
    const old = new Map(this.tiles.map(x => [x.cam.id, x]));
    this.tiles = cams.map(cam => {
      const tile = old.get(cam.id) || new Tile(this, cam);
      old.delete(cam.id);
      tile.name.textContent = cam.name;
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
      tile.focusBtn.querySelector('use').setAttribute('href', this.focus ? '#i-collapse' : '#i-expand');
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

    // Hold everything until all cameras have a picture.
    if (this.visible.some(x => !x.ready) && this.#waited < MAX_WAIT) {
      this.#waited += dt;
      for (const tile of this.visible) tile.sync(this.cursor, { play: !tile.ready, rate: this.rate, master: true });
      return;
    }
    if (this.visible.every(x => x.ready)) this.#waited = 0;

    const master = this.#master;
    if (master) {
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
    this.#applySound();
    this.#emit('time');
  }

  destroyMedia() {
    this.pause();
    for (const tile of this.tiles) { tile.clip = null; release(tile.video); release(tile.spare); }
  }
}

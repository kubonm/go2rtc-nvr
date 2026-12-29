// Slider over the recording that is playing. The timeline shows a whole day, so
// a clip of a few seconds is only a few pixels wide there.
import { BLANK, clock, duration, h, saving, thumbURL, videoURL } from './util.js';

const MAX_SPAN = 15 * 60e3; // a longer slider would be as coarse as the timeline
const THUMB = 16; // width of the handle
const PREVIEW_IDLE = 5000; // then the preview gives back its memory and decoder
const NATIVE_KEYS = ['Home', 'End', 'PageUp', 'PageDown', 'Tab'];

export class SeekBar {
  #part = null; #dragging = false; #pointer = false; #ids = []; #wanted = null; #idle = 0;

  /** @param scrub (ms, done) */
  constructor(root, clips, scrub, { pictures = true } = {}) {
    this.root = root; this.clips = clips; this.pictures = pictures;
    this.input = root.querySelector('input');
    [this.elapsed, this.total] = root.querySelectorAll('span');
    this.video = h('video', { muted: true, playsInline: true, preload: 'auto', tabIndex: -1 });
    this.video.addEventListener('seeked', () => this.#seekPreview());
    this.video.addEventListener('loadedmetadata', () => this.#seekPreview());
    this.time = h('span');
    this.tip = h('output', { hidden: true }, this.video, this.time);
    this.input.parentElement.append(this.tip);

    const { input } = this;
    // The very end already belongs to what follows.
    const ms = () => Math.min(this.#part.end - 100, this.#part.start + Number(input.value));
    const finish = () => {
      if (!this.#dragging) return;
      this.#dragging = false;
      this.#hideTip();
      scrub(ms(), true);
      if (this.#pointer) input.blur(); // give the arrow keys back to the player
    };
    input.addEventListener('pointerdown', () => { this.#pointer = true; });
    input.addEventListener('keydown', e => {
      this.#pointer = false;
      if (NATIVE_KEYS.includes(e.key)) e.stopPropagation(); // everything else is a shortcut of the player
      else if (e.key.length === 1 || e.key.startsWith('Arrow')) e.preventDefault();
    });
    input.addEventListener('input', () => {
      if (!this.#part) return;
      this.#dragging = true;
      this.#paint(Number(input.value));
      scrub(ms(), false);
      if (this.#pointer) this.#showTip(Number(input.value) / input.max);
    });
    for (const name of ['change', 'pointercancel', 'blur']) input.addEventListener(name, finish);
    input.addEventListener('pointermove', e => {
      if (e.pointerType !== 'mouse' || this.#dragging) return;
      const box = input.getBoundingClientRect();
      this.#showTip((e.clientX - box.left - THUMB / 2) / (box.width - THUMB));
    });
    input.addEventListener('pointerleave', () => { if (!this.#dragging) this.#hideTip(); });
    clips.addEventListener('change', () => { if (!this.#dragging) this.#part = null; });
  }

  get dragging() { return this.#dragging; }

  /** Shows the moment ms of the recordings of the given cameras. */
  show(cameraIds, ms) {
    if (this.#dragging) return;
    const key = cameraIds.join();
    if (!this.#part || key !== this.key || ms < this.#part.start || ms >= this.#part.end) {
      this.key = key;
      this.#ids = cameraIds;
      // At the end of the last clip the player stands just behind it.
      this.#part = this.clips.around(cameraIds, ms, MAX_SPAN) || this.clips.around(cameraIds, ms - 1000, MAX_SPAN);
      this.input.disabled = !this.#part;
      this.input.max = this.#part ? this.#part.end - this.#part.start : 1;
      this.input.step = 100;
      this.total.textContent = this.#part ? duration((this.#part.end - this.#part.start) / 1000) : '–:––';
    }
    this.#paint(this.#part ? Math.min(ms, this.#part.end) - this.#part.start : 0);
  }

  #paint(value) {
    this.input.value = value;
    this.input.style.setProperty('--p', value / this.input.max);
    const text = this.#part ? duration(value / 1000) : '–:––';
    if (this.elapsed.textContent === text) return;
    this.elapsed.textContent = text;
    this.input.setAttribute('aria-valuetext', `${text} / ${this.total.textContent}`);
  }

  /** Shows time and picture above the place p (0 to 1) of the slider. */
  #showTip(p) {
    if (!this.#part) return;
    p = Math.min(1, Math.max(0, p));
    const { start, end } = this.#part, ms = Math.min(end - 100, start + p * (end - start));
    this.time.textContent = clock(ms);
    this.#preview(ms);
    this.tip.hidden = false;
    const width = this.input.offsetWidth, half = this.tip.offsetWidth / 2, x = THUMB / 2 + p * (width - THUMB);
    this.tip.style.left = Math.max(half, Math.min(width - half, x)) + 'px';
  }

  #hideTip() {
    this.tip.hidden = true;
    clearTimeout(this.#idle);
    this.#idle = setTimeout(() => this.#load(null), PREVIEW_IDLE);
  }

  // The browser decodes the picture from the recording itself, so the server
  // has nothing to do. Of several cameras the first one with a clip is shown.
  #preview(ms) {
    clearTimeout(this.#idle);
    const clip = this.pictures && this.#ids.map(id => this.clips.at(id, ms)).find(Boolean);
    this.video.hidden = !clip;
    if (!clip) return;
    this.#load(clip);
    this.#wanted = (ms - clip.start) / 1000;
    if (!this.video.seeking) this.#seekPreview();
  }

  #load(clip) {
    const { video } = this;
    if ((clip?.id ?? '') === (video.dataset.clip ?? '')) return;
    this.#wanted = null;
    video.dataset.clip = clip?.id ?? '';
    video.poster = clip?.has_thumb ? thumbURL(clip) : BLANK;
    // On mobile data the thumbnail of the clip has to do.
    if (clip && !saving()) video.src = videoURL(clip);
    else { video.removeAttribute('src'); video.load(); }
  }

  /** One seek at a time, always to the latest place. */
  #seekPreview() {
    if (this.#wanted === null || this.video.readyState < 1) return;
    const to = this.#wanted;
    this.#wanted = null;
    if (Math.abs(this.video.currentTime - to) > .05) this.video.currentTime = to;
  }
}

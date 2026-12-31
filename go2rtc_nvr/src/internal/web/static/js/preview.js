// A small picture of any moment of the recordings, over the slider and the timeline.
// The browser decodes it from the clip itself, so the server has nothing to do.
import { BLANK, h, saving, thumbURL, videoURL } from './util.js';

const IDLE = 5000; // ms, then it gives back its memory and decoder

export class Preview {
  #wanted = null; #idle = 0; #soon = 0;

  /** rest: how long somebody has to stay at a clip before it is opened, in ms. Until then there is its thumbnail. */
  constructor(rest = 0) {
    this.rest = rest;
    this.video = h('video', { muted: true, playsInline: true, preload: 'auto', tabIndex: -1 });
    for (const name of ['seeked', 'loadedmetadata']) this.video.addEventListener(name, () => this.#seek());
  }

  /** Shows a moment of a clip, or nothing without one. With still there is only the thumbnail. */
  show(clip, ms, still = false) {
    clearTimeout(this.#idle);
    this.video.hidden = !clip;
    if (!clip) return clearTimeout(this.#soon);
    this.#load(clip, still);
    this.#wanted = Math.min(clip.end - clip.start - 100, Math.max(0, ms - clip.start)) / 1000;
    if (!this.video.seeking) this.#seek();
  }

  hide() {
    clearTimeout(this.#soon);
    clearTimeout(this.#idle);
    this.#idle = setTimeout(() => this.#load(null), IDLE);
  }

  #load(clip, still) {
    const { video } = this, open = () => { video.src = videoURL(clip); };
    if ((clip?.id ?? '') !== (video.dataset.clip ?? '')) {
      this.#wanted = null;
      video.dataset.clip = clip?.id ?? '';
      video.poster = clip?.has_thumb ? thumbURL(clip) : BLANK;
      video.removeAttribute('src');
      video.load();
    } else if (video.hasAttribute('src')) return;
    clearTimeout(this.#soon);
    // On mobile data the thumbnail of the clip has to do.
    if (!clip || still || saving()) return;
    if (this.rest) this.#soon = setTimeout(open, this.rest); else open();
  }

  /** One seek at a time, always to the latest place. */
  #seek() {
    if (this.#wanted === null || this.video.readyState < 1) return;
    const to = this.#wanted;
    this.#wanted = null;
    if (Math.abs(this.video.currentTime - to) > .05) this.video.currentTime = to;
  }
}

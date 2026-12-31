// Pictures of a video that changes only a few times a second change softly, like those
// of a timelapse. The picture that was there before lies over the new one and quickly
// fades away. For most of the time there is a single clear picture, as who moves would
// otherwise be seen twice. The graphics card does the fading, and a picture is copied
// just when it changes.
import { h } from './util.js';

const PART = .35, SHORTEST = 50, LONGEST = 110; // of the time until the next picture, and ms
const calm = matchMedia('(prefers-reduced-motion: reduce)');

export class Melt {
  #upper = h('canvas', { class: 'melt', hidden: true }); #lower = h('canvas', { class: 'melt', hidden: true });
  #video = null; #call = 0; #last = 0; #length = 200; #fade = null; #drawn = false;

  /** Both lie over the videos and move with them. */
  get layers() { return [this.#lower, this.#upper]; }

  /** Shows what the video plays, until stop(). Another video goes on where the last one was. */
  follow(video) {
    if (this.#video === video) return;
    if (calm.matches || !video.requestVideoFrameCallback) return;
    this.#forget();
    this.#video = video;
    if (video.readyState >= 2) this.#show(performance.now());
    this.#wait();
  }

  stop() {
    if (!this.#video) return;
    this.#forget();
    this.#video = null;
    this.#drawn = false;
    this.#last = 0;
    this.#fade?.cancel();
    for (const layer of this.layers) layer.hidden = true;
  }

  #forget() { this.#video?.cancelVideoFrameCallback(this.#call); }
  #wait() {
    const video = this.#video;
    this.#call = video.requestVideoFrameCallback(now => {
      if (this.#video !== video) return;
      this.#show(now);
      this.#wait();
    });
  }

  #show(now) {
    const { videoWidth, videoHeight, clientWidth } = this.#video;
    if (!videoWidth) return;
    // The time between the last two pictures tells when the next one comes.
    if (this.#last && now - this.#last > 30) this.#length = Math.min(1000, (this.#length + now - this.#last) / 2);
    this.#last = now;
    [this.#upper, this.#lower] = [this.#lower, this.#upper]; // what was new is now the old picture on the top
    this.#fade?.cancel();
    this.#lower.after(this.#upper);
    const scale = Math.min(1, Math.max(320, clientWidth * devicePixelRatio) / videoWidth), width = Math.round(videoWidth * scale), height = Math.round(videoHeight * scale);
    if (this.#lower.width !== width || this.#lower.height !== height) Object.assign(this.#lower, { width, height });
    this.#lower.getContext('2d', { alpha: false }).drawImage(this.#video, 0, 0, width, height);
    this.#lower.hidden = false;
    this.#upper.hidden = !this.#drawn;
    if (this.#drawn) this.#fade = this.#upper.animate([{ opacity: 1 }, { opacity: 0 }], { duration: Math.min(LONGEST, Math.max(SHORTEST, this.#length * PART)), easing: 'ease-in-out', fill: 'forwards' });
    this.#drawn = true;
  }
}

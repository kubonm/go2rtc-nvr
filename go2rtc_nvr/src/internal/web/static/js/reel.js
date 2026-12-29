// The pictures of a timelapse of what was recorded. The NVR only picks keyframes out
// of the clips and puts them into one video without encoding anything. Here
// they are taken out of it one by one, so all the rest works as with pictures.
import { api, cameraPath, h, stamp, url } from './util.js';
import { Frames } from './frames.js';

const FPS = 10; // of the video, no matter how fast it is shown
const PREVIEW = 1280; // wide is enough on the screen, saving takes them as they are
const PATIENCE = 30e3;

export class ReelFrames extends Frames {
  #video = null; #stop = () => {}; #queue = Promise.resolve(); #order; #query;
  failed = false; // the browser cannot play the codec of the camera

  /** wanted: {from, to, trigger, every}, times in ms and seconds between pictures, 0 = one of each clip. */
  static async read(cam, { from, to, trigger, every }) {
    const query = new URLSearchParams({ from: new Date(from).toISOString(), to: new Date(to).toISOString(), trigger, every });
    return new ReelFrames(cam, await api.get(cameraPath(cam.id, '/reel') + '?' + query), query);
  }

  constructor(cam, found, query) {
    const order = new Map();
    found.times.forEach((ms, i) => { if (!order.has(stamp(ms))) order.set(stamp(ms), i); }); // an hour repeats in autumn
    super([cam], [[...order.keys()]]);
    this.found = found;
    this.#order = order;
    this.#query = query;
  }

  #address(more) { return url(cameraPath(this.cams[0].id, '/reel.mp4') + `?${this.#query}&${new URLSearchParams(more)}`); }

  /** Address of the video itself, to be saved. */
  copy(fps) { return this.#address({ fps, download: 1 }); }

  /** One after another, as there is a single video to take them from. */
  load(name, whole = false) {
    const taken = this.#queue.then(() => this.#take(name, whole)).catch(() => { this.failed = !this.closed; return null; });
    this.#queue = taken;
    return taken.then(picture => [picture]);
  }

  async #take(name, whole) {
    if (this.closed || this.failed) return null;
    if (!this.#video) {
      this.#video = h('video', { muted: true, playsInline: true, preload: 'auto', src: this.#address({ fps: FPS }) });
      await this.#wait('loadeddata', () => this.#video.load());
    }
    const video = this.#video;
    await this.#wait('seeked', () => { video.currentTime = (this.#order.get(name) + .5) / FPS; });
    if (this.closed) return null;
    const scale = whole ? 1 : Math.min(1, PREVIEW / video.videoWidth);
    const picture = h('canvas', { width: Math.round(video.videoWidth * scale), height: Math.round(video.videoHeight * scale) });
    picture.getContext('2d').drawImage(video, 0, 0, picture.width, picture.height);
    return picture;
  }

  #wait(event, begin) {
    const video = this.#video;
    return new Promise((resolve, reject) => {
      const done = finish => () => { clearTimeout(timer); video.removeEventListener(event, good); video.removeEventListener('error', bad); finish(); };
      const good = done(resolve), bad = done(() => reject(new Error(event))), timer = setTimeout(bad, PATIENCE);
      video.addEventListener(event, good);
      video.addEventListener('error', bad);
      this.#stop = bad;
      begin();
    });
  }

  /** The memory of large pictures is given back at once, phones have little of it. */
  release(images) { for (const picture of images || []) if (picture) picture.width = 0; }

  close() {
    this.closed = true;
    this.#stop(); // nobody waits for a picture that will not come
    this.#video?.removeAttribute('src');
    this.#video?.load();
  }
}

// Live video: fMP4 packets from a WebSocket fed into Media Source Extensions.
import { wsURL } from './util.js';
import { t } from './i18n.js';
import { sound } from './sound.js';

const MediaSourceClass = window.ManagedMediaSource || window.MediaSource;
const MAX_QUEUE = 300;
const KEEP = 15; // seconds kept behind the live edge

export class LivePlayer {
  #ws = null; #retry = 0; #delay = 2000; #stopped = false; #session = 0;

  /** onState('connecting' | 'playing' | 'error', message) */
  constructor(video, cameraId, quality, onState) {
    this.video = video; this.cameraId = cameraId; this.quality = quality; this.onState = onState;
    this.#connect();
  }

  #connect() {
    if (!MediaSourceClass) return this.onState('error', t('no_mse'));
    this.onState('connecting');
    const session = ++this.#session;
    const alive = () => !this.#stopped && session === this.#session;
    const ws = this.#ws = new WebSocket(wsURL(`api/cameras/${encodeURIComponent(this.cameraId)}/ws?quality=${this.quality}`));
    ws.binaryType = 'arraybuffer';
    const video = this.video;
    let buffer = null, queue = [], message = '', fatal = false, playing = false;

    const fail = () => { if (alive()) ws.close(); };
    const flush = () => {
      if (!alive() || !buffer || buffer.updating) return;
      try {
        if (video.buffered.length) {
          const from = video.buffered.start(0), edge = video.buffered.end(video.buffered.length - 1);
          if (edge - video.currentTime > 3 || video.currentTime < from) video.currentTime = Math.max(from, edge - .4);
          if (edge - from > KEEP * 2) return buffer.remove(0, edge - KEEP);
        }
        if (queue.length) buffer.appendBuffer(queue.shift());
      } catch {
        fail(); // a fresh connection recovers from any decoder error
      }
    };

    ws.onmessage = e => {
      if (!alive()) return;
      if (typeof e.data !== 'string') {
        queue.push(e.data);
        // Dropping single packets would corrupt the picture, so start over.
        if (queue.length > MAX_QUEUE) return fail();
        return flush();
      }
      const msg = JSON.parse(e.data);
      if (msg.type === 'error') { message = msg.value; return; }
      if (!MediaSourceClass.isTypeSupported(msg.value)) {
        const codec = /codecs="([^"]+)"/.exec(msg.value)?.[1] || msg.value;
        fatal = true;
        this.onState('error', t('unsupported', { codec: /^(hvc1|hev1)/.test(codec) ? 'H.265' : codec }));
        return fail();
      }
      const source = new MediaSourceClass();
      video.disableRemotePlayback = true; // required by ManagedMediaSource
      const objectURL = URL.createObjectURL(source);
      video.src = objectURL;
      source.addEventListener('sourceopen', () => {
        URL.revokeObjectURL(objectURL);
        if (!alive()) return;
        try {
          buffer = source.addSourceBuffer(msg.value);
        } catch {
          return fail();
        }
        buffer.addEventListener('updateend', flush);
        buffer.addEventListener('error', fail);
        flush();
      }, { once: true });
      sound.play(video);
    };
    video.onplaying = () => {
      if (!alive() || playing) return;
      playing = true;
      this.#delay = 2000;
      this.onState('playing');
    };
    ws.onclose = () => {
      if (!alive() || fatal) return;
      this.onState(message ? 'error' : 'connecting', message && t('retrying', { error: message }));
      this.#retry = setTimeout(() => this.#connect(), this.#delay);
      this.#delay = Math.min(this.#delay * 1.7, 20000);
    };
  }

  stop() {
    this.#stopped = true;
    clearTimeout(this.#retry);
    this.#ws?.close();
    this.video.onplaying = null;
    this.video.removeAttribute('src');
    this.video.load();
  }
}

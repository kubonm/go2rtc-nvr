// Live video, in the way of the player that comes with go2rtc. The picture
// starts at once with fMP4 packets from a WebSocket (Media Source Extensions).
// At the same time WebRTC is tried, which goes straight from go2rtc to the
// browser and has the smallest delay. When it works, it takes over.
import { wsURL } from './util.js';
import { t } from './i18n.js';
import { problem } from './problems.js';
import { sound } from './sound.js';

const MediaSourceClass = window.ManagedMediaSource || window.MediaSource;
const MAX_QUEUE = 300;
const KEEP = 15; // seconds kept behind the live edge
const RTC_TIMEOUT = 10e3;
const RTC_PAUSE = 5 * 60e3; // away from home it cannot work, so do not try it all the time

let rtcAfter = 0; // no attempts before this time

export class LivePlayer {
  mode = ''; // 'MSE' or 'WebRTC', once it plays
  #ws = null; #pc = null; #retry = 0; #rtcTimer = 0; #delay = 2000; #stopped = false; #session = 0;
  #mseSound = false; #rtcSound = false;

  /** onState('connecting' | 'playing' | 'error', message); beforeClose() comes while the last picture is still there */
  constructor(video, cameraId, quality, onState, beforeClose = () => {}) {
    this.video = video; this.cameraId = cameraId; this.quality = quality; this.onState = onState; this.beforeClose = beforeClose;
    video.onvolumechange = () => {
      // Sound that WebRTC cannot carry, such as AAC, is only in the other stream.
      if (this.mode === 'WebRTC' && !video.muted && !this.#rtcSound && this.#mseSound) this.#connect();
    };
    this.#connect();
  }

  #connect() {
    this.#close();
    const rtc = window.RTCPeerConnection && Date.now() > rtcAfter;
    if (!MediaSourceClass && !rtc) return this.onState('error', t('no_mse'));
    this.onState('connecting');
    const session = ++this.#session;
    const alive = () => !this.#stopped && session === this.#session;
    const ws = this.#ws = new WebSocket(wsURL(`api/cameras/${encodeURIComponent(this.cameraId)}/ws?quality=${this.quality}`));
    ws.binaryType = 'arraybuffer';
    const video = this.video;
    let buffer = null, queue = [], message = '', fatal = false, playing = false, unsupported = '';

    const send = (type, value = '') => { if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type, value })); };
    const fail = () => { if (alive()) ws.close(); };
    const flush = () => {
      if (!alive() || !buffer || buffer.updating || this.mode === 'WebRTC') return;
      try {
        if (video.buffered.length) {
          const from = video.buffered.start(0), edge = video.buffered.end(video.buffered.length - 1), behind = edge - video.currentTime;
          if (behind > 3 || video.currentTime < from) video.currentTime = Math.max(from, edge - .4);
          // A small delay is caught up without a jump.
          const rate = behind > 1 && behind <= 3 ? 1.1 : behind < .5 ? 1 : video.playbackRate;
          if (video.playbackRate !== rate) video.playbackRate = rate;
          if (edge - from > KEEP * 2) return buffer.remove(0, edge - KEEP);
        }
        if (queue.length) buffer.appendBuffer(queue.shift());
      } catch {
        fail(); // a fresh connection recovers from any decoder error
      }
    };
    const startMSE = mime => {
      const source = new MediaSourceClass();
      video.disableRemotePlayback = true; // required by ManagedMediaSource
      const objectURL = URL.createObjectURL(source);
      video.src = objectURL;
      source.addEventListener('sourceopen', () => {
        URL.revokeObjectURL(objectURL);
        if (!alive()) return;
        try {
          buffer = source.addSourceBuffer(mime);
        } catch {
          return fail();
        }
        buffer.addEventListener('updateend', flush);
        buffer.addEventListener('error', fail);
        flush();
      }, { once: true });
      sound.play(video);
    };

    const giveUp = () => {
      if (!alive()) return;
      this.#closeRTC();
      if (!unsupported) return;
      fatal = true; // neither way can show this camera
      this.onState('error', t('unsupported', { codec: unsupported }));
      fail();
    };

    ws.onopen = () => { if (alive() && rtc) this.#startRTC(send, alive, giveUp); };
    ws.onmessage = e => {
      if (!alive()) return;
      if (typeof e.data !== 'string') {
        if (unsupported || this.mode === 'WebRTC') return;
        queue.push(e.data);
        // Dropping single packets would corrupt the picture, so start over.
        if (queue.length > MAX_QUEUE) return fail();
        return flush();
      }
      const msg = JSON.parse(e.data);
      if (msg.type === 'error') {
        message = msg.value;
      } else if (msg.type === 'mime') {
        this.#mseSound = /mp4a|flac|opus/i.test(msg.value);
        if (MediaSourceClass?.isTypeSupported(msg.value)) return startMSE(msg.value);
        const codec = /codecs="([^"]+)"/.exec(msg.value)?.[1] || msg.value;
        unsupported = /^(hvc1|hev1)/.test(codec) ? 'H.265' : codec;
        if (!this.#pc) giveUp();
      } else if (msg.type.startsWith('webrtc/')) {
        this.onsignal?.(msg);
      }
    };
    video.onplaying = () => {
      if (!alive() || playing) return;
      playing = true;
      this.mode ||= 'MSE';
      this.#delay = 2000;
      this.onState('playing');
    };
    ws.onclose = () => {
      if (!alive() || fatal) return;
      this.onState(message ? 'error' : 'connecting', message && t('retrying', { error: problem(message) }));
      this.#retry = setTimeout(() => this.#connect(), this.#delay);
      this.#delay = Math.min(this.#delay * 1.7, 20000);
    };
  }

  #startRTC(send, alive, giveUp) {
    const pc = this.#pc = new RTCPeerConnection({ bundlePolicy: 'max-bundle' });
    const current = () => alive() && this.#pc === pc;
    const failed = () => {
      if (!current()) return;
      rtcAfter = Date.now() + RTC_PAUSE;
      giveUp();
    };
    pc.onicecandidate = e => { if (current()) send('webrtc/candidate', e.candidate?.candidate || ''); };
    pc.onconnectionstatechange = () => {
      if (!current()) return;
      const state = pc.connectionState;
      if (this.mode === 'WebRTC') {
        if (state === 'failed' || state === 'disconnected') this.#connect(); // starts with the other way again
      } else if (state === 'failed') {
        failed();
      } else if (state === 'connected') {
        clearTimeout(this.#rtcTimer);
        this.#rtcTimer = setTimeout(giveUp, RTC_TIMEOUT);
        // Wait for the first picture aside, so that the change is not visible.
        const tracks = pc.getTransceivers().filter(x => x.currentDirection === 'recvonly').map(x => x.receiver.track);
        const aside = document.createElement('video');
        aside.muted = aside.playsInline = true;
        aside.srcObject = new MediaStream(tracks);
        aside.onloadeddata = () => {
          if (current()) this.#takeOver(aside.srcObject, send, giveUp);
          aside.srcObject = null;
        };
        aside.play().catch(() => {});
      }
    };
    this.onsignal = async msg => {
      if (!current()) return;
      try {
        if (msg.type === 'webrtc/answer') {
          // go2rtc answers once it has the camera, which may take a while.
          this.#rtcTimer = setTimeout(failed, RTC_TIMEOUT);
          await pc.setRemoteDescription({ type: 'answer', sdp: msg.value });
        }
        else if (msg.type === 'webrtc/candidate') await pc.addIceCandidate({ candidate: msg.value, sdpMid: '0' });
        else giveUp(); // this camera cannot be sent so, another one may
      } catch { /* one bad address is no reason to give up */ }
    };
    for (const kind of ['video', 'audio']) pc.addTransceiver(kind, { direction: 'recvonly' });
    pc.createOffer().then(async offer => {
      await pc.setLocalDescription(offer);
      if (current()) send('webrtc/offer', offer.sdp);
    }).catch(giveUp);
  }

  #takeOver(stream, send, giveUp) {
    const { video } = this;
    clearTimeout(this.#rtcTimer);
    this.#rtcSound = stream.getAudioTracks().length > 0;
    if (!stream.getVideoTracks().length || (!video.muted && this.#mseSound && !this.#rtcSound)) return giveUp();
    this.mode = 'WebRTC';
    send('stop');
    video.playbackRate = 1;
    video.srcObject = stream;
    video.removeAttribute('src');
    sound.play(video);
    this.onState('playing');
  }

  /** How the picture arrives, as counters since the start: see status.js. */
  async stats() {
    const { video } = this, quality = video.getVideoPlaybackQuality?.() || {};
    const out = { at: performance.now(), mode: this.mode, width: video.videoWidth, height: video.videoHeight, frames: quality.totalVideoFrames || 0, dropped: quality.droppedVideoFrames || 0, lost: 0, received: 0 };
    if (this.mode === 'WebRTC') {
      (await this.#pc?.getStats())?.forEach(s => { if (s.type === 'inbound-rtp' && s.kind === 'video') { out.lost = s.packetsLost || 0; out.received = s.packetsReceived || 0; } });
    }
    return out;
  }

  #closeRTC() {
    clearTimeout(this.#rtcTimer);
    this.onsignal = null;
    this.#pc?.close();
    this.#pc = null;
  }

  #close() {
    clearTimeout(this.#retry);
    this.beforeClose();
    this.#closeRTC();
    this.#session++;
    this.#ws?.close();
    this.#ws = null;
    this.mode = '';
    this.video.playbackRate = 1;
    this.video.srcObject = null;
  }

  stop() {
    this.#stopped = true;
    this.#close();
    this.video.onplaying = this.video.onvolumechange = null;
    this.video.removeAttribute('src');
    this.video.load();
  }
}

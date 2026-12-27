// Talking through the speaker of a camera while a button is held. The sound goes
// from the microphone straight to go2rtc by WebRTC, which hands it to the camera.
import { wsURL } from './util.js';
import { t } from './i18n.js';

const TIMEOUT = 15e3;
const LINGER = 20e3; // the connection waits for the next sentence
const QUIET = -55, LOUD = -15; // dB of a voice, from nothing to a full ring
const UNHEARD = 3e3; // so long without a sound while the button is held

export class Talk extends EventTarget {
  state = 'idle'; // 'connecting', 'ready' or 'talking'
  camera = '';
  onlevel = () => {}; // gets how loud the voice is, 0 to 1
  #sound = null; #meter = 0;
  #held = false; #mic = null; #pc = null; #ws = null; #timer = 0; #session = 0;

  #set(state) {
    if (this.state === state) return;
    this.state = state;
    this.dispatchEvent(new Event('change'));
  }

  /** Throws a message for the user when it cannot work. */
  async press(cameraId) {
    if (this.camera !== cameraId) this.close();
    this.#held = true;
    if (this.state === 'ready') return this.#speak(true);
    if (this.state !== 'idle') return;
    this.camera = cameraId;
    this.#set('connecting');
    try {
      await this.#connect();
    } catch (err) {
      this.close();
      throw err;
    }
  }

  release() {
    this.#held = false;
    if (this.state === 'talking') this.#speak(false);
  }

  #speak(on) {
    clearTimeout(this.#timer);
    for (const track of this.#mic.getAudioTracks()) track.enabled = on;
    this.#set(on ? 'talking' : 'ready');
    this.#measure(on);
    if (!on) this.#timer = setTimeout(() => this.close(), LINGER);
  }

  /** Shows that the microphone hears the user, and says so when it does not. */
  #measure(on) {
    clearInterval(this.#meter);
    this.onlevel(0);
    if (!on || !this.#sound) return;
    const { context, analyser, data } = this.#sound, since = performance.now();
    let heard = false;
    this.#meter = setInterval(() => {
      if (context.state !== 'running') return void context.resume();
      analyser.getFloatTimeDomainData(data);
      const db = 10 * Math.log10(data.reduce((sum, x) => sum + x * x, 0) / data.length || 1e-12);
      this.onlevel(Math.min(1, Math.max(0, (db - QUIET) / (LOUD - QUIET))));
      heard ||= db > QUIET;
      if (heard || performance.now() - since < UNHEARD) return;
      heard = true; // said once
      this.dispatchEvent(new Event('silent'));
    }, 60);
  }

  #listen(mic) {
    try {
      const context = new AudioContext(), analyser = context.createAnalyser();
      context.createMediaStreamSource(mic).connect(analyser);
      this.#sound = { context, analyser, data: new Float32Array(analyser.fftSize) };
    } catch { /* talking works without it */ }
  }

  async #connect() {
    const session = ++this.#session, alive = () => session === this.#session;
    // Browsers give the microphone only to pages with https.
    if (!navigator.mediaDevices?.getUserMedia) throw new Error(t('talk_https'));
    const mic = await navigator.mediaDevices.getUserMedia({ audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true, autoGainControl: true } })
      .catch(err => { throw new Error(t(err.name === 'NotFoundError' ? 'talk_no_mic' : 'talk_denied')); });
    if (!alive()) return mic.getTracks().forEach(track => track.stop());
    this.#mic = mic;
    this.#listen(mic);
    for (const track of mic.getAudioTracks()) track.enabled = false;

    await new Promise((done, fail) => {
      const failed = () => { if (alive()) fail(new Error(t('talk_failed'))); else done(); };
      this.#timer = setTimeout(failed, TIMEOUT);
      const ws = this.#ws = new WebSocket(wsURL(`api/cameras/${encodeURIComponent(this.camera)}/talk`));
      const pc = this.#pc = new RTCPeerConnection({ bundlePolicy: 'max-bundle' });
      const send = (type, value) => { if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type, value })); };
      for (const track of mic.getAudioTracks()) pc.addTransceiver(track, { direction: 'sendonly' });
      pc.onicecandidate = e => send('webrtc/candidate', e.candidate?.candidate || '');
      let connected = false;
      pc.onconnectionstatechange = () => {
        if (!alive()) return done();
        if (pc.connectionState === 'connected') { connected = true; done(); }
        else if (['failed', 'disconnected'].includes(pc.connectionState)) { if (connected) this.close(); else failed(); }
      };
      ws.onopen = async () => {
        const offer = await pc.createOffer();
        await pc.setLocalDescription(offer);
        send('webrtc/offer', offer.sdp);
      };
      ws.onmessage = async e => {
        const { type, value } = JSON.parse(e.data);
        try {
          if (type === 'webrtc/answer') await pc.setRemoteDescription({ type: 'answer', sdp: value });
          else if (type === 'webrtc/candidate') await pc.addIceCandidate({ candidate: value, sdpMid: '0' });
          else if (type === 'webrtc/error') failed();
        } catch { /* one bad address is no reason to give up */ }
      };
      // Later it means that the rights were taken or the NVR restarts.
      ws.onclose = () => { if (connected) { if (alive()) this.close(); } else failed(); };
    });
    if (alive()) this.#speak(this.#held);
  }

  close() {
    this.#session++;
    clearTimeout(this.#timer);
    this.#held = false;
    this.#measure(false);
    this.#sound?.context.close();
    this.#sound = null;
    this.#mic?.getTracks().forEach(track => track.stop());
    this.#pc?.close();
    this.#ws?.close();
    this.#mic = this.#pc = this.#ws = null;
    this.camera = '';
    this.#set('idle');
  }
}

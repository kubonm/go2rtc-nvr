// Sound of the player and of a single live camera: one choice, remembered on
// this device. Browsers may refuse to start a video with sound before the user
// touches the page. Then it plays silently and the next click brings the sound.
import { pref } from './util.js';

class Sound extends EventTarget {
  on = pref.get('sound', false);
  blocked = false;

  get audible() { return this.on && !this.blocked; }
  #emit() { this.dispatchEvent(new Event('change')); }

  toggle() {
    this.on = !this.audible;
    this.blocked = false;
    pref.set('sound', this.on);
    this.#emit();
  }

  /** Starts a video. If its sound is refused, it goes on without. */
  play(video) {
    video.play().catch(e => {
      if (e.name !== 'NotAllowedError' || video.muted) return;
      video.muted = true;
      this.blocked = true;
      this.#emit();
    });
  }

  unblock() {
    if (!this.blocked) return;
    this.blocked = false;
    this.#emit();
  }
}

export const sound = new Sound();
document.addEventListener('click', e => { if (!e.target.closest?.('[data-sound]')) sound.unblock(); }, true);

/**
 * Lets a video start with sound later, when there is no click. The app of Home
 * Assistant and iPhones want a touch for every single video element.
 */
export function unlock(video) {
  if (video.unlocked || !navigator.userActivation?.isActive) return;
  video.unlocked = true;
  const paused = video.paused;
  video.play().catch(() => {});
  if (paused) video.pause();
}

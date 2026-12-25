// Plays a clip in its picture while a finger holds it or the mouse rests on it.
import { h, saving, videoURL } from './util.js';

const HOLD = 350, REST = 700, SHAKE = 10, QUIET = 4;
let current = null;

function stop() {
  if (!current) return;
  const { video } = current;
  current = null;
  video.pause();
  video.removeAttribute('src');
  video.load(); // closes the connection
  video.remove();
}

/** Plays the clips one after another in the element, faster than they were. */
function play(el, clips) {
  stop();
  let at = 0;
  const video = h('video', { class: 'peek', muted: true, playsInline: true, autoplay: true });
  const load = () => {
    const clip = clips[at];
    video.src = videoURL(clip);
    video.onloadedmetadata = () => {
      video.playbackRate = 2;
      // The first seconds of a clip are from before the motion.
      if (clip.trigger === 'motion' && video.duration > 3 * QUIET) video.currentTime = QUIET;
    };
  };
  video.onplaying = () => video.classList.add('on');
  video.onended = () => { at = (at + 1) % clips.length; load(); };
  video.onerror = () => { if (current?.video === video) stop(); };
  current = { video };
  load();
  el.append(video);
}

/** card is the button that opens the clips, shot the picture in it. */
export function peek(card, shot, clips) {
  let timer = 0, held = false, x = 0, y = 0;
  const end = () => { clearTimeout(timer); if (shot.contains(current?.video)) stop(); };
  const begin = wait => { clearTimeout(timer); timer = setTimeout(() => { held = true; if (shot.isConnected) play(shot, clips); }, wait); };
  card.addEventListener('pointerdown', e => {
    held = false;
    if (e.pointerType === 'mouse') return end(); // it is being clicked
    [x, y] = [e.clientX, e.clientY];
    begin(HOLD);
  });
  card.addEventListener('pointermove', e => { if (e.pointerType !== 'mouse' && !held && Math.hypot(e.clientX - x, e.clientY - y) > SHAKE) end(); });
  card.addEventListener('pointerenter', e => { held = false; if (e.pointerType === 'mouse' && !saving()) begin(REST); });
  for (const name of ['pointerup', 'pointercancel', 'pointerleave']) {
    card.addEventListener(name, e => { if (e.pointerType !== 'mouse' || name === 'pointerleave') end(); });
  }
  card.addEventListener('contextmenu', e => { if (held || timer) e.preventDefault(); });
  // Lifting the finger after the preview does not open the clip; a mouse click does.
  card.addEventListener('click', e => { if (held && e.pointerType === 'touch') { e.preventDefault(); e.stopImmediatePropagation(); } held = false; }, true);
  // Holding and then moving must not scroll away what is being watched.
  card.addEventListener('touchmove', e => { if (held && e.cancelable) e.preventDefault(); }, { passive: false });
}

document.addEventListener('visibilitychange', stop);
addEventListener('hashchange', stop);

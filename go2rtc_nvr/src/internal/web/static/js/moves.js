// Small animations of the app. The style sheet has most of them, and all of them move only
// what the graphics card moves by itself, so that even a slow tablet has no work with them.
import { pref } from './util.js';

const reduced = matchMedia('(prefers-reduced-motion: reduce)');
export const moving = () => pref.get('moves', true);
/** Whether nothing should move: by the settings of the device, or those of the app. */
export const still = () => reduced.matches || !moving();

const apply = () => document.documentElement.classList.toggle('still', still());
export function setMoving(on) { pref.set('moves', on); apply(); }
reduced.addEventListener('change', apply);
apply();

/** Lets a class of the style sheet run once from its beginning. */
export function play(el, name) {
  if (still()) return;
  el.classList.remove(name);
  void el.offsetWidth; // otherwise nothing has changed for the browser
  el.classList.add(name);
  el.addEventListener('animationend', e => { if (e.target === el) el.classList.remove(name); }, { once: true });
}

/** Calls step(part) with 0 to 1 on every frame, slower towards the end. Returns a function that stops it. */
export function glide(ms, step) {
  let frame = 0, begin = 0;
  const run = now => {
    begin ||= now;
    const part = Math.min(1, (now - begin) / ms);
    step(1 - (1 - part) ** 3);
    if (part < 1) frame = requestAnimationFrame(run);
  };
  frame = requestAnimationFrame(run);
  return () => cancelAnimationFrame(frame);
}

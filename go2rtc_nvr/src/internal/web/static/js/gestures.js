// Gestures on the picture of a recording: while it is held it plays faster, and
// moving it aside goes through time. An enlarged picture is moved instead.
const HOLD = 450, START = 12; // ms, px

/** zoomed() says whether the picture is enlarged, hold(on), drag(part of the width, done). */
export function gestures(el, { zoomed, hold, drag }) {
  let first = null, mode = '', timer = 0, swallow = false, part = 0;
  const end = () => {
    clearTimeout(timer);
    if (mode === 'hold') hold(false);
    if (mode === 'drag') drag(part, true);
    swallow ||= !!mode;
    first = null;
    mode = '';
  };
  el.addEventListener('pointerdown', e => {
    if (first) return end(); // two fingers zoom
    swallow = false;
    if (e.button || e.target.closest('button')) return;
    first = e;
    timer = setTimeout(() => { mode = 'hold'; hold(true); }, HOLD);
  });
  el.addEventListener('pointermove', e => {
    if (e.pointerId !== first?.pointerId || mode === 'hold') return;
    const dx = e.clientX - first.clientX, dy = e.clientY - first.clientY;
    if (!mode) {
      if (Math.hypot(dx, dy) < START) return;
      clearTimeout(timer);
      if (zoomed() || Math.abs(dx) < Math.abs(dy)) { first = null; return; }
      mode = 'drag';
      el.setPointerCapture(e.pointerId);
    }
    part = dx / el.clientWidth;
    drag(part, false);
  });
  for (const name of ['pointerup', 'pointercancel']) el.addEventListener(name, e => { if (e.pointerId === first?.pointerId) end(); });
  // The page must not scroll away under a finger that is still holding.
  el.addEventListener('touchmove', e => { if (mode && e.cancelable) e.preventDefault(); }, { passive: false });
  el.addEventListener('contextmenu', e => { if (first?.pointerType === 'touch' || mode) e.preventDefault(); });
  // Letting go is not a click on the picture.
  el.addEventListener('click', e => { if (swallow) { swallow = false; e.stopImmediatePropagation(); } }, true);
}

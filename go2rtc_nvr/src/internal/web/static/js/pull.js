// A window that a finger pulls down closes, like in other apps of a phone.
const FAR = 110, FAST = .6; // pixels, or pixels per millisecond at the end
// What a finger moves there itself
const OWN = 'input[type=range], .seek, .zones, .grip, .zoomed, .popover';

/** Something between the finger and the window is scrolled down, so the finger scrolls it back first. */
function scrolled(el, dialog) {
  for (; el && el !== dialog; el = el.parentElement) if (el.scrollTop > 0) return true;
  return false;
}

export function pullToClose(dialog, close) {
  let start = null, changed = false;
  dialog.addEventListener('input', () => { changed = true; });
  dialog.addEventListener('touchstart', e => {
    start = null;
    if (e.touches.length > 1 || e.target.closest(OWN) || scrolled(e.target, dialog)) return;
    // What has been typed is lost only by pulling the title.
    if (changed && dialog.querySelector('footer') && !e.target.closest('header')) return;
    const [{ clientX: x, clientY: y }] = e.touches;
    start = { x, y, pulls: false, last: y, at: e.timeStamp, speed: 0 };
  }, { passive: true });
  dialog.addEventListener('touchmove', e => {
    if (!start) return;
    const [{ clientX: x, clientY: y }] = e.touches, down = y - start.y;
    if (!start.pulls) {
      if (e.touches.length > 1 || !e.cancelable || down <= Math.abs(x - start.x)) { start = null; return; }
      start.pulls = true;
      dialog.classList.remove('let-go');
      dialog.classList.add('pulled');
    }
    e.preventDefault(); // neither scrolling nor reloading the page
    if (e.timeStamp > start.at) start.speed = (y - start.last) / (e.timeStamp - start.at);
    start.last = y;
    start.at = e.timeStamp;
    dialog.style.transform = `translateY(${Math.max(0, down)}px)`;
  }, { passive: false });
  const end = e => {
    if (!start?.pulls) { start = null; return; }
    const down = start.last - start.y, away = e.type === 'touchend' && (down > FAR || (down > 30 && start.speed > FAST && e.timeStamp - start.at < 80));
    start = null;
    dialog.classList.replace('pulled', 'let-go');
    if (!away) { dialog.style.transform = ''; return; }
    dialog.style.transform = 'translateY(100dvh)';
    setTimeout(close, 180);
  };
  for (const name of ['touchend', 'touchcancel']) dialog.addEventListener(name, end);
}

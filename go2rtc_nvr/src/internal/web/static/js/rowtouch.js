// What a finger does with a row of the list: moving it aside deletes or locks,
// holding it starts choosing, and moving on from there chooses the rows on the way.
import { h, icon } from './util.js';

const HOLD = 450, SHAKE = 10, EDGE = 90; // ms, pixels, pixels from the edge where the list scrolls by itself

/**
 * list: contains the rows (.clip). side(row) says what can be done with it: {left, right}, each
 * {icon, run} or nothing, or null when it cannot be moved. canHold(): whether rows can be chosen.
 * start(row), over(row): the row under the finger while choosing. scroller() scrolls.
 */
export function touchRows(list, { side, canHold, start, over, scroller }) {
  list.addEventListener('contextmenu', e => { if (e.target.closest('.clip') && e.pointerType !== 'mouse') e.preventDefault(); });
  list.addEventListener('touchstart', e => {
    const row = e.target.closest('.clip');
    if (!row || e.touches.length > 1) return;
    const [{ clientX: x, clientY: y }] = e.touches;
    let mode = '', dx = 0, sides = null, last = { x, y }, roll = 0, mark = null;
    const width = row.offsetWidth, far = Math.min(120, width * .35);

    /** The row under the finger, or the closest one when something else covers the edge of the list. */
    const find = () => {
      for (let off = 0; off <= EDGE; off += 18) {
        const at = document.elementFromPoint(last.x, last.y + (last.y > innerHeight / 2 ? -off : off))?.closest('.clip');
        if (at && list.contains(at)) return over(at);
      }
    };
    // At the edge of the window the list goes on under the finger.
    const step = () => {
      roll = requestAnimationFrame(step);
      const box = scroller(), page = box === document.scrollingElement;
      const top = (page ? list : box).getBoundingClientRect().top;
      const upper = Math.max(top, list.previousElementSibling?.getBoundingClientRect().bottom || 0), lower = page ? innerHeight - EDGE / 2 : box.getBoundingClientRect().bottom;
      const by = last.y > lower - EDGE ? 8 : last.y < upper + EDGE ? -8 : 0;
      if (by) { box.scrollTop += by; find(); }
    };
    const timer = canHold() ? setTimeout(() => { mode = 'choose'; start(row); roll = requestAnimationFrame(step); }, HOLD) : 0;

    const show = () => {
      row.style.setProperty('--x', `${dx}px`);
      row.classList.toggle('far', Math.abs(dx) > far);
    };
    const move = e => {
      const [{ clientX, clientY }] = e.touches;
      last = { x: clientX, y: clientY };
      if (mode === 'choose') { e.preventDefault(); return find(); }
      const across = clientX - x, down = clientY - y;
      if (!mode) {
        if (Math.hypot(across, down) < SHAKE) return;
        clearTimeout(timer);
        sides = e.touches.length === 1 && e.cancelable && Math.abs(across) > 1.5 * Math.abs(down) ? side(row) : null;
        if (!sides?.[across < 0 ? 'left' : 'right']) return finish();
        mode = 'aside';
        row.classList.remove('back');
        row.classList.add('aside');
        row.append(mark = h('span', { class: 'aside-mark' }));
      }
      e.preventDefault();
      dx = sides[across < 0 ? 'left' : 'right'] ? across : 0; // only where it leads to something
      if (dx) {
        row.classList.toggle('to-left', dx < 0);
        mark.replaceChildren(icon(sides[dx < 0 ? 'left' : 'right'].icon));
      }
      show();
    };
    const end = e => {
      if (mode && e.cancelable) e.preventDefault(); // it was not a tap
      const act = mode === 'aside' && e.type === 'touchend' && Math.abs(dx) > far && sides[dx < 0 ? 'left' : 'right'];
      finish();
      if (mode === 'aside') {
        row.classList.add('back');
        dx = 0;
        show();
        setTimeout(() => { mark.remove(); row.classList.remove('aside', 'back', 'to-left'); }, 200);
      }
      if (act) act.run();
    };
    const finish = () => {
      clearTimeout(timer);
      cancelAnimationFrame(roll);
      row.removeEventListener('touchmove', move);
      for (const name of ['touchend', 'touchcancel']) row.removeEventListener(name, end);
    };
    row.addEventListener('touchmove', move, { passive: false });
    for (const name of ['touchend', 'touchcancel']) row.addEventListener(name, end);
  }, { passive: true });
}

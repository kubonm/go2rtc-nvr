// Lets the user drag a small panel to another place over the picture. The place
// is kept on this device, in parts of the size of the picture, so it fits any.
import { pref } from './util.js';

const SLOP = 8, EDGE = 4; // pixels

/**
 * key is where the place is stored. bottom() is the lowest edge in the window that it
 * may reach; it may be below its box. fixed() says whether a finger that moves means
 * something else now.
 */
export class Floating {
  #start = null; #dragged = false;

  constructor(el, key, bottom, fixed = () => false) {
    this.el = el; this.key = key; this.bottom = bottom; this.fixed = fixed;
    el.addEventListener('pointerdown', e => {
      this.#dragged = false;
      if (e.button || this.#start) return;
      const { left, top } = el.getBoundingClientRect();
      this.#start = { id: e.pointerId, x: e.clientX, y: e.clientY, dx: e.clientX - left, dy: e.clientY - top };
    });
    // On the window, because the pointer is captured only once it really drags:
    // until then a press belongs to the button below it.
    addEventListener('pointermove', e => this.#move(e));
    for (const name of ['pointerup', 'pointercancel']) addEventListener(name, e => this.#end(e));
    el.addEventListener('click', e => {
      if (!this.#dragged) return;
      this.#dragged = false;
      e.preventDefault();
      e.stopImmediatePropagation();
    }, true);
    el.addEventListener('contextmenu', e => e.preventDefault()); // holding a finger opens it
  }

  get dragging() { return this.#dragged; }
  get moved() { return !!pref.get(this.key, null); }

  /** Space for the upper left corner. */
  #room() {
    const { el } = this, box = el.parentElement.getBoundingClientRect();
    return { box, width: Math.max(1, box.width - el.offsetWidth - 2 * EDGE), height: Math.max(0, this.bottom(box) - box.top - el.offsetHeight - 2 * EDGE) };
  }

  /** Puts it where the user has left it, or where the style sheet has it. */
  place() {
    const { el } = this, at = pref.get(this.key, null);
    if (el.hidden || !el.offsetWidth || this.#dragged) return;
    if (!at) { el.removeAttribute('style'); el.classList.remove('outside'); return; }
    const room = this.#room();
    this.#put(at.x * room.width, Math.min(at.y * room.box.height, room.height));
  }

  #put(x, y) {
    const { el } = this;
    Object.assign(el.style, { inset: `${y + EDGE}px auto auto ${x + EDGE}px`, margin: '0' });
    el.classList.toggle('outside', y + el.offsetHeight / 2 > el.parentElement.offsetHeight); // the colors of the page, not of a picture
  }

  #move(e) {
    const start = this.#start;
    if (e.pointerId !== start?.id) return;
    if (!this.#dragged) {
      if (this.fixed() || Math.hypot(e.clientX - start.x, e.clientY - start.y) < SLOP) return;
      this.#dragged = true;
      this.el.setPointerCapture(e.pointerId);
      this.el.classList.add('dragged');
    }
    const { box, width, height } = this.#room();
    const x = Math.max(0, Math.min(width, e.clientX - start.dx - box.left - EDGE)), y = Math.max(0, Math.min(height, e.clientY - start.dy - box.top - EDGE));
    this.#put(x, y);
    start.at = { x: x / width, y: y / box.height };
  }

  #end(e) {
    const start = this.#start;
    if (e.pointerId !== start?.id) return;
    this.#start = null;
    this.el.classList.remove('dragged');
    if (start.at) pref.set(this.key, start.at);
    // The click, if any, comes right after this.
    if (this.#dragged) setTimeout(() => { this.#dragged = false; });
  }

  reset() {
    pref.set(this.key, null);
    this.place();
  }
}

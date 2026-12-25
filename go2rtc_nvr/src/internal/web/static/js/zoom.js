// Zooming into a picture: the wheel or two fingers zoom at the pointer, dragging
// moves the enlarged picture. Only the browser works, the stream stays the same.
import { h } from './util.js';
import { t } from './i18n.js';

const MAX = 10;

export class Zoom {
  scale = 1;
  #x = 0; #y = 0; // offset in parts of the box, always <= 0
  #pointers = new Map();
  #moved = false;

  /** @param el box around the videos, @param allowed () => whether the wheel may be taken from the page */
  constructor(el, videos, allowed = () => true) {
    this.el = el; this.videos = videos; this.allowed = allowed;
    this.mark = h('button', { type: 'button', class: 'zoom-mark', hidden: true, title: t('zoom_reset'), onclick: e => { e.stopPropagation(); this.reset(); } });
    el.append(this.mark);
    el.classList.add('zoomable');

    el.addEventListener('wheel', e => {
      if (e.ctrlKey && !e.deltaY) return;
      if (this.scale === 1 && (e.deltaY > 0 || !allowed())) return; // nothing to zoom out of: scroll the page
      e.preventDefault();
      const lines = e.deltaMode ? 30 : 1; // Firefox counts lines
      this.#zoomAt(e.clientX, e.clientY, Math.exp(-Math.max(-300, Math.min(300, e.deltaY * lines)) * .002));
    }, { passive: false });

    el.addEventListener('pointerdown', e => {
      if (e.button || e.target.closest('button')) return;
      this.#pointers.set(e.pointerId, e);
      if (this.#pointers.size === 1) this.#moved = false;
    });
    el.addEventListener('pointermove', e => this.#move(e));
    for (const name of ['pointerup', 'pointercancel', 'pointerleave']) el.addEventListener(name, e => { this.#pointers.delete(e.pointerId); });
    // The browser must not scroll or zoom the page with the same two fingers.
    for (const name of ['touchstart', 'touchmove']) {
      el.addEventListener(name, e => { if (e.touches.length > 1 && e.cancelable) e.preventDefault(); }, { passive: false });
    }
    // Moving the picture is not a click on it.
    el.addEventListener('click', e => {
      if (!this.#moved || e.target.closest('button')) return;
      this.#moved = false;
      e.stopImmediatePropagation();
    }, true);
  }

  #move(e) {
    const old = this.#pointers.get(e.pointerId);
    if (!old) return;
    const others = [...this.#pointers.values()].filter(p => p.pointerId !== e.pointerId);
    const dx = e.clientX - old.clientX, dy = e.clientY - old.clientY;
    if (others.length) { // two fingers
      const other = others[0], span = p => Math.hypot(p.clientX - other.clientX, p.clientY - other.clientY);
      this.#moved = true;
      this.#pan(dx / 2, dy / 2);
      this.#zoomAt((e.clientX + other.clientX) / 2, (e.clientY + other.clientY) / 2, span(e) / Math.max(1, span(old)));
    } else {
      if (this.scale === 1) return;
      if (!this.#moved && Math.hypot(dx, dy) < 4) return; // a shaky click
      if (!this.#moved) this.el.setPointerCapture(e.pointerId);
      this.#moved = true;
      this.#pan(dx, dy);
    }
    this.#pointers.set(e.pointerId, e);
  }

  #zoomAt(clientX, clientY, factor) {
    const box = this.el.getBoundingClientRect(), x = (clientX - box.left) / box.width, y = (clientY - box.top) / box.height;
    const scale = Math.min(MAX, Math.max(1, this.scale * factor)), by = scale / this.scale;
    this.#x = x - (x - this.#x) * by;
    this.#y = y - (y - this.#y) * by;
    this.scale = scale < 1.02 ? 1 : scale;
    this.#apply();
  }

  #pan(dx, dy) {
    this.#x += dx / this.el.clientWidth;
    this.#y += dy / this.el.clientHeight;
    this.#apply();
  }

  reset() { this.scale = 1; this.#apply(); }

  #apply() {
    const least = 1 - this.scale;
    this.#x = Math.min(0, Math.max(least, this.#x));
    this.#y = Math.min(0, Math.max(least, this.#y));
    const zoomed = this.scale > 1;
    for (const video of this.videos) video.style.transform = zoomed ? `translate(${this.#x * 100}%, ${this.#y * 100}%) scale(${this.scale})` : '';
    this.el.classList.toggle('zoomed', zoomed);
    this.mark.hidden = !zoomed;
    this.mark.textContent = this.scale.toFixed(1) + '×';
  }
}

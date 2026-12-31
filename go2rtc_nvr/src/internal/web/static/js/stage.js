// A picture that fills the window with a player over it, shared by the live view
// and playback: sizes in proportion to the window, fullscreen and controls that
// fade out.
import { hold } from './back.js';
import { h, icon, pref, setIcon } from './util.js';
import { t } from './i18n.js';

export const phone = matchMedia('(max-width: 870px)');
/** A phone has everything in one column and the player below the picture. */
export const oneColumn = () => phone.matches;

/** What scrolls a list of clips: on a phone the page, once its beginning is out of sight. */
export const scrollerOf = list => (oneColumn() && list.getBoundingClientRect().top < 0 ? document.scrollingElement : list);

const GAP = 4;
/**
 * Rows in which n pictures cover the most of W x H. Either all have the same size and
 * the last row is in the middle, or every row is filled and those above have fewer, larger pictures.
 * No picture is narrower than least, if there is a way. sizes: the width of each of
 * them, w: the smallest one.
 */
export function arrange(n, W, H, least = 0) {
  const ways = [];
  for (let k = 1; k <= n; k++) {
    // [pictures in the row, how many would fill it]
    ways.push(Array.from({ length: Math.ceil(n / k) }, (_, i) => [Math.min(k, n - i * k), k]));
    const few = Math.floor(n / k), more = n % k; // k rows
    if (more) ways.push(Array.from({ length: k }, (_, i) => (i < k - more ? [few, few] : [few + 1, few + 1])));
  }
  let best = null;
  for (const rows of ways) {
    const parts = rows.reduce((sum, [, of]) => sum + 1 / of, 0), gaps = rows.reduce((sum, [, of]) => sum + GAP * (of - 1) / of, 0);
    const width = Math.min(W, ((H - GAP * (rows.length - 1)) * 16 / 9 + gaps) / parts);
    const sizes = rows.flatMap(([count, of]) => Array(count).fill((width - GAP * (of - 1)) / of));
    const w = Math.min(...sizes), area = sizes.reduce((sum, x) => sum + x * x, 0), fits = w >= least;
    if (best && (best.fits !== fits ? best.fits : best.area >= area)) continue;
    best = { w, sizes, fits, area, width: Math.ceil(width), height: Math.ceil((width * parts - gaps) * 9 / 16 + GAP * (rows.length - 1)) };
  }
  return best;
}

/** Puts pictures into the rows of arrange(), or without it into those of the style sheet. */
export function place(box, tiles, best) {
  box.classList.toggle('rows', !!best);
  box.style.paddingInline = best ? `${Math.max(0, Math.floor((box.clientWidth - best.width) / 2))}px` : '';
  // The width of the box was rounded, above all when the browser zooms the page. Without
  // the missing part of a pixel the last picture of a row would slip into the next one.
  const missing = best ? Math.max(0, box.offsetWidth - parseFloat(getComputedStyle(box).width)) : 0;
  tiles.forEach((el, i) => { el.style.width = best ? `${Math.floor((best.sizes[i] - missing) * 100) / 100}px` : ''; });
}

const NARROW = 240, PICTURE = 280; // the least width of the panel and of the picture, in pixels

export class Stage {
  #timer = 0;
  #edge; // between the picture and the panel next to it

  /**
   * @param root the view, with a .stage and a .player
   * @param button toggles fullscreen
   * @param size (W, H) => {width, height} of the pictures, or null
   * @param onScale (k) => void
   * @param running () => whether the controls may fade out
   * @param busy () => whether they are being used
   */
  constructor(root, { button, size, onScale = () => {}, running, busy = () => false }) {
    Object.assign(this, { root, button, size, onScale, running, busy });
    this.box = root.querySelector('.stage');
    this.player = root.querySelector('.player');
    const resized = new ResizeObserver(() => requestAnimationFrame(() => this.fit())); // it changes the observed size
    for (const el of [root, this.box]) resized.observe(el, { box: 'border-box' });
    for (const el of [this.box.parentElement, this.player]) {
      for (const name of ['pointermove', 'pointerdown']) el.addEventListener(name, () => this.wake());
      el.addEventListener('pointerleave', e => { if (e.pointerType === 'mouse') this.wake(800); });
    }
    button.onclick = () => this.toggleFull();
    this.#resizable();
    this.#hideable();
    document.addEventListener('fullscreenchange', () => { if (!document.fullscreenElement && this.full) this.#show(false); });
  }

  /**
   * --k scales the controls, the timeline and the clips, and the picture gets
   * all the height that is left. Its width follows from that, and the panel
   * next to it takes the rest, unless somebody has given it another one.
   */
  fit() {
    const { root, box } = this;
    if (root.hidden || this.full) return;
    const W = innerWidth, H = innerHeight, column = oneColumn();
    const k = column ? 1 : Math.round(Math.min(1.5, Math.max(.8, Math.min(W / 1466, H / 720))) * 100) / 100;
    root.style.setProperty('--k', k);
    this.onScale(k);
    if (column) {
      const width = box.clientWidth, size = this.size(width, Math.min(H * .65, width * .9));
      root.style.setProperty('--stage', size ? size.height + 'px' : '56vw');
      return;
    }
    if (!box.clientHeight || this.wide) return;
    const total = root.clientWidth - 24, least = Math.max(root.classList.contains('cutting') ? 340 : 280, total * .23);
    const width = this.size(total - least, box.clientHeight)?.width ?? 0;
    const own = pref.get(this.#key, null), most = Math.max(NARROW, total - PICTURE);
    const clips = own ? Math.min(most, Math.max(root.classList.contains('cutting') ? 340 : NARROW, total * own)) : Math.max(least, Math.min(total * .5, total - width));
    root.style.setProperty('--clips', Math.round(clips) + 'px');
    this.#edge.setAttribute('aria-valuenow', Math.round(clips / total * 100));
  }

  get #key() { return 'side.' + this.root.id; }

  /** The panel is hidden, so the picture has the whole window. */
  get wide() { return this.root.classList.contains('wide'); }

  #hideable() {
    const { root } = this, key = 'wide.' + root.id;
    const button = h('button', { type: 'button', class: 'side-btn' }, icon('right'));
    const show = on => {
      root.classList.toggle('wide', on);
      setIcon(button, on ? 'left' : 'right');
      button.title = t(on ? 'side_show' : 'side_hide');
      button.setAttribute('aria-label', button.title);
    };
    button.onclick = () => { pref.set(key, !this.wide); show(!this.wide); this.fit(); };
    show(pref.get(key, false));
    document.addEventListener('lang', () => show(this.wide));
    root.append(button);
  }

  /** The panel gets another width by dragging its edge or with the arrows; a double click makes it automatic again. */
  #resizable() {
    const edge = this.#edge = h('div', { class: 'edge', role: 'separator', tabindex: '0', 'aria-orientation': 'vertical', 'aria-valuemin': '0', 'aria-valuemax': '100' });
    const label = () => { edge.title = t('side_width'); edge.setAttribute('aria-label', t('side_width')); };
    label();
    document.addEventListener('lang', label);
    this.root.append(edge);
    const set = part => { pref.set(this.#key, part && Math.min(.9, Math.max(.05, part))); this.fit(); };
    let grip = null, frame = 0;
    edge.addEventListener('pointerdown', e => {
      if (e.button) return;
      e.preventDefault();
      edge.setPointerCapture(e.pointerId);
      grip = { x: e.clientX, width: parseInt(this.root.style.getPropertyValue('--clips')), moved: false };
    });
    edge.addEventListener('pointermove', e => {
      if (!grip || (!grip.moved && Math.abs(e.clientX - grip.x) < 3)) return;
      grip.moved = true;
      edge.classList.add('held');
      cancelAnimationFrame(frame);
      frame = requestAnimationFrame(() => { if (grip) set((grip.width + grip.x - e.clientX) / (this.root.clientWidth - 24)); });
    });
    for (const name of ['pointerup', 'pointercancel']) edge.addEventListener(name, () => { grip = null; edge.classList.remove('held'); });
    edge.addEventListener('dblclick', () => set(null));
    edge.addEventListener('keydown', e => {
      const by = { ArrowLeft: .02, ArrowRight: -.02 }[e.key];
      if (!by) return;
      e.preventDefault();
      e.stopPropagation(); // it would move in time
      set(edge.getAttribute('aria-valuenow') / 100 + by);
    });
  }

  get full() { return this.root.classList.contains('full'); }
  /** The controls lie over the picture and are hidden at the moment. */
  get asleep() { return this.root.classList.contains('idle') && (this.full || !oneColumn()); }

  /** Without the permission, and on an iPhone, it fills at least the page. */
  toggleFull() {
    if (this.full) return this.leaveFull();
    this.#show(true);
    this.root.requestFullscreen?.().catch(() => {});
  }

  leaveFull() {
    if (!this.full) return;
    if (document.fullscreenElement) document.exitFullscreen().catch(() => {});
    this.#show(false);
  }

  #show(on) {
    this.root.classList.toggle('full', on);
    hold(this, on, () => this.leaveFull());
    setIcon(this.button, on ? 'fullscreen-exit' : 'fullscreen');
    this.wake();
    this.fit();
    this.onFull?.(on);
  }

  /** Shows the controls until nobody touches them for a while. */
  wake(delay = 3000) {
    this.root.classList.remove('idle');
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => {
      if (!this.running()) return; // starting it wakes them again
      if (this.busy() || document.querySelector('.popover') || this.root.querySelector('.player:hover')) return this.wake();
      this.root.classList.add('idle');
    }, delay);
  }
}

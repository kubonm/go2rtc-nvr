// A picture that fills the window with a player over it, shared by the live view
// and playback: sizes in proportion to the window, fullscreen and controls that
// fade out.
import { hold } from './back.js';
import { setIcon } from './util.js';

export const phone = matchMedia('(max-width: 870px)');
/** A phone has everything in one column and the player below the picture. */
export const oneColumn = () => phone.matches;

/** What scrolls a list of clips: on a phone the page, once its beginning is out of sight. */
export const scrollerOf = list => (oneColumn() && list.getBoundingClientRect().top < 0 ? document.scrollingElement : list);

/** Number of columns that gives n pictures the largest size in W x H. */
export function arrange(n, W, H) {
  const gap = 4;
  let best = { w: 0, cols: 1 };
  for (let cols = 1; cols <= n; cols++) {
    const rows = Math.ceil(n / cols);
    const w = Math.min((W - gap * (cols - 1)) / cols, ((H - gap * (rows - 1)) / rows) * 16 / 9);
    if (w > best.w) best = { w, cols };
  }
  const rows = Math.ceil(n / best.cols);
  return {
    ...best,
    width: Math.ceil(best.w * best.cols + gap * (best.cols - 1)),
    height: Math.ceil(best.w * 9 / 16 * rows + gap * (rows - 1)),
  };
}

export class Stage {
  #timer = 0;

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
    resized.observe(root);
    resized.observe(this.box);
    for (const el of [this.box.parentElement, this.player]) {
      for (const name of ['pointermove', 'pointerdown']) el.addEventListener(name, () => this.wake());
      el.addEventListener('pointerleave', e => { if (e.pointerType === 'mouse') this.wake(800); });
    }
    button.onclick = () => this.toggleFull();
    document.addEventListener('fullscreenchange', () => { if (!document.fullscreenElement && this.full) this.#show(false); });
  }

  /**
   * --k scales the controls, the timeline and the clips, and the picture gets
   * all the height that is left. Its width follows from that, and the panel
   * next to it takes the rest.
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
    if (!box.clientHeight) return;
    const total = root.clientWidth - 24, least = Math.max(280, total * .23);
    const width = this.size(total - least, box.clientHeight)?.width ?? 0;
    root.style.setProperty('--clips', Math.round(Math.max(least, Math.min(total * .5, total - width))) + 'px');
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

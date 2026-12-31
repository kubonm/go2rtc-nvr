// Zoomable timeline with one lane per camera, drawn on a canvas so that a day
// with thousands of clips stays smooth even on a wall tablet.
import { clock, clockShort, dateShort, h } from './util.js';
import { Preview } from './preview.js';
import { t } from './i18n.js';
import { colorOf } from './colors.js';
import { glide, still } from './moves.js';

const MINUTE = 60e3, HOUR = 3600e3, DAY = 24 * HOUR;
const MIN_SPAN = 2 * MINUTE, MAX_SPAN = 7 * DAY;
const HANDLE = 12; // width of the handles of a section, pixels
const HANDS_OFF = 15e3; // the view stays where a hand has put it
const STEPS = [5e3, 10e3, 30e3, MINUTE, 2 * MINUTE, 5 * MINUTE, 10 * MINUTE, 30 * MINUTE, HOUR, 2 * HOUR, 3 * HOUR, 6 * HOUR, 12 * HOUR, DAY];

export class Timeline {
  start = 0; span = DAY; cursor = 0;
  #lanes = []; #clips; #filter = () => true; #live = () => null;
  #k = 1; #names = 132; // width of the column with camera names
  range = null; // {from, to}: section chosen for export
  #drawQueued = false; #pointers = new Map(); #gesture = null;
  #preview = new Preview(120);
  #size = 0; #drawn = ''; // the width, and where the playhead was drawn
  #stop = () => {}; // ends a movement of the view
  #moved = -HANDS_OFF; #away = false; // moved by hand, to a place without the playhead

  /**
   * @param clips ClipIndex
   * @param on {seek(ms, cameraId), scrub(ms, done), view(), range(end, ms), shift(from)}; a click
   *   on the ruler starts as a scrub and ends as a seek
   */
  constructor(root, clips, on) {
    this.root = root; this.#clips = clips; this.on = on;
    this.canvas = h('canvas');
    this.tip = h('div', { class: 'timeline-tip', hidden: true }, this.#preview.video, h('strong'), h('span'));
    root.append(this.canvas);
    document.body.append(this.tip);
    this.ctx = this.canvas.getContext('2d');
    new ResizeObserver(() => { this.#size = root.clientWidth; this.draw(); }).observe(root);
    document.addEventListener('theme', () => this.draw());
    clips.addEventListener('change', () => this.draw());

    const c = this.canvas;
    c.addEventListener('pointerdown', e => this.#down(e));
    c.addEventListener('pointermove', e => this.#move(e));
    c.addEventListener('pointerup', e => this.#up(e));
    c.addEventListener('pointercancel', e => this.#up(e, true));
    c.addEventListener('pointerleave', () => this.#hideTip());
    c.addEventListener('wheel', e => this.#wheel(e), { passive: false });
  }

  // --- State ---
  setLanes(lanes) { this.#lanes = lanes; this.draw(); }
  /** Lanes and texts grow with the window. */
  setScale(k) { if (k !== this.#k) { this.#k = k; this.draw(); } }
  setFilter(fn) { this.#filter = fn; this.draw(); }
  /** fn(cameraId) returns the start of a recording in progress, or null. */
  setLive(fn) { this.#live = fn; }
  get end() { return this.start + this.span; }

  shows(ms) { return ms >= this.start && ms <= this.end; }

  /**
   * With follow the view goes along with the playhead, unless somebody has just
   * moved it to look elsewhere. Then it waits until the playhead is back in it.
   */
  setCursor(ms, follow) {
    this.cursor = ms;
    if (this.shows(ms)) this.#away = false;
    else if (this.#gesture || performance.now() - this.#moved < HANDS_OFF) this.#away = true;
    else if (follow && !this.#away) this.setView(ms - this.span * .15, this.span);
    const drawn = this.shows(ms) ? clock(ms) + Math.round(this.#x(ms)) : '';
    if (drawn === this.#drawn) return; // it plays, but nobody would see a difference
    this.#drawn = drawn;
    this.draw();
  }

  /** The same as setView, but the eye can follow it. */
  show(start, span = this.span) {
    this.#stop();
    const from = this.start, had = this.span;
    span = Math.min(MAX_SPAN, Math.max(MIN_SPAN, span));
    // Far away there is nothing to follow.
    if (still() || Math.abs(start - from) > 4 * Math.max(span, had)) return this.setView(start, span);
    this.#stop = glide(260, part => {
      if (part === 1) return this.#view(start, span);
      // One moment stays where it is, so that the playhead does not leave the view on the way.
      const now = had * (span / had) ** part;
      this.#view(from + (start - from) * (span === had ? part : (now - had) / (span - had)), now);
    });
  }

  setView(start, span) {
    this.#stop();
    this.#view(start, span);
  }

  #view(start, span = this.span) {
    this.span = Math.min(MAX_SPAN, Math.max(MIN_SPAN, span));
    // Leave the present reachable, but do not get lost in the future.
    this.start = Math.min(start, Math.max(Date.now(), this.cursor) + this.span * .5 - this.span * .1);
    this.draw();
    this.on.view();
  }

  #movedByHand() {
    this.#moved = performance.now();
    this.#away = !this.shows(this.cursor);
  }

  zoom(factor, anchor = this.cursor, smooth = false) {
    if (anchor < this.start || anchor > this.end) anchor = this.start + this.span / 2;
    const span = Math.min(MAX_SPAN, Math.max(MIN_SPAN, this.span * factor));
    this[smooth ? 'show' : 'setView'](anchor - (anchor - this.start) * (span / this.span), span);
  }

  // --- Geometry ---
  // Asking the browser each time would make it lay out the page again.
  get #width() { return this.#size ||= this.root.clientWidth; }
  get #gutter() { return this.#width > 700 ? this.#names : 0; }
  get #ruler() { return Math.round(26 * this.#k); }
  get #laneHeight() { return Math.round((this.#lanes.length > 6 ? 22 : this.#lanes.length > 3 ? 28 : 36) * this.#k); }
  #x(ms) { return this.#gutter + ((ms - this.start) / this.span) * (this.#width - this.#gutter); }
  #ms(x) { return this.start + ((x - this.#gutter) / (this.#width - this.#gutter)) * this.span; }
  #laneAt(y) { return this.#lanes[Math.floor((y - this.#ruler) / this.#laneHeight)]; }

  // --- Drawing ---
  draw() {
    if (this.#drawQueued) return;
    this.#drawQueued = true;
    requestAnimationFrame(() => { this.#drawQueued = false; this.#paint(); });
  }

  #paint() {
    const width = this.#width, laneH = this.#laneHeight, RULER = this.#ruler;
    if (!width) return;
    const height = RULER + laneH * Math.max(1, this.#lanes.length);
    const dpr = window.devicePixelRatio || 1;
    if (this.canvas.width !== Math.round(width * dpr) || this.canvas.height !== Math.round(height * dpr)) {
      this.canvas.width = Math.round(width * dpr);
      this.canvas.height = Math.round(height * dpr);
      this.canvas.style.height = height + 'px';
    }
    const css = getComputedStyle(document.documentElement);
    const color = name => css.getPropertyValue(name).trim();
    const text = color('--primary-text-color'), muted = color('--secondary-text-color'), line = color('--divider-color');
    const colors = { manual: color('--error-color'), continuous: color('--primary-color') };
    const g = this.ctx;
    g.setTransform(dpr, 0, 0, dpr, 0, 0);
    g.clearRect(0, 0, width, height);
    g.font = `${Math.round(12 * Math.max(.92, this.#k))}px ${color('--ha-font-family-body') || 'sans-serif'}`;
    g.textBaseline = 'middle';
    this.#names = Math.min(220, Math.max(100, ...this.#lanes.map(lane => Math.ceil(g.measureText(lane.name).width) + 26)));
    const gutter = this.#gutter;
    // The playhead carries its time, over the hours of the ruler.
    const at = this.shows(this.cursor) ? this.#x(this.cursor) : null, time = clock(this.cursor);
    const bubble = Math.ceil(g.measureText(time.replace(/\d/g, '0')).width) + 14; // does not change with the digits
    const left = Math.max(gutter + 1, Math.min(width - bubble - 1, at - bubble / 2));

    // Ruler and grid, aligned to local time
    const pxPerMs = (width - gutter) / this.span;
    const step = STEPS.find(s => s * pxPerMs >= 70 * this.#k) || DAY;
    const offset = new Date(this.start).getTimezoneOffset() * MINUTE;
    const first = Math.ceil((this.start - offset) / step) * step + offset;
    for (let ms = first; ms <= this.end; ms += step) {
      const x = Math.round(this.#x(ms)) + .5;
      const midnight = new Date(ms).getHours() === 0 && new Date(ms).getMinutes() === 0 && step >= MINUTE;
      g.strokeStyle = line;
      g.beginPath(); g.moveTo(x, RULER - 5); g.lineTo(x, height); g.stroke();
      const label = midnight ? dateShort(ms) : step < MINUTE ? clock(ms) : clockShort(ms);
      const half = g.measureText(label).width / 2;
      if (x - half < gutter || x + half > width) continue;
      if (at !== null && x + half > left - 4 && x - half < left + bubble + 4) continue;
      g.fillStyle = midnight ? text : muted;
      g.textAlign = 'center';
      g.fillText(label, x, RULER / 2);
    }

    // Lanes, each on a trace of the colour of its camera
    const now = Date.now();
    this.#lanes.forEach((lane, i) => {
      g.globalAlpha = .1;
      g.fillStyle = colorOf(lane.id);
      g.fillRect(0, RULER + i * laneH, width, laneH);
    });
    g.globalAlpha = 1;
    g.save();
    g.beginPath(); g.rect(gutter, 0, width - gutter, height); g.clip();
    this.#lanes.forEach((lane, i) => {
      const y = RULER + i * laneH;
      g.fillStyle = line;
      g.fillRect(gutter, y, width, 1);
      const top = y + 5, barH = laneH - 9, own = colorOf(lane.id);
      for (const clip of this.#clips.of(lane.id)) {
        if (clip.start > this.end) break;
        if (clip.end < this.start || !this.#filter(clip)) continue;
        const x = this.#x(clip.start), w = Math.max(2.5, this.#x(clip.end) - x);
        const current = clip.start <= this.cursor && this.cursor < clip.end;
        g.globalAlpha = current ? 1 : .72;
        g.fillStyle = colors[clip.kind] || own; // by the camera, except for what somebody recorded by hand or all the time
        g.beginPath(); g.roundRect(x, top, w, barH, Math.min(3, w / 2)); g.fill();
        g.globalAlpha = 1;
      }
      const live = this.#live(lane.id);
      if (live) { // recording in progress: visible, but not playable yet
        g.globalAlpha = .4;
        g.fillStyle = colors.manual;
        g.fillRect(this.#x(live), top, Math.max(3, this.#x(now) - this.#x(live)), barH);
        g.globalAlpha = 1;
      }
    });
    if (now < this.end) { // the future
      const x = Math.max(gutter, this.#x(now));
      g.fillStyle = color('--secondary-background-color');
      g.globalAlpha = .55;
      g.fillRect(x, RULER, width - x, height - RULER);
      g.globalAlpha = 1;
    }
    if (this.range) {
      const x0 = this.#x(this.range.from), x1 = this.#x(this.range.to);
      // Like in an editor of videos: what is cut off is faded, and the rest has a frame with two handles.
      g.globalAlpha = .65;
      g.fillStyle = color('--card-background-color');
      g.fillRect(gutter, RULER, x0 - gutter, height - RULER);
      g.fillRect(x1, RULER, width - x1, height - RULER);
      g.globalAlpha = 1;
      g.fillStyle = colors.continuous;
      g.fillRect(x0, RULER, x1 - x0, 2);
      g.fillRect(x0, height - 2, x1 - x0, 2);
      for (const [x, side] of [[x0 - HANDLE, [6, 0, 0, 6]], [x1, [0, 6, 6, 0]]]) {
        g.fillStyle = colors.continuous;
        g.beginPath(); g.roundRect(x, RULER, HANDLE, height - RULER, side); g.fill();
        g.fillStyle = '#fff';
        g.fillRect(x + HANDLE / 2 - 1, (height + RULER) / 2 - 8, 2, 16);
      }
    }
    // Playhead
    if (at !== null) {
      g.fillStyle = text;
      g.fillRect(at - 1, RULER - 4, 2, height - RULER + 4);
      g.beginPath(); g.roundRect(left, 3, bubble, RULER - 6, 5); g.fill();
      g.fillStyle = color('--card-background-color');
      g.textAlign = 'center';
      g.fillText(time, left + bubble / 2, RULER / 2 + .5);
    }
    g.restore();

    // Camera names
    g.textAlign = 'left';
    this.#lanes.forEach((lane, i) => {
      const y = RULER + i * laneH + laneH / 2 + 1;
      if (gutter) {
        let name = lane.name;
        while (name.length > 2 && g.measureText(name).width > gutter - 26) name = name.slice(0, -2) + '…';
        g.fillStyle = text;
        g.fillText(name, 14, y);
      } else if (this.#lanes.length > 1) { // no room for a column: label inside the lane
        const w = g.measureText(lane.name).width;
        g.fillStyle = color('--card-background-color');
        g.globalAlpha = .8;
        g.fillRect(4, y - 8, w + 12, 16);
        g.fillStyle = colorOf(lane.id);
        g.globalAlpha = .2;
        g.fillRect(4, y - 8, w + 12, 16);
        g.globalAlpha = 1;
        g.fillStyle = text;
        g.fillText(lane.name, 10, y);
      }
    });
  }

  // --- Interaction: click = seek, drag = move, drag on the ruler = scrub,
  //     two fingers or wheel = zoom ---
  #pos(e) {
    const r = this.canvas.getBoundingClientRect();
    return { x: e.clientX - r.left, y: e.clientY - r.top };
  }

  #down(e) {
    if (e.button) return;
    const p = this.#pos(e);
    this.canvas.setPointerCapture(e.pointerId);
    this.#pointers.set(e.pointerId, p);
    if (this.#pointers.size === 2) {
      const [a, b] = [...this.#pointers.values()];
      this.#gesture = { type: 'pinch', dist: Math.max(20, Math.abs(a.x - b.x)), span: this.span, anchor: this.#ms((a.x + b.x) / 2) };
    } else if (this.#pointers.size === 1) {
      const edge = this.#edgeAt(p.x, e.pointerType === 'mouse' ? 4 : 14);
      const scrub = p.y < this.#ruler || (e.pointerType === 'mouse' && Math.abs(p.x - this.#x(this.cursor)) < 5);
      this.#gesture = { type: edge ? 'range' : scrub ? 'scrub' : 'tap', edge, x: p.x, start: this.start, from: !scrub && this.#inside(p.x) ? this.range.from : null };
      if (scrub && !edge) this.on.scrub(this.#ms(p.x), false);
    }
    this.#hideTip();
  }

  /** Whether x is in the export section, which is moved from there. When it fills the view, the view moves instead. */
  #inside(x) { return !!this.range && (this.range.from > this.start || this.range.to < this.end) && x > this.#x(this.range.from) && x < this.#x(this.range.to); }

  /** Which end of the export section is at x, if any. */
  #edgeAt(x, slack) {
    if (!this.range) return null;
    // The handles are outside of the section.
    const from = Math.abs(x - this.#x(this.range.from) + HANDLE / 2) - HANDLE / 2, to = Math.abs(x - this.#x(this.range.to) - HANDLE / 2) - HANDLE / 2;
    if (Math.min(from, to) > slack) return null;
    return from < to || (from === to && x < this.#x(this.range.from)) ? 'from' : 'to';
  }

  #move(e) {
    const p = this.#pos(e), gesture = this.#gesture;
    if (!this.#pointers.has(e.pointerId)) {
      if (e.pointerType === 'mouse') { this.#showTip(e, p); this.canvas.style.cursor = this.#edgeAt(p.x, 4) ? 'ew-resize' : p.y > this.#ruler && this.#inside(p.x) ? 'grab' : ''; }
      return;
    }
    this.#pointers.set(e.pointerId, p);
    if (!gesture) return;
    if (gesture.type === 'pinch' && this.#pointers.size === 2) {
      const [a, b] = [...this.#pointers.values()];
      const span = gesture.span * gesture.dist / Math.max(20, Math.abs(a.x - b.x));
      const ratio = ((a.x + b.x) / 2 - this.#gutter) / (this.#width - this.#gutter);
      this.setView(gesture.anchor - ratio * Math.min(MAX_SPAN, Math.max(MIN_SPAN, span)), span);
      this.#movedByHand();
    } else if (gesture.type === 'range') {
      this.on.range(gesture.edge, this.#ms(p.x));
      this.#showTip(e, p);
    } else if (gesture.type === 'shift' || (gesture.type === 'tap' && gesture.from !== null && Math.abs(p.x - gesture.x) > 5)) {
      gesture.type = 'shift';
      this.canvas.classList.add('grabbing');
      this.on.shift(gesture.from + ((p.x - gesture.x) / (this.#width - this.#gutter)) * this.span);
    } else if (gesture.type === 'scrub') {
      if (!gesture.moved && Math.abs(p.x - gesture.x) <= 3) return;
      gesture.moved = true;
      this.on.scrub(this.#ms(p.x), false);
      this.#showTip(e, p);
    } else if (gesture.type === 'pan' || Math.abs(p.x - gesture.x) > 5) {
      gesture.type = 'pan';
      this.canvas.classList.add('grabbing');
      this.setView(gesture.start - ((p.x - gesture.x) / (this.#width - this.#gutter)) * this.span);
      this.#movedByHand();
    }
  }

  #up(e, cancelled) {
    const gesture = this.#gesture;
    if (!this.#pointers.delete(e.pointerId) || !gesture) return;
    const p = this.#pos(e);
    if (gesture.type === 'scrub' && (gesture.moved || cancelled)) this.on.scrub(this.#ms(p.x), true);
    else if (['tap', 'scrub'].includes(gesture.type) && !cancelled && p.x >= this.#gutter) this.on.seek(this.#ms(p.x), this.#laneAt(p.y)?.id);
    // After a pinch the remaining finger must not start panning with a jump.
    if (this.#pointers.size === 0 || gesture.type === 'pinch') this.#gesture = null;
    this.canvas.classList.remove('grabbing');
    if (e.pointerType !== 'mouse') this.#hideTip();
  }

  #wheel(e) {
    const unit = e.deltaMode === 1 ? 30 : 1;
    if (e.shiftKey || Math.abs(e.deltaX) > Math.abs(e.deltaY)) {
      e.preventDefault();
      const px = (e.shiftKey ? e.deltaY || e.deltaX : e.deltaX) * unit;
      this.setView(this.start + (px / this.#width) * this.span);
    } else {
      e.preventDefault();
      this.zoom(Math.exp(Math.max(-120, Math.min(120, e.deltaY * unit)) * .0022), this.#ms(this.#pos(e).x));
    }
    this.#movedByHand();
  }

  /** What is under the pointer: the moment, the clip there, and whether it is beside the lanes. */
  at(e) {
    const p = this.#pos(e), ms = this.#ms(p.x);
    this.#hideTip();
    return { ms, clip: this.#clipAt(p, ms), beside: p.x < this.#gutter };
  }

  #clipAt(p, ms, lane = this.#laneAt(p.y) || (this.#lanes.length === 1 ? this.#lanes[0] : null)) {
    // A few pixels of tolerance make short clips easy to hit.
    const slack = this.span / this.#width * 3;
    const clip = lane && (this.#clips.at(lane.id, ms) || this.#clips.at(lane.id, ms + slack) || this.#clips.at(lane.id, ms - slack));
    return clip && this.#filter(clip) ? clip : null;
  }

  #showTip(e, p) {
    if (p.x < this.#gutter) return this.#hideTip();
    const ms = this.#ms(p.x), lane = this.#laneAt(p.y) || (this.#lanes.length === 1 ? this.#lanes[0] : null);
    const visible = this.#clipAt(p, ms, lane);
    const [, strong, span] = this.tip.children;
    strong.textContent = clock(ms);
    span.textContent = lane ? `${lane.name}${visible ? ' · ' + t(visible.kind) : ''}` : '';
    // While something is dragged, the player shows the picture.
    this.#preview.show(visible, ms, !!this.#gesture);
    this.tip.classList.toggle('bare', !visible);
    this.tip.hidden = false;
    const half = this.tip.offsetWidth / 2 + 4;
    this.tip.style.left = Math.min(innerWidth - half, Math.max(half, e.clientX)) + 'px';
    this.tip.style.top = this.canvas.getBoundingClientRect().top - 6 + 'px';
  }

  #hideTip() { this.tip.hidden = true; this.#preview.hide(); }
}

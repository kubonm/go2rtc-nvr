// Labels for a video that the NVR makes. The browser draws them as small pictures,
// because it has letters for every language, and the NVR only puts them in.
import { h } from './util.js';
import { lang } from './i18n.js';

const CHARS = '0123456789.:/-, ';
const sizeFor = height => Math.max(11, Math.round(height / 24)); // like those that a browser paints, see frames.js
const font = size => `500 ${size}px Roboto, sans-serif`;
const measure = (text, size) => {
  const g = h('canvas').getContext('2d');
  g.font = font(size);
  return Math.ceil(g.measureText(text).width);
};
const draw = (width, height, size, paint) => {
  const canvas = h('canvas', { width, height }), g = canvas.getContext('2d');
  g.font = font(size);
  paint(g);
  return canvas.toDataURL('image/png').split(',')[1];
};

/** Names of the cameras, for pictures that are height pixels tall. */
export const nameLabels = (names, height) => names.map(name => {
  const size = sizeFor(height), width = Math.min(4000, measure(name, size) + size), tall = Math.round(size * 1.5), edge = Math.round(size * .6);
  return { x: edge, y: edge, png: draw(width, tall, size, g => {
    g.fillStyle = 'rgba(0, 0, 0, .5)';
    g.fillRect(0, 0, width, tall);
    g.fillStyle = '#fff';
    g.fillText(name, size / 2, size * 1.1);
  }) };
});

/** The date and time for the lower corner of a picture: its characters next to each other, and how to use them. */
export function timeStamp(height) {
  const size = sizeFor(height), tall = Math.round(size * 1.5), widths = [...CHARS].map(c => measure(c, size));
  const date = new Intl.DateTimeFormat(lang()).formatToParts(0).map(({ type, value }) => ({ day: '{d}', month: '{m}', year: '{y}' })[type] || value).join('');
  return {
    chars: CHARS, widths, format: `${date} {H}:{M}:{S}`.replace(/\s/g, ' '), zone: Intl.DateTimeFormat().resolvedOptions().timeZone || '',
    x: Math.round(size * .6), up: Math.round(size * 2.1), pad: Math.round(size / 2), tall, drop: 0,
    png: draw(widths.reduce((sum, w) => sum + w, 0), tall, size, g => {
      g.fillStyle = '#fff';
      let x = 0;
      [...CHARS].forEach((c, i) => { g.fillText(c, x, size * 1.1); x += widths[i]; });
    }),
  };
}

// An animated GIF made in the browser. Every picture has 255 colours of its own,
// because the light changes between them.

/** Up to 255 colours that suit the picture, and which of them each pixel gets. */
export function quantize(data, width, height) {
  // Colours are counted in 32 steps of red, green and blue. A fine pattern moves
  // them a little first, so that a sky has no stripes.
  const n = width * height, bins = new Uint16Array(n);
  const count = new Uint32Array(32768), red = new Float64Array(32768), green = new Float64Array(32768), blue = new Float64Array(32768);
  const PATTERN = [0, 4, 1, 5, 6, 2, 7, 3, 1, 5, 0, 4, 7, 3, 6, 2];
  for (let i = 0, p = 0; i < n; i++, p += 4) {
    const shift = PATTERN[(((i / width) & 3) << 2) | (i % width & 3)] - 3.5;
    const bin = (step(data[p] + shift) << 10) | (step(data[p + 1] + shift) << 5) | step(data[p + 2] + shift);
    bins[i] = bin;
    count[bin]++; red[bin] += data[p]; green[bin] += data[p + 1]; blue[bin] += data[p + 2];
  }

  // Median cut: the box that would lose the most is divided until there are enough.
  const used = [];
  for (let bin = 0; bin < 32768; bin++) if (count[bin]) used.push(bin);
  const measure = list => {
    let total = 0, best = 0, shift = 0;
    for (const bin of list) total += count[bin];
    for (const s of [10, 5, 0]) {
      let lo = 31, hi = 0;
      for (const bin of list) { const v = (bin >> s) & 31; if (v < lo) lo = v; if (v > hi) hi = v; }
      if (hi - lo > best) { best = hi - lo; shift = s; }
    }
    return { list, total, shift, loss: best * Math.sqrt(total) };
  };
  const boxes = [measure(used)];
  while (boxes.length < 255) {
    let at = 0;
    for (let i = 1; i < boxes.length; i++) if (boxes[i].loss > boxes[at].loss) at = i;
    const { list, total, shift, loss } = boxes[at];
    if (!loss) break; // no more colours than this
    list.sort((a, b) => ((a >> shift) & 31) - ((b >> shift) & 31));
    let cut = 0, sum = 0;
    while (cut < list.length - 1 && (sum < total / 2 || cut === 0)) sum += count[list[cut++]];
    boxes.splice(at, 1, measure(list.slice(0, cut)), measure(list.slice(cut)));
  }

  const palette = new Uint8Array(768), index = new Uint8Array(32768);
  boxes.forEach(({ list, total }, i) => {
    let r = 0, g = 0, b = 0;
    for (const bin of list) { r += red[bin]; g += green[bin]; b += blue[bin]; index[bin] = i; }
    palette.set([r / total, g / total, b / total], i * 3);
  });
  const pixels = new Uint8Array(n);
  for (let i = 0; i < n; i++) pixels[i] = index[bins[i]];
  return { palette, pixels };
}
const step = v => (v <= 0 ? 0 : v >= 255 ? 31 : v >> 3);

/** Packs the pixels the way GIF wants it: LZW in blocks of up to 255 bytes. */
export function pack(pixels) {
  const CLEAR = 256, END = 257, SIZE = 1 << 13; // of the table, twice the 4096 codes
  const keys = new Int32Array(SIZE).fill(-1), codes = new Uint16Array(SIZE);
  let out = new Uint8Array(1 << 16), at = 1, block = 0; // block: where the length of the current one belongs
  let bits = 0, held = 0, width = 9, next = 258;
  const byte = value => {
    if (at + 2 > out.length) { const more = new Uint8Array(out.length * 2); more.set(out); out = more; }
    out[at++] = value;
    if (at - block === 256) { out[block] = 255; block = at++; }
  };
  const emit = code => {
    held |= code << bits;
    bits += width;
    while (bits >= 8) { byte(held & 255); held >>>= 8; bits -= 8; }
  };
  emit(CLEAR);
  let prefix = pixels[0];
  for (let i = 1; i < pixels.length; i++) {
    const key = (prefix << 8) | pixels[i];
    let slot = (key ^ (key >> 7)) & (SIZE - 1);
    while (keys[slot] !== -1 && keys[slot] !== key) slot = (slot + 1) & (SIZE - 1);
    if (keys[slot] === key) { prefix = codes[slot]; continue; }
    emit(prefix);
    prefix = pixels[i];
    if (next < 4096) {
      if (next === 1 << width) width++;
      keys[slot] = key;
      codes[slot] = next++;
    } else {
      emit(CLEAR);
      keys.fill(-1);
      next = 258;
      width = 9;
    }
  }
  emit(prefix);
  if (next === 1 << width && width < 12) width++;
  emit(END);
  if (bits > 0) byte(held & 255);
  if (at - block === 1) return out.slice(0, at - 1);
  out[block] = at - block - 1;
  return out.slice(0, at);
}

const u16 = v => [v & 255, v >> 8];

/** One picture of the file, shown for the given hundredths of a second. */
export function gifFrame(image, delay) {
  const { width, height, data } = image, { palette, pixels } = quantize(data, width, height);
  return [new Uint8Array([0x21, 0xf9, 4, 4, ...u16(delay), 0, 0, 0x2c, 0, 0, 0, 0, ...u16(width), ...u16(height), 0x87]), palette, new Uint8Array([8]), pack(pixels), new Uint8Array([0])];
}

/** The same as makeVideo in video.js. The animation repeats for ever. */
export async function makeGif({ canvas, count, fps, draw, progress, stopped }) {
  const { width, height } = canvas, g = canvas.getContext('2d');
  const parts = [new TextEncoder().encode('GIF89a'), new Uint8Array([...u16(width), ...u16(height), 0x70, 0, 0, 0x21, 0xff, 11]), new TextEncoder().encode('NETSCAPE2.0'), new Uint8Array([3, 1, 0, 0, 0])];
  const delay = Math.max(2, Math.round(100 / fps)); // browsers slow down anything shorter
  for (let i = 0; i < count; i++) {
    const painted = await draw(i);
    if (stopped()) return null;
    progress(i + 1);
    if (painted === false) continue;
    // Packed right away into a blob, which the browser may keep on the disk.
    parts.push(new Blob(gifFrame(g.getImageData(0, 0, width, height), delay)));
    await new Promise(r => setTimeout(r));
  }
  return { blob: new Blob([...parts, new Uint8Array([0x3b])], { type: 'image/gif' }), ext: 'gif' };
}

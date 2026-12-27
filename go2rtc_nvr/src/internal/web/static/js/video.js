// Turns pictures into a video file in the browser, so that the NVR and the
// computer it runs on have no work with it.

const box = (type, ...parts) => {
  const size = parts.reduce((n, p) => n + p.length, 8), out = new Uint8Array(size);
  new DataView(out.buffer).setUint32(0, size);
  out.set([...type].map(c => c.charCodeAt(0)), 4);
  let at = 8;
  for (const p of parts) { out.set(p, at); at += p.length; }
  return out;
};
const u32 = (...values) => { const out = new Uint8Array(values.length * 4), view = new DataView(out.buffer); values.forEach((v, i) => view.setUint32(i * 4, v)); return out; };
const u16 = (...values) => { const out = new Uint8Array(values.length * 2), view = new DataView(out.buffer); values.forEach((v, i) => view.setUint16(i * 2, v)); return out; };
const text = s => new TextEncoder().encode(s);
const MATRIX = [0x10000, 0, 0, 0, 0x10000, 0, 0, 0, 0x40000000];

/** An MP4 file from H.264 frames {data, key} of the same length. Exported for tests. */
export function mp4({ frames, avcC, width, height, fps }) {
  const SCALE = 1000, n = frames.length, step = Math.round(SCALE / fps), length = n * step;
  const head = box('ftyp', text('isom'), u32(512), text('isomiso2avc1mp41'));
  const stsd = box('stsd', u32(0, 1), box('avc1', new Uint8Array(6), u16(1), new Uint8Array(16), u16(width, height), u32(0x480000, 0x480000, 0), u16(1), new Uint8Array(32), u16(24, 0xffff), box('avcC', avcC)));
  const keys = frames.flatMap((f, i) => (f.key ? [i + 1] : []));
  // All frames lie in one piece behind the description, whose length does not depend on its place.
  const moov = start => box('moov',
    box('mvhd', u32(0, 0, 0, SCALE, length, 0x10000), u16(0x100, 0), u32(0, 0, ...MATRIX, 0, 0, 0, 0, 0, 0, 2)),
    box('trak',
      box('tkhd', u32(3, 0, 0, 1, 0, length, 0, 0), u16(0, 0, 0, 0), u32(...MATRIX, width * 65536, height * 65536)),
      box('mdia',
        box('mdhd', u32(0, 0, 0, SCALE, length), u16(0x55c4, 0)),
        box('hdlr', u32(0, 0), text('vide'), u32(0, 0, 0), text('Video\0')),
        box('minf',
          box('vmhd', u32(1), u16(0, 0, 0, 0)),
          box('dinf', box('dref', u32(0, 1), box('url ', u32(1)))),
          box('stbl', stsd,
            box('stts', u32(0, 1, n, step)),
            box('stss', u32(0, keys.length, ...keys)),
            box('stsc', u32(0, 1, 1, n, 1)),
            box('stsz', u32(0, 0, n, ...frames.map(f => f.data.length))),
            box('stco', u32(0, 1, start)))))));
  const size = frames.reduce((sum, f) => sum + f.data.length, 8);
  const info = moov(head.length + moov(0).length + 8);
  return new Blob([head, info, u32(size), text('mdat'), ...frames.map(f => f.data)], { type: 'video/mp4' });
}

/**
 * Encodes what draw(i) paints on the canvas; one that returns false is left out. Without WebCodecs, which need https,
 * the browser records the canvas in real time instead.
 * Returns {blob, ext}, or null when "stopped" says so.
 */
export async function makeVideo({ canvas, count, fps, draw, progress, stopped }) {
  const { width, height } = canvas,
    // Pictures an hour apart have little in common, so each needs plenty.
    bitrate = Math.round(Math.min(16e6, width * height * Math.max(fps, 8) * .2));
  for (const codec of window.VideoEncoder ? ['avc1.640033', 'avc1.4d0033', 'avc1.42e033', 'avc1.42e01f'] : []) {
    const config = { codec, width, height, bitrate, framerate: fps, latencyMode: 'realtime', avc: { format: 'avc' } };
    if (!(await VideoEncoder.isConfigSupported(config).catch(() => ({}))).supported) continue;
    return encode(config, { canvas, count, fps, draw, progress, stopped });
  }
  return record(bitrate, { canvas, count, fps, draw, progress, stopped });
}

async function encode(config, { canvas, count, fps, draw, progress, stopped }) {
  const frames = [];
  let avcC = null, failed = null;
  const encoder = new VideoEncoder({
    output(chunk, meta) {
      if (meta?.decoderConfig?.description) avcC ??= new Uint8Array(meta.decoderConfig.description).slice();
      const data = new Uint8Array(chunk.byteLength);
      chunk.copyTo(data);
      frames.push({ data, key: chunk.type === 'key' });
    },
    error(err) { failed = err; },
  });
  try {
    encoder.configure(config);
    for (let i = 0, n = 0; i < count; i++) {
      const painted = await draw(i);
      if (stopped()) return null;
      progress(i + 1);
      if (painted === false) continue;
      const frame = new VideoFrame(canvas, { timestamp: Math.round(n * 1e6 / fps), duration: Math.round(1e6 / fps) });
      encoder.encode(frame, { keyFrame: n++ % Math.max(1, fps * 2) === 0 });
      frame.close();
      while (encoder.encodeQueueSize > 8 && !failed) await new Promise(r => setTimeout(r, 5));
      if (failed) throw failed;
    }
    await encoder.flush();
    if (failed) throw failed;
  } finally {
    if (encoder.state !== 'closed') encoder.close();
  }
  if (!frames.length) return null;
  return { blob: mp4({ frames, avcC, width: canvas.width, height: canvas.height, fps }), ext: 'mp4' };
}

async function record(bitrate, { canvas, count, fps, draw, progress, stopped }) {
  const type = ['video/mp4;codecs=avc1', 'video/webm;codecs=vp9', 'video/webm'].find(x => window.MediaRecorder?.isTypeSupported(x));
  if (!type) return null;
  const stream = canvas.captureStream(0), [track] = stream.getVideoTracks(), parts = [];
  const recorder = new MediaRecorder(stream, { mimeType: type, videoBitsPerSecond: bitrate });
  const done = new Promise((resolve, reject) => { recorder.onstop = resolve; recorder.onerror = e => reject(e.error); });
  recorder.ondataavailable = e => parts.push(e.data);
  recorder.start();
  const start = performance.now();
  for (let i = 0, n = 0; i < count && !stopped(); i++) {
    const painted = await draw(i);
    progress(i + 1);
    if (painted === false) continue;
    track.requestFrame();
    await new Promise(r => setTimeout(r, start + ++n * 1000 / fps - performance.now()));
  }
  recorder.stop();
  await done;
  track.stop();
  const [mime] = type.split(';');
  return stopped() ? null : { blob: new Blob(parts, { type: mime }), ext: mime.split('/')[1] };
}

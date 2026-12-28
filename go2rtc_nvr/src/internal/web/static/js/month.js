// A month of the timelapse in one picture: a calendar with a picture of every
// day, all from the same time of day.
import { addDays, api, attempt, clockShort, dayKey, h, iconButton, saveBlob, url } from './util.js';
import { lang, t } from './i18n.js';
import { openDialog, select } from './dialogs.js';
import { closest } from './compare.js';
import { Zoom } from './zoom.js';
import { time } from './tlexport.js';

const W = 320, H = 180, GAP = 6, HEAD = 150, NEAR = 2 * 3600e3;

/** The picture of each day of a month, or null: [{day, name}]. */
export function monthOf(names, first, hour) {
  const out = [];
  for (let day = first; new Date(day).getMonth() === new Date(first).getMonth(); day = addDays(day, 1)) {
    const key = dayKey(day), today = names.filter(name => name.startsWith(key)), name = closest(today, key, hour);
    out.push({ day, name: name && Math.abs(time(name) - new Date(day).setHours(hour)) <= NEAR ? name : null });
  }
  return out;
}

/** cams can be chosen from, id is the one to begin with; open(cam, ms) shows the recordings of a day. */
export const openMonth = (cams, id, open) => attempt(async () => {
  const known = new Map(); // camera id -> names of pictures
  const read = async cam => { if (!known.has(cam)) known.set(cam, (await api.get(`api/cameras/${encodeURIComponent(cam)}/timelapse`)).pictures); return known.get(cam); };
  let names = await read(id), turn = 0, days = [];
  const startOf = ms => new Date(new Date(ms).getFullYear(), new Date(ms).getMonth(), 1).getTime();
  let first = startOf(names.length ? time(names.at(-1)) : Date.now());

  const canvas = h('canvas', { width: 7 * (W + GAP) + GAP, height: HEAD + 6 * (H + GAP) }), g = canvas.getContext('2d');
  const label = h('strong'), note = h('p', { class: 'muted', role: 'status' });
  const change = n => { const d = new Date(first); first = new Date(d.getFullYear(), d.getMonth() + n, 1).getTime(); draw(); };
  const back = iconButton('left', t('month_prev'), () => change(-1)), next = iconButton('right', t('month_next'), () => change(1));
  const camera = select(cams.map(c => [c.id, c.name]), id, { class: 'field-box', title: t('camera'), 'aria-label': t('camera'), onchange: () => attempt(async () => {
    const list = await read(camera.value);
    names = list;
    draw();
  }) });
  const hour = select(Array.from({ length: 24 }, (_, n) => [String(n), t('tl_at', { time: `${n}:00` })]), '12', { class: 'field-box', title: t('tl_hour'), 'aria-label': t('tl_hour'), onchange: () => draw() });
  const title = () => new Date(first).toLocaleDateString(lang(), { month: 'long', year: 'numeric' });
  /** Place of a day in the picture; weeks start on Monday. */
  const place = i => { const n = i + (new Date(first).getDay() + 6) % 7; return [GAP + n % 7 * (W + GAP), HEAD + Math.floor(n / 7) * (H + GAP)]; };

  async function draw() {
    const mine = ++turn;
    days = monthOf(names, first, Number(hour.value));
    canvas.height = place(days.length - 1)[1] + H + GAP; // also clears it
    g.fillStyle = '#111';
    g.fillRect(0, 0, canvas.width, canvas.height);
    g.fillStyle = '#fff';
    g.font = '500 56px Roboto, sans-serif';
    g.fillText(title(), GAP + 10, 72);
    g.textAlign = 'right';
    g.font = '32px Roboto, sans-serif';
    g.fillText(`${cams.find(c => c.id === camera.value).name} · ${hour.value}:00`, canvas.width - GAP - 10, 68);
    g.textAlign = 'center';
    g.fillStyle = '#aaa';
    g.font = '26px Roboto, sans-serif';
    for (let i = 0; i < 7; i++) g.fillText(new Date(2024, 0, 1 + i).toLocaleDateString(lang(), { weekday: 'long' }), GAP + i * (W + GAP) + W / 2, HEAD - 16);
    g.textAlign = 'left';
    label.textContent = title();
    back.disabled = !names.length || first <= startOf(time(names[0]));
    next.disabled = first >= startOf(Date.now());
    const found = days.filter(d => d.name).length;
    note.textContent = found ? t('month_n', { n: found, all: days.length }) : t('month_none');
    days.forEach((_, i) => cell(i));
    await Promise.all(days.map(async ({ name }, i) => {
      if (!name) return;
      const image = new Image();
      image.src = url(`api/cameras/${encodeURIComponent(camera.value)}/timelapse/${name}.jpg`);
      if (await image.decode().then(() => true, () => false) && mine === turn) cell(i, image);
    }));
  }
  function cell(i, image) {
    const [x, y] = place(i);
    g.fillStyle = '#222';
    g.fillRect(x, y, W, H);
    if (image) {
      const k = Math.min(W / image.width, H / image.height), w = image.width * k, tall = image.height * k;
      g.drawImage(image, x + (W - w) / 2, y + (H - tall) / 2, w, tall);
    }
    g.font = '500 34px Roboto, sans-serif';
    const n = String(i + 1);
    g.fillStyle = image ? 'rgba(0, 0, 0, .55)' : 'transparent';
    g.fillRect(x, y, g.measureText(n).width + 24, 48);
    g.fillStyle = image ? '#fff' : '#777';
    g.fillText(n, x + 12, y + 36);
  }

  /** The day under the pointer, if it has a picture. */
  const dayAt = e => {
    const box = canvas.getBoundingClientRect(), k = canvas.width / box.width, x = (e.clientX - box.left) * k, y = (e.clientY - box.top) * k;
    return days.find((d, i) => { const [left, top] = place(i); return d.name && x >= left && x < left + W && y >= top && y < top + H; });
  };
  canvas.onpointermove = e => { const d = dayAt(e); canvas.style.cursor = d ? 'pointer' : ''; canvas.title = d ? clockShort(time(d.name)) : ''; };
  canvas.onclick = e => { const d = dayAt(e); if (d) { dialog.close(); open(cams.find(c => c.id === camera.value), time(d.name)); } };

  const box = h('div', { class: 'month' }, canvas);
  new Zoom(box, [canvas]);
  const save = () => canvas.toBlob(blob => { if (blob) saveBlob(blob, `${camera.value}_${dayKey(first).slice(0, 7)}.jpg`); }, 'image/jpeg', .9);
  const dialog = openDialog({
    title: t('month'), subtitle: cams.length === 1 && cams[0].name, cls: 'timelapse', actions: [iconButton('download', t('month_save'), save)],
    body: [h('div', { class: 'month-nav' }, back, label, next), box, note, h('div', { class: 'tl-options' }, cams.length > 1 && camera, hour)],
    onClose: () => { turn++; },
  });
  draw();
});

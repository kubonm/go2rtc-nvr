// The filter by what a recording was started by, the same in the recordings and
// the events: all, or one of them.
import { api, attempt, duration, h, icon, kindOf, outdated, thumbURL, toast } from './util.js';
import { cover } from './clips.js';
import { lang, t } from './i18n.js';
import { can, inUse, loadCameras, state } from './state.js';

const ORDER = ['person', 'animal', 'vehicle', 'motion', 'manual', 'continuous'];

/** Vehicles of these colours are among the recordings, as kinds like vehicle:red. */
const coloursOf = ids => Object.keys(PAINT).map(color => 'vehicle:' + color).filter(kind => found(ids).has(kind));

const found = (ids = inUse('view').map(c => c.id)) => new Set(state.recorded.filter(c => ids.includes(c.id)).flatMap(c => c.kinds || []).map(kindOf));

/** Kinds that the recordings of these cameras have, of all that are shown without ids. */
export function kindsOf(ids) {
  const all = found(ids);
  return [...ORDER, ...coloursOf(ids)].filter(kind => all.has(kind));
}

const THINGS = ['person', 'vehicle', 'animal']; // what can be recognized, the most important first
export const SYMBOLS = { motion: 'run', manual: 'record', continuous: 'repeat', person: 'person', animal: 'paw', vehicle: 'car', locked: 'lock', false_alarm: 'false-alarm' };

/** Whether a clip belongs to a kind: what started it, or something it shows. */
export const isKind = (clip, kind) => clip.kind === kind || !!clip.things?.includes(kind) || (!!clip.vehicle_color && kind === `vehicle:${clip.vehicle_color}`);

export const PAINT = { red: '#e53935', orange: '#fb8c00', yellow: '#fdd835', green: '#43a047', blue: '#42a5f5', black: '#757575', grey: '#b0bec5', white: '#fff' };
export const vehicleName = color => t(color ? 'vehicle_' + color : 'vehicle');

/** What clips show, or what started them when nothing was recognized. */
export function tagOf(clips) {
  const things = THINGS.filter(thing => clips.some(c => c.things?.includes(thing)));
  const paint = clips.find(c => c.vehicle_color)?.vehicle_color;
  const names = things.map(thing => thing === 'vehicle' ? vehicleName(paint) : t(thing));
  const text = [clips.length > 1 && t('clips_n', { n: clips.length }), names.map((name, i) => i && lang() !== 'de' ? name[0].toLowerCase() + name.slice(1) : name).join(', ') || (clips.length < 2 && t(clips[0].kind))].filter(Boolean).join(' · ');
  const symbols = (things.length ? things : [clips[0].kind]).map(kind => {
    const el = icon(SYMBOLS[kind]);
    if (kind === 'vehicle' && paint) { el.style.color = PAINT[paint]; el.classList.add('painted'); }
    return el;
  });
  // Several names would be cut off where there is little room, and the icons say the same.
  const short = names.length > 1 && (clips.length > 1 ? t('clips_n', { n: clips.length }) : '');
  return h('span', { class: 'tag', title: names.length ? text : t(clips[0].kind) }, symbols, h('span', { class: short === false ? '' : 'long' }, text), short && h('span', { class: 'short' }, short));
}

/** The picture of a clip, or of an event made of several, with its length and what comes over it. */
export function shot(event, ...over) {
  const picture = cover(event), length = Math.max(...event.map(c => c.end)) - event[0].start;
  return h('span', { class: 'shot' + (event.length > 1 ? ' stack' : '') }, picture.has_thumb && h('img', { src: thumbURL(picture), loading: 'lazy', alt: '' }),
    over, h('span', { class: 'len' }, duration(length / 1000)));
}

function colourChip(kind, on, onclick) {
  const color = kind.slice(kind.indexOf(':') + 1), symbol = icon('car');
  symbol.style.color = PAINT[color];
  symbol.classList.add('painted');
  return h('button', { type: 'button', class: 'chip colour', 'aria-pressed': String(on), title: vehicleName(color), 'aria-label': vehicleName(color), onclick }, symbol);
}

/** Items of a menu that correct what clips were wrongly marked with, and add what is missing. */
export function corrections(list) {
  if (!list.length || !list.every(c => can('control', c.camera_id)) || list.some(c => c.camera_id !== list[0].camera_id)) return [];
  const item = (kind, is, label) => ({ icon: SYMBOLS[is || kind], label: t(label), run: () => attempt(async () => {
    const { changed, lesson } = await api.post('api/recognition/lessons', { ids: list.map(c => c.id), kind, is });
    loadCameras().catch(() => {}); // the filters
    toast(changed > list.length ? t('corrected_n', { n: changed - list.length }) : t('corrected'), { ms: 8000, action: { label: t('undo'), run: () => attempt(async () => {
      await api.del('api/recognition/lessons/' + encodeURIComponent(lesson));
      loadCameras().catch(() => {});
    }) } });
  }) });
  const shows = thing => list.some(c => c.things?.includes(thing));
  // A cat from behind looks like somebody far away, so these two are often mixed up.
  const other = { person: 'animal', animal: 'person' };
  // What was missed can be added, and that taken back. It teaches the NVR nothing.
  const added = thing => list.every(c => !c.things?.includes(thing) || c.added?.includes(thing));
  const put = (kind, shows, ids) => api.put('api/recognition/marks', { ids, kind, shows }).then(() => { loadCameras().catch(() => {}); });
  const mark = (kind, on) => ({ icon: SYMBOLS[kind], label: t(on ? kind : 'not_' + kind), run: () => attempt(async () => {
    const ids = list.filter(c => !!c.things?.includes(kind) !== on).map(c => c.id);
    await put(kind, on, ids);
    toast(t(on ? 'mark_added' : 'corrected'), { ms: 8000, action: { label: t('undo'), run: () => attempt(() => put(kind, !on, ids)) } });
  }) });
  const missing = state.me.recognizing || list.some(c => c.things) ? THINGS.filter(thing => !shows(thing)) : [];
  return [...THINGS.filter(shows).flatMap(thing => added(thing) ? [mark(thing, false)] : [other[thing] && !shows(other[thing]) && item(thing, other[thing], `${thing}_is_${other[thing]}`), item(thing, '', 'not_' + thing)].filter(Boolean)),
    missing.length > 0 && { icon: 'plus', label: t('mark_add'), more: missing.map(thing => mark(thing, true)) }].filter(Boolean);
}

/** Draws the chips. With one kind there is nothing to choose from, except for the marks. */
export function drawKinds(box, chosen, ids, marks, pick) {
  // The colours come once vehicles are chosen, and only when there are several.
  const ofVehicle = chosen.startsWith('vehicle'), all = coloursOf(ids), colours = all.length > 1 || chosen.includes('vehicle:') ? all : [];
  const kinds = kindsOf(ids).filter(kind => !kind.includes(':')).flatMap(kind => (kind === 'vehicle' && ofVehicle ? [kind, ...colours] : [kind]));
  const some = kinds.length > 1 || kinds.includes(chosen) ? kinds : [];
  const names = ['', ...some, ...marks];
  box.hidden = names.length < 2;
  const more = name => name === 'vehicle' && !ofVehicle && colours.length > 0;
  if (!outdated(box, names, colours.length, chosen, t('all'))) return;
  box.replaceChildren(...names.map(name =>
    (name.startsWith('vehicle:') ? colourChip(name, chosen === name, () => pick(chosen === name ? 'vehicle' : name))
      : h('button', { type: 'button', class: 'chip', 'aria-pressed': String(chosen === name || (name === 'vehicle' && ofVehicle)), onclick: () => pick(name) },
        name && icon(SYMBOLS[name]), name ? t(name) : t('all'), more(name) && icon('right')))));
  // On a phone the colours would be out of sight.
  const at = ofVehicle && box.children[names.indexOf('vehicle')];
  if (at) box.scrollLeft += at.getBoundingClientRect().left - box.getBoundingClientRect().left - 8;
}

// What the recognition has marked, how much of it was wrong and what it has learned.
import { api, attempt, dateShort, h, icon, thumbURL } from './util.js';
import { lang, t } from './i18n.js';
import { state } from './state.js';
import { button, openDialog } from './dialogs.js';
import { SYMBOLS } from './kinds.js';

const KINDS = ['person', 'animal', 'vehicle'];
const total = (cam, key) => KINDS.reduce((sum, kind) => sum + (cam.kinds[kind]?.[key] || 0), 0);
const percent = (part, all) => (all ? (part / all * 100).toLocaleString(lang(), { maximumFractionDigits: part / all < .1 ? 1 : 0 }) : 0);

/** The part of the thumbnail of a clip that was taken for something, 4:3 and with some room around. */
function cutout({ clip, box, kind }) {
  if (!clip) return h('span', { class: 'cutout' }, icon(SYMBOLS[kind]));
  const [x, y, w, height] = box || [0, 0, 1, 1]; // the picture is taken for 16 by 9
  const wide = Math.min(12, Math.max(2, w * 16 * 1.3, height * 9 * 1.3 * 4 / 3)), high = wide * 3 / 4;
  const place = (middle, size, all) => (size >= all ? 0 : Math.min(1, Math.max(0, (middle * all - size / 2) / (all - size))) * 100);
  return h('span', { class: 'cutout', style: `background-image:url("${thumbURL({ id: clip, within: true })}");background-size:${1600 / wide}% ${900 / high}%;background-position:${place(x + w / 2, wide, 16)}% ${place(y + height / 2, high, 9)}%` });
}

/** What was learned at a camera, one by one, so that a single thing can be forgotten. */
function mistakes(cam) {
  const list = cam.mistakes;
  return list.length > 0 && h('details', {}, h('summary', {}, t('learn_list', { n: list.length })), h('div', { class: 'list' }, list.map(m => {
    const about = [dateShort(Date.parse(m.at)), t('learn_by', { who: t('learn_who_' + m.by) }), m.clips > 0 && t('clips_n', { n: m.clips }), m.hits > 0 && t('learn_again', { n: m.hits })].filter(Boolean).join(' · ');
    const row = h('div', { class: 'list-row' }, cutout(m),
      h('div', { class: 'list-main' }, h('strong', {}, m.is ? `${t(m.kind)} → ${t(m.is).toLowerCase()}` : t('not_' + m.kind)), h('small', {}, about)),
      button(t('forget'), () => attempt(async () => { await api.del('api/recognition/lessons/' + encodeURIComponent(m.id)); row.remove(); }), 'plain'));
    return row;
  })));
}

/** One bar for a day, the wrong marks on top. */
function chart(days) {
  const most = Math.max(1, ...days.map(d => d.marked));
  return h('div', { class: 'learn-days', role: 'img', 'aria-label': t('learn_chart') }, days.map(({ day, marked, wrong }) => {
    const date = dateShort(Date.parse(day + 'T12:00'));
    return h('div', { title: `${date}: ${t('learn_day', { n: marked, wrong })}` },
      h('span', { style: `height:${marked / most * 100}%` }, wrong > 0 && h('i', { style: `height:${wrong / marked * 100}%` })));
  }), h('small', {}, dateShort(Date.parse(days[0].day + 'T12:00'))), h('small', {}, t('today')));
}

function camera(cam, name) {
  const marked = total(cam, 'marked'), wrong = total(cam, 'wrong'), last = Math.max(0, ...cam.mistakes.map(m => Date.parse(m.last) || 0));
  const by = who => cam.mistakes.filter(m => m.by === who).length, hits = cam.mistakes.reduce((sum, m) => sum + m.hits, 0);
  const learned = [
    ...['user', 'assistant', 'itself'].map(who => by(who) > 0 && t('learn_by_' + who, { n: by(who) })),
    hits > 0 && t('learn_hits', { n: hits, date: dateShort(last) }),
  ].filter(Boolean).join(' · ');
  return h('div', { class: 'takes' },
    h('span', {}, name), h('span', { class: 'muted' }, t('learn_wrong', { n: wrong, all: marked + wrong })),
    h('div', { class: 'bar' }, marked > 0 && h('i', { style: `width:${marked / (marked + wrong) * 100}%;--c:var(--primary-color)` }), wrong > 0 && h('i', { style: `width:${wrong / (marked + wrong) * 100}%;--c:var(--warning-color)` })),
    h('div', { class: 'learn-kinds' }, KINDS.filter(kind => cam.kinds[kind]).map(kind => {
      const { marked: n, wrong: bad } = cam.kinds[kind];
      return h('span', { title: t(kind) }, icon(SYMBOLS[kind]), `${t(kind)} ${n}`, bad > 0 && h('b', {}, ` −${bad}`));
    })),
    total(cam, 'missed') > 0 && h('small', { class: 'muted' }, t('learn_missed', { n: total(cam, 'missed') })),
    learned && h('small', { class: 'muted' }, learned),
    mistakes(cam));
}

export const openLearning = () => attempt(async () => {
  const { cameras, days } = await api.get('api/recognition/learning');
  const names = new Map(state.available.map(c => [c.id, c.name]));
  const wrong = cameras.reduce((sum, c) => sum + total(c, 'wrong'), 0), all = cameras.reduce((sum, c) => sum + total(c, 'marked'), wrong);
  openDialog({
    title: t('learn_title'), cls: 'learning',
    body: all || cameras.length ? [
      h('p', {}, t('learn_sum', { n: all, wrong, percent: percent(wrong, all) })),
      chart(days),
      h('div', { class: 'legend' }, [['learn_marked', 'var(--primary-color)'], ['learn_corrected', 'var(--warning-color)']].map(([key, color]) => h('span', { class: 'tag', style: `--c:${color}` }, t(key)))),
      cameras.map(c => camera(c, names.get(c.id) || c.name)),
      h('p', { class: 'muted' }, t('learn_hint')),
    ] : h('p', { class: 'muted' }, t('learn_none')),
  });
});

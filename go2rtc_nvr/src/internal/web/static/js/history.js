// The card about what has happened: outages, errors, deletions and changed settings.
import { api, attempt, bytes, clockShort, dateShort, duration, h, icon } from './util.js';
import { t } from './i18n.js';
import { button, section } from './dialogs.js';

const ICONS = { started: 'play', offline: 'video-off', snapshot: 'image', record: 'alert', disk_full: 'harddisk', deleted: 'delete', notify: 'alert', changed: 'pencil' };
const SHOWN = 6;
let all = false;

function historyTitle(e) {
  const title = e.kind === 'changed' ? t('did_' + e.what, { name: e.text || '' }) : e.kind === 'deleted' ? t('hist_deleted', { n: e.count, size: bytes(e.bytes || 0) }) : t('hist_' + e.kind);
  return e.camera_name ? `${e.camera_name}: ${title}` : title;
}

function historyRow(e) {
  const start = Date.parse(e.start), end = e.end ? Date.parse(e.end) : null;
  const lasting = ['offline', 'snapshot', 'disk_full'].includes(e.kind);
  const span = lasting && (e.open ? t('hist_still') : end ? t('hist_for', { time: duration((end - start) / 1000) }) : '');
  const details = [
    span, e.count > 1 && e.kind !== 'deleted' && `${e.count}×`, e.kind === 'deleted' && !e.user && t('hist_by_' + e.reason), e.user, e.kind !== 'changed' && e.text,
  ].filter(Boolean).join(' · ');
  return h('div', { class: 'list-row' + (e.open ? ' problem' : '') }, icon(ICONS[e.kind] || 'info'),
    h('div', { class: 'list-main' }, h('strong', {}, historyTitle(e)), details && h('small', {}, details)),
    h('time', {}, `${dateShort(start)} ${clockShort(start)}`));
}

/** The card for administrators. onChange redraws the settings. */
export async function historyCard(onChange) {
  const { entries } = await api.get('api/history').catch(() => ({ entries: [] }));
  const shown = all ? entries : entries.slice(0, SHOWN);
  const open = entries.find(e => e.open);
  return section('history', 'history', t('history'), open ? historyTitle(open) : t('hist_quiet'),
    h('div', { class: 'list history' }, shown.length ? shown.map(historyRow) : h('p', { class: 'card-content muted' }, t('hist_none'))),
    entries.length > SHOWN && h('div', { class: 'card-actions' },
      button(t(all ? 'show_less' : 'show_all'), () => { all = !all; attempt(onChange); }, 'plain')));
}

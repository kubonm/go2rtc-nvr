// False alarms: marking clips and suggesting settings that would avoid them.
import { api, attempt, cameraPath, clipPath, h, toast, url } from './util.js';
import { t } from './i18n.js';
import { openDialog } from './dialogs.js';
import { clips } from './clips.js';
import { state } from './state.js';

const path = (id, rest = '') => cameraPath(id, rest);

/** Marks clips as false alarms, or takes it back, and offers what can be learned from them. */
export const markFalse = (list, on) => attempt(async () => {
  for (const clip of list) {
    const rec = await api.put(clipPath(clip.id), { false_alarm: on });
    clip.false_alarm = !!rec.false_alarm;
    clips.update(clip);
  }
  if (!on) return toast(t('false_unmarked'));
  if (!state.me.admin) return toast(t('false_marked')); // the settings are not theirs to change
  const cameras = [...new Set(list.map(c => c.camera_id))];
  const found = await Promise.all(cameras.map(id => api.get(path(id, '/tuning')).then(res => res.suggestions.length && id, () => null)));
  const id = found.find(Boolean);
  toast(t('false_marked'), id ? { ms: 8000, action: { label: t('show_suggestion'), run: () => attempt(() => openTuning(id)) } } : {});
});

const CHANGES = {
  size: s => ({ title: t('tune_size', { n: s.value }), patch: { min_motion_percent: s.value } }),
  sensitivity: s => ({ title: t('tune_sensitivity', { n: s.value }), patch: { bitrate_sensitivity: s.value } }),
  zone: s => ({ title: t('tune_zone'), patch: { zones: [s.zone] } }),
};

export async function openTuning(cameraId, name = '') {
  const res = await api.get(path(cameraId, '/tuning'));
  const row = s => {
    const { title, patch } = CHANGES[s.kind](s);
    const apply = h('button', { type: 'button', class: 'btn small', onclick: () => attempt(async () => {
      await api.put(path(cameraId), patch);
      toast(t('saved'));
      dialog.close();
      document.dispatchEvent(new CustomEvent('tuned'));
    }) }, t('apply'));
    const percent = n => n * 100 + '%';
    return h('div', { class: 'suggestion' },
      h('div', { class: 'list-row' }, h('div', { class: 'list-main' }, h('strong', {}, title),
        h('small', {}, s.empty ? t('tune_effect_empty', { removes: s.removes, empty: res.empty, loses: s.loses, shown: res.shown })
          : t('tune_effect', { removes: s.removes, marked: res.marked, loses: s.loses, others: res.others }))), apply),
      s.zone && h('div', { class: 'zones still' }, h('img', { alt: '', src: url(path(cameraId, '/snapshot.jpg')) }),
        h('div', { class: 'zone', style: `left:${percent(s.zone.x)};top:${percent(s.zone.y)};width:${percent(s.zone.w)};height:${percent(s.zone.h)}` })));
  };
  const none = res.marked ? 'tune_none' : res.unmeasured ? 'tune_old' : 'tune_empty';
  const dialog = openDialog({
    title: t('tuning'), subtitle: name,
    body: res.suggestions.length ? [h('p', { class: 'muted' }, t('tune_intro')), ...res.suggestions.map(row)] : h('p', { class: 'muted' }, t(none)),
  });
}

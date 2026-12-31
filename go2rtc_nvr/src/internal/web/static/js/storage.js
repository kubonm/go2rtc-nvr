// The card about the disk: what fills it, for how long it lasts and what is deleted.
import { api, bytes, h, icon, outdated, toast } from './util.js';
import { t } from './i18n.js';
import { state } from './state.js';
import { embedded } from './ha.js';
import { button, field, form, number, openDialog, section, select, text } from './dialogs.js';

/** What fills the disk, like in the storage settings of Home Assistant. */
function diskUsage(health, exports) {
  const locked = health.stats.locked_bytes, bin = health.stats.bin_bytes, recordings = health.stats.total_bytes - locked;
  const total = health.total_bytes, free = health.free_bytes;
  const parts = [
    ['bar_rec', recordings, 'var(--primary-color)'], ['bar_locked', locked, 'var(--accent-color)'], ['bin', bin, 'var(--warning-color)'], ['exports', exports, 'var(--success-color)'],
    ['bar_other', Math.max(0, total - free - recordings - locked - bin - exports), 'var(--secondary-text-color)'],
  ].filter(([, size]) => size > 0);
  return [
    total > 0 && h('div', { class: 'bar' }, parts.map(([, size, color]) => h('i', { style: `width:${size / total * 100}%;--c:${color}` }))),
    h('div', { class: 'legend' }, [...parts, total > 0 && ['bar_free', free, 'color-mix(in srgb, var(--disabled-color) 40%, transparent)']].filter(Boolean)
      .map(([key, size, color]) => h('span', { class: 'tag', style: `--c:${color}` }, t(key), h('b', {}, bytes(size))))),
  ];
}

/** For how long the space lasts and which camera takes the most. */
function lasting(usage, retention) {
  if (!usage) return null;
  const days = Math.floor(usage.days ?? -1), most = Math.max(1, ...usage.cameras.map(c => c.bytes));
  const names = new Map(state.available.map(c => [c.id, c.name]));
  const text = days < 0 ? t('lasts_unknown') : [
    t(days > 999 ? 'lasts_long' : 'lasts', { n: days, size: bytes(usage.per_day) }),
    retention > 0 && days > retention && t('lasts_age', { n: retention }),
  ].filter(Boolean).join(' ');
  return h('div', { class: 'lasting' }, h('p', {}, text),
    usage.cameras.length > 0 && h('details', {}, h('summary', {}, t('takes_most')), usage.cameras.map(c => h('div', { class: 'takes' },
      h('span', {}, names.get(c.id) || c.name), h('span', { class: 'muted' }, [bytes(c.bytes), c.per_day > 0 && t('per_day', { size: bytes(c.per_day) })].filter(Boolean).join(' · ')),
      h('div', { class: 'bar' }, h('i', { style: `width:${c.bytes / most * 100}%;--c:var(--primary-color)` }))))));
}

/** The card for administrators. onChange redraws the settings. */
export async function storageCard(onChange, config) {
  const def = config.defaults, health = state.health;
  const dir = text(config.data_dir, { required: true });
  const quota = number(def.max_storage_gb, 0, 1e6, 'any'), days = number(def.retention_days, 0, 3650);
  const max = def.max_storage_gb * 1024 ** 3;
  const [{ locations }, usage] = await Promise.all([api.get('api/storage/locations').catch(() => ({ locations: [] })), api.get('api/storage/usage').catch(() => null)]);
  const chips = locations.map(loc => h('button', {
    type: 'button', class: 'chip', title: loc.path, 'aria-pressed': String(loc.path === config.data_dir),
    onclick: e => { dir.value = loc.path; for (const c of e.currentTarget.parentElement.children) c.setAttribute('aria-pressed', String(c === e.currentTarget)); },
  }, icon('harddisk'), `${loc.label} (${bytes(loc.free_bytes)})`));
  // The NVR frees space by itself, so this means that it has nothing left to delete.
  const low = now => now.free_bytes < now.reserve_bytes && t('low_space', { free: bytes(now.free_bytes) });
  const line = now => low(now) || [t('storage_line', { used: bytes(now.stats.total_bytes), free: bytes(now.free_bytes) }), usage?.days > 0 && usage.days < 1000 && t('lasts_short', { n: Math.floor(usage.days) })].filter(Boolean).join(' · ');
  const disk = h('div', {});
  const fill = now => {
    if (outdated(disk, low(now), now.stats, now.free_bytes)) disk.replaceChildren(...[low(now) && h('div', { class: 'alert' }, icon('alert'), h('span', {}, low(now))), diskUsage(now, usage?.exports.bytes || 0)].flat().filter(Boolean));
  };
  fill(health);
  const card = section('storage', 'harddisk', t('storage'), line(health), form([
    disk,
    lasting(usage, def.retention_days),
    usage && h('div', { class: 'setting' }, h('span', {}, t('exports'), h('small', {}, t('exports_used', { used: bytes(usage.exports.bytes), max: bytes(usage.exports.max_bytes) }))),
      button(t('open'), () => document.dispatchEvent(new Event('exports')), 'plain')),
    h('div', { class: 'form' },
      field(t('quota'), quota, max > 0 && t('quota_line', { used: bytes(health.stats.total_bytes - health.stats.locked_bytes), max: bytes(max) })), field(t('retention'), days)),
    h('details', {}, h('summary', {}, t('storage_path')), h('div', { class: 'form' },
      h('div', { class: 'full' }, field(t('storage_path'), dir, t(embedded ? 'storage_hint' : 'storage_hint_docker'))),
      h('div', { class: 'chips full' }, chips))),
  ], () => api.put('api/config', { data_dir: dir.value, defaults: { max_storage_gb: Number(quota.value), retention_days: Number(days.value) } }), onChange,
  button(t('clear_disk') + '…', () => clearDisk(onChange), 'plain danger-text')));
  card.update = now => { fill(now); card.querySelector('summary small').textContent = line(now); };
  return card;
}

/** Deletes everything that is not locked, after showing how much that is. */
function clearDisk(onChange) {
  const total = { id: '', name: t('all_cameras'), clips: 0, bytes: 0, locked: 0 };
  for (const cam of state.recorded) for (const key of ['clips', 'bytes', 'locked']) total[key] += cam[key];
  const names = new Map(state.available.map(c => [c.id, c.name]));
  const all = [total, ...state.recorded.filter(c => c.clips || c.locked)];
  if (!total.clips) return toast(t(total.locked ? 'only_locked' : 'no_recordings'));
  const which = select(all.map(c => [c.id, `${names.get(c.id) || c.name} (${bytes(c.bytes)})`]), '');
  const info = h('p');
  const describe = () => {
    const cam = all.find(c => c.id === which.value);
    info.replaceChildren(t('clear_n', { n: cam.clips, size: bytes(cam.bytes) }), cam.locked ? ' ' + t('clear_locked', { n: cam.locked }) : '');
  };
  which.onchange = describe;
  describe();
  openDialog({
    title: t('clear_disk'), submit: t('delete'), danger: true, cls: 'confirm',
    body: [field(t('camera'), which), h('div', { class: 'alert', style: 'margin:16px 0 0' }, icon('alert'), h('div', {}, info, h('p', {}, t('clear_final'))))],
    onSubmit: async () => {
      const res = await api.post('api/storage/clear', { camera: which.value, confirm: true });
      if (res.error) toast(res.error, true);
      else toast(t('cleared', { n: res.deleted, size: bytes(res.freed_bytes) }));
      await onChange();
    },
  });
}

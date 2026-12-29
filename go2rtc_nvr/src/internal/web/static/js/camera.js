// The dialog with the settings of one camera, and what can be chosen there and in
// the settings for all of them.
import { api, below, cameraPath, h, toast } from './util.js';
import { t } from './i18n.js';
import { loadCameras } from './state.js';
import { COLORS } from './colors.js';
import { field, number, openDialog, select, text, toggle, values } from './dialogs.js';
import { zoneEditor } from './zones.js';
import { turnable, turnables } from './ptz.js';

export const modes = () => ['hybrid', 'bitrate', 'jpeg', 'continuous', 'off', 'live'].map(m => [m, t('mode_' + m)]);
export const sounds = () => [['on', t('sound_rec_on')], ['off', t('sound_rec_off')]];
export const intervals = () => [[60, t('tl_every_hour')], [30, t('tl_every_30')], [15, t('tl_every_15')], [-1, t('tl_never')]];
/** How the interval that all cameras share is called. */
export const intervalName = config => intervals().find(([n]) => n === config.defaults.timelapse_minutes)?.[1] || '';
export const onOff = on => t(on ? 'state_on' : 'state_off');

/** Opens the dialog of an existing camera, or of a new one for id === null. onSaved comes after it was saved. */
export async function editCamera(id, onSaved = loadCameras) {
  // Always start from the stored values: a status only knows effective ones.
  const config = await api.get('api/config');
  const c = config.cameras.find(x => x.id === id) || { enabled: true, server_id: config.servers[0]?.id };
  const streams = h('datalist', { id: 'streams' });
  const inputs = {
    name: text(c.name),
    server_id: select(config.servers.map(s => [s.id, s.name]), c.server_id),
    stream: text(c.stream, { required: true, list: 'streams' }),
    detect_stream: text(c.detect_stream, { list: 'streams' }),
    motion_mode: select([['', t('mode_default')], ...modes()], c.motion_mode || ''),
    sound: select([['', `${t('mode_default')} (${sounds().find(([v]) => v === config.defaults.sound)[1].toLowerCase()})`], ...sounds()], c.sound || ''),
    pre_buffer_seconds: number(c.pre_buffer_seconds || 0, 0, 60),
    post_record_seconds: number(c.post_record_seconds || 0, 0, 600),
    bitrate_sensitivity: number(c.bitrate_sensitivity || 0, 0, 20, 'any'),
    bitrate_min_bytes: number(c.bitrate_min_bytes || 0, 0, 1e6),
    bitrate_consecutive: number(c.bitrate_consecutive || 0, 0, 15),
    jpeg_area_percent: number(c.jpeg_area_percent || 0, 0, 100, 'any'),
    talk_stream: h('select'),
    recognize: select([['', `${t('mode_default')} (${onOff(config.defaults.recognition.enabled).toLowerCase()})`], ['on', t('state_on')], ['off', t('state_off')]], c.recognize || ''),
  };
  const every = c.timelapse === false ? -1 : c.timelapse_minutes || 0;
  const pictures = select([[0, `${t('mode_default')} (${intervalName(config).toLowerCase()})`], ...intervals()], every);
  // Only Home Assistant knows what can turn; without it the choice stays as it is.
  const motors = turnables();
  if (motors.length) {
    const found = turnable({ ...c, ptz: '' });
    inputs.ptz = select([['', found ? `${t('auto')} (${found.name})` : t('auto')], ['off', t('ptz_none')], ...motors.map(m => [m.key, m.name])], c.ptz || '');
  }
  const enabled = toggle(t('cam_enabled'), { checked: c.enabled });
  const colors = h('div', { class: 'swatches', role: 'radiogroup', 'aria-label': t('cam_color') }, [...new Set(['', ...COLORS, c.color || ''])].map(value =>
    h('label', { class: value ? 'chip swatch' : 'chip', style: value && `--c:${value}` }, h('input', { type: 'radio', name: 'color', value, checked: value === (c.color || ''), 'aria-label': value || t('auto') }), !value && t('auto'))));
  const talking = field(t('talk_stream'), inputs.talk_stream, t('talk_stream_hint'));
  const listStreams = () => api.get(below('servers', inputs.server_id.value, '/streams'))
    .then(res => res.streams, () => [])
    .then(all => {
      streams.replaceChildren(...all.map(s => h('option', { value: s.name })));
      const names = all.toSorted((a, b) => b.two_way - a.two_way).map(s => s.name), chosen = inputs.talk_stream.value || c.talk_stream || '';
      if (chosen && chosen !== 'off' && !names.includes(chosen)) names.unshift(chosen);
      inputs.talk_stream.replaceChildren(...[['', t('auto')], ['off', t('talk_none')], ...names.map(n => [n, n])].map(([value, label]) => h('option', { value }, label)));
      inputs.talk_stream.value = chosen;
      talking.hidden = !chosen && !all.some(s => s.two_way);
    });
  inputs.server_id.onchange = listStreams;
  listStreams();

  let zones = null;
  const zoneDetails = id && h('details', {
    ontoggle: e => { if (e.target.open && !zones) { zones = zoneEditor(id, c.zones, c.min_motion_percent); e.target.append(zones.el); } },
  }, h('summary', {}, t('zones') + (c.zones?.length ? ` (${c.zones.length})` : '')));

  // Settings that do nothing in the chosen mode would only confuse.
  const byMotion = [field(t('pre_buffer'), inputs.pre_buffer_seconds, t('pre_buffer_hint')), field(t('post_record'), inputs.post_record_seconds, t('post_record_hint'))];
  const bySize = [field(t('sensitivity'), inputs.bitrate_sensitivity, t('sensitivity_hint')), field(t('min_bytes'), inputs.bitrate_min_bytes, t('min_bytes_hint')), field(t('consecutive'), inputs.bitrate_consecutive, t('consecutive_hint'))];
  const byPicture = [field(t('jpeg_area'), inputs.jpeg_area_percent, t('jpeg_area_hint'))];
  const fine = h('details', {}, h('summary', {}, t('advanced')), h('p', { class: 'muted', style: 'padding-bottom:16px' }, t('zero_default')), h('div', { class: 'form' }, byMotion, bySize, byPicture));
  const sort = () => {
    const mode = inputs.motion_mode.value || config.defaults.motion_mode, size = ['hybrid', 'bitrate'].includes(mode), picture = ['hybrid', 'jpeg'].includes(mode);
    for (const el of bySize) el.hidden = !size;
    for (const el of byPicture) el.hidden = !picture;
    fine.hidden = !size && !picture;
    if (zoneDetails) zoneDetails.hidden = !picture;
  };
  inputs.motion_mode.onchange = sort;
  sort();

  openDialog({
    title: c.name || t('add_camera'),
    submit: t('save'),
    body: [streams, h('div', { class: 'form' },
      h('div', { class: 'full' }, enabled),
      field(t('name'), inputs.name), config.servers.length > 1 && field(t('server'), inputs.server_id),
      field(t('main_stream'), inputs.stream, t('main_stream_hint')), field(t('detect_stream'), inputs.detect_stream, t('detect_stream_hint')),
      h('div', { class: 'full' }, h('span', { class: 'swatches-name' }, t('cam_color')), colors),
      h('div', { class: 'full' }, field(t('mode'), inputs.motion_mode, t('mode_hint'))),
      h('div', { class: 'full' }, field(t('sound_rec'), inputs.sound))),
    zoneDetails,
    h('details', {}, h('summary', {}, t('extras')), h('div', { class: 'form' },
      h('div', { class: 'full' }, field(t('tl_take'), pictures, t('tl_take_own'))),
      h('div', { class: 'full' }, field(t('recognition'), inputs.recognize, t('rec_own'))),
      talking,
      inputs.ptz && field(t('ptz_from'), inputs.ptz))),
    fine],
    onSubmit: async () => {
      const body = { ...values(inputs), enabled: enabled.firstChild.checked, color: colors.querySelector(':checked').value };
      // What nobody touched keeps following the way the camera is used.
      body.timelapse_minutes = Number(pictures.value);
      if (zones) Object.assign(body, { zones: zones.value(), min_motion_percent: zones.size() });
      if (id) await api.put(cameraPath(id), body); else await api.post('api/cameras', body);
      toast(t('saved'));
      await onSaved();
    },
  });
}

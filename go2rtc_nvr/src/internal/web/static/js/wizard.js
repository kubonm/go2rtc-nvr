// First start: the address of go2rtc, then the cameras to record.
import { api, below, bytes, cameraPath, h, toast } from './util.js';
import { t } from './i18n.js';
import { openView } from './back.js';
import { state, loadCameras, loadHealth } from './state.js';
import { field, openDialog, select, text, toggle } from './dialogs.js';

export async function openWizard() {
  const config = await api.get('api/config');
  const server = config.servers[0];
  let id = server?.id;
  const url = text(server?.url, { required: true, placeholder: 'http://192.168.1.10:1984' });
  const username = text(server?.username), password = h('input', { type: 'password', autocomplete: 'new-password' });
  const tls = toggle(t('insecure_tls'), { checked: !!server?.insecure_tls });
  const body = h('div', {}, h('p', { class: 'muted' }, t('wizard_server')),
    h('div', { class: 'form' }, h('div', { class: 'full' }, field(t('url'), url)), field(t('username'), username), field(t('password'), password), h('div', { class: 'full' }, tls)));
  let choice = null; // the second step

  const connect = async () => {
    const data = { url: url.value.trim(), username: username.value.trim(), password: password.value, insecure_tls: tls.firstChild.checked };
    if (id) await api.put(below('servers', id), data); else ({ id } = await api.post('api/servers', data)); // kept for another attempt
    await api.post(below('servers', id, '/test'));
    await api.post('api/go2rtc/discover');
    await loadCameras();
    if (!state.available.length) throw new Error(t('wizard_no_streams'));
    const boxes = state.available.map(c => [c, toggle('', { checked: c.enabled || state.available.length <= 8, 'aria-label': c.name })]);
    const mode = select(['hybrid', 'bitrate', 'continuous', 'off', 'live'].map(m => [m, t('mode_' + m)]), config.defaults.motion_mode);
    choice = { boxes, mode };
    const { health } = state;
    body.replaceChildren(h('p', { class: 'muted' }, t('wizard_cameras')),
      h('div', { class: 'list' }, boxes.map(([c, box]) => h('label', { class: 'list-row' }, h('div', { class: 'list-main' }, h('strong', {}, c.name), h('small', {}, c.stream)), box))),
      field(t('mode'), mode),
      health && h('p', { class: 'hint' }, t('wizard_storage', { dir: health.data_dir, free: bytes(health.free_bytes) })));
    dialog.querySelector('footer [type=submit]').textContent = t('wizard_start');
  };

  const finish = async () => {
    await api.put('api/config', { defaults: { motion_mode: choice.mode.value } });
    for (const [camera, box] of choice.boxes) {
      const enabled = box.firstChild.checked;
      if (enabled !== camera.enabled) await api.post(cameraPath(camera.id, '/enable'), { enabled });
    }
    await Promise.all([loadCameras(), loadHealth()]);
    toast(t('wizard_done'));
    openView('live');
  };

  const dialog = openDialog({
    title: t('wizard'), submit: t('wizard_next'), body,
    onSubmit: async () => {
      if (choice) return finish();
      await connect();
      return false; // the second step comes
    },
  });
}

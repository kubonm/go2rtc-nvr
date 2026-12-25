// Saves the settings into a file and takes them back.
import { api, attempt, dateLong, h, toast, url } from './util.js';
import { t } from './i18n.js';
import { openDialog, section, toggle } from './dialogs.js';

export function backupCard() {
  const file = h('input', { type: 'file', accept: '.json,application/json', hidden: true });
  file.onchange = () => attempt(async () => {
    const [chosen] = file.files;
    file.value = '';
    if (chosen) restoreDialog(await chosen.text());
  });
  const act = (label, onclick) => h('button', { type: 'button', class: 'btn plain', onclick }, label);
  return section('backup', 'download', t('backup'), '',
    h('p', { class: 'card-content muted' }, t('backup_hint')),
    h('div', { class: 'card-actions' }, file, act(t('backup_restore') + '…', () => file.click()), act(t('backup_save') + '…', saveDialog)));
}

function saveDialog() {
  const secrets = toggle(t('backup_secrets'), { checked: false });
  const link = h('a', { class: 'btn', download: '', onclick: () => dialog.close() }, t('backup_save'));
  const choose = () => { link.href = url('api/backup' + (secrets.firstChild.checked ? '?secrets=1' : '')); };
  secrets.firstChild.onchange = choose;
  choose();
  const dialog = openDialog({ title: t('backup_save'), cls: 'confirm', body: [secrets, h('p', { class: 'hint' }, t('backup_secrets_hint')), h('div', { class: 'card-actions' }, link)] });
}

function restoreDialog(text) {
  let data = null;
  try { data = JSON.parse(text); } catch { /* reported below */ }
  if (data?.app !== 'go2rtc-nvr' || !Array.isArray(data.cameras)) return toast(t('backup_wrong'), true);
  openDialog({
    title: t('backup_restore'), submit: t('backup_replace'), danger: true, cls: 'confirm',
    body: [
      h('p', {}, t('backup_from', { date: dateLong(Date.parse(data.created)), cameras: data.cameras.length, servers: data.servers?.length || 0, users: data.users?.length || 0 })),
      h('p', { class: 'muted', style: 'padding-top:12px' }, t('backup_replaces')),
      !data.secrets && h('p', { class: 'muted', style: 'padding-top:12px' }, t('backup_no_secrets')),
    ],
    onSubmit: () => attempt(async () => {
      await api.post('api/backup', data);
      toast(t('backup_done'));
      setTimeout(() => location.reload(), 1200);
      return true;
    }).then(done => done === true),
  });
}

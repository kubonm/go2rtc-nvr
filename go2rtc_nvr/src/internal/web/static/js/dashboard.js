// Offers the dashboard card and puts its script among the resources of Home
// Assistant. The script is stored in the address itself, so no file is needed.
import { attempt, copyText, h, icon, request, toast } from './util.js';
import { t } from './i18n.js';
import { hass, haWindow, panelPrefix } from './ha.js';
import { openDialog } from './dialogs.js';

const TAG = 'nvr-go2rtc-card';

export const canAddCard = () => !!hass()?.user?.is_admin && !!panelPrefix();

const list = async () => (await hass().callWS({ type: 'lovelace/resources' })).filter(r => r.url.startsWith('data:') && r.url.includes(TAG));

async function script() {
  const code = await (await request('card-loader.js')).text();
  const slug = panelPrefix().split('/').pop();
  const text = code.replace(/^\s*\/\/.*$/gm, '').replace(/\n\s*/g, '\n').replace('__SLUG__', slug).replace('__PANEL__', panelPrefix());
  return 'data:text/javascript;charset=utf-8,' + encodeURIComponent(text.trim());
}

async function install() {
  const [found, wanted] = await Promise.all([list(), script()]);
  if (!found.length) await hass().callWS({ type: 'lovelace/resources/create', res_type: 'module', url: wanted });
  else if (found[0].url !== wanted) await hass().callWS({ type: 'lovelace/resources/update', resource_id: found[0].id, res_type: 'module', url: wanted });
  // Dashboards load their resources only once, so this page gets it at once.
  const { document } = haWindow();
  if (haWindow().customElements.get(TAG)) return;
  const el = document.createElement('script');
  el.type = 'module';
  el.src = wanted;
  document.body.append(el);
}

export const openCardDialog = cam => attempt(async () => {
  const installed = (await list()).length > 0;
  const code = `type: custom:${TAG}\ncamera: "${cam?.id || ''}"\nevents: 6`;
  if (installed) await install(); // keeps it current
  const box = h('div', {});
  const draw = ready => box.replaceChildren(...(ready ? [
    h('ol', { class: 'steps' }, ['card_step1', 'card_step2', 'card_step3'].map(key => h('li', {}, t(key)))),
    h('p', { class: 'muted' }, t('card_yaml')),
    h('pre', { class: 'code' }, code),
    h('div', { class: 'chips' },
      h('button', { type: 'button', class: 'btn tonal small', onclick: () => attempt(async () => { await copyText(code); toast(t('card_copied')); }) }, t('card_copy')),
      h('button', { type: 'button', class: 'btn plain small', onclick: () => attempt(async () => {
        for (const res of await list()) await hass().callWS({ type: 'lovelace/resources/delete', resource_id: res.id });
        draw(false);
      }) }, t('card_remove'))),
  ] : [
    h('p', {}, t('card_intro')),
    h('p', { class: 'muted', style: 'padding:8px 0 16px' }, t('card_what')),
    h('button', { type: 'button', class: 'btn', onclick: () => attempt(async () => { await install(); draw(true); }) }, icon('dashboard'), t('card_install')),
  ]));
  draw(installed);
  openDialog({ title: t('card_title'), body: box });
});

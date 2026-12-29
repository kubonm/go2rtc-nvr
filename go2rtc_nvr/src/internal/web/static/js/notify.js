// Messages about motion through ntfy, for administrators.
import { api, attempt, h, icon, toast } from './util.js';
import { lang, t } from './i18n.js';
import { linkTo } from './ha.js';
import { state } from './state.js';
import { field, section, toggle } from './dialogs.js';

/** A topic of ntfy.sh is open to everybody who knows its name, so nobody may guess it. */
const newTopic = () => 'https://ntfy.sh/nvr-' + Array.from(crypto.getRandomValues(new Uint8Array(12)), n => (n % 36).toString(36)).join('');

export async function notifyCard(onChange, config) {
  const saved = await api.get('api/notify');
  const on = toggle(t('notify_on'), { checked: saved.enabled });
  const topic = h('input', { type: 'url', value: saved.url || newTopic(), required: true, autocomplete: 'off', spellcheck: false });
  const token = h('input', { type: 'password', autocomplete: 'new-password', maxLength: 300 });
  const pause = h('input', { type: 'number', value: saved.pause_minutes, min: 0, max: 1440, step: 1, required: true, inputMode: 'numeric' });
  const link = h('input', { type: 'url', value: saved.url ? saved.link || '' : linkTo('/'), autocomplete: 'off', spellcheck: false });
  const muted = new Set(saved.muted);
  const chips = state.cameras.map(c => h('button', {
    type: 'button', class: 'chip', 'aria-pressed': String(!muted.has(c.id)),
    onclick: e => { if (!muted.delete(c.id)) muted.add(c.id); e.currentTarget.setAttribute('aria-pressed', String(!muted.has(c.id))); },
  }, icon('video'), c.name));

  // Recognition may be on for some cameras only.
  const able = config.defaults.recognition.enabled || config.cameras.some(c => c.recognize === 'on');
  const only = new Set(saved.only);
  const things = [['person', 'person', 'rec_people'], ['vehicle', 'car', 'vehicles'], ['animal', 'paw', 'rec_animals']].map(([name, symbol, label]) => h('button', {
    type: 'button', class: 'chip', disabled: !able, 'aria-pressed': String(only.has(name)),
    onclick: e => { if (!only.delete(name)) only.add(name); e.currentTarget.setAttribute('aria-pressed', String(only.has(name))); },
  }, icon(symbol), t(label)));

  const details = h('div', { class: 'form', hidden: !saved.enabled },
    h('p', { class: 'muted full' }, t('notify_steps')),
    h('div', { class: 'full' }, field(t('notify_topic'), topic, t('notify_secret'))),
    field(t(saved.has_token ? 'notify_token_keep' : 'notify_token'), token), field(t('notify_pause'), pause, t('notify_pause_hint')),
    h('div', { class: 'full' }, field(t('notify_link'), link, t('notify_link_hint'))),
    h('div', { class: 'full' }, h('span', { class: 'swatches-name' }, t('notify_only')), h('div', { class: 'chips' }, things), h('small', { class: 'hint' }, t(able ? 'notify_only_hint' : 'notify_only_off'))),
    h('div', { class: 'chips full' }, chips));
  const values = () => ({
    enabled: on.firstChild.checked, url: topic.value, pause_minutes: Number(pause.value), link: link.value, lang: lang(),
    muted: [...muted], only: [...only], ...(token.value && { token: token.value }),
  });
  const test = h('button', { type: 'button', class: 'btn plain', hidden: !saved.enabled, onclick: () => attempt(async () => {
    test.disabled = true;
    try { await api.post('api/notify/test', values()); toast(t('notify_sent')); } finally { test.disabled = false; }
  }) }, t('notify_test'));
  on.firstChild.onchange = () => {
    details.hidden = test.hidden = !on.firstChild.checked;
    for (const el of [topic, pause, link]) el.disabled = details.hidden; // hidden fields must not stop the form
  };
  on.firstChild.onchange();

  return section('notify', 'bell', t('notify'), t(saved.enabled ? 'state_on' : 'state_off'), h('form', {
    onsubmit: e => {
      e.preventDefault();
      attempt(async () => { await api.put('api/notify', values()); toast(t('saved')); await onChange(); });
    },
  }, h('div', { class: 'card-content' }, h('div', { class: 'setting' }, on), details),
  h('div', { class: 'card-actions' }, test, h('button', { type: 'submit', class: 'btn' }, t('save')))));
}

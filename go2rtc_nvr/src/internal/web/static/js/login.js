// Page shown instead of the NVR until the visitor signs in. On the first start
// it asks for a new password.
import { $, api, h } from './util.js';
import { lang, t } from './i18n.js';
import './ha.js'; // theme

const { setup, accounts } = await api.get('api/login');
document.documentElement.lang = lang();

const input = (label, autocomplete) => {
  const el = h('input', { type: 'password', autocomplete, required: true, maxLength: 200, ...(setup && { minLength: 8 }) });
  return [el, h('label', { class: 'field' }, h('span', {}, label), el)];
};
const name = h('input', { type: 'text', name: 'username', autocomplete: 'username', maxLength: 64, spellcheck: false, autocapitalize: 'none', value: accounts ? '' : 'admin', readOnly: !accounts, required: accounts });
const [password, field] = input(t(setup ? 'new_password' : 'login_password'), setup ? 'new-password' : 'current-password');
const [repeat, repeatField] = input(t('repeat_password'), 'new-password');
const error = h('p', { class: 'login-error', role: 'alert', hidden: true });
const button = h('button', { type: 'submit', class: 'btn' }, t(setup ? 'set_password' : 'sign_in'));

const fail = message => { error.textContent = message; error.hidden = false; password.select(); };

async function submit(e) {
  e.preventDefault();
  error.hidden = true;
  if (setup && password.value !== repeat.value) return fail(t('passwords_differ'));
  button.disabled = true;
  try {
    if (setup) await api.post('api/login/setup', { new: password.value });
    else await api.post('api/login', { name: name.value, password: password.value });
    location.reload();
  } catch (err) {
    if (err.status === 409) return location.reload(); // somebody else was faster
    fail(err.status === 403 ? t(accounts ? 'wrong_login' : 'wrong_password') : err.message);
    button.disabled = false;
  }
}

$('login').append(h('form', { class: 'card', onsubmit: submit },
  h('h1', {}, 'NVR (go2rtc)'),
  h('p', { class: 'muted' }, t(setup ? 'setup_hint' : accounts ? 'login_hint_accounts' : 'login_hint')),
  // Password managers want to know whom the password belongs to.
  h('label', { class: 'field', hidden: !accounts }, h('span', {}, t('user_name')), name),
  field, setup && repeatField, error, button));
(accounts ? name : password).focus();

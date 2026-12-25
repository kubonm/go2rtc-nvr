// Rights: who may open the NVR and what they may do with each camera. The server
// enforces them; the page only hides what would be refused.
import { api, attempt, h, icon, iconButton, toast } from './util.js';
import { t } from './i18n.js';
import { haUsers } from './ha.js';
import { openMenu } from './menu.js';
import { LEVELS, state } from './state.js';
import { confirmDialog, field, openDialog, select, toggle } from './dialogs.js';

const path = id => 'api/users/' + encodeURIComponent(id);
const button = (label, onclick, cls = '') => h('button', { type: 'button', class: 'btn ' + cls, onclick }, label);
const levels = () => LEVELS.map(level => [level, t('level_' + level)]);

/** Cameras in use and removed ones that still have recordings. */
const cameras = () => [...state.cameras, ...state.recorded.filter(r => !state.cameras.some(c => c.id === r.id))];

function summary(user) {
  if (user.admin) return t('user_admin');
  const known = cameras(), names = new Map(known.map(c => [c.id, c.name]));
  const own = Object.entries(user.cameras || {}).filter(([id, level]) => names.has(id) && level !== user.level);
  const rest = known.length > own.length || !own.length;
  return [rest && t(own.length ? 'others_level' : 'all_level', { level: t('level_' + (user.level || 'none')) }),
    ...own.map(([id, level]) => `${names.get(id)}: ${t('level_' + level)}`)].filter(Boolean).join(' · ');
}

/** The card for administrators. onChange redraws the settings. */
export async function usersCard(onChange) {
  const { users, home_assistant: ha, direct } = await api.get('api/users');
  const saved = new Map(users.map(u => [u.id, u]));
  let list = users, known = true;
  if (ha) {
    // The page asks Home Assistant with the rights of the administrator who looks at it.
    const all = await haUsers().catch(() => null);
    known = !!all;
    for (const u of all || []) {
      if (u.system_generated || !u.is_active) continue;
      const owner = u.is_owner || u.group_ids.includes('system-admin');
      saved.set(u.id, { level: 'none', ...saved.get(u.id), id: u.id, name: u.name || u.username || u.id, ...(owner && { admin: true, fixed: true }) });
    }
    list = [...saved.values()].toSorted((a, b) => !!b.fixed - !!a.fixed || a.name.localeCompare(b.name));
  } else {
    list = [{ name: 'admin', admin: true, fixed: true }, ...users];
  }

  const stored = new Set(users.map(u => u.id));
  const remove = user => attempt(async () => {
    if (!await confirmDialog(t('delete'), t('confirm_del_user', { name: user.name }))) return;
    await api.del(path(user.id));
    await onChange();
  });
  const row = user => {
    const text = [h('strong', {}, user.name), h('small', {}, user.fixed ? t(ha ? 'user_ha_admin' : 'user_owner') : summary(user))];
    if (user.fixed) return h('div', { class: 'list-row' }, icon('account'), h('div', { class: 'list-main' }, text));
    const edit = () => userDialog(user, ha, onChange);
    const more = iconButton('dots', t('more'), () => openMenu(more, [
      { icon: 'pencil', label: t('edit'), run: edit },
      stored.has(user.id) && '-',
      stored.has(user.id) && { icon: 'delete', label: t(ha ? 'user_revoke' : 'delete'), danger: true, run: () => remove(user) },
    ]));
    const none = !user.admin && ![user.level, ...Object.values(user.cameras || {})].some(level => level && level !== 'none');
    return h('div', { class: 'list-row' + (none ? ' off' : '') }, icon('account'), h('button', { type: 'button', class: 'list-main', onclick: edit }, text), more);
  };
  return h('section', { class: 'card' }, h('h2', { class: 'card-header' }, t('users')),
    h('p', { class: 'card-content muted' }, t(ha ? 'users_hint_ha' : 'users_hint')),
    direct && h('div', { class: 'card-content' }, h('div', { class: 'alert' }, icon('alert'), h('span', {}, t('users_direct')))),
    !known && h('p', { class: 'card-content muted' }, t('users_unknown')),
    h('div', { class: 'list' }, list.map(row)),
    !ha && h('div', { class: 'card-actions' }, button(t('add_user'), () => userDialog(null, false, onChange), 'plain')));
}

function userDialog(user, ha, onChange) {
  const name = h('input', { type: 'text', value: user?.name || '', required: true, maxLength: 64, autocomplete: 'off', spellcheck: false, readOnly: !!user });
  const password = h('input', { type: 'password', autocomplete: 'new-password', required: !user, minLength: 8, maxLength: 200 });
  const admin = toggle(t('user_admin'), { checked: !!user?.admin });
  const level = select(levels(), user?.level || (user ? 'none' : 'view'));
  const own = cameras().map(c => [c.id, c.name, select([['', t('level_same')], ...levels()], user?.cameras?.[c.id] || '')]);
  const hint = h('small', { class: 'hint' });
  const details = h('div', { class: 'form' },
    h('div', { class: 'full' }, h('label', { class: 'field' }, h('span', {}, t('all_cameras')), level), hint),
    own.map(([, label, box]) => field(label, box)));
  const describe = () => { hint.textContent = t(`level_${level.value}_hint`); details.hidden = admin.firstChild.checked; };
  level.onchange = admin.firstChild.onchange = describe;
  describe();

  openDialog({
    title: user?.name || t('add_user'), submit: t('save'),
    body: [
      !ha && h('div', { class: 'form' }, !user && field(t('user_name'), name), field(t(user ? 'password_keep' : 'login_password'), password, t('password_rule'))),
      h('div', { class: 'full', style: 'margin:16px 0' }, admin, h('small', { class: 'hint', style: 'padding-left:0' }, t('user_admin_hint'))),
      details,
    ],
    onSubmit: () => attempt(async () => {
      const id = user?.id ?? name.value.trim().toLowerCase();
      if (!user && (id === 'admin' || (await api.get('api/users')).users.some(u => u.id === id))) throw new Error(t('user_exists'));
      // Rights of cameras that are unknown here stay as they are.
      const rights = { ...user?.cameras };
      for (const [cam, , box] of own) if (box.value) rights[cam] = box.value; else delete rights[cam];
      await api.put(path(id), { name: name.value, admin: admin.firstChild.checked, level: level.value, cameras: rights, ...(!ha && { password: password.value }) });
      toast(t('saved'));
      await onChange();
      return true;
    }).then(done => done === true),
  });
}

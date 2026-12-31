import { openView, replaceView } from './back.js';
import { connectPanel, panelPath, setPanelPath, toggleMenu } from './ha.js';
import { $, api, attempt, h, hideToast, icon, reload, toast } from './util.js';
import { play } from './moves.js';
import { t, translate } from './i18n.js';
import { openHelp } from './help.js';
import { openSearch } from './search.js';
import { openMenu } from './menu.js';
import { can, connectEvents, loadCameras, loadHealth, loadMe, state } from './state.js';
import { initLive, liveView } from './live.js';
import { initPlayback, playbackView } from './playback.js';
import { eventsView, initEvents } from './events.js';
import { clips } from './clips.js';
import { settingsView } from './settings.js';
import { openWizard } from './wizard.js';
import { showNews } from './news.js';
import { watchErrors } from './pageerrors.js';

watchErrors();

const views = { live: liveView, playback: playbackView, events: eventsView, settings: settingsView };
const each = (method, ...args) => Object.values(views).forEach(view => view[method]?.(...args));
const tabs = [...document.querySelectorAll('.tabs button')];
let current = null;
let ready = false; // the rights and the cameras are known
const places = new Map(); // how far the views are scrolled

/** Opens "#view" or "#view/argument/argument"; the arguments are used once. */
function route() {
  if (!ready) return; // Home Assistant tells the path of the panel right away
  const decode = part => { try { return decodeURIComponent(part); } catch { return ''; } };
  const [name, ...args] = location.hash.slice(1).split('/').map(decode);
  const next = name in views && !tabs.find(btn => btn.dataset.tab === name).hidden ? name : 'live';
  if (args.length) replaceView(next);
  if (next === current && !args.length) return;
  const changed = next !== current;
  if (changed) {
    const before = current, order = tabs.map(btn => btn.dataset.tab);
    places.set(current, scrollY);
    views[current]?.hide();
    current = next;
    for (const btn of tabs) btn.setAttribute('aria-selected', String(btn.dataset.tab === next));
    for (const id of Object.keys(views)) $('tab-' + id).hidden = id !== next;
    if (before) play($('tab-' + next), order.indexOf(next) > order.indexOf(before) ? 'from-right' : 'from-left');
    scrollTo(0, 0);
    renderActions();
    setPanelPath('/' + next);
  }
  views[next].show(...args);
  if (changed && !args.length && next !== 'playback') scrollTo(0, places.get(next) || 0);
}

/** The address of the panel in Home Assistant changed, e.g. by a link in a dashboard. */
function openPanelPath(path) {
  if (path.length < 2 || path === '/' + current) return;
  replaceView(path.slice(1));
  route();
}

function renderActions() {
  $('actions').replaceChildren(...(current && views[current].actions?.() || []));
}

function renderHeader() {
  const name = state.health?.server_name;
  if (name) document.title = $('app-name').textContent = name;
}

let linkTimer = 0, lost = false;
function showLink(up) {
  if (up) {
    clearTimeout(linkTimer);
    linkTimer = 0;
    if (lost) hideToast();
    lost = false;
  } else if (!linkTimer) { // every failed attempt to reconnect reports it again
    // Ignore short hiccups; the message stays until the connection is back.
    linkTimer = setTimeout(() => { lost = true; toast(t('offline'), { ms: 0 }); }, 4000);
  }
}

/** Nothing else of the page starts for a user without rights. */
function noAccess() {
  const { me } = state;
  if (me) document.title = $('app-name').textContent = me.server_name;
  document.querySelector('.tabs').hidden = $('btn-more').hidden = $('btn-search').hidden = true;
  const text = !me ? 'offline' : me.old_supervisor ? 'old_supervisor' : 'no_access_hint';
  document.querySelector('main').replaceChildren(h('div', { class: 'empty' }, icon('lock'), h('h2', {}, t('no_access')), h('p', {}, t(text)),
    h('div', { class: 'chips' }, h('button', { type: 'button', class: 'btn', onclick: () => reload() }, t('try_again')),
      me?.login && h('button', { type: 'button', class: 'btn tonal', onclick: () => attempt(async () => { await api.post('api/logout'); location.reload(); }) }, t('sign_out')))));
  return new Promise(() => {});
}

for (const btn of tabs) {
  btn.onclick = () => {
    if (btn.dataset.tab === current) scrollTo({ top: 0, behavior: 'smooth' }); // back from a long list
    else openView(btn.dataset.tab);
  };
}
$('btn-menu').onclick = toggleMenu;
$('btn-more').onclick = () => {
  const items = views[current]?.menu?.() || [];
  openMenu($('btn-more'), [...items, items.length > 0 && '-',
    { icon: 'help', label: t('help'), run: () => openHelp(current) }]);
};
$('btn-search').onclick = openSearch;
addEventListener('keydown', e => {
  const key = e.key.toLowerCase(), wanted = (e.ctrlKey || e.metaKey) ? key === 'k' && !e.altKey : key === '/' && !e.target.matches?.('input, select, textarea');
  if (!wanted || !ready || document.querySelector('dialog[open]')) return;
  e.preventDefault();
  openSearch();
});
addEventListener('hashchange', route);
// The browser cannot point at an invalid field inside a collapsed section.
document.addEventListener('invalid', e => { for (let box = e.target.closest('details'); box; box = box.parentElement.closest('details')) box.open = true; }, true);
document.addEventListener('lang', () => { renderActions(); each('relabel'); });
document.addEventListener('tuned', () => each('tuned'));
document.addEventListener('cameras', () => each('camerasChanged'));
document.addEventListener('deleted', e => clips.remove(e.detail));
for (const name of ['restored', 'recordings']) document.addEventListener(name, () => each('recordingsChanged'));
document.addEventListener('health', () => { renderHeader(); each('healthChanged'); });
document.addEventListener('fresh', e => {
  const badge = document.querySelector('[data-tab=events] .tab-badge');
  badge.hidden = !e.detail;
  badge.textContent = e.detail;
});

translate();
connectPanel(openPanelPath);
await attempt(loadMe);
if (!state.me?.sees) await noAccess();
for (const btn of tabs) btn.hidden = ['playback', 'events'].includes(btn.dataset.tab) && !can('view');
initLive();
initPlayback();
initEvents();
await attempt(() => Promise.all([loadCameras(), loadHealth()]));
replaceView(panelPath().length > 1 ? panelPath().slice(1) : location.hash.slice(1) || 'live');
ready = true;
route();
// A fresh installation outside of Home Assistant starts with the wizard.
if (state.me.login && state.me.admin && !state.cameras.length) attempt(openWizard);
else showNews();
connectEvents({ onRecording: rec => each('recordingSaved', rec), onChanged: rec => { clips.change(rec); each('recordingChanged', rec); }, onLink: showLink });
setInterval(() => { if (!document.hidden) loadHealth().catch(() => {}); }, 30000);

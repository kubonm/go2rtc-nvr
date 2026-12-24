import { connectPanel, panelPath, setPanelPath, toggleMenu } from './ha.js';
import { $, attempt, h, hideToast, toast } from './util.js';
import { helpHTML, t, translate } from './i18n.js';
import { openDialog } from './dialogs.js';
import { openMenu } from './menu.js';
import { connectEvents, loadCameras, loadHealth, state } from './state.js';
import { initLive, liveView } from './live.js';
import { initPlayback, playbackView } from './playback.js';
import { eventsView, initEvents } from './events.js';
import { settingsView } from './settings.js';

const views = { live: liveView, playback: playbackView, events: eventsView, settings: settingsView };
const each = (method, ...args) => Object.values(views).forEach(view => view[method]?.(...args));
const tabs = [...document.querySelectorAll('.tabs button')];
let current = null;

/** Opens "#view" or "#view/argument/argument"; the arguments are used once. */
function route() {
  const decode = part => { try { return decodeURIComponent(part); } catch { return ''; } };
  const [name, ...args] = location.hash.slice(1).split('/').map(decode);
  const next = name in views ? name : 'live';
  if (args.length) history.replaceState(null, '', '#' + next);
  if (next === current && !args.length) return;
  if (next !== current) {
    views[current]?.hide();
    current = next;
    for (const btn of tabs) btn.setAttribute('aria-selected', String(btn.dataset.tab === next));
    for (const id of Object.keys(views)) $('tab-' + id).hidden = id !== next;
    scrollTo(0, 0);
    renderActions();
    setPanelPath('/' + next);
  }
  views[next].show(...args);
}

/** The address of the panel in Home Assistant changed, e.g. by a link in a dashboard. */
function openPanelPath(path) {
  if (path.length < 2 || path === '/' + current) return;
  history.replaceState(null, '', '#' + path.slice(1));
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

for (const btn of tabs) btn.onclick = () => { location.hash = btn.dataset.tab; };
$('btn-menu').onclick = toggleMenu;
$('btn-more').onclick = () => {
  const items = views[current].menu?.() || [];
  openMenu($('btn-more'), [...items, items.length > 0 && '-',
    { icon: 'help', label: t('help'), run: () => openDialog({ title: t('help'), body: h('div', { class: 'help', innerHTML: helpHTML() }) }) }]);
};
addEventListener('hashchange', route);
// The browser cannot point at an invalid field inside a collapsed section.
document.addEventListener('invalid', e => { const box = e.target.closest('details'); if (box) box.open = true; }, true);
document.addEventListener('lang', () => { renderActions(); each('relabel'); });
document.addEventListener('cameras', () => each('camerasChanged'));
document.addEventListener('health', () => { renderHeader(); each('healthChanged'); });
document.addEventListener('fresh', e => {
  const badge = document.querySelector('[data-tab=events] .tab-badge');
  badge.hidden = !e.detail;
  badge.textContent = e.detail > 99 ? '99+' : e.detail;
});

translate();
connectPanel(openPanelPath);
initLive();
initPlayback();
initEvents();
await attempt(() => Promise.all([loadCameras(), loadHealth()]));
if (panelPath().length > 1) history.replaceState(null, '', '#' + panelPath().slice(1));
route();
connectEvents({ onRecording: rec => each('recordingSaved', rec), onLink: showLink });
setInterval(() => { if (!document.hidden) loadHealth().catch(() => {}); }, 30000);

// Makes the page a part of Home Assistant when it runs in an ingress panel:
// takes over its theme, font and language, replaces the header that Home
// Assistant would add on phones, and keeps the address of the panel in sync.
//
// The messages are defined by ha-panel-app.ts of the Home Assistant frontend.
// Versions without them, and other websites, simply do not answer.
const TOKENS = [
  'primary-color', 'text-primary-color', 'primary-background-color', 'secondary-background-color', 'card-background-color',
  'primary-text-color', 'secondary-text-color', 'disabled-text-color', 'disabled-color', 'divider-color', 'accent-color',
  'error-color', 'warning-color', 'success-color', 'info-color', 'scrollbar-thumb-color', 'header-height',
  'sidebar-background-color', 'sidebar-text-color', 'sidebar-icon-color',
  'ha-card-background', 'ha-card-border-radius', 'ha-card-border-width', 'ha-card-border-color', 'ha-card-box-shadow',
  'ha-font-family-body', 'ha-dialog-border-radius', 'ha-dialog-scrim-backdrop-filter', 'ha-picture-card-background-color',
  'ha-color-form-background', 'ha-color-form-background-hover', 'ha-color-border-neutral-quiet', 'ha-color-border-neutral-normal',
  'ha-color-border-neutral-loud', 'ha-color-on-neutral-normal', 'ha-color-fill-neutral-normal-resting', 'ha-color-fill-disabled-quiet-resting',
  'ha-color-fill-primary-normal-resting', 'ha-color-fill-primary-normal-hover', 'ha-color-fill-primary-loud-hover', 'ha-color-on-primary-normal',
  'ha-color-fill-danger-normal-resting', 'ha-color-fill-danger-normal-hover', 'ha-color-on-danger-normal',
].map(name => '--' + name);

const root = document.documentElement;
const system = matchMedia('(prefers-color-scheme: dark)');
const phone = matchMedia('(max-width: 870px)'); // the same limit as in Home Assistant

export const embedded = window.parent !== window;

const app = (() => {
  try {
    return embedded ? window.parent.document.querySelector('home-assistant') : null;
  } catch {
    return null; // embedded by a foreign page
  }
})();
const haRoot = app?.ownerDocument.documentElement;

export const haLanguage = () => haRoot?.lang || '';

/** State and services of Home Assistant for the user who is signed in there. */
export const hass = () => app?.hass;
export const haWindow = () => app.ownerDocument.defaultView;

/** The accounts of Home Assistant; it gives them only to administrators. */
export const haUsers = async () => app.hass.callWS({ type: 'config/auth/list' });

// --- Theme ---

export const themeMode = () => {
  const saved = localStorage.getItem('nvr_theme');
  return saved === 'light' || saved === 'dark' ? saved : 'auto';
};

function isDark(color) {
  const [r, g, b] = (color.match(/[\d.]+/g) || [255, 255, 255]).map(Number);
  return r * .299 + g * .587 + b * .114 < 128;
}

export function applyTheme(mode = themeMode()) {
  localStorage.setItem('nvr_theme', mode);
  for (const name of TOKENS) root.style.removeProperty(name);
  let dark = system.matches;
  if (mode !== 'auto') {
    dark = mode === 'dark';
  } else if (app) {
    const style = getComputedStyle(haRoot);
    for (const name of TOKENS) {
      const value = style.getPropertyValue(name).trim();
      if (value) root.style.setProperty(name, value);
    }
    dark = app.hass?.themes?.darkMode ?? isDark(getComputedStyle(app.ownerDocument.body).backgroundColor);
  }
  root.dataset.theme = dark ? 'dark' : 'light';
  // The bar of a phone above the installed app
  document.querySelector('meta[name=theme-color]')?.setAttribute('content', getComputedStyle(root).getPropertyValue('--card-background-color').trim());
  document.dispatchEvent(new Event('theme'));
}

/** Home Assistant ships Roboto; most computers and iPhones do not have it. */
function loadFont() {
  for (const [weight, name] of [[400, 'Regular'], [500, 'Medium'], [700, 'Bold']]) {
    const face = new FontFace('Roboto', `local("Roboto ${name}"), url(/static/fonts/roboto/Roboto-${name}.woff2)`, { weight, display: 'swap' });
    document.fonts.add(face);
    face.load().then(() => document.dispatchEvent(new Event('theme')), () => {});
  }
}

// --- Frame ---

let panel = null; // last properties sent by Home Assistant
let kiosk = false;

const send = (type, data = {}) => window.parent.postMessage({ type: 'home-assistant/' + type, ...data }, '*');
const subscribe = () => send('subscribe-properties', { handleSafeArea: true, kioskMode: kiosk });

export const toggleMenu = () => send('toggle-menu');

/** Address of a view below the panel, e.g. "/playback/garage/2026-12-24T10:00:00". */
export const panelPath = () => panel?.route?.path || '';

/** Address of the panel itself, e.g. "/abc_go2rtc_nvr". */
export const panelPrefix = () => panel?.route?.prefix || '';

export function setPanelPath(path) {
  if (panel?.route?.prefix && panel.route.path !== path) send('navigate', { path: panel.route.prefix + path, options: { replace: true } });
}

/** A link that opens the same view for another user of this Home Assistant. */
export const linkTo = path => (panel?.route?.prefix && app
  ? window.parent.location.origin + panel.route.prefix + path
  : new URL('#' + path.slice(1), document.baseURI).href);

function layout() {
  const narrow = panel ? panel.narrow : phone.matches;
  // Without a docked sidebar Home Assistant shows a header of its own. In kiosk
  // mode it leaves the header, including the menu button, to the panel.
  const menu = !!panel && (narrow || app?.hass?.dockedSidebar === 'always_hidden');
  if (panel && menu !== kiosk) {
    kiosk = menu;
    if (!menu) send('unsubscribe-properties'); // the only way to leave kiosk mode
    subscribe();
  }
  root.classList.toggle('narrow', narrow);
  root.classList.toggle('has-menu', menu);
  root.classList.toggle('embedded', embedded);
  document.dispatchEvent(new Event('frame'));
  for (const [side, value] of Object.entries(panel?.safeAreaInsets || {})) root.style.setProperty('--safe-' + side, value || '0px');
}

export function connectPanel(onPath) {
  layout();
  phone.addEventListener('change', layout);
  if (!embedded) return;
  addEventListener('message', e => {
    if (e.source !== window.parent || e.data?.type !== 'home-assistant/properties') return;
    const old = panelPath();
    panel = e.data;
    layout();
    if (panelPath() !== old) onPath(panelPath());
  });
  subscribe();
}

system.addEventListener('change', () => applyTheme());
if (app) {
  new MutationObserver(() => applyTheme()).observe(haRoot, { attributes: true, attributeFilter: ['style', 'class'] });
  loadFont();
}
applyTheme();

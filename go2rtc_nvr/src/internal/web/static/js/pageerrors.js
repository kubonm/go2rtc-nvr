// Errors of this program are told to the NVR while access for debugging is allowed, so that
// whoever looks for a mistake sees them, too. Nothing is sent at any other time.
import { api } from './util.js';
import { state } from './state.js';

const MOST = 20; // until the page is loaded again
let left = MOST;

export function watchErrors() {
  addEventListener('error', e => tell(e.message, e.error?.stack || `${e.filename}:${e.lineno}:${e.colno}`));
  addEventListener('unhandledrejection', e => tell(String(e.reason?.message || e.reason), e.reason?.stack));
}

function tell(text, where = '') {
  if (!state.me?.debugging || !text || left <= 0) return;
  left--;
  // The address of the page says where the NVR is, and in Home Assistant who is signed in.
  const place = String(where).replace(/\w+:\/\/[^\s)]*\/([^/\s):]*)/g, '$1');
  api.post('api/page-errors', {
    text: text.slice(0, 160), where: place.slice(0, 600), view: location.hash.slice(1).split('/')[0].slice(0, 20),
    browser: navigator.userAgent.match(/(Firefox|Edg|Chrome|Safari)\/\d+/)?.[0] || '', window: `${innerWidth}x${innerHeight}`,
  }).catch(() => {});
}

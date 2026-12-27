// The page as an app on the phone or computer, for an NVR that runs without Home
// Assistant. Inside of it the app of Home Assistant does the same.
import { h } from './util.js';
import { embedded } from './ha.js';
import { t } from './i18n.js';

const running = matchMedia('(display-mode: standalone)').matches || navigator.standalone === true;
const apple = /iPhone|iPad/.test(navigator.userAgent) || (/Macintosh/.test(navigator.userAgent) && navigator.maxTouchPoints > 1);
let offer = null; // the question of the browser, kept until somebody wants it
let done = false;
const box = h('div', { class: 'setting' });

addEventListener('beforeinstallprompt', e => { e.preventDefault(); offer = e; draw(); });
addEventListener('appinstalled', () => { offer = null; done = true; draw(); });

if (!embedded && isSecureContext) navigator.serviceWorker?.register('sw.js').catch(() => {});

async function install() {
  const question = offer;
  offer = null; // it can be asked only once
  question.prompt();
  await question.userChoice;
  draw();
}

function draw() {
  const hint = done ? 'app_done' : offer ? 'app_hint' : apple ? 'app_apple' : !isSecureContext ? 'app_https' : 'app_menu';
  box.replaceChildren(h('span', {}, t('app_title'), h('small', {}, t(hint))),
    offer ? h('button', { type: 'button', class: 'btn tonal', onclick: install }, t('app_install')) : '');
  return box;
}

/** A row for the settings: a button, or how to do it by hand. */
export const installRow = () => (embedded || running ? null : draw());

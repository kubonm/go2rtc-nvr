// A short vibration for the finger, so gentle that it is hardly noticed, and only
// where something happens outside of the page: turning, talking, recording, a
// photo, deleting. On Android the browser makes it, in the app of Home Assistant
// too: those of the app are all as strong as a key press. An iPhone has only the
// ones of the app.
import { hass, haWindow } from './ha.js';
import { pref } from './util.js';

const MS = 3;

const inApp = () => { try { return !!hass()?.auth?.external; } catch { return false; } };
const byBrowser = () => 'vibrate' in navigator && matchMedia('(any-pointer: coarse)').matches;

/** Whether this device can vibrate at all. */
export const canBuzz = () => byBrowser() || inApp();
export const buzzing = () => pref.get('haptic', true);

export function buzz() {
  if (!buzzing()) return;
  try {
    if (byBrowser()) navigator.vibrate(MS);
    else if (inApp()) haWindow().dispatchEvent(new (haWindow().CustomEvent)('haptic', { detail: 'selection' })); // data/haptics.ts there
  } catch { /* only a comfort */ }
}

// What is new, shown once on every device after an update.
import { h, pref } from './util.js';
import { lang, t } from './i18n.js';
import { can, state } from './state.js';
import { openDialog } from './dialogs.js';

// The newest first. A third item says who can use it.
const NEWS = {
  '2.5.0': [
    ['<b>State of the camera</b>: when there is no picture or sound, it says whether the fault is in the camera, go2rtc, the NVR or the way to your device. ⋮ of a camera.', '<b>Stav kamery</b>: keď nejde obraz či zvuk, povie, či je chyba v kamere, v go2rtc, v NVR alebo cestou do vášho zariadenia. ⋮ pri kamere.', 'admin'],
    ['<b>Tidier settings</b>: they fit on one screen, every part opens with a tap and tells its state even when closed.', '<b>Prehľadnejšie nastavenia</b>: vojdú sa na jednu obrazovku, každá časť sa otvorí ťuknutím a svoj stav povie aj zavretá.', 'admin'],
    ['<b>Shorter menus</b>: the menu of a camera has only what you need. Open the camera for the rest.', '<b>Kratšie menu</b>: pri kamere je len to potrebné. Ostatné nájdete po jej otvorení.'],
  ],
  '2.4.0': [
    ['<b>Bin</b>: deleted recordings can be brought back for 24 hours, in Events → ⋮ → Bin.', '<b>Kôš</b>: zmazané záznamy sa dajú vrátiť ešte 24 hodín, v Udalostiach → ⋮ → Kôš.'],
    ['<b>Hold a picture</b> in Events, or leave the mouse on it, and the clip plays right there.', '<b>Podržte obrázok</b> v Udalostiach, alebo na ňom nechajte myš, a klip sa prehrá priamo tam.'],
    ['<b>Swipe</b> over the live picture to get to the next camera.', '<b>Potiahnutím</b> po živom obraze prejdete na ďalšiu kameru.'],
    ['<b>Follow motion</b> for a tablet on the wall: the camera with motion gets large by itself. Live → ⋮.', '<b>Sledovať pohyb</b> pre tablet na stene: kamera s pohybom sa sama zväčší. Naživo → ⋮.'],
    ['<b>Timelapse as a video</b>: the arrow at the top of the timelapse saves it as a file.', '<b>Časozber ako video</b>: šípka hore v časozbere ho uloží ako súbor.'],
    ['<b>Tapo cameras</b>: privacy mode, night vision, light and siren in the ⋮ menu of the camera.', '<b>Tapo kamery</b>: súkromný režim, nočné videnie, svetlo a siréna v menu ⋮ pri kamere.', 'control'],
    ['<b>How long the disk lasts</b> and which camera takes the most: Settings → Storage.', '<b>Na koľko dní vystačí disk</b> a ktorá kamera zaberá najviac: Nastavenia → Úložisko.', 'admin'],
    ['<b>Backup of settings</b> into a file and back: Settings.', '<b>Záloha nastavení</b> do súboru a späť: Nastavenia.', 'admin'],
  ],
};

// Before this page stores anything itself.
const returning = Object.keys(localStorage).some(key => key.startsWith('nvr.'));

const order = version => version.split('.').reduce((n, part) => n * 1000 + Number(part), 0);

const list = version => h('ul', { class: 'news' }, NEWS[version].filter(([, , who]) => !who || (who === 'admin' ? state.me.admin : can(who)))
  .map(item => h('li', { innerHTML: item[lang() === 'sk' ? 1 : 0] })));

export const openNews = () => {
  const [version] = Object.keys(NEWS);
  openDialog({ title: t('news'), subtitle: `NVR (go2rtc) ${version}`, body: list(version) });
};

/** Shows what was added since the last visit. A new device has nothing to catch up on. */
export function showNews() {
  const now = state.health?.version || '';
  if (!/^\d+\.\d+\.\d+$/.test(now)) return;
  const seen = pref.get('news', '') || (returning ? '2.3.1' : now);
  pref.set('news', now);
  const [version] = Object.keys(NEWS);
  if (order(version) > order(seen) && order(version) <= order(now) && !document.querySelector('dialog[open]')) openNews();
}

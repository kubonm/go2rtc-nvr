// What is new, shown once on every device after an update.
import { h, pref } from './util.js';
import { lang, own, t } from './i18n.js';
import { can, state } from './state.js';
import { openDialog } from './dialogs.js';

// The newest first. A third item says who can use it.
const NEWS = {
  '2.14.0': [
    ['<b>Hold the picture</b> of a recording and it plays twice as fast. <b>Move it aside</b> and you go through time, also from clip to clip.', '<b>Podržte obraz</b> záznamu a pôjde dvojnásobne rýchlo. <b>Potiahnite po ňom</b> do strany a posuniete sa v čase, aj cez viac klipov.', 'view'],
    ['<b>Fast playback waits less</b> when you are away from home, and there is a new speed 1.5×.', '<b>Rýchle prehrávanie menej čaká</b>, keď ste mimo domu, a pribudla rýchlosť 1,5×.', 'view'],
    ['<b>Every camera has its colour</b> on the timeline and in the lists. Change it in the settings of the camera.', '<b>Každá kamera má svoju farbu</b> na časovej osi aj v zoznamoch. Zmeníte ju v nastaveniach kamery.', 'view'],
    ['<b>Keep only a section</b> of a long clip: ⋮ → Export from – to → Keep in the NVR for good.', '<b>Nechajte si iba výsek</b> dlhého klipu: ⋮ → Exportovať od – do → Natrvalo nechať v NVR.', 'control'],
    ['<b>Month in one picture</b>: a calendar with a picture of every day. At the bottom of the timelapse window.', '<b>Mesiac na obrázku</b>: kalendár s obrázkom z každého dňa. Dole v okne časozberu.', 'view'],
  ],
  '2.13.0': [
    ['<b>Swiping works in Live, too</b>: a clip in the list next to the live picture goes to the left to be deleted, to the right to be locked. On a phone.', '<b>Potiahnutie funguje aj v Naživo</b>: klip v zozname pri živom obraze doľava zmažete, doprava zamknete. V telefóne.', 'control'],
  ],
  '2.12.0': [
    ['<b>Swipe a picture in Events</b> to the left to delete it, to the right to lock it, on a phone.', '<b>Potiahnite obrázok v Udalostiach</b> doľava a zmaže sa, doprava a zamkne sa. V telefóne.', 'control'],
    ['<b>Then and now</b>: two pictures of a camera over each other and an edge that you move. At the bottom of the timelapse window.', '<b>Kedysi a teraz</b>: dva obrázky kamery na sebe a hranica, ktorú posúvate. Dole v okne časozberu.', 'view'],
    ['<b>New</b> events are the same on all your devices: what you have seen on the phone is not new on the computer.', '<b>Nové</b> udalosti sú na všetkých vašich zariadeniach rovnaké: čo uvidíte v telefóne, nie je nové ani na počítači.', 'view'],
    ['<b>An event of several clips</b> has the picture of the one with the largest motion.', '<b>Udalosť z viacerých klipov</b> má obrázok toho s najväčším pohybom.', 'view'],
  ],
  '2.11.0': [
    ['<b>Swipe a clip in the list</b> to the left to delete it, to the right to lock it, on a phone.', '<b>Potiahnite klip v zozname</b> doľava a zmaže sa, doprava a zamkne sa. V telefóne.', 'control'],
    ['<b>Hold a clip</b> and move on to choose several at once.', '<b>Podržte klip</b> a ťahajte ďalej, vyberiete viac naraz.', 'control'],
    ['<b>Better picture of a clip</b>: the one on which the most can be seen.', '<b>Lepší náhľad klipu</b>: vyberie sa obrázok, na ktorom je toho najviac vidieť.', 'view'],
  ],
  '2.10.0': [
    ['<b>Frame by frame</b>: pause a recording and find the clearest picture with the arrows in it.', '<b>Po jednom obrázku</b>: pozastavte záznam a šípkami v obraze nájdite najostrejší záber.', 'view'],
    ['<b>Pull a window down</b> to close it, on a phone.', '<b>Okno zavriete potiahnutím nadol</b>, v telefóne.'],
    ['<b>Smooth transitions</b> in the timelapse: More options in its window.', '<b>Plynulé prechody</b> v časozbere: Ďalšie možnosti v jeho okne.', 'view'],
  ],
  '2.9.1': [
    ['<b>The Back button works</b>: it closes a window, a menu, the full screen or a large camera, one after another.', '<b>Tlačidlo Späť funguje</b>: postupne zavrie okno, ponuku, celú obrazovku aj veľkú kameru.'],
    ['<b>Finished timelapses</b>: the fast ones of all cameras in one list, ⋮ at the top.', '<b>Dokončené časozbery</b>: rýchle časozbery všetkých kamier v jednom zozname, ⋮ hore.', 'view'],
  ],
  '2.9.0': [
    ['<b>Go to a time</b>: in Playback tap the time under the picture and type, for example, yesterday 14:35.', '<b>Prejsť na čas</b>: v Záznamoch ťuknite na čas pod obrazom a napíšte napríklad včera 14:35.', 'view'],
    ['<b>Fast timelapse for later</b>: plan it for the next sunrise, for example.', '<b>Rýchly časozber na neskôr</b>: naplánujte ho napríklad na zajtrajší východ slnka.', 'control'],
    ['<b>The microphone shows that it hears you</b>: the ring around the button grows with your voice.', '<b>Mikrofón ukazuje, že vás počuje</b>: krúžok okolo tlačidla rastie s vaším hlasom.', 'control'],
  ],
  '2.8.0': [
    ['<b>Fast timelapse</b> of a storm or building work: a picture every few seconds for some hours, it ends by itself. ⋮ → Timelapse → Fast timelapse.', '<b>Rýchly časozber</b> búrky alebo stavby: obrázok každých pár sekúnd na niekoľko hodín, skončí sa sám. ⋮ → Časozber → Rýchly časozber.', 'control'],
    ['<b>Timelapse without dark pictures</b>: those on which nothing can be seen are left out by themselves.', '<b>Časozber bez tmavých záberov</b>: tie, na ktorých nič nevidno, sa vynechajú samé.', 'view'],
    ['<b>Czech and German</b>: Settings → Appearance → Language.', '<b>Čeština a nemčina</b>: Nastavenia → Vzhľad → Jazyk.'],
  ],
  '2.7.1': [
    ['<b>Only your cameras</b> are in the app. Others that go2rtc offers wait in Settings → Cameras → Not added.', '<b>Iba vaše kamery</b> sú v aplikácii. Ostatné, ktoré ponúka go2rtc, čakajú v Nastavenia → Kamery → Nepridané.', 'admin'],
    ['<b>Recordings without sound</b>, for all cameras or a single one. The live view keeps the sound.', '<b>Nahrávanie bez zvuku</b> pre všetky kamery alebo len jednu. Naživo zvuk ostáva.', 'admin'],
    ['<b>Timelapse every 15 or 30 minutes</b>: Settings → Timelapse.', '<b>Časozber po 15 alebo 30 minútach</b>: Nastavenia → Časozber.', 'admin'],
  ],
  '2.7.0': [
    ['<b>Export exactly from – to</b>: ⋮ → Export from – to in Playback. You see the picture of both ends and get one file in one piece.', '<b>Export presne od – do</b>: ⋮ → Exportovať od – do v Záznamoch. Vidíte obraz oboch koncov a dostanete jeden súbor v kuse.', 'view'],
    ['<b>Timelapse your way</b>: any period, hours, days and speed, one camera or all of them.', '<b>Časozber podľa vás</b>: ľubovoľné obdobie, hodiny, dni aj rýchlosť, jedna kamera alebo všetky.'],
    ['<b>Timelapse as a GIF</b>, a video or a picture: the arrow at the top of the timelapse.', '<b>Časozber ako GIF</b>, video alebo obrázok: šípka hore v časozbere.'],
  ],
  '2.6.0': [
    ['<b>More picture on a phone</b>: the day of the recordings is in the header and the arrows that turn a camera are below the picture.', '<b>Viac obrazu na telefóne</b>: deň záznamov je v hlavičke a šípky na otáčanie kamery sú pod obrazom.'],
    ['<b>All or one camera</b> in Playback with one tap. More of them: ⋮ at the top → Choose cameras.', '<b>Všetky alebo jedna kamera</b> v Záznamoch jedným ťuknutím. Viac kamier: ⋮ hore → Vybrať kamery.', 'view'],
    ['<b>Lists scroll with the page</b> on a phone. A tap on the open tab goes back to the top.', '<b>Zoznamy sa posúvajú so stránkou</b> na telefóne. Ťuknutie na otvorenú kartu vás vráti hore.'],
    ['<b>Errors in plain words</b> on the picture. A tap on them opens the state of the camera.', '<b>Zrozumiteľné chyby</b> na obraze. Ťuknutím na ne otvoríte stav kamery.', 'admin'],
  ],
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

const list = version => h('ul', { class: 'news' }, NEWS[version].map(([en, sk, who], i) => (!who || (who === 'admin' ? state.me.admin : can(who)))
  && h('li', { innerHTML: own('news')[version]?.[i] ?? (lang() === 'sk' ? sk : en) })));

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

// What is new, shown once on every device after an update.
import { h, pref } from './util.js';
import { lang, own, t } from './i18n.js';
import { can, state } from './state.js';
import { openDialog } from './dialogs.js';

// The newest first. A third item says who can use it.
const NEWS = {
  '2.36.0': [
    ['<b>Timelapse of clips:</b> Playback → ⋮ puts together what was recorded on motion, for example birds on a balcony.', '<b>Časozber z klipov:</b> Záznamy → ⋮ poskladá, čo sa nahralo pri pohybe, napríklad vtáky na balkóne.'],
    ['<b>After changing the camera</b>, Playback plays its latest recording at once.', '<b>Po prepnutí kamery</b> sa v Záznamoch hneď prehrá jej posledný záznam.'],
  ],
  '2.35.0': [
    ['<b>Several cameras together play smoothly,</b> also when one of them has a shorter video or a bad connection.', '<b>Viac kamier naraz hrá plynulo,</b> aj keď má jedna z nich kratšie video alebo zlé pripojenie.'],
    ['<b>Colours of cameras</b> are now in one place: Settings → Cameras → Colours of cameras. Any colour can be chosen.', '<b>Farby kamier</b> sú na jednom mieste: Nastavenia → Kamery → Farby kamier. Vybrať možno akúkoľvek farbu.', 'admin'],
  ],
  '2.34.0': [
    ['<b>Recordings follow each other smoothly.</b> The next one is loaded ahead at every speed, so a connection that falters is not seen.', '<b>Záznamy na seba plynulo nadväzujú.</b> Ďalší sa načíta vopred pri každej rýchlosti, takže výpadok pripojenia na chvíľu nevidno.'],
  ],
  '2.33.0': [
    ['<b>The guide explains more:</b> wrong marks, missing snapshots and a disk that something else fills. The documentation now has all settings of recording.', '<b>Návod vysvetľuje viac:</b> zlé značky, chýbajúce snímky a disk, ktorý plní niečo iné. V dokumentácii pribudli všetky nastavenia nahrávania.', 'admin'],
  ],
  '2.32.0': [
    ['<b>Older clips are recognized much faster</b> on a fast computer, a weak one still takes its time.', '<b>Staršie klipy rozpozná oveľa rýchlejšie</b> na rýchlom počítači, slabý naďalej šetrí.', 'admin'],
  ],
  '2.31.0': [
    ['<b>State of the camera</b> shows the codec of the sound with go2rtc 1.11, too.', '<b>Stav kamery</b> ukazuje kodek zvuku aj s go2rtc 1.11.', 'admin'],
  ],
  '2.30.0': [
    ['<b>A parked vehicle no longer marks clip after clip</b>, and the time since when it stands there is right.', '<b>Zaparkované vozidlo už neoznačuje jeden klip za druhým</b> a čas, odkedy tam stojí, sedí.', 'admin'],
    ['<b>State of the camera</b> tells correctly whether there is sound and who takes the stream.', '<b>Stav kamery</b> správne povie, či je tam zvuk a kto stream odoberá.', 'admin'],
  ],
  '2.29.0': [
    ['<b>People right at the camera are recognized</b>, and many more cats in the dark.', '<b>Spozná aj ľudí tesne pri kamere</b> a oveľa viac mačiek v tme.', 'admin'],
    ['<b>A cat from behind is a person less often.</b> Every camera learns whether it mostly sees animals.', '<b>Mačka odzadu je menej často osobou.</b> Každá kamera sa učí, či vidí hlavne zvieratá.', 'admin'],
  ],
  '2.28.0': [
    ['<b>Many more animals are recognized in the dark.</b> What is hard to tell counts when it is the thing that moved.', '<b>V tme spozná oveľa viac zvierat.</b> Čo sa ťažko rozoznáva, sa ráta vtedy, keď sa pohlo práve to.', 'admin'],
    ['<b>Access for debugging</b> is a normal card in Settings with a button.', '<b>Prístup pre ladenie</b> je normálna karta v Nastaveniach s tlačidlom.', 'admin'],
  ],
  '2.27.0': [
    ['<b>The app opens almost twice as fast</b> and playing costs a phone much less.', '<b>Appka sa otvára takmer dvakrát rýchlejšie</b> a prehrávanie telefón zaťaží oveľa menej.'],
    ['<b>Less load for the NVR:</b> a quick start with many recordings and less memory.', '<b>Menej záťaže pre NVR:</b> rýchly štart aj s množstvom nahrávok a menej pamäte.', 'admin'],
  ],
  '2.26.0': [
    ['<b>An AI assistant can help with debugging.</b> The access for debugging is now also an MCP server, which only reads.', '<b>Pri hľadaní chýb pomôže AI asistent.</b> Prístup pre ladenie je teraz aj MCP server, ktorý iba číta.', 'admin'],
  ],
  '2.25.0': [
    ['<b>Cats are taken for people less often</b>, and a chair that looks like somebody counts only when something moved there.', '<b>Mačka sa menej často označí ako osoba</b> a stolička, ktorá sa na niekoho podobá, sa ráta iba vtedy, keď sa na nej niečo pohlo.', 'admin'],
    ['<b>The arrows for single frames</b> work on every phone and show the exact time.', '<b>Šípky po jednom obrázku</b> fungujú na každom telefóne a ukážu presný čas.', 'view'],
    ['<b>Cameras are told apart by a very light background</b> instead of dots.', '<b>Kamery rozlišuje veľmi jemné podfarbenie</b> namiesto bodiek.', 'view'],
    ['<b>Access for debugging</b> appears after three taps on the version in Settings and lets one computer read clips and what was recognized when something is wrong.', '<b>Prístup pre ladenie</b> sa ukáže po troch ťuknutiach na verziu v Nastaveniach a dovolí jednému počítaču čítať klipy a čo sa rozpoznalo, keď je niečo zle.', 'admin'],
  ],
  '2.24.0': [
    ['<b>Recordings show the last 24 hours</b>, so the evening does not disappear at midnight.', '<b>Záznamy ukazujú posledných 24 hodín</b>, takže večer po polnoci nezmizne.', 'view'],
  ],
  '2.23.0': [
    ['<b>The history does not load again and again</b> and playback does not stop because of it.', '<b>História sa nenačítava stále dokola</b> a prehrávanie sa pre ňu nezastaví.', 'view'],
  ],
  '2.22.0': [
    ['<b>Recognition is wrong much less often</b> and does not take a person for a vehicle. It looks once more from close up at what it is not sure about.', '<b>Rozpoznávanie sa mýli oveľa menej</b> a nepovie na osobu, že je vozidlo. Na čo si nie je isté, to si pozrie ešte raz zblízka.', 'admin'],
  ],
  '2.21.0': [
    ['<b>Vehicles by colour</b>: choose Vehicle in the filter and the colours appear next to it.', '<b>Vozidlá podľa farby</b>: vo filtri zvoľte Vozidlo a vedľa sa ukážu farby.', 'view'],
    ['<b>This is not a person</b> in the menu of a clip corrects a wrong mark, also in similar clips.', '<b>Toto nie je osoba</b> v ponuke klipu opraví zlú značku, aj v podobných klipoch.', 'control'],
    ['<b>Recognition learns by itself</b> what always looks the same and is nobody.', '<b>Rozpoznávanie sa samo učí</b>, čo vyzerá stále rovnako a nikto to nie je.', 'admin'],
  ],
  '2.20.0': [
    ['<b>Settings are live.</b> The processor, memory, clips and disk change in front of you.', '<b>Nastavenia sú naživo.</b> Procesor, pamäť, klipy aj disk sa menia priamo pred vami.', 'admin'],
  ],
  '2.19.0': [
    ['<b>Recognition does not hurry</b> with older clips. It takes about a tenth of a core instead of a whole one.', '<b>Rozpoznávanie sa pri starších klipoch neponáhľa</b>. Namiesto celého jadra berie asi desatinu.', 'admin'],
  ],
  '2.18.0': [
    ['<b>No more error 401</b> after a return to the app. The NVR waits until Home Assistant lets it in again and stays where you were.', '<b>Koniec chyby 401</b> po návrate do appky. NVR počká, kým ho Home Assistant znova pustí, a ostane tam, kde ste boli.'],
    ['<b>Settings show the load of the processor</b> at the very bottom, of the NVR alone.', '<b>Nastavenia ukazujú vyťaženie procesora</b> úplne dole, iba samotným NVR.', 'admin'],
  ],
  '2.17.0': [
    ['<b>The timeline has the colours of the cameras</b>, and so does Live. What a clip shows is an icon: a person, a vehicle, an animal or motion.', '<b>Časová os má farby kamier</b> a rovnako aj Naživo. Čo je na klipe, ukáže ikona: osoba, vozidlo, zviera alebo pohyb.', 'view'],
    ['<b>Recognition sees much more</b>, above all people far away. After the update it looks at the clips of the last day again.', '<b>Rozpoznávanie vidí oveľa viac</b>, hlavne ľudí v diaľke. Po aktualizácii sa znova pozrie na klipy za posledný deň.', 'admin'],
  ],
  '2.16.0': [
    ['<b>Recognition</b> tells whether a clip shows a person, an animal or a vehicle and its colour, with a filter for each. It is off, turn it on in Settings → Recognition.', '<b>Rozpoznávanie</b> povie, či je na klipe osoba, zviera alebo vozidlo a akej je farby, a dá sa podľa toho filtrovať. Je vypnuté, zapnete ho v Nastaveniach → Rozpoznávanie.', 'admin'],
    ['<b>A parked vehicle</b> is shown with the live picture, with the time since when it stands there. It does not mark clips again and again.', '<b>Zaparkované vozidlo</b> vidíte pri živom obraze aj s časom, odkedy tam stojí. Klipy kvôli nemu značku nedostávajú.', 'view'],
    ['<b>Messages only about people</b>, vehicles or animals can be chosen in Settings → Notifications.', '<b>Upozornenia iba na osoby</b>, vozidlá alebo zvieratá si zvolíte v Nastaveniach → Upozornenia.', 'admin'],
    ['<b>Explanations</b> are now below every setting of recording and cameras.', '<b>Vysvetlivky</b> sú teraz pri každej voľbe nahrávania aj kamery.', 'admin'],
  ],
  '2.15.0': [
    ['<b>A click on an event</b> opens just its camera, whatever was shown before.', '<b>Kliknutie na udalosť</b> otvorí iba jej kameru, nech ste predtým pozerali čokoľvek.', 'view'],
    ['<b>The button at the top of Playback</b> is there only when it leads somewhere. When new clips come, it says how many and plays them from the first one.', '<b>Tlačidlo hore v Záznamoch</b> vidíte, iba keď má kam viesť. Keď pribudnú klipy, povie koľko a pustí ich od prvého.', 'view'],
  ],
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

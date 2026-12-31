// What is new, shown once on every device after an update.
import { h, pref } from './util.js';
import { lang, own, t } from './i18n.js';
import { can, state } from './state.js';
import { openDialog } from './dialogs.js';

// The newest first. A third item says who can use it.
const NEWS = {
  '2.61.0': [
    ['<b>The number at Events</b> counts events in which something was recognized, not every clip.', '<b>Číslo pri Udalostiach</b> počíta udalosti, v ktorých sa niečo rozpoznalo, a nie každý klip.'],
    ['<b>A cat at the edge of the picture</b> is taken for a person less often.', '<b>Mačka na kraji obrazu</b> sa menej často označí ako osoba.'],
  ],
  '2.60.0': [
    ['<b>All cameras are seen at once again.</b> In some sizes of the window one of them slipped into the next row and left a hole.', '<b>Všetky kamery sú zase vidieť naraz.</b> Pri niektorých veľkostiach okna jedna z nich skočila do ďalšieho riadku a ostala po nej diera.'],
  ],
  '2.59.0': [
    ['<b>Fewer clips without a mark.</b> When no picture of a clip shows anybody, the NVR looks into its video, too. Until now it did that only with clips of Tapo cameras.', '<b>Menej klipov bez značky.</b> Keď na obrázkoch z klipu nikto nie je, NVR sa pozrie aj do videa. Doteraz to robilo iba pri klipoch z Tapo kamier.'],
    ['<b>Restoring an older backup</b> no longer turns off settings that did not exist when it was made.', '<b>Obnova staršej zálohy</b> už nevypne nastavenia, ktoré vtedy ešte neboli.', 'admin'],
  ],
  '2.58.0': [
    ['<b>Somebody who bends down is no animal any more</b> in clips of Tapo cameras: after an animal the NVR also looks whether a person is seen later.', '<b>Zohnutý človek už nie je zviera</b> v klipoch z Tapo kamier: po náleze zvieraťa sa NVR pozrie, či o chvíľu nevidno človeka.'],
    ['<b>Thumbnails of Tapo clips show who came,</b> not the empty place before that.', '<b>Náhľady Tapo klipov ukazujú, kto prišiel,</b> nie prázdne miesto predtým.'],
  ],
  '2.57.0': [
    ['<b>Clips of Tapo cameras are recognized much better.</b> When the thumbnail shows nobody, the NVR also looks inside of the clip. You can turn that off in Settings → Recognition.', '<b>Klipy z Tapo kamier sa rozpoznávajú oveľa lepšie.</b> Keď na náhľade nikto nie je, NVR sa pozrie aj dovnútra klipu. Dá sa to vypnúť v Nastaveniach → Rozpoznávanie.'],
    ['<b>Fewer missed cats:</b> when nothing is found, the place that moved is looked at from close up.', '<b>Menej prehliadnutých mačiek:</b> keď sa nič nenájde, miesto pohybu sa pozrie ešte raz zblízka.'],
    ['<b>Better thumbnails.</b> The thumbnail is the picture in which somebody is seen best, not the first one.', '<b>Lepšie náhľady.</b> Náhľadom je snímka, na ktorej je niekoho vidieť najlepšie, nie prvá v poradí.'],
  ],
  '2.56.0': [
    ['<b>Fewer needless clips.</b> A camera that turns night vision on or off starts no clip any more, and motion that comes back soon continues the same clip.', '<b>Menej zbytočných klipov.</b> Prepnutie kamery na nočné videnie a späť už klip nezačne a keď sa pohyb o chvíľu vráti, pokračuje ten istý klip.'],
    ['<b>Clips in which nothing is recognized are shorter</b> and take less space. You can turn that off in Settings → Recognition.', '<b>Klipy, na ktorých sa nič nerozpozná, sú kratšie</b> a zaberú menej miesta. Dá sa to vypnúť v Nastaveniach → Rozpoznávanie.'],
    ['<b>Suggested settings</b> in the menu of a camera now also learn from clips in which nothing was recognized.', '<b>Návrhy nastavení</b> v ponuke kamery sa učia aj z klipov, na ktorých sa nič nerozpoznalo.', 'admin'],
  ],
  '2.55.0': [
    ['<b>Recognition misses less.</b> When the thumbnail shows nobody, it looks at other moments of the clip too, and the one that shows somebody becomes the thumbnail.', '<b>Rozpoznávanie menej prehliadne.</b> Keď na náhľade nikto nie je, pozrie aj iné okamihy klipu a náhľadom sa stane ten, na ktorom niekoho vidno.'],
    ['<b>Add a missing mark</b> in the menu of a clip when somebody was missed. Statistics also have a list of learned mistakes with a picture.', '<b>Doplniť chýbajúcu značku</b> v ponuke klipu, keď sa niekto prehliadol. V Štatistikách je aj zoznam naučených omylov s obrázkom.'],
    ['<b>A change of light alone</b>, such as the sun or a lamp, starts no clip any more. Where light matters, turn it on in Settings → Recording and motion.', '<b>Samotná zmena svetla</b>, napríklad slnko alebo lampa, už nezačne klip. Kde na svetle záleží, zapnite ju v Nastaveniach → Nahrávanie a pohyb.'],
  ],
  '2.54.0': [
    ['<b>Statistics of learning</b> in Settings → Recognition: how many marks were wrong, by day and camera, and what the NVR has learned from that.', '<b>Štatistiky učenia</b> v Nastaveniach → Rozpoznávanie: koľko značiek bolo zlých podľa dní a kamier a čo sa z toho NVR naučilo.'],
    ['The menu of a clip can say <b>This is an animal, not a person</b>, so the clip gets the right mark and the next one, too.', 'V ponuke klipu je aj <b>Toto je zviera, nie osoba</b>, takže klip dostane správnu značku a ďalší podobný tiež.'],
  ],
  '2.53.0': [
    ['<b>Access for debugging</b> helps to find more: an allowed AI assistant also sees other moments of a clip, storage, exports, the log and errors of the page.', '<b>Prístup pre ladenie</b> pomôže nájsť viac: povolený AI asistent vidí aj iné okamihy klipu, úložisko, exporty, denník a chyby stránky.'],
    ['It can also <b>correct a wrong mark</b>, such as a chair taken for a person. You can turn that off, and it is in the history.', 'Vie tiež <b>opraviť zlú značku</b>, napríklad stoličku označenú ako osobu. Dá sa to vypnúť a je to v histórii.'],
  ],
  '2.52.0': [
    ['<b>Without Home Assistant</b>: https with a certificate from Let’s Encrypt that the NVR gets and renews by itself, or with your own. The README tells how.', '<b>Bez Home Assistanta</b>: https s certifikátom od Let’s Encrypt, ktorý si NVR samo vybaví aj obnoví, alebo s vlastným. Postup je v README.'],
    ['<b>Codes from the phone</b> as a second step of the sign-in outside of Home Assistant: Settings → Your account.', '<b>Kód z mobilu</b> ako druhý krok prihlásenia mimo Home Assistanta: Nastavenia → Váš účet.'],
  ],
  '2.51.0': [
    ['<b>Exports with sound</b>: a joined video at 0.5× to 2× has the sound of one camera or of all together.', '<b>Export so zvukom</b>: spoločné video 0,5× až 2× má zvuk jednej kamery alebo všetkých spolu.'],
    ['<b>Slow motion</b> at 0.5× and 0.25×, and also 1× and 2×. The player can do 0.25×, too.', '<b>Spomalené video</b> 0,5× a 0,25×, a tiež 1× a 2×. Prehrávač vie po novom aj 0,25×.'],
    ['<b>Cut-out and covering</b>: the frame in the corner of the preview cuts out a part of the picture, or covers a face or a window of a neighbour.', '<b>Výrez a zakrytie</b>: rámik v rohu ukážky vyreže časť obrazu alebo zakryje tvár či okno suseda.'],
  ],
  '2.50.0': [
    ['<b>Search for everything</b>: the magnifier at the top finds cameras, days, “person yesterday”, “14:30”, settings, exports and the guide.', '<b>Hľadanie vo všetkom</b>: lupa hore nájde kamery, dni, „osoba včera“, „14:30“, nastavenia, exporty aj návod.'],
    ['<b>A right click</b> on a camera, a clip, the timeline or an export opens its menu.', '<b>Pravé tlačidlo myši</b> na kamere, klipe, časovej osi alebo exporte otvorí ponuku.'],
    ['<b>More room for the cameras</b>: they fill the window without holes, and the small arrow beside them hides the panel.', '<b>Viac miesta pre kamery</b>: vyplnia okno bez dier a malá šípka vedľa nich skryje bočné okno.'],
    ['<b>The section for an export</b> moves as a whole when you drag its middle. A single clip goes to Exports with one tap in its menu.', '<b>Úsek na export</b> posuniete celý, keď ho chytíte za stred. Jeden klip dáte do Exportov jedným ťuknutím z jeho ponuky.'],
  ],
  '2.49.0': [
    ['<b>Originals go to Exports, too</b>: choose a section and tap To Exports. Play it there and download it later.', '<b>Do Exportov ide aj originál</b>: vyberte úsek a ťuknite na Do Exportov. Prehráte ho tam a stiahnete neskôr.'],
    ['<b>Exports can be renamed</b> in their ⋮ menu.', '<b>Exporty sa dajú premenovať</b> v ich menu ⋮.'],
  ],
  '2.48.0': [
    ['<b>Exports play right in the NVR</b>, and each one has a picture. You no longer have to download them first.', '<b>Exporty sa prehrajú priamo v NVR</b> a každý má náhľad. Už ich netreba najprv sťahovať.'],
    ['<b>Drag the edge of the panel</b> next to the cameras to make it wider or narrower. A double click makes it automatic again.', '<b>Potiahnite okraj bočného okna</b> vedľa kamier a zmeníte jeho šírku. Dvojklik ju vráti na automatickú.'],
  ],
  '2.47.0': [
    ['<b>The NVR makes sped-up videos and GIFs</b> by itself, much faster than a phone. You can close the app meanwhile.', '<b>Zrýchlené videá a GIF-y vyrába samo NVR</b>, oveľa rýchlejšie ako telefón. Appku môžete medzitým zavrieť.'],
    ['<b>Gentle animations</b> in the whole app. You can turn them off in Settings → Appearance.', '<b>Jemné animácie</b> v celej appke. Vypnúť sa dajú v Nastavenia → Vzhľad.'],
  ],
  '2.46.0': [
    ['<b>Export right on the timeline</b>, like in an editor of videos: drag both ends of the section, and the settings are beside it.', '<b>Export priamo na časovej osi</b>, ako v strihovom programe: potiahnite oba konce úseku, nastavenia sú hneď vedľa.'],
    ['<b>Videos and GIFs are made in the background</b> and wait for you in the new folder <b>Exports</b> (⋮ in Playback).', '<b>Videá a GIF-y vznikajú na pozadí</b> a čakajú na vás v novom priečinku <b>Exporty</b> (⋮ v Záznamoch).'],
  ],
  '2.45.0': [
    ['<b>Choose several cameras in Playback</b> and export just these, all files at once.', '<b>V Záznamoch vyberiete viac kamier</b> a exportujete práve tie, všetky súbory naraz.'],
    ['<b>A GIF or a sped-up video of any section</b>, with the cameras side by side or below each other in the order you like.', '<b>GIF alebo zrýchlené video z ľubovoľného úseku</b>, kamery vedľa seba alebo pod sebou v poradí, aké chcete.'],
  ],
  '2.44.0': [
    ['<b>Fast playback no longer freezes and then jumps</b> when the computer cannot keep up with several cameras.', '<b>Rýchle prehrávanie už nezamŕza a neodskakuje</b>, keď počítač nestíha viac kamier naraz.'],
  ],
  '2.43.0': [
    ['<b>16× is smoother:</b> cameras play every picture where that is possible, and elsewhere the change of pictures is much less visible.', '<b>16× je plynulejšie:</b> kamery, pri ktorých to ide, hrajú celé, a pri ostatných už prelínanie toľko neruší.'],
  ],
  '2.42.0': [
    ['<b>16× with several cameras starts at once</b>, and one that is late no longer stops the others.', '<b>16× s viacerými kamerami nabehne hneď</b> a jedna oneskorená kamera už nezastaví ostatné.'],
  ],
  '2.40.0': [
    ['<b>Find similar</b> in the menu of a clip with an animal shows other clips, mostly with the same cat.', '<b>Nájsť podobné</b> v ponuke klipu so zvieraťom ukáže ďalšie klipy, zvyčajne s tou istou mačkou.'],
  ],
  '2.39.0': [
    ['<b>At 16× the pictures melt into each other</b> like in a timelapse, and nothing waits even over a slow connection.', '<b>Pri 16× sa obrázky plynulo prelínajú</b> ako v časozbere a nečaká sa ani cez pomalé pripojenie.'],
  ],
  '2.38.0': [
    ['<b>16× is smooth again</b> and still does not wait. Only over a slow connection the picture changes a few times a second.', '<b>Rýchlosť 16× je opäť plynulá</b> a pritom nečaká. Iba cez pomalé pripojenie sa obraz mení niekoľkokrát za sekundu.'],
  ],
  '2.37.0': [
    ['<b>16× plays without waiting,</b> also over a VPN and with several cameras. The picture then changes a few times a second.', '<b>Rýchlosť 16× hrá bez čakania,</b> aj cez VPN a s viacerými kamerami. Obraz sa pri nej mení niekoľkokrát za sekundu.'],
  ],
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

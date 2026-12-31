// The guide: short topics that can be searched. Only those that the user can
// make use of are listed, and the one about the open view is unfolded.
import { h, icon, plain } from './util.js';
import { openDialog } from './dialogs.js';
import { openNews } from './news.js';
import { lang, own, t } from './i18n.js';
import { embedded } from './ha.js';
import { can, state } from './state.js';

const admin = () => state.me.admin;
const records = () => can('view');

// The view that a topic belongs to, its icon, who sees it, and [title, text] in
// English and Slovak. Other languages have them in lang/ under the same id.
const TOPICS = [
  { id: 'start', icon: 'star', show: admin, en: ['First steps', `
    <ol>
      <li><b>Settings → go2rtc servers</b>: the NVR takes all pictures from go2rtc. <b>Test connection</b> shows whether it answers.</li>
      <li><b>Settings → Cameras</b>: turn on the cameras that you want. A new one in go2rtc is offered by itself.</li>
      <li><b>Settings → Storage</b>: choose the folder and how much space or how many days the recordings may take.</li>
      <li>Walk past a camera. Within a minute its clip is in <b>Events</b>.</li>
    </ol>
    <p>A camera that you only want to look at: <b>⋮ → Only watch</b>. Nothing is recorded then.</p>`],
  sk: ['Prvé kroky', `
    <ol>
      <li><b>Nastavenia → Servery go2rtc</b>: všetok obraz berie NVR z go2rtc. <b>Otestovať spojenie</b> ukáže, či odpovedá.</li>
      <li><b>Nastavenia → Kamery</b>: zapnite kamery, ktoré chcete. Novú kameru z go2rtc vám NVR ponúkne samo.</li>
      <li><b>Nastavenia → Úložisko</b>: vyberte priečinok a koľko miesta alebo dní smú nahrávky zabrať.</li>
      <li>Prejdite sa pred kamerou. Do minúty je klip v <b>Udalostiach</b>.</li>
    </ol>
    <p>Kamera, na ktorú sa chcete iba pozerať: <b>⋮ → Iba pozerať</b>. Vtedy sa z nej nič nenahráva.</p>`] },

  { id: 'live', view: 'live', icon: 'live', en: ['Live view', `
    <ul>
      <li><b>Click a camera</b> to see it large, in HD and with its latest recordings. <b>All</b> goes back to the grid.</li>
      <li>The <b>Back button</b> of the phone or browser closes what was opened last: a window, a menu, the full screen or a large camera. Only then does it leave the page. On a phone you can also <b>pull a window down</b> to close it.</li>
      <li><b>Zoom</b> with the wheel or two fingers and drag the picture to move. The number in the corner shows all of it again.</li>
      <li><b>⋮ of a camera</b>: picture in picture, timelapse and, for administrators, its state and settings. <b>⋮ at the top</b>: layout and order of cameras.</li>
      <li><b>Swipe</b> over a large picture to get to the next camera.</li>
      <li><b>⋮ at the top → Follow motion</b>, for a tablet on the wall: the camera with motion gets large and goes back 10 seconds after it ends. It works for cameras that the NVR records by motion.</li>
      <li><b>The magnifier at the top</b> finds a camera, a day, a time, what was seen, a setting, an export or a topic of this guide. Try “person yesterday” or “14:30”.</li>
      <li>With a mouse, a <b>right click</b> on a camera, a clip or an export opens its menu.</li>
      <li>The <b>small arrow</b> beside the pictures hides the panel next to them, a second click brings it back.</li>
      <li><b>Red button</b>: records right now, also without motion.</li>
      <li>Sound is off at first. The choice is remembered on this device.</li>
    </ul>`],
  sk: ['Živý obraz', `
    <ul>
      <li><b>Kliknutím na kameru</b> ju uvidíte veľkú, v HD a s poslednými záznamami. Späť na mriežku sa dostanete cez <b>Všetky</b>.</li>
      <li><b>Tlačidlo Späť</b> v telefóne aj prehliadači zavrie to, čo ste otvorili naposledy: okno, ponuku, celú obrazovku alebo veľkú kameru. Až potom odíde zo stránky. V telefóne okno zavriete aj <b>potiahnutím nadol</b>.</li>
      <li><b>Priblížite</b> kolieskom alebo dvoma prstami, ťahaním obraz posúvate. Číslo v rohu ukáže znova celý obraz.</li>
      <li><b>⋮ pri kamere</b>: obraz v obraze, časozber a pre správcu aj jej stav a nastavenia. <b>⋮ hore</b>: rozloženie a poradie kamier.</li>
      <li><b>Potiahnutím</b> po veľkom obraze prejdete na ďalšiu kameru.</li>
      <li><b>⋮ hore → Sledovať pohyb</b>, pre tablet na stene: kamera s pohybom sa zväčší a 10 sekúnd po jeho konci sa vráti. Platí pre kamery, ktoré NVR nahráva pri pohybe.</li>
      <li><b>Lupa hore</b> nájde kameru, deň, čas, čo bolo vidno, nastavenie, export aj tému tohto návodu. Skúste „osoba včera“ alebo „14:30“.</li>
      <li><b>Pravým tlačidlom</b> myši na kamere, klipe alebo exporte otvoríte jeho ponuku.</li>
      <li><b>Malá šípka</b> vedľa obrazu skryje bočné okno, druhým kliknutím ho vrátite.</li>
      <li><b>Červené tlačidlo</b>: nahráva hneď, aj bez pohybu.</li>
      <li>Zvuk je na začiatku vypnutý. Vašu voľbu si toto zariadenie zapamätá.</li>
    </ul>`] },

  { id: 'talk', view: 'live', icon: 'mic', show: () => can('control'), en: ['Talking and Tapo controls', `
    <ul>
      <li><b>Microphone</b>: open one camera, hold the button and talk. The ring around it grows with your voice. Nothing is sent after you let go. The camera is muted meanwhile.</li>
      <li>Talking needs a camera with two-way audio in go2rtc, a page with <b>https</b>, and you at home or on a VPN.</li>
      <li><b>Arrows</b> turn a Tapo camera; hold one to go on turning. Drag their circle to another place if you like. It hides after a while, a tap on the picture brings it back. The <b>star</b> between them holds the saved positions and the size of a step.</li>
      <li><b>⋮ of the camera</b>: privacy mode, night vision, light and siren, as far as it has them.</li>
      <li>All of this goes through the integration “Tapo: Cameras Control” in Home Assistant.</li>
    </ul>`],
  sk: ['Rozprávanie a ovládanie Tapo', `
    <ul>
      <li><b>Mikrofón</b>: otvorte jednu kameru, podržte tlačidlo a hovorte. Krúžok okolo neho rastie s vaším hlasom. Po pustení sa už nič neposiela. Zvuk z kamery je zatiaľ stíšený.</li>
      <li>Treba kameru s obojsmerným zvukom v go2rtc, stránku cez <b>https</b> a byť doma alebo na VPN.</li>
      <li><b>Šípky</b> otáčajú Tapo kameru, podržaním sa otáča ďalej. Kruh sa dá potiahnuť inam, po chvíli sa skryje a ťuknutie na obraz ho vráti. Pod <b>hviezdičkou</b> medzi nimi sú uložené polohy a veľkosť kroku.</li>
      <li><b>⋮ pri kamere</b>: súkromný režim, nočné videnie, svetlo a siréna, podľa toho, čo má.</li>
      <li>Toto všetko ide cez rozšírenie „Tapo: Cameras Control“ v Home Assistante.</li>
    </ul>`] },

  { id: 'playback', view: 'playback', icon: 'playback', show: records, en: ['Playing recordings', `
    <ul>
      <li><b>Tap a camera</b> above the picture to see only that one, <b>All</b> plays them at the same moment; <kbd>⤢</kbd> enlarges one and keeps the time. <b>Choose cameras</b> next to them (the icon with ticks on a phone) shows several of your choice: tap to add one or take it away. <b>Export</b> beside it saves just these.</li>
      <li>The <b>slider</b> moves within the current clip, the <b>timeline</b> through the whole day. You can also <b>move the picture itself aside</b>: from edge to edge it is a minute.</li>
      <li>Rest with the mouse on the timeline and you see the <b>picture of that moment</b>. A right click there offers to play it or to begin an export.</li>
      <li><b>Click the timeline</b> to play that moment, or the closest clip. Drag it to look around, zoom with the wheel or two fingers.</li>
      <li><b>Tap the time</b> under the picture to type when you want to look, for example yesterday 14:35.</li>
      <li>A click on the picture pauses. On a phone, a double tap on its side skips 10 seconds.</li>
      <li>When it is paused, the <b>arrows in the picture</b> move by a single frame, holding one goes on. Zoom in and find the clearest face.</li>
      <li>On a phone, <b>swipe a clip in the list</b> to the left to delete it, to the right to lock it. <b>Hold</b> one to start choosing, and move on to choose those on the way.</li>
      <li><b>Speed</b> up to 16×. At 16× cameras play smoothly as far as the connection and this device can manage. Of the others you see a few pictures a second, so that nothing has to wait. Time without recordings is skipped. <b>Hold the picture</b> and it plays twice as fast until you let go.</li>
      <li><b>Live</b> shows the same camera as it is now.</li>
    </ul>`],
  sk: ['Prehrávanie záznamov', `
    <ul>
      <li><b>Ťuknite na kameru</b> nad obrazom a uvidíte len ju. <b>Všetky</b> ich prehrá v tom istom okamihu, <kbd>⤢</kbd> jednu zväčší a čas zostane. Viac kamier podľa vlastného výberu ukáže <b>Vybrať kamery</b> vedľa nich (v telefóne ikona s fajkami): ťuknutím kameru pridáte alebo uberiete. <b>Exportovať</b> hneď vedľa uloží práve tieto.</li>
      <li><b>Posuvník</b> posúva v práve prehrávanom klipe, <b>časová os</b> v celom dni. V čase sa posuniete aj <b>potiahnutím po obraze</b> do strany, od kraja po kraj je to minúta.</li>
      <li>Podržte myš nad časovou osou a uvidíte <b>obraz z toho okamihu</b>. Pravé tlačidlo ho tam ponúkne prehrať alebo začať export.</li>
      <li><b>Kliknutím na časovú os</b> spustíte daný okamih alebo najbližší klip. Ťahaním sa po nej pozeráte, kolieskom alebo dvoma prstami približujete.</li>
      <li><b>Ťuknite na čas</b> pod obrazom a napíšte, kedy sa chcete pozrieť, napríklad včera 14:35.</li>
      <li>Kliknutie na obraz pozastaví. V telefóne dvojité ťuknutie na okraj obrazu preskočí 10 sekúnd.</li>
      <li>Pri pozastavenom zázname posúvajú <b>šípky v obraze</b> po jednom obrázku, podržaním ďalej. Priblížte si obraz a nájdite najostrejší záber.</li>
      <li>Na telefóne <b>potiahnite klip v zozname</b> doľava a zmažete ho, doprava a zamknete ho. <b>Podržaním</b> začnete vyberať, ťahaním ďalej vyberiete aj ostatné.</li>
      <li><b>Rýchlosť</b> až 16×. Pri 16× hrajú kamery plynulo, pokiaľ to pripojenie a toto zariadenie zvládnu. Z ostatných vidíte niekoľko obrázkov za sekundu, aby sa na nič nečakalo. Čas bez záznamu sa preskakuje. <b>Podržte obraz</b> a kým držíte, ide dvojnásobne rýchlo.</li>
      <li><b>Naživo</b> ukáže tú istú kameru, ako vyzerá teraz.</li>
    </ul>`] },

  { id: 'events', view: 'events', icon: 'history', show: records, en: ['Events and keeping clips', `
    <ul>
      <li>Clips less than a minute apart are one <b>event</b>. The arrow next to it shows all of them.</li>
      <li>The number on the tab counts recordings since your last visit, on any of your devices.</li>
      <li><b>Lock</b> keeps a clip until you unlock it. A clip of a Tapo camera is copied into the NVR, so it stays even when the original is deleted.</li>
      <li><b>Download</b> one clip in its ⋮ menu. For a section use the <b>scissors</b> above the timeline: drag its two ends, or its middle to move it as a whole, or press <kbd>I</kbd> and <kbd>O</kbd>, and click the cameras you want. <b>Original</b> gives one file per camera, <b>Keep in the NVR</b> saves and locks only that section.</li>
      <li><b>Video</b>, from slow motion at 0.25× to 64×, and <b>GIF</b> put all chosen cameras into one picture; choose two in the preview and they change places. The NVR makes the file, so you can close the app meanwhile. It ends up in <b>⋮ at the top → Exports</b>, where you can play, download, rename or delete it. The original gets there by <b>To Exports</b>.</li>
      <li>The <b>frame in the corner of the preview</b> cuts out a part of the picture, or covers a face or a window of a neighbour. From 0.5× to 2× a video can have <b>sound</b>, of one camera or all of them.</li>
      <li><b>Drag the edge of the panel</b> next to the cameras to make it wider or narrower. A double click makes it automatic again.</li>
      <li>A <b>deleted</b> clip waits in the bin for 24 hours: <b>⋮ at the top → Bin</b>.</li>
      <li><b>Hold a picture</b>, or leave the mouse on it, and the clip plays right there.</li>
      <li>On a phone, <b>swipe a picture</b> to the left to delete it, to the right to lock it, as in the lists of Live and Playback.</li>
      <li><b>⋮ → Copy link to this moment</b> in Playback: send it to somebody else in your home.</li>
    </ul>`],
  sk: ['Udalosti a uloženie klipov', `
    <ul>
      <li>Klipy s odstupom do minúty sú jedna <b>udalosť</b>. Šípka pri nej ukáže všetky.</li>
      <li>Číslo na karte počíta záznamy od vašej poslednej návštevy, na ktoromkoľvek vašom zariadení.</li>
      <li><b>Zámok</b> uchová klip, kým ho neodomknete. Klip z Tapo kamery sa skopíruje do NVR, takže zostane, aj keď originál zmizne.</li>
      <li><b>Stiahnuť</b> jeden klip sa dá v jeho menu ⋮. Na úsek použite <b>nožnice</b> nad časovou osou: potiahnite jeho dva konce, alebo stred, ktorým posuniete celý úsek, alebo stlačte <kbd>I</kbd> a <kbd>O</kbd>, a ťuknite na kamery, ktoré chcete. <b>Originál</b> dá jeden súbor na kameru, <b>Nechať v NVR</b> uloží a zamkne iba tento úsek.</li>
      <li><b>Video</b>, od spomalenia 0,25× až po 64×, a <b>GIF</b> dajú všetky vybrané kamery do jedného obrazu; ťuknite v ukážke na dve a vymenia si miesto. Súbor vytvorí NVR, takže appku môžete medzitým zavrieť. Nájdete ho v <b>⋮ hore → Exporty</b>, kde ho môžete aj prehrať, stiahnuť, premenovať alebo zmazať. Originál tam uložíte cez <b>Do Exportov</b>.</li>
      <li><b>Rámik v rohu ukážky</b> vyreže časť obrazu alebo zakryje tvár či okno suseda. Od 0,5× do 2× môže mať video <b>zvuk</b> z jednej kamery alebo zo všetkých.</li>
      <li><b>Potiahnite okraj bočného okna</b> vedľa kamier a zmeníte jeho šírku. Dvojklik ju vráti na automatickú.</li>
      <li><b>Zmazaný</b> klip čaká 24 hodín v koši: <b>⋮ hore → Kôš</b>.</li>
      <li><b>Podržte obrázok</b>, alebo na ňom nechajte myš, a klip sa prehrá priamo tam.</li>
      <li>Na telefóne <b>potiahnite obrázok</b> doľava a zmažete ho, doprava a zamknete ho, rovnako ako v zozname v Naživo a v Záznamoch.</li>
      <li><b>⋮ → Kopírovať odkaz na tento okamih</b> v Záznamoch: pošlite ho niekomu z domácnosti.</li>
    </ul>`] },

  { id: 'app', icon: 'download', show: () => !embedded, en: ['The NVR as an app', `
    <ul>
      <li><b>Settings → Appearance → App on this device → Install</b> gives the NVR its own icon and window, without the bar of the browser.</li>
      <li>The browser offers it only at an address with <b>https</b>. The NVR can get a certificate for your domain by itself: set <code>NVR_DOMAIN</code>, the README tells how.</li>
      <li><b>Settings → Your account → Turn on codes from the phone</b>: signing in then needs a code from an authenticator app, too. Turn it on when the NVR can be reached from the internet. If you lose the phone, set a new password: with <code>NVR_PASSWORD</code> for admin, in <b>Settings → Users</b> for the others.</li>
      <li><b>iPhone and iPad</b>: open the page in Safari, tap <b>Share</b> and then <b>Add to Home Screen</b>.</li>
      <li>The app shows what the page does, so it needs a connection to the NVR. Messages about motion come through ntfy, see Other people and notifications.</li>
    </ul>`],
  sk: ['NVR ako appka', `
    <ul>
      <li><b>Nastavenia → Vzhľad → Appka v tomto zariadení → Nainštalovať</b> dá NVR vlastnú ikonu a okno, bez lišty prehliadača.</li>
      <li>Prehliadač to ponúkne iba na adrese s <b>https</b>. Certifikát pre vašu doménu si NVR vie vybaviť samo: nastavte <code>NVR_DOMAIN</code>, postup je v README.</li>
      <li><b>Nastavenia → Váš účet → Zapnúť kód z mobilu</b>: na prihlásenie potom treba aj kód z overovacej appky. Zapnite ho, ak je NVR dostupné z internetu. Pri strate mobilu nastavte nové heslo: správcovi admin cez <code>NVR_PASSWORD</code>, ostatným v <b>Nastavenia → Používatelia</b>.</li>
      <li><b>iPhone a iPad</b>: otvorte stránku v Safari, ťuknite na <b>Zdieľať</b> a potom <b>Pridať na plochu</b>.</li>
      <li>Appka ukazuje to isté čo stránka, takže potrebuje spojenie s NVR. Správy o pohybe chodia cez ntfy, pozrite Ďalší ľudia a upozornenia.</li>
    </ul>`] },

  { id: 'timelapse', icon: 'timelapse', show: records, en: ['Timelapse and dashboard card', `
    <ul>
      <li><b>⋮ at the top → Timelapse</b> in Live or Playback, or ⋮ of a camera, plays the pictures taken every hour, or every 15 or 30 minutes as set for the camera. Choose the period, hours, days and speed, one camera or all. The same time of day is calmer than the whole day.</li>
      <li><b>Playback → ⋮ → Timelapse of clips</b> puts together what was recorded, for example a day of birds at a feeder. Instead of motion it can take only clips with animals, people or vehicles, when recognition is on. The interval between pictures is under <b>More options</b>. The pictures are in the quality of the recordings, and the NVR only picks them out of the clips.</li>
      <li>The <b>arrow at the top</b> of the timelapse saves it as a video, a GIF or a picture. The browser makes it, so the NVR has no work with it.</li>
      <li><b>More options → Smooth transitions</b> makes the pictures melt into each other instead of jumping, also in a saved video or GIF.</li>
      <li><b>Fast timelapse</b> at the bottom of the same window takes a picture every few seconds for some hours, for example of a storm, and ends by itself. It can also begin later, such as before sunrise. While it runs, a badge on the live picture says how many pictures there are; tap it to see the latest one and the time left. Pictures on which nothing can be seen are left out.</li>
      <li><b>⋮ at the top → Finished timelapses</b> lists the fast ones of all cameras. Tap one to play, save or delete it. The page also tells you when one has just been finished.</li>
      <li><b>Then and now</b> at the bottom of the timelapse lays two pictures of a camera over each other, for example the garden in summer and in winter. Choose the days and move the edge between them. <b>Month in one picture</b> next to it makes a calendar with a picture of every day.</li>
      <li>The first pictures appear after a few hours. A year of one camera takes about 400 MB.</li>
      <li><b>Live → ⋮ at the top → Card for a dashboard</b> puts a live camera with its latest events on a dashboard of Home Assistant. Only its administrator can add it.</li>
    </ul>`],
  sk: ['Časozber a karta na dashboard', `
    <ul>
      <li><b>⋮ hore → Časozber</b> v Naživo a Záznamoch, alebo ⋮ pri kamere, prehrá obrázky odkladané každú hodinu, alebo po 15 či 30 minútach podľa nastavenia kamery. Zvoľte obdobie, hodiny, dni a rýchlosť, jednu kameru alebo všetky. Rovnaká hodina každý deň je pokojnejšia než celý deň.</li>
      <li><b>Záznamy → ⋮ → Časozber z klipov</b> poskladá to, čo sa nahralo, napríklad deň vtákov na kŕmidle. Namiesto pohybu môže brať iba klipy so zvieratami, osobami alebo vozidlami, ak je zapnuté rozpoznávanie. Interval medzi obrázkami je v <b>Ďalšie možnosti</b>. Obrázky majú kvalitu záznamov a NVR ich z klipov iba vyberie.</li>
      <li><b>Šípka hore</b> v časozbere ho uloží ako video, GIF alebo obrázok. Vytvorí ho prehliadač, takže NVR to nezaťaží.</li>
      <li><b>Ďalšie možnosti → Plynulé prechody</b>: obrázky sa jemne prelínajú, namiesto toho, aby preskakovali. Platí to aj pre uložené video a GIF.</li>
      <li><b>Rýchly časozber</b> dole v tom istom okne odkladá obrázok každých pár sekúnd na niekoľko hodín, napríklad počas búrky, a skončí sa sám. Začať sa môže aj neskôr, napríklad pred východom slnka. Kým beží, na živom obraze vidíte štítok s počtom obrázkov; ťuknutím naň uvidíte najnovší a koľko ešte zostáva. Zábery, na ktorých nič nevidno, sa vynechajú.</li>
      <li><b>⋮ hore → Dokončené časozbery</b> ukáže rýchle časozbery všetkých kamier. Ťuknutím ich prehráte, uložíte alebo zmažete. Keď sa niektorý práve dokončí, stránka vám to povie.</li>
      <li><b>Kedysi a teraz</b> dole v časozbere položí dva obrázky kamery na seba, napríklad záhradu v lete a v zime. Zvoľte dni a posúvajte hranicu medzi nimi. <b>Mesiac na obrázku</b> hneď vedľa zostaví kalendár s obrázkom z každého dňa.</li>
      <li>Prvé obrázky pribudnú po pár hodinách. Rok jednej kamery zaberie asi 400 MB.</li>
      <li><b>Naživo → ⋮ hore → Karta na dashboard</b> dá živú kameru s poslednými udalosťami na dashboard Home Assistanta. Pridať ju môže iba jeho správca.</li>
    </ul>`] },

  { id: 'motion', view: 'settings', icon: 'tune', show: admin, en: ['When to record and false alarms', `
    <p><b>Settings → Recording and motion</b> is for all cameras, each can have its own choice:</p>
    <ul>
      <li><b>Motion by bitrate</b>: motion makes the compressed frames larger. No load at all.</li>
      <li><b>Verified by snapshot</b>: also compares two pictures. Fewer false alarms, and zones work.</li>
      <li><b>By snapshots</b>: for cameras with a constant bitrate, where the first two see nothing.</li>
    </ul>
    <p>Too many needless clips?</p>
    <ol>
      <li>Mark a few of them as a <b>false alarm</b> in their ⋮ menu.</li>
      <li>Open <b>Settings → Cameras → ⋮ → Suggested settings</b>. The NVR shows what would help and what it would miss.</li>
      <li>Nothing changes until you choose <b>Apply</b>.</li>
    </ol>
    <p>Against cats and trees by the road use <b>Zones and size of motion</b> in the settings of the camera.</p>
    <p>The sun, a lamp or the camera adapting to the dark starts no clip when nothing else changes. Where light matters, turn on <b>Change of light alone</b>.</p>`],
  sk: ['Kedy nahrávať a falošné poplachy', `
    <p><b>Nastavenia → Nahrávanie a pohyb</b> platí pre všetky kamery, každá môže mať vlastnú voľbu:</p>
    <ul>
      <li><b>Pohyb podľa bitrate</b>: pohyb zväčší komprimované snímky. Úplne bez záťaže.</li>
      <li><b>Overený snímkou</b>: navyše porovná dva obrázky. Menej falošných poplachov a fungujú zóny.</li>
      <li><b>Podľa snímok</b>: pre kamery so stálym bitrate, kde prvé dve nič nevidia.</li>
    </ul>
    <p>Priveľa zbytočných klipov?</p>
    <ol>
      <li>Niekoľko z nich označte v ich menu ⋮ ako <b>falošný poplach</b>.</li>
      <li>Otvorte <b>Nastavenia → Kamery → ⋮ → Návrhy nastavení</b>. NVR ukáže, čo by pomohlo a o čo by ste prišli.</li>
      <li>Kým nezvolíte <b>Použiť</b>, nič sa nezmení.</li>
    </ol>
    <p>Na mačky a stromy pri ceste sú <b>Zóny a veľkosť pohybu</b> v nastavení kamery.</p>
    <p>Slnko, lampa alebo prispôsobenie kamery tme klip nezačne, keď sa nič iné nezmení. Kde na svetle záleží, zapnite <b>Samotná zmena svetla</b>.</p>`] },

  { id: 'tapo', icon: 'folder', show: admin, en: ['Recordings of Tapo cameras', `
    <p>Tapo cameras record to their own SD card. The integration “Tapo: Cameras Control” copies it to Home Assistant and the NVR shows it in the same timeline.</p>
    <ol>
      <li><b>Settings → Recordings of Tapo cameras → Create a folder</b>, one for each camera. Copy its path.</li>
      <li>In Home Assistant: <b>Settings → Devices & services → Tapo: Cameras Control → Configure → Configure media</b>. Paste the path into <b>Cold storage path</b> and set the hours to synchronize.</li>
      <li>Back in the NVR choose <b>Find folders</b> and the go2rtc camera for each.</li>
    </ol>
    <p>New clips come with a delay, once the integration has downloaded them. How long they stay is set there, too.</p>`],
  sk: ['Nahrávky Tapo kamier', `
    <p>Tapo kamery nahrávajú na vlastnú SD kartu. Rozšírenie „Tapo: Cameras Control“ ich kopíruje do Home Assistanta a NVR ich ukáže v tej istej časovej osi.</p>
    <ol>
      <li><b>Nastavenia → Nahrávky Tapo kamier → Vytvoriť priečinok</b>, pre každú kameru jeden. Skopírujte jeho cestu.</li>
      <li>V Home Assistante: <b>Nastavenia → Zariadenia a služby → Tapo: Cameras Control → Konfigurovať → Configure media</b>. Cestu vložte do <b>Cold storage path</b> a zadajte počet hodín na synchronizáciu.</li>
      <li>Späť v NVR zvoľte <b>Nájsť priečinky</b> a ku každému kameru z go2rtc.</li>
    </ol>
    <p>Nové klipy pribudnú s oneskorením, až keď ich rozšírenie stiahne. Aj to, ako dlho zostanú, sa nastavuje tam.</p>`] },

  { id: 'disk', icon: 'harddisk', show: admin, en: ['Disk space and backup', `
    <ul>
      <li><b>Settings → Storage</b> says for how many days the space lasts and which camera takes the most.</li>
      <li>Over the <b>quota</b> or the number of <b>days</b> the oldest clips are deleted by themselves. Locked ones stay.</li>
      <li>When something else fills the disk, the NVR deletes its oldest clips, too, but always keeps the last 24 hours.</li>
      <li><b>Clear disk</b> deletes all recordings, or those of one camera. It asks first.</li>
      <li>Another <b>folder</b> applies to new recordings, the old ones stay where they are.</li>
      <li><b>Settings → Backup of settings</b> saves cameras, zones and users into a file and takes them back.</li>
    </ul>`],
  sk: ['Miesto na disku a záloha', `
    <ul>
      <li><b>Nastavenia → Úložisko</b> ukáže, na koľko dní miesto vystačí a ktorá kamera zaberá najviac.</li>
      <li>Nad <b>kvótu</b> alebo počet <b>dní</b> sa najstaršie klipy mažú samé. Zamknuté zostanú.</li>
      <li>Keď disk zaplní niečo iné, NVR tiež maže svoje najstaršie klipy, ale posledných 24 hodín nechá vždy.</li>
      <li><b>Vyčistiť disk</b> zmaže všetky nahrávky alebo nahrávky jednej kamery. Najprv sa spýta.</li>
      <li>Iný <b>priečinok</b> platí pre nové nahrávky, staré zostanú, kde sú.</li>
      <li><b>Nastavenia → Záloha nastavení</b> uloží kamery, zóny a používateľov do súboru a vie ich z neho vrátiť.</li>
    </ul>`] },

  { id: 'recognition', icon: 'person', show: admin, en: ['People, animals and vehicles', `
    <ul>
      <li><b>Settings → Recognition</b> marks clips by what they show. It is off by default, as it is the most demanding thing here, and every choice says what it costs.</li>
      <li>Then <b>Playback</b> and <b>Events</b> have a filter for people, animals and vehicles, these also by colour.</li>
      <li>A <b>parked vehicle</b> marks no clips. You see it with the live picture, with its colour and the time since when it stands there.</li>
      <li>It cannot tell the colour in a black and white night picture. Small, distant or half hidden things can be missed, also a car behind a fence or a bush.</li>
      <li><b>Find similar</b> in the menu of a clip with an animal shows clips in which one as dark or light was seen, mostly the same cat.</li>
      <li>A <b>wrong mark</b> is corrected in the menu of a clip: <b>This is not a person</b>, or <b>This is an animal, not a person</b>. It disappears from similar clips, too, and what looks the same for hours it learns by itself.</li>
      <li>When no picture of a clip shows anybody, the NVR also looks <b>into its video</b>.</li>
      <li>The pictures of <b>Tapo clips</b> are from before somebody comes, so the NVR looks inside of those clips, too, and takes a picture that shows somebody as the thumbnail. That can be turned off.</li>
      <li>Somebody is in the clip and the mark is missing? The menu of the clip has <b>Add a missing mark</b>.</li>
      <li><b>Statistics</b> in Settings → Recognition show how many marks were wrong and what was learned. A learned mistake can be forgotten there.</li>
      <li>A cat from behind looks like somebody far away. So where a camera sees hardly anything but animals, a small doubtful person is marked as an animal as well.</li>
      <li>It goes on being wrong? <b>Access for debugging</b> in Settings lets one computer of your network read the clips, thumbnails and what was recognized for 7 days, so that whoever helps you can find the reason. An AI assistant on it may also correct wrong marks, unless you turn that off.</li>
      <li>An <b>AI assistant</b> such as Claude can look for the reason itself: the NVR is also an MCP server. The documentation says how to connect it.</li>
      <li><b>Settings → Notifications</b> can send messages only about people, for example.</li>
    </ul>`],
  sk: ['Osoby, zvieratá a vozidlá', `
    <ul>
      <li><b>Nastavenia → Rozpoznávanie</b> označí klipy podľa toho, čo na nich je. Je predvolene vypnuté, lebo je to tu najnáročnejšia vec, a každá voľba hovorí, koľko stojí.</li>
      <li><b>Záznamy</b> a <b>Udalosti</b> potom majú filter na osoby, zvieratá a vozidlá, tie aj podľa farby.</li>
      <li><b>Zaparkované vozidlo</b> klipy neoznačuje. Vidíte ho pri živom obraze aj s farbou a časom, odkedy tam stojí.</li>
      <li>V čiernobielom nočnom obraze farbu nepozná. Malé, vzdialené alebo napoly skryté veci môže prehliadnuť, aj auto za plotom alebo kríkom.</li>
      <li><b>Nájsť podobné</b> v ponuke klipu so zvieraťom ukáže klipy s rovnako tmavým alebo svetlým zvieraťom, zvyčajne s tou istou mačkou.</li>
      <li><b>Zlú značku</b> opravíte v ponuke klipu: <b>Toto nie je osoba</b> alebo <b>Toto je zviera, nie osoba</b>. Zmizne aj z podobných klipov a čo celé hodiny vyzerá rovnako, to sa naučí samo.</li>
      <li>Keď na obrázkoch z klipu nikto nie je, NVR sa pozrie aj <b>do jeho videa</b>.</li>
      <li>Náhľady <b>Tapo klipov</b> sú z chvíle, kým niekto príde, preto sa NVR pozrie aj dovnútra týchto klipov a za náhľad vezme snímku, na ktorej niekto je. Dá sa to vypnúť.</li>
      <li>Niekto na klipe je a značka chýba? V ponuke klipu je <b>Doplniť chýbajúcu značku</b>.</li>
      <li><b>Štatistiky</b> v Nastaveniach → Rozpoznávanie ukážu, koľko značiek bolo zlých a čo sa z toho naučilo. Naučený omyl sa tam dá aj zabudnúť.</li>
      <li>Mačka odzadu vyzerá ako človek v diaľke. Kde kamera vidí takmer len zvieratá, označí preto ako zviera aj malú neistú osobu.</li>
      <li>Mýli sa stále? <b>Prístup pre ladenie</b> v Nastaveniach dovolí jednému počítaču z vašej siete 7 dní čítať klipy, náhľady a čo sa rozpoznalo, aby ten, kto vám pomáha, našiel príčinu. AI asistent na ňom smie aj opraviť zlú značku, ak to nevypnete.</li>
      <li>Príčinu môže hľadať aj <b>AI asistent</b>, napríklad Claude: NVR je aj MCP server. Ako ho pripojiť, je v dokumentácii.</li>
      <li><b>Nastavenia → Upozornenia</b> môžu posielať správy napríklad iba o osobách.</li>
    </ul>`] },

  { id: 'people', icon: 'account', show: admin, en: ['Other people and notifications', `
    <ul>
      <li><b>Settings → Users</b>: administrators of Home Assistant may do everything, the others nothing until you allow it. A single camera can have a level of its own.</li>
      <li><b>Settings → Notifications</b>: install the free app <b>ntfy</b> on the phone, subscribe to the topic shown there and choose <b>Send a test</b>.</li>
      <li>Whoever knows the name of the topic sees the pictures, so keep the random one.</li>
      <li><b>Settings → History</b> shows outages, deleted recordings and who changed what.</li>
    </ul>`],
  sk: ['Ďalší ľudia a upozornenia', `
    <ul>
      <li><b>Nastavenia → Používatelia</b>: správcovia Home Assistanta môžu všetko, ostatní nič, kým im to nepovolíte. Jednotlivá kamera môže mať vlastnú úroveň.</li>
      <li><b>Nastavenia → Upozornenia</b>: do telefónu nainštalujte bezplatnú appku <b>ntfy</b>, prihláste sa na odber zobrazenej témy a zvoľte <b>Poslať skúšobnú</b>.</li>
      <li>Kto pozná názov témy, vidí aj obrázky, preto nechajte ten náhodný.</li>
      <li><b>Nastavenia → História</b> ukáže výpadky, zmazané nahrávky a kto čo zmenil.</li>
    </ul>`] },

  { id: 'keyboard', icon: 'keyboard', show: () => matchMedia('(hover: hover)').matches, en: ['Keyboard', `
    <dl>
      <dt><kbd>Space</kbd></dt><dd>play or pause</dd>
      <dt><kbd>←</kbd> <kbd>→</kbd></dt><dd>10 seconds back or forward; in the live view turn the camera</dd>
      <dt><kbd>↑</kbd> <kbd>↓</kbd></dt><dd>newer or older clip; in the live view turn the camera</dd>
      <dt><kbd>,</kbd> <kbd>.</kbd></dt><dd>one frame back or forward</dd>
      <dt><kbd>1</kbd>–<kbd>9</kbd> <kbd>0</kbd></dt><dd>choose a camera, all cameras</dd>
      <dt><kbd>G</kbd></dt><dd>go to a time in the recordings</dd>
      <dt><kbd>N</kbd></dt><dd>from the recording to the live picture</dd>
      <dt><kbd>T</kbd></dt><dd>hold to talk through the live camera</dd>
      <dt><kbd>S</kbd></dt><dd>save the picture</dd>
      <dt><kbd>/</kbd> <kbd>Ctrl K</kbd></dt><dd>search for anything</dd>
      <dt><kbd>X</kbd></dt><dd>false alarm</dd>
      <dt><kbd>I</kbd> <kbd>O</kbd></dt><dd>start and end of the section to export</dd>
      <dt><kbd>F</kbd> <kbd>M</kbd></dt><dd>fullscreen, sound</dd>
      <dt><kbd>+</kbd> <kbd>−</kbd></dt><dd>zoom the timeline</dd>
    </dl>`],
  sk: ['Klávesnica', `
    <dl>
      <dt><kbd>medzerník</kbd></dt><dd>prehrať alebo pozastaviť</dd>
      <dt><kbd>←</kbd> <kbd>→</kbd></dt><dd>o 10 sekúnd dozadu alebo dopredu, naživo otáčanie kamery</dd>
      <dt><kbd>↑</kbd> <kbd>↓</kbd></dt><dd>novší alebo starší klip, naživo otáčanie kamery</dd>
      <dt><kbd>,</kbd> <kbd>.</kbd></dt><dd>o snímku dozadu alebo dopredu</dd>
      <dt><kbd>1</kbd> – <kbd>9</kbd> <kbd>0</kbd></dt><dd>výber kamery, všetky kamery</dd>
      <dt><kbd>G</kbd></dt><dd>prejsť na čas v záznamoch</dd>
      <dt><kbd>N</kbd></dt><dd>zo záznamu na živý obraz</dd>
      <dt><kbd>T</kbd></dt><dd>podržaním hovoríte cez živú kameru</dd>
      <dt><kbd>S</kbd></dt><dd>uložiť obrázok</dd>
      <dt><kbd>/</kbd> <kbd>Ctrl K</kbd></dt><dd>hľadať čokoľvek</dd>
      <dt><kbd>X</kbd></dt><dd>falošný poplach</dd>
      <dt><kbd>I</kbd> <kbd>O</kbd></dt><dd>začiatok a koniec úseku na export</dd>
      <dt><kbd>F</kbd> <kbd>M</kbd></dt><dd>celá obrazovka, zvuk</dd>
      <dt><kbd>+</kbd> <kbd>−</kbd></dt><dd>priblíženie časovej osi</dd>
    </dl>`] },

  { id: 'trouble', icon: 'alert', en: ['When something does not work', `
    <h4>There is no picture or sound, or it stutters</h4>
    <p>Choose <b>⋮ of the camera → State of the camera</b>. It follows the picture from the camera through go2rtc and the NVR to your device and says where the problem is and what helps.</p>
    <h4>Somebody walked by and there is no clip</h4>
    <p>Open <b>⋮ of the camera → State of the camera</b> and walk past the camera. If the bar at <b>Motion</b> does not reach the mark, lower the threshold of the camera. If it does not move at all, choose <b>Motion by snapshots</b>. See also whether the camera is set to <b>Live view only</b>.</p>
    <h4>There is no sound</h4>
    <p>Check the speaker button. <b>State of the camera</b> shows whether the camera sends any. It has to send sound to go2rtc, and older clips made without it stay silent.</p>
    <h4>The live picture is delayed or stutters</h4>
    <p>At home the browser connects straight to go2rtc, which needs its port 8555. Away from home it goes through the NVR and depends on your connection; <b>Settings → Appearance → Save data</b> helps.</p>
    <h4>The microphone button is missing</h4>
    <p>go2rtc does not know a speaker of this camera, or you do not have the right <b>Watch and control</b>. The NVR looks for speakers every 5 minutes, and only while the camera is connected.</p>
    <h4>The arrows for turning are missing</h4>
    <p>Choose the camera under <b>Timelapse, recognition, talking, turning</b> in its settings. The integration has to work in Home Assistant.</p>
    <h4>A Tapo clip is missing</h4>
    <p>The integration downloads clips one after another, which takes time. Look whether the synchronization of the camera runs in Home Assistant.</p>
    <h4>A Tapo camera makes many empty clips</h4>
    <p>The camera itself decides what it records. In the settings of its motion detection in the Tapo app lower the sensitivity or choose an area without the road and trees. The camera then does not record what is outside of it.</p>
    <h4>Another user sees nothing</h4>
    <p>Allow them cameras in <b>Settings → Users</b>.</p>
    <h4>A clip is marked wrongly or not at all</h4>
    <p>Correct a wrong mark in the menu of the clip. Something small, far away or half hidden can be missed, but the clip itself is there in any case. When it goes on, see <b>Settings → Access for debugging</b>.</p>
    <h4>The history shows missing snapshots</h4>
    <p>go2rtc did not make a picture in time. A few seconds now and then do no harm, the NVR records then without the check. When it lasts, choose a smaller <b>stream for detection and grid</b> for the camera.</p>
    <h4>The disk is getting full although recordings are small</h4>
    <p>Something else takes the space. In Home Assistant look at <b>Settings → System → Storage</b>; it is often backups or the database.</p>`],
  sk: ['Keď niečo nefunguje', `
    <h4>Nejde obraz či zvuk, alebo to seká</h4>
    <p>Zvoľte <b>⋮ pri kamere → Stav kamery</b>. Prejde cestu obrazu od kamery cez go2rtc a NVR až do vášho zariadenia a povie, kde je problém a čo pomôže.</p>
    <h4>Niekto prešiel a klip nie je</h4>
    <p>Otvorte <b>⋮ pri kamere → Stav kamery</b> a prejdite sa pred kamerou. Ak pásik pri položke <b>Pohyb</b> nedôjde k značke, znížte kamere prah. Ak sa nehýbe vôbec, zvoľte <b>Pohyb podľa snímok</b>. Pozrite aj, či kamera nie je nastavená na <b>Iba naživo</b>.</p>
    <h4>Nie je počuť zvuk</h4>
    <p>Skontrolujte tlačidlo reproduktora. <b>Stav kamery</b> ukáže, či vôbec nejaký posiela. Kamera musí zvuk do go2rtc posielať a staršie klipy nahrané bez neho zostanú tiché.</p>
    <h4>Živý obraz mešká alebo seká</h4>
    <p>Doma sa prehliadač spojí priamo s go2rtc, na to treba jeho port 8555. Mimo domu ide obraz cez NVR a záleží na vašom pripojení, pomôže <b>Nastavenia → Vzhľad → Šetriť dáta</b>.</p>
    <h4>Chýba tlačidlo mikrofónu</h4>
    <p>go2rtc nevie o reproduktore tejto kamery, alebo nemáte právo <b>Pozerať a ovládať</b>. NVR hľadá reproduktory každých 5 minút a iba vtedy, keď je kamera pripojená.</p>
    <h4>Chýbajú šípky na otáčanie</h4>
    <p>V nastavení kamery ju vyberte v časti <b>Časozber, rozpoznávanie, rozprávanie, otáčanie</b>. Rozšírenie musí v Home Assistante fungovať.</p>
    <h4>Chýba klip z Tapo kamery</h4>
    <p>Rozšírenie sťahuje klipy postupne a chvíľu to trvá. Pozrite v Home Assistante, či synchronizácia kamery beží.</p>
    <h4>Tapo kamera robí veľa prázdnych klipov</h4>
    <p>O nahrávaní rozhoduje sama kamera. V aplikácii Tapo jej v nastavení detekcie pohybu znížte citlivosť alebo vyberte oblasť bez cesty a stromov. Čo je mimo nej, kamera potom nenahrá.</p>
    <h4>Iný používateľ nič nevidí</h4>
    <p>Povoľte mu kamery v časti <b>Nastavenia → Používatelia</b>.</p>
    <h4>Klip má zlú značku alebo žiadnu</h4>
    <p>Zlú značku opravíte v ponuke klipu. Niečo malé, vzdialené alebo napoly skryté môže prehliadnuť, samotný klip však máte v každom prípade. Ak sa to opakuje, pomôže <b>Nastavenia → Prístup pre ladenie</b>.</p>
    <h4>História ukazuje chýbajúce snímky</h4>
    <p>go2rtc nestihlo spraviť obrázok. Pár sekúnd sem-tam nevadí, NVR vtedy nahráva aj bez overenia. Ak to trvá, zvoľte kamere menší <b>stream pre detekciu a mriežku</b>.</p>
    <h4>Disk sa plní, hoci nahrávok je málo</h4>
    <p>Miesto berie niečo iné. V Home Assistante pozrite <b>Nastavenia → Systém → Úložisko</b>, často sú to zálohy alebo databáza.</p>`] },
];

// "zaznam" finds "záznam", too.

/** Opens the guide at the topic about a view. */
/** The topics that the user can make use of. */
const visible = () => TOPICS.filter(topic => topic.show?.() ?? true).map(topic => {
  const [title, text] = own('help')[topic.id] || topic[lang() === 'sk' ? 'sk' : 'en'];
  return { ...topic, title, text };
});
/** Titles and texts, for the search. */
export const guide = () => visible().map(({ title, text }) => ({ title, text: `${title} ${text.replace(/<[^>]*>/g, ' ')}` }));

/** view: whose topic is unfolded, query: what is searched for. */
export function openHelp(view, query = '') {
  const topics = visible().map(({ title, text, ...topic }) => {
    const box = h('details', {}, h('summary', {}, icon(topic.icon), title), h('div', { innerHTML: text }));
    return { view: topic.view, box, words: plain(box.textContent) };
  });
  const first = topics.find(topic => topic.view === view);
  const none = h('p', { class: 'hint', hidden: true }, t('help_none'));
  const input = h('input', { type: 'search', value: query, placeholder: t('help_search'), 'aria-label': t('help_search') });
  const search = () => {
    const words = plain(input.value).split(/\s+/).filter(Boolean);
    const found = topics.filter(topic => words.every(word => topic.words.includes(word)));
    for (const topic of topics) {
      topic.box.hidden = !found.includes(topic);
      topic.box.open = words.length ? found.length <= 2 && found.includes(topic) : topic === first;
    }
    none.hidden = found.length > 0;
  };
  input.oninput = search;
  search();
  const dialog = openDialog({ title: t('help'), body: h('div', { class: 'help' }, h('label', { class: 'search' }, icon('search'), input), topics.map(topic => topic.box), none, h('button', { type: 'button', class: 'btn plain', onclick: () => { dialog.close(); openNews(); } }, icon('star'), t('news'))) });
}

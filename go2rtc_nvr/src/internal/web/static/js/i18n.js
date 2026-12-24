import { haLanguage } from './ha.js';

// Texts as key: [English, Slovak].
const T = {
  nav_live: ['Live', 'Naživo'],
  nav_playback: ['Playback', 'Záznamy'],
  nav_events: ['Events', 'Udalosti'],
  nav_settings: ['Settings', 'Nastavenia'],
  help: ['Help', 'Pomocník'],
  error: ['Something went wrong', 'Niečo sa nepodarilo'],
  offline: ['Connection to the NVR lost, reconnecting…', 'Spojenie s NVR sa prerušilo, pripájam…'],
  close: ['Close', 'Zavrieť'],
  more: ['More options', 'Ďalšie možnosti'],
  ha_menu: ['Home Assistant menu', 'Menu Home Assistanta'],
  today: ['Today', 'Dnes'],
  yesterday: ['Yesterday', 'Včera'],
  new: ['New', 'Nové'],
  undo: ['Undo', 'Vrátiť späť'],
  cancel: ['Cancel', 'Zrušiť'],
  save: ['Save', 'Uložiť'],
  saved: ['Saved', 'Uložené'],
  delete: ['Delete', 'Zmazať'],
  edit: ['Edit', 'Upraviť'],
  pip: ['Picture in picture', 'Obraz v obraze'],
  pip_failed: ['Picture in picture is not available here', 'Obraz v obraze tu nie je dostupný'],
  download: ['Download MP4', 'Stiahnuť MP4'],
  fullscreen: ['Fullscreen', 'Celá obrazovka'],
  sound: ['Sound', 'Zvuk'],
  camera: ['Camera', 'Kamera'],
  day: ['Day', 'Deň'],

  search_cameras: ['Search camera', 'Hľadať kameru'],
  show_disabled: ['Show disabled cameras', 'Zobraziť aj vypnuté kamery'],
  show_diag: ['Motion diagnostics', 'Diagnostika pohybu'],
  cols_auto: ['Automatic layout', 'Automatické rozloženie'],
  cols_1: ['1 camera per row', '1 kamera v riadku'],
  cols_2: ['2 cameras per row', '2 kamery v riadku'],
  cols_3: ['3 cameras per row', '3 kamery v riadku'],
  cols_4: ['4 cameras per row', '4 kamery v riadku'],
  wall: ['Video wall', 'Stena kamier'],
  all: ['All', 'Všetky'],
  live_empty: ['No cameras to display. Enable a camera in Settings or let the NVR search go2rtc.', 'Žiadne kamery na zobrazenie. Zapnite kameru v Nastaveniach alebo ich nechajte vyhľadať v go2rtc.'],
  discover_cams: ['Find cameras', 'Vyhľadať kamery'],
  discovered: ['New cameras: {n}', 'Nové kamery: {n}'],
  recent: ['Recent recordings', 'Posledné záznamy'],
  no_recordings: ['No recordings', 'Žiadne záznamy'],
  cam_removed: ['Removed camera, recordings kept', 'Odstránená kamera, záznamy ostali'],
  cam_disabled: ['Camera is disabled', 'Kamera je vypnutá'],
  enable: ['Enable camera', 'Zapnúť kameru'],
  disable: ['Disable camera', 'Vypnúť kameru'],
  move_before: ['Move forward', 'Posunúť dopredu'],
  move_after: ['Move back', 'Posunúť dozadu'],
  preview: ['Preview', 'Náhľad'],
  connecting: ['Connecting…', 'Pripájam…'],
  unsupported: ['This browser cannot play {codec}. Recording is not affected.', 'Tento prehliadač nevie prehrať {codec}. Nahrávania sa to netýka.'],
  no_mse: ['This browser does not support live video.', 'Tento prehliadač nepodporuje živé video.'],
  retrying: ['{error} Retrying…', '{error} Skúšam znova…'],
  motion: ['Motion', 'Pohyb'],
  manual: ['Manual', 'Ručne'],
  continuous: ['Continuous', 'Nepretržite'],
  record: ['Record now', 'Nahrávať'],
  record_stop: ['Stop recording', 'Zastaviť nahrávanie'],
  snapshot: ['Snapshot', 'Snímka'],
  open_recordings: ['Recordings', 'Záznamy'],
  quality: ['Always in HD', 'Vždy v HD'],
  diag_gop: ['P-frame {last} B, limit {limit} B', 'P-snímka {last} B, prah {limit} B'],
  diag_jpeg: ['Changed area {n} %', 'Zmena plochy {n} %'],
  diag_none: ['Detection is off', 'Detekcia je vypnutá'],

  day_prev: ['Previous day', 'Predchádzajúci deň'],
  day_next: ['Next day', 'Nasledujúci deň'],
  month_prev: ['Previous month', 'Predchádzajúci mesiac'],
  month_next: ['Next month', 'Nasledujúci mesiac'],
  latest: ['Latest', 'Najnovšie'],
  save_picture: ['Save picture (S)', 'Uložiť obrázok (S)'],
  copy_link: ['Copy link to this moment', 'Kopírovať odkaz na tento okamih'],
  link_copied: ['Link copied', 'Odkaz je skopírovaný'],
  mode_single: ['One camera', 'Jedna kamera'],
  mode_together: ['Together', 'Spolu'],
  prev_clip: ['Previous clip (←)', 'Predchádzajúci klip (←)'],
  next_clip: ['Next clip (→)', 'Nasledujúci klip (→)'],
  back_10: ['Back 10 s (J)', 'Späť o 10 s (J)'],
  fwd_10: ['Forward 10 s (L)', 'Dopredu o 10 s (L)'],
  play_pause: ['Play / pause (Space)', 'Prehrať / pozastaviť (medzerník)'],
  speed: ['Playback speed', 'Rýchlosť prehrávania'],
  skip_gaps: ['Skip time without recordings', 'Preskakovať čas bez záznamu'],
  zoom: ['Visible time span', 'Zobrazený úsek'],
  zoom_in: ['Zoom in (+)', 'Priblížiť (+)'],
  zoom_out: ['Zoom out (−)', 'Oddialiť (−)'],
  timeline: ['Timeline', 'Časová os'],
  lock: ['Lock: never delete automatically', 'Zamknúť: nikdy nemazať automaticky'],
  unlock: ['Unlock', 'Odomknúť'],
  locked: ['Locked', 'Zamknuté'],
  is_locked: ['The recording is locked. Unlock it first.', 'Záznam je zamknutý. Najprv ho odomknite.'],
  locked_kept: ['Locked recordings were kept: {n}', 'Zamknuté záznamy zostali: {n}'],
  export: ['Export a section', 'Exportovať úsek'],
  range_from: ['Start here', 'Začiatok tu'],
  range_to: ['End here', 'Koniec tu'],
  export_none: ['No recordings in this section', 'V tomto úseku nie je žiadny záznam'],
  export_hint: ['One file per camera, without the gaps between clips and without loss of quality. It may start a few seconds earlier, at the nearest full frame.', 'Jeden súbor na kameru, bez medzier medzi klipmi a bez straty kvality. Začiatok môže byť o pár sekúnd skôr, na najbližšej úplnej snímke.'],
  gap: ['No recording', 'Bez záznamu'],
  gap_next: ['next at {time}', 'ďalší o {time}'],
  focus: ['Enlarge camera', 'Zväčšiť kameru'],
  unfocus: ['Back to all cameras', 'Späť na všetky kamery'],
  playback_failed: ['Clip cannot be played', 'Klip sa nedá prehrať'],
  clips_n: ['Clips: {n}', 'Klipy: {n}'],
  select_clips: ['Select clips', 'Vybrať klipy'],
  select_all: ['All', 'Všetky'],
  delete_n: ['Delete ({n})', 'Zmazať ({n})'],
  confirm_del_clips: ['Delete {n} recording(s)? This cannot be undone.', 'Zmazať nahrávky ({n})? Nedá sa to vrátiť späť.'],
  delete_title: ['Delete recordings?', 'Zmazať nahrávky?'],
  deleted_one: ['Recording deleted', 'Nahrávka je zmazaná'],
  deleted_n: ['Deleted recordings: {n}', 'Zmazané nahrávky: {n}'],
  all_cameras: ['All cameras', 'Všetky kamery'],
  all_days: ['All days', 'Všetky dni'],
  load_more: ['Load more', 'Načítať ďalšie'],

  nvr_name: ['NVR name', 'Názov NVR'],
  theme: ['Theme', 'Téma'],
  theme_auto: ['Same as Home Assistant', 'Rovnaká ako v Home Assistante'],
  theme_light: ['Light', 'Svetlá'],
  theme_dark: ['Dark', 'Tmavá'],
  language: ['Language', 'Jazyk'],
  lang_auto: ['Same as Home Assistant', 'Rovnaký ako v Home Assistante'],
  device_hint: ['Theme and language apply to this device only.', 'Téma a jazyk platia iba pre toto zariadenie.'],
  about_line: ['Recordings: {n} · memory: {mb} MB', 'Nahrávky: {n} · pamäť: {mb} MB'],

  storage: ['Storage', 'Úložisko'],
  storage_path: ['Folder for recordings', 'Priečinok pre nahrávky'],
  storage_hint: ['Network storage added in Home Assistant (Settings → System → Storage) appears under /media or /share. Existing recordings stay in the old folder.', 'Sieťové úložisko pridané v Home Assistante (Nastavenia → Systém → Úložisko) nájdete pod /media alebo /share. Existujúce nahrávky zostanú v starom priečinku.'],
  quota: ['Quota (GB, 0 = unlimited)', 'Kvóta (GB, 0 = bez limitu)'],
  retention: ['Keep for (days, 0 = forever)', 'Uchovať (dní, 0 = navždy)'],
  bar_rec: ['Recordings', 'Nahrávky'],
  bar_locked: ['Locked', 'Zamknuté'],
  bar_other: ['Other data', 'Iné dáta'],
  bar_free: ['Free', 'Voľné'],
  quota_line: ['Quota: {used} of {max}', 'Kvóta: {used} z {max}'],
  low_space: ['Only {free} left on the disk. The NVR is deleting its oldest recordings, but keeps the last day and locked ones. Something else is probably filling the disk.', 'Na disku zostáva už len {free}. NVR maže svoje najstaršie nahrávky, posledný deň a zamknuté však ponechá. Disk zrejme zapĺňa niečo iné.'],
  test_write: ['Test folder', 'Otestovať priečinok'],
  write_ok: ['Folder is writable, {free} free', 'Do priečinka sa dá zapisovať, voľných {free}'],
  clean_now: ['Clean up now', 'Vyčistiť teraz'],

  appearance: ['Appearance', 'Vzhľad'],
  servers: ['go2rtc servers', 'Servery go2rtc'],
  add_server: ['Add server', 'Pridať server'],
  edit_server: ['Server {name}', 'Server {name}'],
  no_servers: ['No go2rtc server yet.', 'Zatiaľ žiadny server go2rtc.'],
  name: ['Name', 'Názov'],
  url: ['URL', 'URL adresa'],
  username: ['Username (optional)', 'Používateľ (nepovinné)'],
  password: ['Password (optional)', 'Heslo (nepovinné)'],
  password_keep: ['Password (empty = keep)', 'Heslo (prázdne = ponechať)'],
  insecure_tls: ['Accept an untrusted TLS certificate', 'Povoliť nedôveryhodný TLS certifikát'],
  find_after_add: ['Find cameras right away', 'Hneď vyhľadať kamery'],
  test: ['Test connection', 'Otestovať spojenie'],
  test_ok: ['Connected: go2rtc {version}, {n} streams', 'Spojenie funguje: go2rtc {version}, streamy: {n}'],
  cameras_n: ['cameras: {n}', 'kamery: {n}'],
  confirm_del_server: ['Remove server {name} and its cameras? Recordings stay on disk.', 'Odstrániť server {name} aj s jeho kamerami? Nahrávky zostanú na disku.'],

  cameras: ['Cameras', 'Kamery'],
  add_camera: ['Add camera', 'Pridať kameru'],
  no_cameras: ['No cameras yet.', 'Zatiaľ žiadne kamery.'],
  confirm_del_camera: ['Remove camera {name}? Its recordings stay on disk.', 'Odstrániť kameru {name}? Jej nahrávky zostanú na disku.'],
  server: ['Server', 'Server'],
  main_stream: ['Recorded stream', 'Nahrávaný stream'],
  detect_stream: ['Stream for detection and grid (SD)', 'Stream pre detekciu a mriežku (SD)'],
  cam_enabled: ['Camera enabled', 'Kamera zapnutá'],
  zones: ['Detection zones', 'Zóny detekcie'],
  zones_hint: ['Draw rectangles with the mouse or finger. Motion counts only inside them; without zones the whole picture counts. Used by the hybrid and JPEG modes.', 'Myšou alebo prstom nakreslite obdĺžniky. Pohyb sa počíta len v nich, bez zón v celom obraze. Platí pre režimy hybrid a JPEG.'],
  zones_no_image: ['Snapshot is not available', 'Snímka nie je dostupná'],

  defaults: ['Recording and motion', 'Nahrávanie a pohyb'],
  mode: ['When to record', 'Kedy nahrávať'],
  mode_default: ['As in general settings', 'Podľa spoločného nastavenia'],
  mode_bitrate: ['Motion by bitrate (no load at all)', 'Pohyb podľa bitrate (úplne bez záťaže)'],
  mode_hybrid: ['Motion by bitrate, verified by snapshot', 'Pohyb podľa bitrate, overený snímkou'],
  mode_jpeg: ['Motion by snapshots', 'Pohyb podľa snímok'],
  mode_continuous: ['Always', 'Stále'],
  mode_off: ['Only manually', 'Iba ručne'],
  mode_hint: ['go2rtc needs ffmpeg to make a snapshot of an H.264/H.265 camera. Hybrid asks for one only when it has to; detection by bitrate never does.', 'Na snímku z H.264/H.265 kamery potrebuje go2rtc ffmpeg. Hybrid si ju pýta, len keď treba, detekcia podľa bitrate nikdy.'],
  pre_buffer: ['Before motion (s)', 'Pred pohybom (s)'],
  post_record: ['After motion (s)', 'Po pohybe (s)'],
  max_clip: ['Longest clip (s)', 'Najdlhší klip (s)'],
  advanced: ['Fine tuning', 'Jemné ladenie'],
  zero_default: ['0 = general setting', '0 = spoločné nastavenie'],
  sensitivity: ['Bitrate threshold (×, lower = more sensitive; adapts to the noise of the camera)', 'Prah bitrate (×, nižší = citlivejší; prispôsobuje sa šumu kamery)'],
  min_bytes: ['Smallest P-frame (B)', 'Najmenšia P-snímka (B)'],
  consecutive: ['Frames above the threshold', 'Snímok nad prahom'],
  jpeg_interval: ['Snapshot interval (ms)', 'Interval snímok (ms)'],
  jpeg_threshold: ['Brightness change (1–255)', 'Zmena jasu (1 – 255)'],
  jpeg_area: ['Changed area (%)', 'Zmenená plocha (%)'],
};

const HELP = {
  en: `
    <h3>Playback</h3>
    <ul>
      <li><b>One camera</b> shows a single camera in full size, <b>Together</b> plays several cameras at the same moment.</li>
      <li>Click the timeline to jump. Drag it to move, use the wheel or two fingers to zoom. Drag the time ruler to scrub.</li>
      <li><kbd>I</kbd> and <kbd>O</kbd> mark the start and end of a section to <b>export</b> as one file. <b>Locked</b> clips are never deleted automatically.</li>
      <li>In Together click <kbd>⤢</kbd> on a camera to enlarge it and keep the time. On a phone, double-tap the side of the picture to skip 10 s.</li>
    </ul>
    <h3>Keyboard</h3>
    <ul>
      <li><kbd>Space</kbd> play or pause, <kbd>J</kbd> <kbd>L</kbd> ±10 s, <kbd>,</kbd> <kbd>.</kbd> frame by frame</li>
      <li><kbd>←</kbd> <kbd>→</kbd> previous and next clip, <kbd>+</kbd> <kbd>−</kbd> zoom, <kbd>F</kbd> fullscreen, <kbd>M</kbd> sound</li>
      <li><kbd>1</kbd>–<kbd>9</kbd> choose a camera, <kbd>0</kbd> all of them, <kbd>S</kbd> save the picture</li>
    </ul>
    <h3>When to record</h3>
    <ul>
      <li><b>By bitrate</b>: a moving object makes compressed frames larger. Nothing is decoded, so there is no load. The threshold adapts to the noise of each camera; see <b>Motion diagnostics</b> in the live view.</li>
      <li><b>Verified by snapshot</b>: a jump in bitrate is confirmed by comparing two snapshots from go2rtc. Fewer false alarms and support for zones.</li>
      <li><b>By snapshots</b>: for cameras with a strictly constant bitrate.</li>
    </ul>
    <h3>Storage</h3>
    <ul><li>When the quota or the number of days is exceeded, the oldest clips are deleted automatically, and also when the disk itself is running full. Locked clips stay.</li></ul>`,
  sk: `
    <h3>Prehrávanie</h3>
    <ul>
      <li><b>Jedna kamera</b> ukáže jednu kameru na celú plochu, <b>Spolu</b> prehráva viac kamier v tom istom okamihu.</li>
      <li>Kliknutím na časovú os skočíte na daný čas. Ťahaním ju posúvate, kolieskom alebo dvoma prstami približujete. Ťahaním po pravítku s časom prechádzate záznamom.</li>
      <li><kbd>I</kbd> a <kbd>O</kbd> označia začiatok a koniec úseku, ktorý sa dá <b>exportovať</b> ako jeden súbor. <b>Zamknuté</b> klipy sa nikdy nezmažú samé.</li>
      <li>V režime Spolu kameru zväčšíte tlačidlom <kbd>⤢</kbd>, čas zostane zachovaný. V telefóne dvojitým ťuknutím na okraj obrazu preskočíte 10 s.</li>
    </ul>
    <h3>Klávesnica</h3>
    <ul>
      <li><kbd>medzerník</kbd> prehrať alebo pozastaviť, <kbd>J</kbd> <kbd>L</kbd> ±10 s, <kbd>,</kbd> <kbd>.</kbd> po snímkach</li>
      <li><kbd>←</kbd> <kbd>→</kbd> predchádzajúci a nasledujúci klip, <kbd>+</kbd> <kbd>−</kbd> priblíženie, <kbd>F</kbd> celá obrazovka, <kbd>M</kbd> zvuk</li>
      <li><kbd>1</kbd> až <kbd>9</kbd> výber kamery, <kbd>0</kbd> všetky, <kbd>S</kbd> uložiť obrázok</li>
    </ul>
    <h3>Kedy nahrávať</h3>
    <ul>
      <li><b>Podľa bitrate</b>: pohyb v obraze zväčší komprimované snímky. Nič sa nedekóduje, takže bez záťaže. Prah sa prispôsobuje šumu kamery, sledovať ho môžete v živom pohľade cez menu <b>⋮ → Diagnostika pohybu</b>.</li>
      <li><b>Overený snímkou</b>: skok bitrate potvrdí porovnanie dvoch snímok z go2rtc. Menej falošných poplachov a možnosť zón.</li>
      <li><b>Podľa snímok</b>: pre kamery s prísne konštantným bitrate.</li>
    </ul>
    <h3>Úložisko</h3>
    <ul><li>Po prekročení kvóty alebo počtu dní sa najstaršie klipy mažú samé, a takisto keď dochádza miesto na disku. Zamknuté klipy zostávajú.</li></ul>`,
};

export const langMode = () => localStorage.getItem('nvr_lang') || 'auto';
const choose = () => (/^(sk|cs)/.test(langMode() !== 'auto' ? langMode() : haLanguage() || navigator.language) ? 'sk' : 'en');
let current = choose();

export const lang = () => current;
export const helpHTML = () => HELP[current];

export function t(key, vars) {
  let text = T[key]?.[current === 'sk' ? 1 : 0] ?? key;
  for (const [k, v] of Object.entries(vars || {})) text = text.replace(`{${k}}`, v);
  return text;
}

/** Switches to "en", "sk" or "auto"; views redraw themselves on the "lang" event. */
export function setLang(next) {
  if (next === 'auto') localStorage.removeItem('nvr_lang');
  else localStorage.setItem('nvr_lang', next);
  current = choose();
  translate();
  document.dispatchEvent(new Event('lang'));
}

export function translate(root = document) {
  document.documentElement.lang = current;
  for (const el of root.querySelectorAll('[data-i18n]')) el.textContent = t(el.dataset.i18n);
  for (const el of root.querySelectorAll('[data-i18n-ph]')) el.placeholder = t(el.dataset.i18nPh);
  for (const el of root.querySelectorAll('[data-i18n-title]')) {
    el.title = t(el.dataset.i18nTitle);
    el.setAttribute('aria-label', el.title);
  }
}

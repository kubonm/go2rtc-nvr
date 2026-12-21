const I18N = {
  sk: {
    console_sub: "NVR Konzola",
    nav_live: "Živý dohľad",
    nav_playback: "Prehrávanie",
    nav_events: "Udalosti",
    nav_settings: "Servery & Systém",
    stat_servers: "Servery",
    stat_cameras: "Aktívne kamery",
    stat_recording: "Práve nahráva",
    stat_storage: "Úložisko",
    stat_free: "Voľné miesto",
    rename_nvr_hint: "Kliknutím premenujete NVR server",
    rename_nvr_prompt: "Zadajte nový názov tohto NVR servera:",
    nvr_renamed: "Názov NVR servera aktualizovaný",
    search_cameras: "Hľadať kameru...",
    show_disabled: "Aj vypnuté",
    show_diag: "Diagnostika",
    wall_fs: "Stena",
    discover_cams: "Objaviť kamery",
    live_empty: "Žiadne kamery na zobrazenie. Zapnite kamery alebo pridajte go2rtc server v sekcii Servery & Systém.",
    recent_recordings: "Posledné záznamy",
    view_all: "Zobraziť všetky →",
    no_recordings_yet: "Zatiaľ žiadne uložené záznamy.",
    all_cameras: "Všetky kamery",
    all_days: "Všetky dni",
    all_events: "Všetky udalosti",
    all_servers: "Všetky",
    trig_motion: "Pohyb",
    trig_manual: "Manuálne",
    trig_continuous: "Kontinuálne",
    autoplay_next: "Auto-prehrať ďalší",
    refresh: "Obnoviť",
    select_recording: "Vyberte záznam zo zoznamu alebo časovej osi",
    shortcuts_hint: "Skratky: Space (Play/Pause), J/L (-10s/+10s), F (celá obrazovka), M (stlmiť), ←/→ (klip)",
    prev_clip: "Predch.",
    next_clip: "Ďalšia",
    delete: "Zmazať",
    timeline_title: "NVR Časová os",
    clips_list: "Zoznam klipov",
    no_recordings_filter: "Žiadne nahrávky pre zvolený filter.",
    no_events_filter: "Žiadne udalosti pre zvolený filter.",
    nvr_identity_title: "Identita tohto NVR servera",
    nvr_identity_sub: "Zobrazuje sa v hlavičke konzoly, v názve karty a v bočnom paneli",
    nvr_server_name: "Názov NVR servera",
    rename_nvr_btn: "Premenovať NVR server",
    storage_title: "Úložisko nahrávok (lokálne & sieťové)",
    storage_sub: "Vyberte lokálny priečinok, pripojený NAS v Home Assistant (/media/...) alebo sieťovú SMB/UNC cestu (\\\\server\\zdielanie)",
    storage_path_label: "Cesta priečinka pre nahrávky",
    test_write: "Otestovať zápis",
    save_storage: "Uložiť úložisko",
    storage_ha_tip: "Tip pre Home Assistant: Sieťové úložisko (SMB/NFS) pripojené v Nastavenia → Systém → Úložisko sa automaticky zobrazí pod /media/... alebo /share/...",
    storage_free_fmt: "{free} voľných z {total}",
    quota_usage: "Využitie kvóty nahrávok (FIFO rotácia)",
    quota_gb_label: "Kvóta (GB, 0 = ∞)",
    quota_unlimited: "neobmedzená kvóta",
    rotate_now: "Rotovať teraz",
    toast_rotated: "Rotácia hotová: vymazaných {n} starších klipov",
    toast_storage_ok: "Zápis úspešný ({free} voľných)",
    toast_storage_saved: "Úložisko a kvóta uložené",
    go2rtc_servers_title: "go2rtc Servery",
    go2rtc_servers_sub: "Pripojte ľubovoľný počet go2rtc serverov, upravujte ich mená a objavujte kamery",
    discover_all: "Objaviť zo všetkých",
    add_server_btn: "Pridať go2rtc server",
    server_name: "Meno servera",
    server_url: "URL adresa",
    username_opt: "Používateľ (voliteľné)",
    password_opt: "Heslo (voliteľné)",
    new_password_opt: "Nové heslo (prázdne = ponechať)",
    insecure_tls: "Ignorovať neoverený TLS certifikát",
    discover_after_add: "Po pridaní hneď objaviť kamery",
    add_server_submit: "Pridať server",
    cancel: "Zrušiť",
    defaults_title: "Predvolené parametre",
    motion_mode: "Režim detekcie pohybu",
    mode_default: "Predvolený globálny",
    mode_bitrate: "Bitrate (full-GOP P-frame, 0% CPU)",
    mode_hybrid: "Hybrid (bitrate + JPEG overenie, odporúčaný)",
    mode_jpeg: "JPEG diff (periodické snímky)",
    mode_continuous: "Kontinuálne nahrávanie",
    mode_off: "Vypnutá detekcia (len manuálne)",
    pre_buffer: "Pre-buffer (s)",
    post_record: "Donahrávanie (s)",
    max_clip: "Max dĺžka klipu (s)",
    retention_days: "Retencia (dní, 0 = ∞)",
    max_gb: "Max disk (GB, 0 = ∞)",
    bitrate_sens: "Citlivosť Bitrate (×)",
    bitrate_min: "Min P-frame bajty",
    bitrate_consec: "Počet snímok nad prahom",
    jpeg_interval: "JPEG interval (ms)",
    jpeg_area: "JPEG zmena plochy (%)",
    save_defaults: "Uložiť parametre",
    cameras_title: "Kamery",
    add_cam_btn: "Pridať kameru",
    go2rtc_server: "go2rtc Server",
    cam_name: "Názov kamery",
    main_stream: "Hlavný stream",
    detect_stream: "Detekčný stream (SD / JPEG)",
    add_cam_submit: "Pridať kameru",
    cam_sens_hint: "Citlivosť Bitrate (0 = predvol., napr. 1.85)",
    cam_pre_hint: "Pre-buffer (s, 0 = predvol.)",
    cam_post_hint: "Donahrávanie (s, 0 = predvol.)",
    cam_active_toggle: "Aktívna kamera (NVR monitoring & nahrávanie)",
    save: "Uložiť zmeny",
    save_server: "Uložiť server",
    cam_disabled_label: "Kamera je vypnutá",
    enable_nvr_btn: "Zapnúť NVR",
    quick_preview_btn: "Rýchly náhľad",
    badge_connecting: "PRIPÁJA SA",
    badge_off: "VYPNUTÁ",
    badge_motion: "POHYB",
    snapshot_btn: "Snímka",
    sound_on: "Zvuk",
    sound_off: "Stíšiť",
    rec_start: "REC",
    rec_stop: "Stop REC",
    diag_off: "Detekcia vypnutá",
    diag_jpeg: "JPEG zmena",
    diag_cont: "Kontinuálne nahrávanie",
    diag_manual: "Manuálny režim",
    diag_gop: "GOP priem",
    diag_thr: "prah",
    diag_score: "Skóre",
    score_word: "skóre",
    edit: "Upraviť",
    test_conn: "Test spojenia",
    testing: "Testujem...",
    streams_word: "streamov",
    cams_word: "kamier",
    active_word: "Aktívna",
    disabled_word: "Vypnutá",
    enable_word: "Zapnúť",
    disable_word: "Vypnúť",
    no_servers: "Zatiaľ nie je pridaný žiadny go2rtc server.",
    confirm_del_rec: "Zmazať túto nahrávku?",
    confirm_del_srv: "Odstrániť server {name} vrátane jeho kamier?",
    confirm_del_cam: "Odstrániť kameru {name}?",
    toast_rec_deleted: "Nahrávka zmazaná",
    confirm_del_bulk: "Zmazať {n} vybraných nahrávok?",
    toast_bulk_deleted: "Zmazaných {n} nahrávok",
    delete_selected: "Zmazať ({n})",
    quality_badge_hint: "SD v mriežke / HD na celej obrazovke (kliknutím prepnúť)",
    toast_cam_saved: "Nastavenie kamery uložené",
    toast_cam_added: "Kamera pridaná",
    toast_srv_saved: "Server aktualizovaný",
    toast_srv_added: "Server pridaný",
    toast_defaults_saved: "Predvolené parametre uložené",
    toast_discovered: "Objavených {n} nových kamier",
    clips_word: "klipov",
    srv_1: "1 server",
    srv_2_4: "{n} servery",
    srv_n: "{n} serverov",
    modal_cam_title: "Nastavenie: {name}",
    modal_srv_title: "Upraviť server: {name}",
    theme_system: "Téma: Podľa systému",
    theme_light: "Svetlá téma",
    theme_dark: "Tmavá téma",
    help_title: "Pomocník & Návod",
    close: "Zavrieť",
    help_html: `
      <h4>Režimy detekcie pohybu (nízke HW nároky)</h4>
      <ul>
        <li><code>hybrid</code> *(odporúčaný)*: P-frame skok hneď spustí 1× overenie cez JPEG (eliminuje falošné výkyvy bitrate) + pomalá záložná JPEG kontrola pre CBR.</li>
        <li><code>bitrate</code>: Sleduje len veľkosť P-frame paketov za celý GOP (~0 % CPU, žiadne dekódovanie).</li>
        <li><code>jpeg</code>: Periodické porovnávanie snímok <code>/api/frame.jpeg</code> na 64×36 mriežke (vhodné pre prísne CBR kamery).</li>
      </ul>
      <h4>Úložisko &amp; FIFO rotácia</h4>
      <ul>
        <li>Nastavte lokálnu cestu, sieťovú UNC cestu (<code>\\\\NAS\\nvr</code>) alebo priečinok v Home Assistant (<code>/media/...</code>).</li>
        <li>Po prekročení kvóty (GB) alebo počtu dní sa najstaršie záznamy automaticky mažú hneď po uložení nového klipu.</li>
      </ul>
      <h4>Klávesové skratky (Prehrávanie)</h4>
      <ul>
        <li><code>Space</code>: Play / Pause · <code>J</code> / <code>L</code>: -10s / +10s · <code>←</code> / <code>→</code>: predchádzajúci / ďalší klip · dvojklik na video: celá obrazovka.</li>
      </ul>
    `,
  },
  en: {
    console_sub: "NVR Console",
    nav_live: "Live View",
    nav_playback: "Playback",
    nav_events: "Events",
    nav_settings: "Servers & System",
    stat_servers: "Servers",
    stat_cameras: "Active cameras",
    stat_recording: "Recording now",
    stat_storage: "Storage",
    stat_free: "Free space",
    rename_nvr_hint: "Click to rename this NVR server",
    rename_nvr_prompt: "Enter new name for this NVR server:",
    nvr_renamed: "NVR server name updated",
    search_cameras: "Search camera...",
    show_disabled: "Show disabled",
    show_diag: "Diagnostics",
    wall_fs: "Wall",
    discover_cams: "Discover cameras",
    live_empty: "No cameras to display. Enable cameras or add a go2rtc server in Servers & System.",
    recent_recordings: "Recent recordings",
    view_all: "View all →",
    no_recordings_yet: "No recordings saved yet.",
    all_cameras: "All cameras",
    all_days: "All days",
    all_events: "All events",
    all_servers: "All",
    trig_motion: "Motion",
    trig_manual: "Manual",
    trig_continuous: "Continuous",
    autoplay_next: "Auto-play next",
    refresh: "Refresh",
    select_recording: "Select a recording from the list or timeline",
    shortcuts_hint: "Shortcuts: Space (Play/Pause), J/L (-10s/+10s), F (fullscreen), M (mute), ←/→ (clip)",
    prev_clip: "Prev",
    next_clip: "Next",
    delete: "Delete",
    timeline_title: "NVR Timeline",
    clips_list: "Clips",
    no_recordings_filter: "No recordings match the selected filter.",
    no_events_filter: "No events match the selected filter.",
    nvr_identity_title: "NVR Server Identity",
    nvr_identity_sub: "Displayed in the top bar, browser tab title, and navigation rail",
    nvr_server_name: "NVR Server Name",
    rename_nvr_btn: "Rename NVR server",
    storage_title: "Recordings Storage (Local & Network)",
    storage_sub: "Pick a local folder, Home Assistant mounted NAS (/media/...), or UNC network share (\\\\server\\share)",
    storage_path_label: "Recordings folder path",
    test_write: "Test write",
    save_storage: "Save storage",
    storage_ha_tip: "Home Assistant tip: Network storage (SMB/NFS) added in Settings → System → Storage appears under /media/... or /share/...",
    storage_free_fmt: "{free} free of {total}",
    quota_usage: "Recordings quota usage (FIFO rotation)",
    quota_gb_label: "Quota (GB, 0 = ∞)",
    quota_unlimited: "unlimited",
    rotate_now: "Rotate now",
    toast_rotated: "Rotation finished: removed {n} older clip(s)",
    toast_storage_ok: "Write check OK ({free} free)",
    toast_storage_saved: "Storage & quota saved",
    go2rtc_servers_title: "go2rtc Servers",
    go2rtc_servers_sub: "Connect any number of go2rtc servers, customize their names, and discover cameras",
    discover_all: "Discover all",
    add_server_btn: "Add go2rtc server",
    server_name: "Server name",
    server_url: "Server URL",
    username_opt: "Username (optional)",
    password_opt: "Password (optional)",
    new_password_opt: "New password (blank = keep)",
    insecure_tls: "Ignore untrusted TLS certificate",
    discover_after_add: "Discover cameras immediately",
    add_server_submit: "Add server",
    cancel: "Cancel",
    defaults_title: "Default Recording & Motion Settings",
    motion_mode: "Motion detection mode",
    mode_default: "Global default",
    mode_bitrate: "Bitrate (full-GOP P-frame, 0% CPU)",
    mode_hybrid: "Hybrid (bitrate + JPEG verify, recommended)",
    mode_jpeg: "JPEG diff (periodic snapshots)",
    mode_continuous: "Continuous recording",
    mode_off: "Detection off (manual only)",
    pre_buffer: "Pre-buffer (s)",
    post_record: "Post-record (s)",
    max_clip: "Max clip length (s)",
    retention_days: "Retention (days, 0 = ∞)",
    max_gb: "Max storage (GB, 0 = ∞)",
    bitrate_sens: "Bitrate sensitivity (×)",
    bitrate_min: "Min P-frame bytes",
    bitrate_consec: "Frames over threshold",
    jpeg_interval: "JPEG interval (ms)",
    jpeg_area: "JPEG changed area (%)",
    save_defaults: "Save defaults",
    cameras_title: "Cameras",
    add_cam_btn: "Add camera",
    go2rtc_server: "go2rtc Server",
    cam_name: "Camera name",
    main_stream: "Main stream",
    detect_stream: "Detection stream (SD / JPEG)",
    add_cam_submit: "Add camera",
    cam_sens_hint: "Bitrate sensitivity (0 = default, e.g. 1.85)",
    cam_pre_hint: "Pre-buffer (s, 0 = default)",
    cam_post_hint: "Post-record (s, 0 = default)",
    cam_active_toggle: "Active camera (NVR monitoring & recording)",
    save: "Save changes",
    save_server: "Save server",
    cam_disabled_label: "Camera is disabled",
    enable_nvr_btn: "Enable NVR",
    quick_preview_btn: "Quick preview",
    badge_connecting: "CONNECTING",
    badge_off: "DISABLED",
    badge_motion: "MOTION",
    snapshot_btn: "Snapshot",
    sound_on: "Audio",
    sound_off: "Mute",
    rec_start: "REC",
    rec_stop: "Stop REC",
    diag_off: "Detection disabled",
    diag_jpeg: "JPEG delta",
    diag_cont: "Continuous recording",
    diag_manual: "Manual mode",
    diag_gop: "GOP avg",
    diag_thr: "thr",
    diag_score: "Score",
    score_word: "score",
    edit: "Edit",
    test_conn: "Test",
    testing: "Testing...",
    streams_word: "streams",
    cams_word: "cameras",
    active_word: "Active",
    disabled_word: "Disabled",
    enable_word: "Enable",
    disable_word: "Disable",
    no_servers: "No go2rtc servers configured yet.",
    confirm_del_rec: "Delete this recording?",
    confirm_del_srv: "Remove server {name} and its cameras?",
    confirm_del_cam: "Remove camera {name}?",
    toast_rec_deleted: "Recording deleted",
    confirm_del_bulk: "Delete {n} selected recording(s)?",
    toast_bulk_deleted: "Deleted {n} recording(s)",
    delete_selected: "Delete ({n})",
    quality_badge_hint: "SD in grid / HD in Fullscreen (click to toggle)",
    toast_cam_saved: "Camera settings saved",
    toast_cam_added: "Camera added",
    toast_srv_saved: "Server updated",
    toast_srv_added: "Server added",
    toast_defaults_saved: "Default settings saved",
    toast_discovered: "Discovered {n} new camera(s)",
    clips_word: "clips",
    srv_1: "1 server",
    srv_2_4: "{n} servers",
    srv_n: "{n} servers",
    modal_cam_title: "Camera: {name}",
    modal_srv_title: "Edit server: {name}",
    theme_system: "Theme: System",
    theme_light: "Light theme",
    theme_dark: "Dark theme",
    help_title: "Help & Quick Guide",
    close: "Close",
    help_html: `
      <h4>Motion Detection Modes (Ultra-Low Hardware Load)</h4>
      <ul>
        <li><code>hybrid</code> *(recommended)*: P-frame spike triggers instant JPEG pixel verification (blocks false VBR/encoder triggers) plus slow periodic JPEG check for CBR cameras.</li>
        <li><code>bitrate</code>: Monitors rolling full-GOP P-frame byte averages only (~0% CPU, zero video decoding).</li>
        <li><code>jpeg</code>: Periodic pure-Go <code>/api/frame.jpeg</code> 64×36 luma grid comparison.</li>
      </ul>
      <h4>Storage &amp; FIFO Quota Rotation</h4>
      <ul>
        <li>Use any local directory, Windows UNC network share (<code>\\\\NAS\\nvr</code>), or Home Assistant network storage under <code>/media/...</code>.</li>
        <li>When the GB quota or retention days limit is reached, oldest clips are rotated out automatically after each new recording.</li>
      </ul>
      <h4>Playback Shortcuts</h4>
      <ul>
        <li><code>Space</code>: Play / Pause · <code>J</code> / <code>L</code>: -10s / +10s · <code>←</code> / <code>→</code>: previous / next clip · double-click video: fullscreen.</li>
      </ul>
    `,
  },
};

function detectLang() {
  const saved = localStorage.getItem("nvr_lang");
  if (saved === "sk" || saved === "en") return saved;
  return "en";
}

const state = {
  lang: detectLang(),
  theme: localStorage.getItem("nvr_theme") || "system",
  serverName: "go2rtc NVR",
  servers: [],
  cameras: [],
  recordings: [],
  dates: [],
  activeRecId: null,
  livePlayers: new Map(),
  liveGridCols: "auto",
  fullscreenCamId: null,
  forcedHD: new Set(),
  selectedRecIds: new Set(),
  showDisabled: false,
  serverFilter: "",
  searchQuery: "",
  config: null,
  lastHealth: null,
};

function t(key, vars) {
  const dict = I18N[state.lang] || I18N.en;
  let str = dict[key] || I18N.en[key] || key;
  if (vars) {
    for (const [k, v] of Object.entries(vars)) {
      str = str.replace(`{${k}}`, String(v));
    }
  }
  return str;
}

function apiURL(rel) {
  return new URL(rel.replace(/^\/+/, ""), document.baseURI).toString();
}

function wsURL(rel) {
  const u = new URL(rel.replace(/^\/+/, ""), document.baseURI);
  u.protocol = u.protocol === "https:" ? "wss:" : "ws:";
  return u.toString();
}

const SVG_PATHS = {
  cam: "M17 10.5V7c0-.55-.45-1-1-1H4c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.55 0 1-.45 1-1v-3.5l4 4v-11l-4 4z",
  cam_off: "M21 6.5l-4 4V7c0-.55-.45-1-1-1H9.82L21 17.18V6.5zM3.27 2L2 3.27 4.73 6H4c-.55 0-1 .45-1 1v10c0 .55.45 1 1 1h12c.21 0 .39-.08.54-.18L19.73 21 21 19.73 3.27 2z",
  snap: "M9 2L7.17 4H4c-1.1 0-2 .9-2 2v12c0 1.1.9 2 2 2h16c1.1 0 2-.9 2-2V6c0-1.1-.9-2-2-2h-3.17L15 2H9zm3 15c-2.76 0-5-2.24-5-5s2.24-5 5-5 5 2.24 5 5-2.24 5-5 5z",
  tune: "M3 17v2h6v-2H3zM3 5v2h10V5H3zm10 16v-2h8v-2h-8v-2h-2v6h2zM7 9v2H3v2h4v2h2V9H7zm14 4v-2H11v2h10zm-6-4h2V7h4V5h-4V3h-2v6z",
  fs: "M7 14H5v5h5v-2H7v-3zm-2-4h2V7h3V5H5v5zm12 7h-3v2h5v-5h-2v3zM14 5v2h3v3h2V5h-5z",
  vol_off: "M16.5 12c0-1.77-1.02-3.29-2.5-4.03v2.21l2.45 2.45c.03-.2.05-.41.05-.63zm2.5 0c0 .94-.2 1.82-.54 2.64l1.51 1.51C20.63 14.91 21 13.5 21 12c0-4.28-2.99-7.86-7-8.77v2.06c2.89.86 5 3.54 5 6.71zM4.27 3L3 4.27 7.73 9H3v6h4l5 5v-6.73l4.25 4.25c-.67.52-1.42.93-2.25 1.18v2.06c1.38-.31 2.63-.95 3.69-1.81L19.73 21 21 19.73l-9-9L4.27 3zM12 4L9.91 6.09 12 8.18V4z",
  vol_on: "M3 9v6h4l5 5V4L7 9H3zm13.5 3c0-1.77-1.02-3.29-2.5-4.03v8.05c1.48-.73 2.5-2.25 2.5-4.02zM14 3.23v2.06c2.89.86 5 3.54 5 6.71s-2.11 5.85-5 6.71v2.06c4.01-.91 7-4.49 7-8.77s-2.99-7.86-7-8.77z",
  rec: "M12 7c-2.76 0-5 2.24-5 5s2.24 5 5 5 5-2.24 5-5-2.24-5-5-5z",
  stop: "M6 6h12v12H6z",
  eye: "M12 4.5C7 4.5 2.73 7.61 1 12c1.73 4.39 6 7.5 11 7.5s9.27-3.11 11-7.5c-1.73-4.39-6-7.5-11-7.5zM12 17c-2.76 0-5-2.24-5-5s2.24-5 5-5 5 2.24 5 5-2.24 5-5 5zm0-8c-1.66 0-3 1.34-3 3s1.34 3 3 3 3-1.34 3-3-1.34-3-3-3z",
  edit: "M3 17.25V21h3.75L17.81 9.94l-3.75-3.75L3 17.25zM20.71 7.04a1.003 1.003 0 0 0 0-1.42l-2.34-2.34a1.003 1.003 0 0 0-1.42 0l-1.83 1.83 3.75 3.75 1.84-1.82z",
  net: "M15.9 5c-.17 0-.32.09-.41.23l-.07.15-5.18 11.65c-.16.29-.26.61-.26.96 0 1.11.9 2.01 2.01 2.01.96 0 1.77-.68 1.96-1.59l.01-.03L16.4 5.5c0-.28-.22-.5-.5-.5zM1 9l2 2c2.88-2.88 6.79-4.08 10.53-3.62l1.19-2.68C9.89 3.84 4.74 5.27 1 9zm20 2l2-2c-1.64-1.64-3.55-2.82-5.59-3.57l-.53 2.82c1.5.62 2.9 1.53 4.12 2.75zm-4 4l2-2c-.8-.8-1.7-1.42-2.66-1.89l-.55 2.92c.42.27.83.59 1.21.97zM5 13l2 2c1.13-1.13 2.56-1.79 4.03-2l1.28-2.88c-2.63-.08-5.3.87-7.31 2.88z",
  refresh: "M17.65 6.35A7.958 7.958 0 0 0 12 4c-4.42 0-7.99 3.58-7.99 8s3.57 8 7.99 8c3.73 0 6.84-2.55 7.73-6h-2.08A5.99 5.99 0 0 1 12 18c-3.31 0-6-2.69-6-6s2.69-6 6-6c1.66 0 3.14.69 4.22 1.78L13 11h7V4l-2.35 2.35z",
  del: "M6 19c0 1.1.9 2 2 2h8c1.1 0 2-.9 2-2V7H6v12zM19 4h-3.5l-1-1h-5l-1 1H5v2h14V4z",
  download: "M5 20h14v-2H5v2zM19 9h-4V3H9v6H5l7 7 7-7z",
  play_circle: "M12 2C6.48 2 2 6.48 2 12s4.48 10 10 10 10-4.48 10-10S17.52 2 12 2zm-2 14.5v-9l6 4.5-6 4.5z",
  play: "M8 5v14l11-7z",
  pause: "M6 19h4V5H6v14zm8-14v14h4V5h-4z",
  motion: "M13.49 5.48c1.1 0 2-.9 2-2s-.9-2-2-2-2 .9-2 2 .9 2 2 2zm-3.6 13.9l1-4.4 2.1 2v6h2v-7.5l-2.1-2 .6-3c1.3 1.5 3.3 2.5 5.5 2.5v-2c-1.9 0-3.5-1-4.3-2.4l-1-1.6c-.4-.6-1-1-1.7-1-.3 0-.5.1-.8.1l-5.2 2.2v4.7h2v-3.4l1.8-.7-1.6 8.1-4.9-1-.4 2 7 1.4z",
  storage: "M2 20h20v-4H2v4zm2-3h2v2H4v-2zM2 4v4h20V4H2zm4 3H4V5h2v2zm-4 7h20v-4H2v4zm2-3h2v2H4v-2z",
};

function svgIcon(name, cls = "md-icon-sm") {
  const p = SVG_PATHS[name] || "";
  return `<svg viewBox="0 0 24 24" class="${cls}"><path d="${p}"/></svg>`;
}

function $(id) { return document.getElementById(id); }

function applyLang() {
  document.documentElement.lang = state.lang;
  document.querySelectorAll(".lang-btn").forEach(b => b.classList.toggle("active", b.dataset.lang === state.lang));
  document.querySelectorAll("[data-i18n]").forEach(el => {
    el.textContent = t(el.dataset.i18n);
  });
  document.querySelectorAll("[data-i18n-ph]").forEach(el => {
    el.placeholder = t(el.dataset.i18nPh);
  });
  document.querySelectorAll("[data-i18n-title]").forEach(el => {
    el.title = t(el.dataset.i18nTitle);
  });
  if ($("help-modal-body")) $("help-modal-body").innerHTML = t("help_html");
  if (state.lastHealth) renderHealth(state.lastHealth);
  populateCameraFilters();
  renderServerPills();
  renderLiveGrid();
  loadRecentStrip();
  if (document.querySelector('#tab-recordings.active')) loadRecordings();
  if (document.querySelector('#tab-events.active')) loadEventsGallery();
  if (document.querySelector('#tab-settings.active')) loadConfig();
}

document.querySelectorAll(".lang-btn").forEach(btn => {
  btn.addEventListener("click", () => {
    state.lang = btn.dataset.lang;
    localStorage.setItem("nvr_lang", state.lang);
    applyLang();
  });
});

function showToast(msg) {
  const el = $("toast");
  el.textContent = msg;
  el.classList.remove("hidden");
  clearTimeout(el._t);
  el._t = setTimeout(() => el.classList.add("hidden"), 3200);
}

function fmtBytes(b) {
  if (!b) return "0 B";
  if (b < 1024) return b + " B";
  if (b < 1024 * 1024) return (b / 1024).toFixed(1) + " KB";
  if (b < 1024 * 1024 * 1024) return (b / (1024 * 1024)).toFixed(1) + " MB";
  return (b / (1024 * 1024 * 1024)).toFixed(2) + " GB";
}

function fmtDur(sec) {
  sec = Math.max(0, Math.round(sec || 0));
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return m > 0 ? `${m}m ${String(s).padStart(2, "0")}s` : `${s}s`;
}

function fmtTime(iso) {
  if (!iso) return "";
  return new Date(iso).toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}

function fmtDateTime(iso) {
  if (!iso) return "";
  const d = new Date(iso);
  return d.toLocaleDateString() + " " + d.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}

// --- Clock ---
function updateClock() {
  $("live-clock").textContent = new Date().toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
}
setInterval(updateClock, 1000);
updateClock();

function stopPlaybackVideo() {
  const v = $("rec-video");
  if (!v) return;
  try {
    v.pause();
  } catch {}
}

// --- Navigation ---
function switchTab(tab) {
  document.querySelectorAll(".rail-item").forEach(b => b.classList.toggle("active", b.dataset.tab === tab));
  document.querySelectorAll(".tab-panel").forEach(p => p.classList.toggle("active", p.id === "tab-" + tab));
  if (tab === "live") {
    syncLivePlayers();
    loadRecentStrip();
  } else {
    stopAllLivePlayers();
  }
  if (tab !== "recordings") {
    stopPlaybackVideo();
  }
  if (tab === "recordings") loadRecordings();
  if (tab === "events") loadEventsGallery();
  if (tab === "settings") loadConfig();
}

document.querySelectorAll(".rail-item").forEach(btn => btn.addEventListener("click", () => switchTab(btn.dataset.tab)));
$("btn-goto-events").addEventListener("click", () => switchTab("events"));

$("btn-rename-nvr").addEventListener("click", async () => {
  const next = prompt(t("rename_nvr_prompt"), state.serverName);
  if (!next || !next.trim()) return;
  await saveNVRName(next.trim());
});

async function saveNVRName(name) {
  const res = await fetch(apiURL("api/config"), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ server_name: name }),
  });
  if (res.ok) {
    applyServerName(name);
    if ($("cfg-server-name")) $("cfg-server-name").value = name;
    showToast(t("nvr_renamed"));
  }
}

function applyServerName(name) {
  if (!name) return;
  state.serverName = name;
  document.title = name;
  if ($("topbar-nvr-name")) $("topbar-nvr-name").textContent = name;
  if ($("sidebar-nvr-name")) $("sidebar-nvr-name").textContent = name;
}

// --- Health & SSE ---
function renderHealth(data) {
  if (data.server_name) applyServerName(data.server_name);
  const n = (data.servers || []).length;
  $("servers-badge").textContent = n === 1 ? t("srv_1") : (n >= 2 && n <= 4 ? t("srv_2_4", { n }) : t("srv_n", { n }));
  $("side-servers").textContent = String(n);
  $("stat-mem").textContent = `RAM ${data.mem_mb.toFixed(1)} MB`;
  $("side-mem").textContent = `${data.mem_mb.toFixed(1)} MB`;
  $("stat-storage").textContent = `${data.stats.total_recordings} ${t("clips_word")} · ${fmtBytes(data.stats.total_bytes)}`;
  $("side-disk").textContent = fmtBytes(data.stats.total_bytes);
  if ($("side-free")) $("side-free").textContent = data.free_bytes ? fmtBytes(data.free_bytes) : "--";
  renderQuotaBar(data.stats.total_bytes, data.max_storage_gb);
  const badge = $("nav-events-badge");
  badge.textContent = data.stats.total_recordings;
  badge.classList.toggle("hidden", data.stats.total_recordings === 0);
}

function renderQuotaBar(usedBytes, maxGB) {
  const lbl = $("quota-usage-label");
  const fill = $("quota-bar-fill");
  if (!lbl || !fill) return;
  if (!maxGB || maxGB <= 0) {
    lbl.textContent = `${fmtBytes(usedBytes)} / ${t("quota_unlimited")}`;
    fill.style.width = "0%";
    fill.className = "quota-bar-fill";
    return;
  }
  const maxBytes = maxGB * 1024 * 1024 * 1024;
  const pct = Math.min(100, (usedBytes / maxBytes) * 100);
  lbl.textContent = `${fmtBytes(usedBytes)} / ${maxGB} GB (${pct.toFixed(1)}%)`;
  fill.style.width = `${pct}%`;
  fill.className = "quota-bar-fill" + (pct >= 90 ? " full" : (pct >= 75 ? " warn" : ""));
}

async function refreshHealth() {
  try {
    const res = await fetch(apiURL("api/health"));
    const data = await res.json();
    state.lastHealth = data;
    renderHealth(data);
  } catch {}
}

function updateLiveCounts() {
  const enabled = state.cameras.filter(c => c.enabled).length;
  const rec = state.cameras.filter(c => c.recording).length;
  $("side-cams").textContent = `${enabled} / ${state.cameras.length}`;
  $("side-rec").textContent = String(rec);
  const pill = $("stat-rec-pill");
  pill.textContent = `REC: ${rec}`;
  pill.className = "md-chip-outline " + (rec > 0 ? "pill-red-chip" : "");
}

function connectEvents() {
  const es = new EventSource(apiURL("api/events"));
  es.onmessage = (ev) => {
    try {
      const msg = JSON.parse(ev.data);
      if (msg.type === "camera_status" && msg.camera) {
        const idx = state.cameras.findIndex(c => c.id === msg.camera.id);
        if (idx >= 0) state.cameras[idx] = msg.camera;
        else state.cameras.push(msg.camera);
        updateCameraCardDOM(msg.camera);
        updateLiveCounts();
      } else if (msg.type === "recording_saved" || msg.type === "retention_ran") {
        refreshHealth();
        loadRecentStrip();
        if ($("tab-recordings").classList.contains("active")) loadRecordings();
        if ($("tab-events").classList.contains("active")) loadEventsGallery();
      }
    } catch {}
  };
}

// --- Live Matrix ---
async function loadCameras() {
  const res = await fetch(apiURL("api/cameras"));
  const data = await res.json();
  state.cameras = data.cameras || [];
  state.servers = data.servers || [];

  if (state.cameras.length > 0 && state.cameras.every(c => !c.enabled)) {
    state.showDisabled = true;
    $("show-disabled-cams").checked = true;
  }
  updateLiveCounts();
  renderServerPills();
  renderLiveGrid();
  populateCameraFilters();
}

function renderServerPills() {
  const wrap = $("live-server-pills");
  wrap.innerHTML = "";
  if (state.servers.length <= 1) return;

  const addPill = (id, label) => {
    const b = document.createElement("button");
    b.className = "filter-chip" + (state.serverFilter === id ? " active" : "");
    b.textContent = label;
    b.addEventListener("click", () => {
      state.serverFilter = id;
      renderServerPills();
      renderLiveGrid();
    });
    wrap.appendChild(b);
  };
  addPill("", `${t("all_servers")} (${state.cameras.length})`);
  for (const s of state.servers) {
    const cnt = state.cameras.filter(c => c.server_id === s.id).length;
    addPill(s.id, `${s.name} (${cnt})`);
  }
}

function visibleCameras() {
  const q = state.searchQuery.trim().toLowerCase();
  return state.cameras.filter(c => {
    if (!state.showDisabled && !c.enabled) return false;
    if (state.serverFilter && c.server_id !== state.serverFilter) return false;
    if (q && !c.name.toLowerCase().includes(q) && !c.stream.toLowerCase().includes(q)) return false;
    return true;
  });
}

function renderLiveGrid() {
  const grid = $("live-grid");
  const list = visibleCameras();
  $("live-empty").classList.toggle("hidden", list.length > 0);

  stopAllLivePlayers();
  grid.innerHTML = "";
  for (const cam of list) {
    const hasSD = !!(cam.detect_stream && cam.detect_stream !== cam.stream);
    const q = desiredQualityFor(cam);
    const card = document.createElement("div");
    card.className = "cam-card" + (cam.recording ? " is-rec" : (cam.motion_active ? " is-motion" : ""));
    card.id = "cam-card-" + cam.id;
    card.innerHTML = `
      <div class="cam-video-wrap">
        <video id="live-vid-${cam.id}" autoplay muted playsinline></video>
        ${!cam.enabled ? `
          <div class="cam-disabled-cover" data-role="disabled-cover">
            ${svgIcon("cam_off", "md-icon")}
            <span class="muted">${t("cam_disabled_label")}</span>
            <div style="display:flex;gap:8px;flex-wrap:wrap;justify-content:center">
              <button class="md-btn-filled md-btn-sm" data-action="enable-btn" data-id="${cam.id}">${svgIcon("cam")}<span>${t("enable_nvr_btn")}</span></button>
              <button class="md-btn-tonal md-btn-sm" data-action="preview" data-id="${cam.id}">${svgIcon("eye")}<span>${t("quick_preview_btn")}</span></button>
            </div>
          </div>
        ` : ""}
        <div class="cam-overlay-top">
          <div class="cam-badges">
            <span class="badge badge-srv">${escapeHtml(cam.server_name || cam.server_id || "go2rtc")}</span>
            <span class="badge ${cam.enabled ? (cam.connected ? "badge-live" : "badge-off") : "badge-off"}" data-role="conn">
              ${cam.enabled ? (cam.connected ? "LIVE" : t("badge_connecting")) : t("badge_off")}
            </span>
            ${hasSD ? `<span class="badge badge-quality ${q === "hd" ? "is-hd" : ""}" data-role="quality" data-id="${cam.id}" title="${t("quality_badge_hint")}">${q.toUpperCase()}</span>` : ""}
            <span class="badge badge-rec ${cam.recording ? "" : "hidden"}" data-role="rec">
              ● REC ${cam.recording ? fmtDur(cam.recording_sec) : ""}
            </span>
            <span class="badge badge-motion ${cam.motion_active ? "" : "hidden"}" data-role="motion">${t("badge_motion")}</span>
          </div>
          <span class="badge" data-role="mode">${cam.motion_mode}</span>
        </div>
        <div class="cam-overlay-bottom" data-role="osd-bottom">
          <span>${escapeHtml(cam.name)}</span>
          <span>${cam.fps ? cam.fps.toFixed(1) + " fps" : "-- fps"} · ${cam.bitrate_kbps ? Math.round(cam.bitrate_kbps) + " kbps" : "-- kbps"}</span>
        </div>
      </div>
      <div class="cam-body">
        <div class="cam-title-row">
          <span class="cam-name">${escapeHtml(cam.name)}</span>
          <label class="md-switch-wrap">
            <input type="checkbox" class="md-switch-input" ${cam.enabled ? "checked" : ""} data-action="enable" data-id="${cam.id}" />
            <span class="md-switch-track"><span class="md-switch-thumb"></span></span>
            <span>NVR</span>
          </label>
        </div>
        ${cam.last_error ? `<div class="pill-tag pill-red">${escapeHtml(cam.last_error)}</div>` : ""}
        <div class="motion-diag">
          <div class="motion-diag-row" data-role="diag">
            <span>${formatDiagLeft(cam)}</span>
            <span>${formatDiagRight(cam)}</span>
          </div>
          <div class="motion-meter">
            <div class="motion-meter-threshold"></div>
            <div class="motion-meter-fill ${cam.motion_active ? "hot" : ""}" data-role="meter" style="width:${scorePercent(cam)}%"></div>
          </div>
        </div>
        <div class="cam-actions">
          <a class="md-icon-btn" href="${apiURL("api/cameras/" + encodeURIComponent(cam.id) + "/snapshot.jpg")}" target="_blank" title="${t("snapshot_btn")}">${svgIcon("snap")}</a>
          <div class="cam-btn-group">
            <button class="md-icon-btn" data-action="edit" data-id="${cam.id}" title="${t("edit")}">${svgIcon("tune")}</button>
            <button class="md-icon-btn" data-action="fs" data-id="${cam.id}" title="Fullscreen">${svgIcon("fs")}</button>
            <button class="md-icon-btn" data-action="mute" data-id="${cam.id}" title="${t("sound_on")}">${svgIcon("vol_off")}</button>
            <button class="md-btn-sm ${cam.manual_hold ? "md-btn-rec-active" : "md-btn-tonal"}" style="border:none;border-radius:9999px;font-weight:600;cursor:pointer;display:inline-flex;align-items:center;gap:4px" data-action="record" data-id="${cam.id}">
              ${cam.manual_hold ? svgIcon("stop") : svgIcon("rec")}
              <span>${cam.manual_hold ? t("rec_stop") : t("rec_start")}</span>
            </button>
          </div>
        </div>
      </div>
    `;
    grid.appendChild(card);
  }

  grid.querySelectorAll('[data-action="enable"]').forEach(el => el.addEventListener("change", (e) => toggleCameraEnable(e.currentTarget.dataset.id, e.currentTarget.checked)));
  grid.querySelectorAll('[data-action="enable-btn"]').forEach(el => el.addEventListener("click", (e) => toggleCameraEnable(e.currentTarget.dataset.id, true)));
  grid.querySelectorAll('[data-action="preview"]').forEach(el => {
    el.addEventListener("click", (e) => {
      const id = e.currentTarget.dataset.id;
      const cover = e.currentTarget.closest('[data-role="disabled-cover"]');
      if (cover) cover.classList.add("hidden");
      const cam = state.cameras.find(c => c.id === id);
      startLivePlayer(id, desiredQualityFor(cam));
    });
  });
  grid.querySelectorAll('[data-role="quality"]').forEach(el => {
    el.addEventListener("click", (e) => {
      e.stopPropagation();
      const id = e.currentTarget.dataset.id;
      if (state.forcedHD.has(id)) state.forcedHD.delete(id);
      else state.forcedHD.add(id);
      syncLivePlayers();
      updateQualityBadges();
    });
  });
  grid.querySelectorAll('[data-action="edit"]').forEach(el => el.addEventListener("click", (e) => openCameraModal(e.currentTarget.dataset.id)));
  grid.querySelectorAll('[data-action="fs"]').forEach(el => {
    el.addEventListener("click", (e) => {
      const wrap = document.querySelector(`#cam-card-${CSS.escape(e.currentTarget.dataset.id)} .cam-video-wrap`) || $("live-vid-" + e.currentTarget.dataset.id);
      if (wrap && wrap.requestFullscreen) wrap.requestFullscreen().catch(() => {});
    });
  });
  grid.querySelectorAll('[data-action="record"]').forEach(el => {
    el.addEventListener("click", async (e) => {
      const id = e.currentTarget.dataset.id;
      const cam = state.cameras.find(c => c.id === id);
      if (!cam) return;
      const res = await fetch(apiURL(`api/cameras/${encodeURIComponent(id)}/record`), {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ recording: !cam.manual_hold }),
      });
      if (!res.ok) {
        const err = await res.json();
        showToast(err.error || "Error");
      }
      await loadCameras();
    });
  });
  grid.querySelectorAll('[data-action="mute"]').forEach(el => {
    el.addEventListener("click", (e) => {
      const btn = e.currentTarget;
      const v = $("live-vid-" + btn.dataset.id);
      if (!v) return;
      v.muted = !v.muted;
      btn.innerHTML = v.muted ? svgIcon("vol_off") : svgIcon("vol_on");
      btn.title = v.muted ? t("sound_on") : t("sound_off");
    });
  });

  grid.querySelectorAll("video").forEach(v => {
    v.addEventListener("dblclick", () => {
      const wrap = v.closest(".cam-video-wrap") || v;
      if (wrap.requestFullscreen) wrap.requestFullscreen().catch(() => {});
    });
  });

  syncLivePlayers();
  updateQualityBadges();
}

async function toggleCameraEnable(id, enabled) {
  await fetch(apiURL(`api/cameras/${encodeURIComponent(id)}/enable`), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ enabled }),
  });
  await loadCameras();
}

function updateCameraCardDOM(cam) {
  const card = $("cam-card-" + cam.id);
  if (!card) return;
  card.classList.toggle("is-rec", !!cam.recording);
  card.classList.toggle("is-motion", !cam.recording && !!cam.motion_active);

  const conn = card.querySelector('[data-role="conn"]');
  conn.className = "badge " + (cam.enabled ? (cam.connected ? "badge-live" : "badge-off") : "badge-off");
  conn.textContent = cam.enabled ? (cam.connected ? "LIVE" : t("badge_connecting")) : t("badge_off");

  const rec = card.querySelector('[data-role="rec"]');
  rec.classList.toggle("hidden", !cam.recording);
  if (cam.recording) rec.textContent = "● REC " + fmtDur(cam.recording_sec);

  const mot = card.querySelector('[data-role="motion"]');
  mot.classList.toggle("hidden", !cam.motion_active);
  mot.textContent = t("badge_motion");

  const osd = card.querySelector('[data-role="osd-bottom"]');
  if (osd) {
    osd.innerHTML = `<span>${escapeHtml(cam.name)}</span><span>${cam.fps ? cam.fps.toFixed(1) + " fps" : "-- fps"} · ${cam.bitrate_kbps ? Math.round(cam.bitrate_kbps) + " kbps" : "-- kbps"}</span>`;
  }

  const diag = card.querySelector('[data-role="diag"]');
  if (diag) diag.innerHTML = `<span>${formatDiagLeft(cam)}</span><span>${formatDiagRight(cam)}</span>`;

  const meter = card.querySelector('[data-role="meter"]');
  meter.style.width = scorePercent(cam) + "%";
  meter.classList.toggle("hot", !!cam.motion_active);

  const recBtn = card.querySelector('[data-action="record"]');
  if (recBtn) {
    recBtn.className = "md-btn-sm " + (cam.manual_hold ? "md-btn-rec-active" : "md-btn-tonal");
    recBtn.innerHTML = `${cam.manual_hold ? svgIcon("stop") : svgIcon("rec")}<span>${cam.manual_hold ? t("rec_stop") : t("rec_start")}</span>`;
  }
}

function formatDiagLeft(cam) {
  if (!cam.enabled) return t("diag_off");
  if (cam.motion_mode === "jpeg") return `${t("diag_jpeg")}: ${(cam.motion_score || 0).toFixed(1)}%`;
  if (cam.motion_mode === "continuous") return t("diag_cont");
  if (cam.motion_mode === "off") return t("diag_manual");
  const last = cam.last_p_bytes ? `${cam.last_p_bytes} B` : "--";
  const thr = cam.threshold_p_bytes ? `${Math.round(cam.threshold_p_bytes)} B` : "--";
  return `${t("diag_gop")}: ${last} / ${t("diag_thr")} ${thr}`;
}

function formatDiagRight(cam) {
  if (!cam.enabled || cam.motion_mode === "jpeg" || cam.motion_mode === "continuous" || cam.motion_mode === "off") return "";
  return `${t("diag_score")}: ${(cam.motion_score || 0).toFixed(2)}x`;
}

function scorePercent(cam) {
  if (cam.motion_mode === "jpeg") return Math.min(100, (cam.motion_score || 0) * 15);
  const sens = cam.bitrate_sensitivity || 1.85;
  return Math.min(100, ((cam.motion_score || 0) / sens) * 55);
}

// --- Recent Strip ---
async function loadRecentStrip() {
  try {
    const res = await fetch(apiURL("api/recordings?limit=6"));
    const data = await res.json();
    const wrap = $("live-recent-list");
    wrap.innerHTML = "";
    const recs = data.recordings || [];
    if (recs.length === 0) {
      wrap.innerHTML = `<span class="muted" style="font-size:12px">${t("no_recordings_yet")}</span>`;
      return;
    }
    for (const r of recs) {
      const chip = document.createElement("div");
      chip.className = "recent-chip";
      const thumb = r.has_thumb
        ? `<img src="${apiURL("api/recordings/" + encodeURIComponent(r.id) + "/thumb.jpg")}" loading="lazy" />`
        : `<img alt="" />`;
      chip.innerHTML = `
        ${thumb}
        <div class="recent-chip-txt">
          <strong>${escapeHtml(r.camera_name || r.camera_id)}</strong>
          <span class="muted">${fmtTime(r.start_time)} · ${fmtDur(r.duration_sec)}</span>
          <span class="pill-tag ${r.trigger === "motion" ? "pill-amber" : "pill-red"}" style="align-self:flex-start">${triggerLabel(r.trigger)}</span>
        </div>
      `;
      chip.addEventListener("click", () => {
        switchTab("recordings");
        setTimeout(() => selectRecording(r.id, true), 150);
      });
      wrap.appendChild(chip);
    }
  } catch {}
}

function triggerLabel(trig) {
  if (trig === "motion") return t("trig_motion");
  if (trig === "manual") return t("trig_manual");
  if (trig === "continuous") return t("trig_continuous");
  return trig;
}

// --- MSE over WebSocket (Auto SD in grid, HD in Fullscreen / 1x1) ---
function desiredQualityFor(cam) {
  if (!cam || !cam.detect_stream || cam.detect_stream === cam.stream) return "hd";
  if (state.fullscreenCamId === cam.id || state.liveGridCols === "1" || state.forcedHD.has(cam.id)) {
    return "hd";
  }
  return "sd";
}

function updateQualityBadges() {
  for (const cam of state.cameras) {
    const badge = document.querySelector(`#cam-card-${CSS.escape(cam.id)} [data-role="quality"]`);
    if (!badge) continue;
    const q = desiredQualityFor(cam);
    badge.textContent = q.toUpperCase();
    badge.classList.toggle("is-hd", q === "hd");
  }
}

document.addEventListener("fullscreenchange", () => {
  const fsEl = document.fullscreenElement;
  const vid = fsEl ? (fsEl.tagName === "VIDEO" ? fsEl : fsEl.querySelector("video")) : null;
  const nextId = (vid && vid.id && vid.id.startsWith("live-vid-")) ? vid.id.slice(9) : null;
  if (nextId !== state.fullscreenCamId) {
    state.fullscreenCamId = nextId;
    syncLivePlayers();
    updateQualityBadges();
  }
});

function syncLivePlayers() {
  if (!$("tab-live").classList.contains("active")) return;
  for (const cam of visibleCameras()) {
    if (!cam.enabled) continue;
    const q = desiredQualityFor(cam);
    const cur = state.livePlayers.get(cam.id);
    if (!cur) {
      startLivePlayer(cam.id, q);
    } else if (cur.quality !== q) {
      stopLivePlayer(cam.id);
      startLivePlayer(cam.id, q);
    }
  }
}

function stopAllLivePlayers() {
  for (const id of Array.from(state.livePlayers.keys())) stopLivePlayer(id);
}

function stopLivePlayer(id) {
  const p = state.livePlayers.get(id);
  if (!p) return;
  p.closed = true;
  try { p.ws.close(); } catch {}
  if (p.video && p.video.src) {
    URL.revokeObjectURL(p.video.src);
    p.video.removeAttribute("src");
  }
  state.livePlayers.delete(id);
}

function startLivePlayer(id, quality) {
  const video = $("live-vid-" + id);
  if (!video || !window.MediaSource) return;

  const cam = state.cameras.find(c => c.id === id);
  const q = quality || desiredQualityFor(cam);
  const ws = new WebSocket(wsURL(`api/cameras/${encodeURIComponent(id)}/ws?quality=${encodeURIComponent(q)}`));
  ws.binaryType = "arraybuffer";

  const p = { ws, video, quality: q, queue: [], ms: null, sb: null, closed: false };
  state.livePlayers.set(id, p);

  const flush = () => {
    if (!p.sb || p.sb.updating || p.queue.length === 0) return;
    const chunk = p.queue.shift();
    try { p.sb.appendBuffer(chunk); } catch { p.queue = []; }
  };

  ws.onmessage = (ev) => {
    if (p.closed) return;
    if (typeof ev.data === "string") {
      try {
        const msg = JSON.parse(ev.data);
        if (msg.type === "mime" && MediaSource.isTypeSupported(msg.value)) {
          const ms = new MediaSource();
          p.ms = ms;
          video.src = URL.createObjectURL(ms);
          ms.addEventListener("sourceopen", () => {
            if (p.closed || p.sb) return;
            p.sb = ms.addSourceBuffer(msg.value);
            p.sb.mode = "segments";
            p.sb.addEventListener("updateend", () => {
              if (video.buffered.length > 0) {
                const end = video.buffered.end(video.buffered.length - 1);
                if (end - video.currentTime > 2.5) video.currentTime = Math.max(0, end - 0.3);
                if (!p.sb.updating && end - video.buffered.start(0) > 20) {
                  try { p.sb.remove(0, end - 8); return; } catch {}
                }
              }
              flush();
            });
            flush();
          });
        }
      } catch {}
      return;
    }
    p.queue.push(new Uint8Array(ev.data));
    if (p.queue.length > 60) p.queue.splice(0, p.queue.length - 15);
    flush();
  };

  ws.onclose = () => {
    if (!p.closed && state.livePlayers.get(id) === p) {
      state.livePlayers.delete(id);
      setTimeout(() => {
        const cam = state.cameras.find(c => c.id === id);
        if (cam && cam.enabled && $("tab-live").classList.contains("active") && $("live-vid-" + id)) {
          startLivePlayer(id, desiredQualityFor(cam));
        }
      }, 2500);
    }
  };
}

$("show-disabled-cams").addEventListener("change", (e) => { state.showDisabled = e.target.checked; renderLiveGrid(); });
$("live-search").addEventListener("input", (e) => { state.searchQuery = e.target.value; renderLiveGrid(); });
document.querySelectorAll("[data-cols]").forEach(btn => {
  btn.addEventListener("click", () => {
    document.querySelectorAll("[data-cols]").forEach(b => b.classList.toggle("active", b === btn));
    const g = $("live-grid");
    g.classList.remove("cols-1", "cols-2", "cols-3", "cols-4");
    state.liveGridCols = btn.dataset.cols;
    if (btn.dataset.cols !== "auto") g.classList.add("cols-" + btn.dataset.cols);
    syncLivePlayers();
    updateQualityBadges();
  });
});
$("btn-wall-fs").addEventListener("click", () => {
  const g = $("live-grid");
  if (g.requestFullscreen) g.requestFullscreen().catch(() => {});
});
$("btn-discover-live").addEventListener("click", discoverAll);

async function discoverAll() {
  const res = await fetch(apiURL("api/go2rtc/discover"), { method: "POST" });
  const data = await res.json();
  if (!res.ok) { showToast(data.error || "Error"); return; }
  showToast(t("toast_discovered", { n: data.added }));
  await loadCameras();
  if ($("tab-settings").classList.contains("active")) await loadConfig();
}

// --- Camera Dialog ---
function openCameraModal(id) {
  const cam = state.cameras.find(c => c.id === id);
  const rawCam = state.config ? (state.config.cameras || []).find(c => c.id === id) : null;
  if (!cam) return;

  $("cam-modal-title").textContent = t("modal_cam_title", { name: cam.name });
  $("edit-cam-id").value = cam.id;
  $("edit-cam-name").value = cam.name;
  $("edit-cam-stream").value = cam.stream;
  $("edit-cam-detect").value = cam.detect_stream || "";
  $("edit-cam-mode").value = rawCam ? (rawCam.motion_mode || "") : "";
  $("edit-cam-sens").value = rawCam ? (rawCam.bitrate_sensitivity || 0) : 0;
  $("edit-cam-pre").value = rawCam ? (rawCam.pre_buffer_seconds || 0) : 0;
  $("edit-cam-post").value = rawCam ? (rawCam.post_record_seconds || 0) : 0;
  $("edit-cam-enabled").checked = !!cam.enabled;

  const srvSel = $("edit-cam-server");
  srvSel.innerHTML = "";
  for (const s of state.servers) {
    const opt = document.createElement("option");
    opt.value = s.id;
    opt.textContent = `${s.name} (${s.url})`;
    srvSel.appendChild(opt);
  }
  srvSel.value = cam.server_id || (state.servers[0] ? state.servers[0].id : "");
  $("cam-modal").classList.remove("hidden");
}

function closeCameraModal() { $("cam-modal").classList.add("hidden"); }
$("cam-modal-close").addEventListener("click", closeCameraModal);
$("cam-modal-cancel").addEventListener("click", closeCameraModal);

$("cam-modal-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const id = $("edit-cam-id").value;
  const payload = {
    name: $("edit-cam-name").value.trim(),
    server_id: $("edit-cam-server").value,
    stream: $("edit-cam-stream").value.trim(),
    detect_stream: $("edit-cam-detect").value.trim(),
    motion_mode: $("edit-cam-mode").value,
    bitrate_sensitivity: parseFloat($("edit-cam-sens").value) || 0,
    pre_buffer_seconds: parseInt($("edit-cam-pre").value, 10) || 0,
    post_record_seconds: parseInt($("edit-cam-post").value, 10) || 0,
    enabled: $("edit-cam-enabled").checked,
  };
  await fetch(apiURL(`api/cameras/${encodeURIComponent(id)}`), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  closeCameraModal();
  showToast(t("toast_cam_saved"));
  await loadCameras();
  if ($("tab-settings").classList.contains("active")) await loadConfig();
});

// --- Server Dialog ---
function openServerModal(srv) {
  $("srv-modal-title").textContent = t("modal_srv_title", { name: srv.name });
  $("edit-srv-id").value = srv.id;
  $("edit-srv-name").value = srv.name;
  $("edit-srv-url").value = srv.url;
  $("edit-srv-user").value = srv.username || "";
  $("edit-srv-pass").value = "";
  $("edit-srv-tls").checked = !!srv.insecure_tls;
  $("srv-modal").classList.remove("hidden");
}
function closeServerModal() { $("srv-modal").classList.add("hidden"); }
$("srv-modal-close").addEventListener("click", closeServerModal);
$("srv-modal-cancel").addEventListener("click", closeServerModal);

$("srv-modal-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const id = $("edit-srv-id").value;
  const payload = {
    name: $("edit-srv-name").value.trim(),
    url: $("edit-srv-url").value.trim(),
    username: $("edit-srv-user").value.trim(),
    password: $("edit-srv-pass").value,
    insecure_tls: $("edit-srv-tls").checked,
  };
  const res = await fetch(apiURL(`api/servers/${encodeURIComponent(id)}`), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!res.ok) {
    const err = await res.json();
    showToast(err.error || "Error");
    return;
  }
  closeServerModal();
  showToast(t("toast_srv_saved"));
  await loadConfig();
  await loadCameras();
  await refreshHealth();
});

// --- Playback & Timeline ---
function populateCameraFilters() {
  for (const id of ["rec-filter-cam", "ev-filter-cam"]) {
    const sel = $(id);
    if (!sel) continue;
    const cur = sel.value;
    sel.innerHTML = `<option value="">${t("all_cameras")}</option>`;
    for (const c of state.cameras) {
      const opt = document.createElement("option");
      opt.value = c.id;
      opt.textContent = state.servers.length > 1 ? `[${c.server_name}] ${c.name}` : c.name;
      sel.appendChild(opt);
    }
    sel.value = cur;
  }
}

async function loadRecordings() {
  const cam = $("rec-filter-cam").value;
  const date = $("rec-filter-date").value;
  const trig = $("rec-filter-trigger").value;

  const qs = new URLSearchParams();
  if (cam) qs.set("camera", cam);
  if (date) qs.set("date", date);
  if (trig) qs.set("trigger", trig);
  qs.set("limit", "300");

  const res = await fetch(apiURL("api/recordings?" + qs.toString()));
  const data = await res.json();
  state.recordings = data.recordings || [];
  state.dates = data.dates || [];

  const dateSel = $("rec-filter-date");
  const prevDate = dateSel.value;
  dateSel.innerHTML = `<option value="">${t("all_days")}</option>`;
  for (const d of state.dates) {
    const opt = document.createElement("option");
    opt.value = d;
    opt.textContent = d;
    dateSel.appendChild(opt);
  }
  if (prevDate && state.dates.includes(prevDate)) dateSel.value = prevDate;

  $("rec-count").textContent = state.recordings.length;
  renderRecordingsList();
  renderTimeline();

  if (!state.activeRecId && state.recordings.length > 0) {
    selectRecording(state.recordings[0].id, false);
  }
}

function syncBulkSelectionUI() {
  const validIds = new Set(state.recordings.map(r => r.id));
  for (const id of Array.from(state.selectedRecIds)) {
    if (!validIds.has(id)) state.selectedRecIds.delete(id);
  }
  const n = state.selectedRecIds.size;
  const total = state.recordings.length;
  const delBtn = $("btn-bulk-delete-rec");
  const delLbl = $("bulk-delete-label");
  const allChk = $("rec-select-all");
  if (delBtn) delBtn.classList.toggle("hidden", n === 0);
  if (delLbl) delLbl.textContent = t("delete_selected", { n });
  if (allChk) {
    allChk.checked = total > 0 && n === total;
    allChk.indeterminate = n > 0 && n < total;
  }
}

function renderRecordingsList() {
  const list = $("rec-list");
  list.innerHTML = "";
  syncBulkSelectionUI();
  if (state.recordings.length === 0) {
    list.innerHTML = `<div class="muted" style="padding:18px;text-align:center">${t("no_recordings_filter")}</div>`;
    return;
  }

  for (const r of state.recordings) {
    const el = document.createElement("div");
    el.className = "rec-item" + (r.id === state.activeRecId ? " active" : "");
    el.dataset.id = r.id;
    const trigPill = r.trigger === "motion" ? "pill-amber" : (r.trigger === "manual" ? "pill-red" : "pill-blue");
    const thumbHTML = r.has_thumb
      ? `<img class="rec-thumb" src="${apiURL("api/recordings/" + encodeURIComponent(r.id) + "/thumb.jpg")}" loading="lazy" />`
      : `<div class="rec-thumb" style="display:flex;align-items:center;justify-content:center;color:#64748b;font-size:11px">MP4</div>`;

    el.innerHTML = `
      <input type="checkbox" class="rec-check" data-rec-check="${escapeHtml(r.id)}" ${state.selectedRecIds.has(r.id) ? "checked" : ""} />
      ${thumbHTML}
      <div class="rec-item-info">
        <div class="rec-item-top">
          <span>${escapeHtml(r.camera_name || r.camera_id)}</span>
          <span class="pill-tag ${trigPill}">${triggerLabel(r.trigger)}</span>
        </div>
        <div class="rec-item-sub"><span>${fmtDateTime(r.start_time)}</span></div>
        <div class="rec-item-sub">
          <span>${fmtDur(r.duration_sec)}</span>
          <span>${fmtBytes(r.size_bytes)}</span>
          ${r.motion_score ? `<span>${t("score_word")} ${r.motion_score.toFixed(1)}</span>` : ""}
        </div>
      </div>
    `;
    const chk = el.querySelector("[data-rec-check]");
    if (chk) {
      chk.addEventListener("click", (e) => e.stopPropagation());
      chk.addEventListener("change", (e) => {
        if (e.currentTarget.checked) state.selectedRecIds.add(r.id);
        else state.selectedRecIds.delete(r.id);
        syncBulkSelectionUI();
      });
    }
    el.addEventListener("click", () => selectRecording(r.id, true));
    list.appendChild(el);
  }
}

function renderTimeline() {
  const bar = $("timeline-bar");
  const playhead = $("timeline-playhead");
  const hover = $("timeline-hover");
  bar.innerHTML = "";
  bar.appendChild(playhead);
  if (hover) bar.appendChild(hover);

  const selectedDate = $("rec-filter-date").value || (state.recordings[0] ? new Date(state.recordings[0].start_time).toLocaleDateString("en-CA") : "");
  $("timeline-date-label").textContent = selectedDate || "—";
  if (!selectedDate) { playhead.classList.add("hidden"); return; }

  const dayStart = new Date(selectedDate + "T00:00:00").getTime();
  const dayMs = 24 * 3600 * 1000;

  for (const r of state.recordings) {
    const t0 = new Date(r.start_time).getTime();
    if (t0 < dayStart || t0 >= dayStart + dayMs) continue;
    const leftPct = ((t0 - dayStart) / dayMs) * 100;
    const widthPct = Math.max(0.45, (((r.duration_sec || 5) * 1000) / dayMs) * 100);

    const seg = document.createElement("div");
    seg.className = `timeline-seg trig-${r.trigger}` + (r.id === state.activeRecId ? " active" : "");
    seg.style.left = leftPct + "%";
    seg.style.width = widthPct + "%";
    seg.title = `${r.camera_name} · ${fmtTime(r.start_time)} (${fmtDur(r.duration_sec)})`;
    bar.appendChild(seg);
  }
  updatePlayhead();
}

function updatePlayhead() {
  const playhead = $("timeline-playhead");
  const rec = state.recordings.find(r => r.id === state.activeRecId);
  const selectedDate = $("timeline-date-label").textContent;
  if (!rec || !selectedDate || selectedDate === "—") {
    playhead.classList.add("hidden");
    return;
  }
  const dayStart = new Date(selectedDate + "T00:00:00").getTime();
  const curMs = new Date(rec.start_time).getTime() + ($("rec-video").currentTime || 0) * 1000;
  const pct = ((curMs - dayStart) / (24 * 3600 * 1000)) * 100;
  if (pct >= 0 && pct <= 100) {
    playhead.style.left = pct + "%";
    playhead.classList.remove("hidden");
  } else {
    playhead.classList.add("hidden");
  }
}

function selectRecording(id, autoplay, startOffsetSec = 0) {
  const rec = state.recordings.find(r => r.id === id);
  if (!rec) return;
  state.activeRecId = id;

  const video = $("rec-video");
  $("rec-placeholder").classList.add("hidden");
  $("rec-osd").classList.remove("hidden");
  $("osd-cam-name").textContent = rec.camera_name || rec.camera_id;
  $("osd-time").textContent = fmtDateTime(rec.start_time);

  const srcURL = apiURL(`api/recordings/${encodeURIComponent(id)}/video.mp4`);
  const sameSrc = video.getAttribute("data-rec-id") === id && !!video.src;
  const applySeekAndPlay = () => {
    if (startOffsetSec > 0 && isFinite(startOffsetSec)) {
      const dur = isFinite(video.duration) && video.duration > 0 ? video.duration : startOffsetSec;
      video.currentTime = Math.min(Math.max(0, startOffsetSec), Math.max(0, dur - 0.25));
    }
    if (autoplay) video.play().catch(() => {});
  };

  if (sameSrc && video.readyState >= 1) {
    applySeekAndPlay();
  } else {
    video.setAttribute("data-rec-id", id);
    video.src = srcURL;
    const activeSpeed = document.querySelector(".btn-speed.active");
    if (activeSpeed) video.playbackRate = parseFloat(activeSpeed.dataset.rate);
    const onMeta = () => {
      video.removeEventListener("loadedmetadata", onMeta);
      applySeekAndPlay();
    };
    video.addEventListener("loadedmetadata", onMeta);
  }

  $("player-title").textContent = `${rec.camera_name || rec.camera_id} — ${fmtDateTime(rec.start_time)}`;
  $("player-meta").textContent = `${triggerLabel(rec.trigger)} · ${fmtDur(rec.duration_sec)} · ${fmtBytes(rec.size_bytes)}`;

  const dl = $("btn-download-rec");
  dl.href = apiURL(`api/recordings/${encodeURIComponent(id)}/video.mp4?download=1`);
  dl.classList.remove("hidden");
  $("btn-delete-rec").classList.remove("hidden");

  document.querySelectorAll(".rec-item").forEach(el => {
    const active = el.dataset.id === id;
    el.classList.toggle("active", active);
    if (active) el.scrollIntoView({ block: "nearest", behavior: "smooth" });
  });
  renderTimeline();
}

$("rec-video").addEventListener("timeupdate", () => {
  updatePlayhead();
  const rec = state.recordings.find(r => r.id === state.activeRecId);
  if (rec) {
    const absTime = new Date(new Date(rec.start_time).getTime() + ($("rec-video").currentTime || 0) * 1000);
    $("osd-time").textContent = absTime.toLocaleDateString() + " " + absTime.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit", second: "2-digit" });
  }
});

$("rec-video").addEventListener("ended", () => {
  if (!$("rec-autoplay-next").checked) return;
  const idx = state.recordings.findIndex(r => r.id === state.activeRecId);
  if (idx > 0) selectRecording(state.recordings[idx - 1].id, true);
});

document.querySelectorAll(".btn-speed").forEach(btn => {
  btn.addEventListener("click", () => {
    const rate = parseFloat(btn.dataset.rate);
    $("rec-video").playbackRate = rate;
    document.querySelectorAll(".btn-speed").forEach(b => b.classList.toggle("active", b === btn));
  });
});

$("rec-video").addEventListener("play", () => {
  if ($("btn-play-pause")) $("btn-play-pause").innerHTML = svgIcon("pause");
});
$("rec-video").addEventListener("pause", () => {
  if ($("btn-play-pause")) $("btn-play-pause").innerHTML = svgIcon("play");
});
if ($("btn-play-pause")) {
  $("btn-play-pause").addEventListener("click", () => {
    const v = $("rec-video");
    if (v.src) v.paused ? v.play().catch(() => {}) : v.pause();
  });
}

function timelineMatchAtClientX(clientX) {
  const selectedDate = $("timeline-date-label").textContent;
  if (!selectedDate || selectedDate === "—") return null;
  const rect = $("timeline-bar").getBoundingClientRect();
  const ratio = Math.max(0, Math.min(1, (clientX - rect.left) / Math.max(1, rect.width)));
  const dayStart = new Date(selectedDate + "T00:00:00").getTime();
  const dayMs = 24 * 3600 * 1000;
  const targetMs = dayStart + ratio * dayMs;

  let best = null;
  let bestDist = Infinity;
  let exactOffset = 0;

  for (const r of state.recordings) {
    const t0 = new Date(r.start_time).getTime();
    if (t0 < dayStart || t0 >= dayStart + dayMs) continue;
    const durMs = Math.max(1000, (r.duration_sec || 5) * 1000);
    const t1 = t0 + durMs;
    if (targetMs >= t0 && targetMs <= t1) {
      return { rec: r, offsetSec: (targetMs - t0) / 1000, ratio, exact: true };
    }
    const dist = targetMs < t0 ? (t0 - targetMs) : (targetMs - t1);
    if (dist < bestDist) {
      bestDist = dist;
      best = r;
      exactOffset = targetMs < t0 ? 0 : Math.max(0, (durMs / 1000) - 0.5);
    }
  }
  if (best && bestDist <= 10 * 60 * 1000) {
    return { rec: best, offsetSec: exactOffset, ratio, exact: false };
  }
  return null;
}

function seekTimelineAtClientX(clientX) {
  const hit = timelineMatchAtClientX(clientX);
  if (!hit) return;
  selectRecording(hit.rec.id, true, hit.offsetSec);
}

let timelineDragging = false;
$("timeline-bar").addEventListener("pointerdown", (e) => {
  timelineDragging = true;
  if ($("timeline-bar").setPointerCapture) {
    try { $("timeline-bar").setPointerCapture(e.pointerId); } catch {}
  }
  seekTimelineAtClientX(e.clientX);
});
$("timeline-bar").addEventListener("pointermove", (e) => {
  const hover = $("timeline-hover");
  const rect = $("timeline-bar").getBoundingClientRect();
  const ratio = Math.max(0, Math.min(1, (e.clientX - rect.left) / Math.max(1, rect.width)));
  if (hover) {
    const totalSec = Math.floor(ratio * 24 * 3600);
    const hh = String(Math.floor(totalSec / 3600)).padStart(2, "0");
    const mm = String(Math.floor((totalSec % 3600) / 60)).padStart(2, "0");
    const hit = timelineMatchAtClientX(e.clientX);
    hover.textContent = hit && hit.exact ? `${hh}:${mm} · ${hit.rec.camera_name || hit.rec.camera_id}` : `${hh}:${mm}`;
    hover.style.left = `${ratio * 100}%`;
    hover.classList.remove("hidden");
  }
  if (timelineDragging) seekTimelineAtClientX(e.clientX);
});
$("timeline-bar").addEventListener("pointerup", () => { timelineDragging = false; });
$("timeline-bar").addEventListener("pointercancel", () => { timelineDragging = false; });
$("timeline-bar").addEventListener("mouseleave", () => {
  timelineDragging = false;
  if ($("timeline-hover")) $("timeline-hover").classList.add("hidden");
});

$("btn-skip-back").addEventListener("click", () => { const v = $("rec-video"); v.currentTime = Math.max(0, v.currentTime - 10); });
$("btn-skip-fwd").addEventListener("click", () => { const v = $("rec-video"); v.currentTime = Math.min(v.duration || v.currentTime + 10, v.currentTime + 10); });
$("btn-rec-fs").addEventListener("click", () => {
  const w = $("playback-video-wrap");
  if (w.requestFullscreen) w.requestFullscreen().catch(() => {});
});
$("btn-prev-rec").addEventListener("click", () => {
  const idx = state.recordings.findIndex(r => r.id === state.activeRecId);
  if (idx >= 0 && idx + 1 < state.recordings.length) selectRecording(state.recordings[idx + 1].id, true);
});
$("btn-next-rec").addEventListener("click", () => {
  const idx = state.recordings.findIndex(r => r.id === state.activeRecId);
  if (idx > 0) selectRecording(state.recordings[idx - 1].id, true);
});

document.addEventListener("keydown", (e) => {
  if (!$("tab-recordings").classList.contains("active")) return;
  if (["INPUT", "SELECT", "TEXTAREA"].includes(document.activeElement.tagName)) return;
  const v = $("rec-video");
  if (e.code === "Space") { e.preventDefault(); v.paused ? v.play().catch(() => {}) : v.pause(); }
  if (e.key === "j" || e.key === "J") v.currentTime = Math.max(0, v.currentTime - 10);
  if (e.key === "l" || e.key === "L") v.currentTime = Math.min(v.duration || v.currentTime + 10, v.currentTime + 10);
  if (e.key === "f" || e.key === "F") $("btn-rec-fs").click();
  if (e.key === "m" || e.key === "M") v.muted = !v.muted;
  if (e.key === "ArrowLeft") $("btn-prev-rec").click();
  if (e.key === "ArrowRight") $("btn-next-rec").click();
});

$("btn-delete-rec").addEventListener("click", async () => {
  if (!state.activeRecId) return;
  if (!confirm(t("confirm_del_rec"))) return;
  const id = state.activeRecId;
  await fetch(apiURL(`api/recordings/${encodeURIComponent(id)}`), { method: "DELETE" });
  state.selectedRecIds.delete(id);
  state.activeRecId = null;
  $("rec-video").removeAttribute("src");
  $("rec-video").removeAttribute("data-rec-id");
  $("rec-placeholder").classList.remove("hidden");
  $("rec-osd").classList.add("hidden");
  await loadRecordings();
  await refreshHealth();
  showToast(t("toast_rec_deleted"));
});

if ($("rec-select-all")) {
  $("rec-select-all").addEventListener("change", (e) => {
    if (e.currentTarget.checked) {
      for (const r of state.recordings) state.selectedRecIds.add(r.id);
    } else {
      state.selectedRecIds.clear();
    }
    document.querySelectorAll("[data-rec-check]").forEach(c => {
      c.checked = e.currentTarget.checked;
    });
    syncBulkSelectionUI();
  });
}

if ($("btn-bulk-delete-rec")) {
  $("btn-bulk-delete-rec").addEventListener("click", async () => {
    const ids = Array.from(state.selectedRecIds);
    if (ids.length === 0) return;
    if (!confirm(t("confirm_del_bulk", { n: ids.length }))) return;
    const res = await fetch(apiURL("api/recordings/bulk-delete"), {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ ids }),
    });
    const data = res.ok ? await res.json() : { deleted: 0 };
    if (state.activeRecId && state.selectedRecIds.has(state.activeRecId)) {
      state.activeRecId = null;
      $("rec-video").removeAttribute("src");
      $("rec-video").removeAttribute("data-rec-id");
      $("rec-placeholder").classList.remove("hidden");
      $("rec-osd").classList.add("hidden");
    }
    state.selectedRecIds.clear();
    await loadRecordings();
    await refreshHealth();
    showToast(t("toast_bulk_deleted", { n: data.deleted || 0 }));
  });
}

$("rec-filter-cam").addEventListener("change", loadRecordings);
$("rec-filter-date").addEventListener("change", loadRecordings);
$("rec-filter-trigger").addEventListener("change", loadRecordings);
$("btn-refresh-rec").addEventListener("click", loadRecordings);

// --- Events Gallery ---
async function loadEventsGallery() {
  const cam = $("ev-filter-cam").value;
  const dateSel = $("ev-filter-date");
  const date = dateSel ? dateSel.value : "";
  const trig = $("ev-filter-trigger").value;
  const qs = new URLSearchParams({ limit: "120" });
  if (cam) qs.set("camera", cam);
  if (date) qs.set("date", date);
  if (trig) qs.set("trigger", trig);

  const res = await fetch(apiURL("api/recordings?" + qs.toString()));
  const data = await res.json();
  if (dateSel) {
    const prevDate = dateSel.value;
    const dates = data.dates || [];
    dateSel.innerHTML = `<option value="">${t("all_days")}</option>`;
    for (const d of dates) {
      const opt = document.createElement("option");
      opt.value = d;
      opt.textContent = d;
      dateSel.appendChild(opt);
    }
    if (prevDate && dates.includes(prevDate)) dateSel.value = prevDate;
  }

  const grid = $("events-grid");
  grid.innerHTML = "";
  const recs = data.recordings || [];
  if (recs.length === 0) {
    grid.innerHTML = `<div class="md-empty" style="grid-column:1/-1">${t("no_events_filter")}</div>`;
    return;
  }
  for (const r of recs) {
    const card = document.createElement("div");
    card.className = "event-card";
    const trigPill = r.trigger === "motion" ? "pill-amber" : (r.trigger === "manual" ? "pill-red" : "pill-blue");
    card.innerHTML = `
      <div class="event-thumb-wrap">
        ${r.has_thumb ? `<img src="${apiURL("api/recordings/" + encodeURIComponent(r.id) + "/thumb.jpg")}" loading="lazy" />` : ""}
        <div class="event-play-overlay">${svgIcon("play_circle", "md-icon")}</div>
        <span class="badge-dur">${fmtDur(r.duration_sec)}</span>
      </div>
      <div class="event-card-body">
        <div style="display:flex;justify-content:space-between;align-items:center;gap:6px">
          <strong>${escapeHtml(r.camera_name || r.camera_id)}</strong>
          <span class="pill-tag ${trigPill}" style="display:inline-flex;align-items:center;gap:3px">${r.trigger === "motion" ? svgIcon("motion") : ""}${triggerLabel(r.trigger)}</span>
        </div>
        <span class="muted" style="font-size:12px">${fmtDateTime(r.start_time)}</span>
        <div style="display:flex;justify-content:space-between;align-items:center;gap:6px;margin-top:2px">
          <span class="muted" style="font-size:11.5px">${fmtBytes(r.size_bytes)}${r.motion_score ? ` · ${t("score_word")} ${r.motion_score.toFixed(2)}x` : ""}</span>
          <div style="display:flex;gap:2px">
            <a class="md-icon-btn" style="width:28px;height:28px" href="${apiURL("api/recordings/" + encodeURIComponent(r.id) + "/video.mp4?download=1")}" title="MP4" data-ev-dl>${svgIcon("download")}</a>
            <button type="button" class="md-icon-btn text-error" style="width:28px;height:28px" title="${t("delete")}" data-ev-del="${escapeHtml(r.id)}">${svgIcon("del")}</button>
          </div>
        </div>
      </div>
    `;
    const dl = card.querySelector("[data-ev-dl]");
    if (dl) dl.addEventListener("click", (e) => e.stopPropagation());
    const delBtn = card.querySelector("[data-ev-del]");
    if (delBtn) {
      delBtn.addEventListener("click", async (e) => {
        e.stopPropagation();
        if (!confirm(t("confirm_del_rec"))) return;
        await fetch(apiURL(`api/recordings/${encodeURIComponent(r.id)}`), { method: "DELETE" });
        if (state.activeRecId === r.id) state.activeRecId = null;
        await loadEventsGallery();
        await refreshHealth();
        showToast(t("toast_rec_deleted"));
      });
    }
    card.addEventListener("click", () => {
      switchTab("recordings");
      setTimeout(() => selectRecording(r.id, true), 150);
    });
    grid.appendChild(card);
  }
}
$("ev-filter-cam").addEventListener("change", loadEventsGallery);
if ($("ev-filter-date")) $("ev-filter-date").addEventListener("change", loadEventsGallery);
$("ev-filter-trigger").addEventListener("change", loadEventsGallery);
$("btn-refresh-events").addEventListener("click", loadEventsGallery);

// --- Settings & Servers ---
async function loadConfig() {
  const res = await fetch(apiURL("api/config"));
  const cfg = await res.json();
  state.config = cfg;
  state.servers = cfg.servers || [];
  if (cfg.server_name) applyServerName(cfg.server_name);
  $("cfg-server-name").value = cfg.server_name || "go2rtc NVR";
  if ($("cfg-data-dir")) $("cfg-data-dir").value = cfg.data_dir || "nvr_data";
  loadStorageLocations();

  const d = cfg.defaults || {};
  $("cfg-motion-mode").value = d.motion_mode || "hybrid";
  $("cfg-pre-buffer").value = d.pre_buffer_seconds || 6;
  $("cfg-post-record").value = d.post_record_seconds || 10;
  $("cfg-max-clip").value = d.max_clip_seconds || 300;
  $("cfg-retention-days").value = d.retention_days ?? 14;
  $("cfg-max-gb").value = d.max_storage_gb ?? 50;
  if ($("cfg-storage-quota-gb")) $("cfg-storage-quota-gb").value = d.max_storage_gb ?? 50;
  if ($("cfg-storage-ret-days")) $("cfg-storage-ret-days").value = d.retention_days ?? 14;
  $("cfg-bitrate-sens").value = d.bitrate_sensitivity || 1.85;
  $("cfg-bitrate-min").value = d.bitrate_min_bytes || 900;
  $("cfg-bitrate-consec").value = d.bitrate_consecutive || 5;
  $("cfg-jpeg-interval").value = d.jpeg_interval_ms || 2000;
  $("cfg-jpeg-area").value = d.jpeg_area_percent || 1.0;

  renderServersList(state.servers);
  populateAddCamServers();
  renderCamerasConfig(cfg.cameras || []);
}

$("nvr-identity-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const val = $("cfg-server-name").value.trim();
  if (!val) return;
  await saveNVRName(val);
});

async function loadStorageLocations() {
  try {
    const res = await fetch(apiURL("api/storage/locations"));
    if (!res.ok) return;
    const data = await res.json();
    if ($("cfg-data-dir") && data.current_dir) $("cfg-data-dir").value = data.current_dir;
    if ($("storage-free-pill")) {
      $("storage-free-pill").textContent = data.disk_ok
        ? t("storage_free_fmt", { free: fmtBytes(data.free_bytes), total: fmtBytes(data.total_bytes) })
        : "--";
    }
    const chips = $("storage-locations-chips");
    if (!chips) return;
    chips.innerHTML = "";
    for (const loc of data.locations || []) {
      const b = document.createElement("button");
      b.type = "button";
      b.className = "filter-chip" + (loc.path === data.current_dir ? " active" : "");
      b.style.display = "inline-flex";
      b.style.alignItems = "center";
      b.style.gap = "6px";
      b.innerHTML = `${svgIcon("storage")}<span>${escapeHtml(loc.label)} (${fmtBytes(loc.free_bytes)})</span>`;
      b.title = loc.path;
      b.addEventListener("click", () => {
        $("cfg-data-dir").value = loc.path;
        chips.querySelectorAll(".filter-chip").forEach(x => x.classList.toggle("active", x === b));
      });
      chips.appendChild(b);
    }
  } catch {}
}

$("btn-test-storage").addEventListener("click", async () => {
  const dir = $("cfg-data-dir").value.trim();
  if (!dir) return;
  const res = await fetch(apiURL("api/storage/test"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ data_dir: dir }),
  });
  const data = await res.json();
  if (!res.ok) {
    showToast(data.error || "Error");
    return;
  }
  showToast(t("toast_storage_ok", { free: fmtBytes(data.free_bytes) }));
});

$("btn-rotate-now").addEventListener("click", async () => {
  const res = await fetch(apiURL("api/storage/rotate"), { method: "POST" });
  const data = await res.json();
  if (!res.ok) {
    showToast(data.error || "Error");
    return;
  }
  showToast(t("toast_rotated", { n: data.deleted || 0 }));
  await refreshHealth();
  await loadStorageLocations();
});

$("storage-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const dir = $("cfg-data-dir").value.trim();
  if (!dir) return;
  const defs = Object.assign({}, (state.config && state.config.defaults) || {});
  if ($("cfg-storage-quota-gb")) {
    const q = parseFloat($("cfg-storage-quota-gb").value);
    if (!isNaN(q) && q >= 0) defs.max_storage_gb = q;
  }
  if ($("cfg-storage-ret-days")) {
    const r = parseInt($("cfg-storage-ret-days").value, 10);
    if (!isNaN(r) && r >= 0) defs.retention_days = r;
  }
  const res = await fetch(apiURL("api/config"), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ data_dir: dir, defaults: defs }),
  });
  const data = await res.json();
  if (!res.ok) {
    showToast(data.error || "Error");
    return;
  }
  showToast(t("toast_storage_saved"));
  await loadConfig();
  await refreshHealth();
});

function renderServersList(servers) {
  const wrap = $("servers-list");
  wrap.innerHTML = "";
  if (servers.length === 0) {
    wrap.innerHTML = `<div class="muted">${t("no_servers")}</div>`;
    return;
  }
  for (const s of servers) {
    const card = document.createElement("div");
    card.className = "srv-card";
    card.innerHTML = `
      <div class="srv-card-top">
        <div>
          <strong>${escapeHtml(s.name)}</strong>
          <span class="pill-tag pill-muted" style="margin-left:6px">${s.camera_count} ${t("cams_word")}</span>
          ${s.has_password ? `<span class="pill-tag pill-blue">Auth</span>` : ""}
          ${s.insecure_tls ? `<span class="pill-tag pill-amber">TLS</span>` : ""}
        </div>
        <span class="pill-tag pill-muted" data-role="srv-status">ID: ${escapeHtml(s.id)}</span>
      </div>
      <div class="srv-url">${escapeHtml(s.url)}</div>
      <div class="srv-actions">
        <button class="md-btn-tonal md-btn-sm" data-action="edit">${svgIcon("edit")}<span>${t("edit")}</span></button>
        <button class="md-btn-tonal md-btn-sm" data-action="test">${svgIcon("net")}<span>${t("test_conn")}</span></button>
        <button class="md-btn-filled md-btn-sm" data-action="discover">${svgIcon("refresh")}<span>${t("discover_cams")}</span></button>
        <button class="md-icon-btn" style="background:var(--md-error-container);color:var(--md-error)" data-action="del" title="${t("delete")}">${svgIcon("del")}</button>
      </div>
    `;
    const statusPill = card.querySelector('[data-role="srv-status"]');
    card.querySelector('[data-action="edit"]').addEventListener("click", () => openServerModal(s));
    card.querySelector('[data-action="test"]').addEventListener("click", async () => {
      statusPill.textContent = t("testing");
      statusPill.className = "pill-tag pill-muted";
      const res = await fetch(apiURL(`api/servers/${encodeURIComponent(s.id)}/test`), { method: "POST" });
      const data = await res.json();
      if (res.ok) {
        statusPill.textContent = `OK · v${data.version || "?"} · ${data.stream_count} ${t("streams_word")}`;
        statusPill.className = "pill-tag pill-green";
      } else {
        statusPill.textContent = data.error || "Error";
        statusPill.className = "pill-tag pill-red";
      }
    });
    card.querySelector('[data-action="discover"]').addEventListener("click", async () => {
      const res = await fetch(apiURL(`api/servers/${encodeURIComponent(s.id)}/discover`), { method: "POST" });
      const data = await res.json();
      if (!res.ok) { showToast(data.error || "Error"); return; }
      showToast(`${s.name}: ${t("toast_discovered", { n: data.added })}`);
      await loadConfig();
      await loadCameras();
    });
    card.querySelector('[data-action="del"]').addEventListener("click", async () => {
      if (!confirm(t("confirm_del_srv", { name: s.name }))) return;
      await fetch(apiURL(`api/servers/${encodeURIComponent(s.id)}`), { method: "DELETE" });
      await loadConfig();
      await loadCameras();
      await refreshHealth();
    });
    wrap.appendChild(card);
  }
}

$("btn-add-srv-toggle").addEventListener("click", () => $("add-srv-form").classList.toggle("hidden"));
$("btn-add-srv-cancel").addEventListener("click", () => $("add-srv-form").classList.add("hidden"));
$("btn-discover-all").addEventListener("click", discoverAll);

$("add-srv-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const doDiscover = $("add-srv-discover").checked ? "?discover=1" : "";
  const payload = {
    name: $("add-srv-name").value.trim(),
    url: $("add-srv-url").value.trim(),
    username: $("add-srv-user").value.trim(),
    password: $("add-srv-pass").value,
    insecure_tls: $("add-srv-tls").checked,
  };
  const res = await fetch(apiURL("api/servers" + doDiscover), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  const data = await res.json();
  if (!res.ok) { showToast(data.error || "Error"); return; }
  $("add-srv-form").reset();
  $("add-srv-discover").checked = true;
  $("add-srv-form").classList.add("hidden");
  showToast(`${t("toast_srv_added")}${data.added ? ` (${data.added})` : ""}`);
  await loadConfig();
  await loadCameras();
  await refreshHealth();
});

async function populateAddCamServers() {
  const sel = $("add-cam-server");
  sel.innerHTML = "";
  for (const s of state.servers) {
    const opt = document.createElement("option");
    opt.value = s.id;
    opt.textContent = `${s.name} (${s.url})`;
    sel.appendChild(opt);
  }
  if (sel.value) loadServerStreamsDatalist(sel.value);
}
$("add-cam-server").addEventListener("change", (e) => loadServerStreamsDatalist(e.target.value));

async function loadServerStreamsDatalist(serverId) {
  try {
    const res = await fetch(apiURL(`api/servers/${encodeURIComponent(serverId)}/streams`));
    if (!res.ok) return;
    const data = await res.json();
    const dl = $("add-cam-streams-list");
    dl.innerHTML = "";
    for (const s of data.streams || []) {
      const opt = document.createElement("option");
      opt.value = s.name;
      dl.appendChild(opt);
    }
  } catch {}
}

function renderCamerasConfig(cameras) {
  $("cfg-cam-count").textContent = cameras.length;
  const wrap = $("cameras-table-wrap");
  wrap.innerHTML = "";
  const srvMap = new Map(state.servers.map(s => [s.id, s.name]));

  for (const c of cameras) {
    const row = document.createElement("div");
    row.className = "cam-cfg-row";
    row.innerHTML = `
      <div class="cam-cfg-meta">
        <div>
          <strong>${escapeHtml(c.name)}</strong>
          <span class="pill-tag pill-blue" style="margin-left:6px">${escapeHtml(srvMap.get(c.server_id) || c.server_id)}</span>
          <span class="pill-tag ${c.enabled ? "pill-green" : "pill-muted"}">${c.enabled ? t("active_word") : t("disabled_word")}</span>
        </div>
        <span class="muted" style="font-size:12px">${escapeHtml(c.stream)} ${c.detect_stream && c.detect_stream !== c.stream ? `· ${escapeHtml(c.detect_stream)}` : ""}</span>
      </div>
      <div class="cam-cfg-actions">
        <span class="pill-tag pill-muted">${escapeHtml(c.motion_mode || t("mode_default"))}</span>
        <button class="md-btn-tonal md-btn-sm" data-action="edit">${svgIcon("edit")}<span>${t("edit")}</span></button>
        <button class="md-btn-tonal md-btn-sm" data-action="toggle">${c.enabled ? t("disable_word") : t("enable_word")}</button>
        <button class="md-icon-btn" style="background:var(--md-error-container);color:var(--md-error)" data-action="del" title="${t("delete")}">${svgIcon("del")}</button>
      </div>
    `;
    row.querySelector('[data-action="edit"]').addEventListener("click", () => openCameraModal(c.id));
    row.querySelector('[data-action="toggle"]').addEventListener("click", async () => {
      await toggleCameraEnable(c.id, !c.enabled);
      await loadConfig();
    });
    row.querySelector('[data-action="del"]').addEventListener("click", async () => {
      if (!confirm(t("confirm_del_cam", { name: c.name }))) return;
      await fetch(apiURL(`api/cameras/${encodeURIComponent(c.id)}`), { method: "DELETE" });
      await loadConfig();
      await loadCameras();
    });
    wrap.appendChild(row);
  }
}

$("global-config-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const payload = {
    defaults: {
      motion_mode: $("cfg-motion-mode").value,
      pre_buffer_seconds: parseInt($("cfg-pre-buffer").value, 10),
      post_record_seconds: parseInt($("cfg-post-record").value, 10),
      max_clip_seconds: parseInt($("cfg-max-clip").value, 10),
      retention_days: parseInt($("cfg-retention-days").value, 10),
      max_storage_gb: parseFloat($("cfg-max-gb").value),
      bitrate_sensitivity: parseFloat($("cfg-bitrate-sens").value),
      bitrate_min_bytes: parseInt($("cfg-bitrate-min").value, 10),
      bitrate_consecutive: parseInt($("cfg-bitrate-consec").value, 10),
      jpeg_interval_ms: parseInt($("cfg-jpeg-interval").value, 10),
      jpeg_threshold: 20,
      jpeg_area_percent: parseFloat($("cfg-jpeg-area").value),
    },
  };
  await fetch(apiURL("api/config"), {
    method: "PUT",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  showToast(t("toast_defaults_saved"));
  await loadCameras();
});

$("btn-add-cam-toggle").addEventListener("click", () => {
  $("add-cam-form").classList.toggle("hidden");
  if ($("add-cam-server").value) loadServerStreamsDatalist($("add-cam-server").value);
});

$("add-cam-form").addEventListener("submit", async (e) => {
  e.preventDefault();
  const payload = {
    server_id: $("add-cam-server").value,
    name: $("add-cam-name").value.trim(),
    stream: $("add-cam-stream").value.trim(),
    detect_stream: $("add-cam-detect").value.trim(),
    enabled: true,
  };
  const res = await fetch(apiURL("api/cameras"), {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(payload),
  });
  if (!res.ok) {
    const err = await res.json();
    showToast(err.error || "Error");
    return;
  }
  $("add-cam-form").reset();
  $("add-cam-form").classList.add("hidden");
  await loadConfig();
  await loadCameras();
  showToast(t("toast_cam_added"));
});

function escapeHtml(s) {
  return String(s || "").replace(/[&<>"']/g, m => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[m]));
}

const diagSaved = localStorage.getItem("nvr_show_diag") === "1";
$("show-motion-diag").checked = diagSaved;
document.body.classList.toggle("show-diag", diagSaved);
$("show-motion-diag").addEventListener("change", (e) => {
  document.body.classList.toggle("show-diag", e.target.checked);
  localStorage.setItem("nvr_show_diag", e.target.checked ? "1" : "0");
});

function applyTheme(theme) {
  state.theme = theme || "system";
  document.documentElement.setAttribute("data-theme", state.theme);
  localStorage.setItem("nvr_theme", state.theme);
  document.querySelectorAll(".theme-btn").forEach(b => b.classList.toggle("active", b.dataset.theme === state.theme));
}

document.querySelectorAll(".theme-btn").forEach(btn => {
  btn.addEventListener("click", () => applyTheme(btn.dataset.theme));
});

if ($("btn-help")) {
  $("btn-help").addEventListener("click", () => {
    $("help-modal-body").innerHTML = t("help_html");
    $("help-modal").classList.remove("hidden");
  });
}
if ($("help-modal-close")) $("help-modal-close").addEventListener("click", () => $("help-modal").classList.add("hidden"));
if ($("help-modal-ok")) $("help-modal-ok").addEventListener("click", () => $("help-modal").classList.add("hidden"));

// --- Boot ---
(async function init() {
  applyTheme(state.theme);
  applyLang();
  await refreshHealth();
  await loadCameras();
  await loadRecentStrip();
  connectEvents();
  setInterval(refreshHealth, 10000);
})();

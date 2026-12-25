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
  no_sound: ['This was recorded without sound', 'Tento záznam je bez zvuku'],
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
  mode_all: ['All', 'Všetky'],
  recent: ['Recent recordings', 'Posledné záznamy'],
  no_recordings: ['No recordings', 'Žiadne záznamy'],
  cam_removed: ['Removed camera, recordings kept', 'Odstránená kamera, záznamy ostali'],
  cam_disabled: ['Camera is disabled', 'Kamera je vypnutá'],
  enable: ['Enable camera', 'Zapnúť kameru'],
  disable: ['Disable camera', 'Vypnúť kameru'],
  order: ['Order of cameras', 'Poradie kamier'],
  order_hint: ['Drag the cameras into the order in which everybody sees them, live and in playback.', 'Presuňte kamery do poradia, v akom ich uvidia všetci, naživo aj v záznamoch.'],
  order_grip: ['Move', 'Presunúť'],
  order_name: ['By name', 'Podľa názvu'],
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
  tapo: ['Tapo', 'Tapo'],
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
  prev_clip: ['Previous clip (↓)', 'Predchádzajúci klip (↓)'],
  next_clip: ['Next clip (↑)', 'Nasledujúci klip (↑)'],
  back_10: ['Back 10 s (←)', 'Späť o 10 s (←)'],
  fwd_10: ['Forward 10 s (→)', 'Dopredu o 10 s (→)'],
  go_live: ['Go live (N)', 'Prejsť na živý obraz (N)'],
  zoom_reset: ['Show the whole picture', 'Zobraziť celý obraz'],
  expand_event: ['Show all clips', 'Zobraziť všetky klipy'],
  collapse_event: ['Show as one event', 'Zobraziť ako jednu udalosť'],
  false_alarm: ['False alarm', 'Falošný poplach'],
  false_marked: ['Marked as a false alarm', 'Označené ako falošný poplach'],
  false_unmarked: ['Mark removed', 'Označenie je zrušené'],
  show_suggestion: ['Show suggestion', 'Zobraziť návrh'],
  tuning: ['Suggestions from false alarms', 'Návrhy podľa falošných poplachov'],
  tune_intro: ['Calculated from the recordings of the last 60 days. Nothing changes until you apply it.', 'Vypočítané zo záznamov za posledných 60 dní. Kým návrh nepoužijete, nič sa nezmení.'],
  tune_size: ['Ignore motion smaller than {n} % of the picture', 'Ignorovať pohyb menší ako {n} % obrazu'],
  tune_sensitivity: ['Raise the bitrate threshold to {n}×', 'Zvýšiť prah bitrate na {n}×'],
  tune_zone: ['Watch only this part of the picture', 'Sledovať iba túto časť obrazu'],
  tune_effect: ['Avoids {removes} of {marked} false alarms and loses {loses} of {others} other clips.', 'Predíde {removes} z {marked} falošných poplachov a stratí {loses} z {others} ostatných klipov.'],
  tune_none: ['The marked false alarms look like real motion. Any setting that avoids them would also lose real recordings, so there is nothing to suggest.', 'Označené falošné poplachy sa podobajú na skutočný pohyb. Každé nastavenie, ktoré by im predišlo, by stratilo aj skutočné záznamy, preto niet čo navrhnúť.'],
  tune_old: ['The marked recordings were made before version 2.0 and contain no measurements. Mark some new ones.', 'Označené záznamy vznikli pred verziou 2.0 a chýbajú v nich merania. Označte niektoré novšie.'],
  tune_empty: ['No false alarms to learn from. Mark a needless recording as a false alarm in its menu.', 'Zatiaľ sa niet z čoho poučiť. Zbytočný záznam označte v jeho ponuke ako falošný poplach.'],
  apply: ['Apply', 'Použiť'],
  seek_bar: ['Position in the recording', 'Pozícia v zázname'],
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
  is_external: ['Recordings of Tapo cameras are managed by their integration.', 'Nahrávky Tapo kamier spravuje ich rozšírenie.'],
  tapo_title: ['Recordings of Tapo cameras', 'Nahrávky Tapo kamier'],
  tapo_hint: ['Shows recordings that the integration “Tapo: Cameras Control” copies from SD cards. The NVR only reads them, it never deletes or changes them.', 'Ukáže záznamy, ktoré rozšírenie „Tapo: Cameras Control“ kopíruje z SD kariet. NVR ich iba číta, nikdy ich nemaže ani nemení.'],
  tapo_find: ['Find folders', 'Nájsť priečinky'],
  tapo_add: ['Add a folder', 'Pridať priečinok'],
  tapo_path: ['Folder', 'Priečinok'],
  tapo_path_hint: ['The storage path from the integration. It has the folder “videos” in it.', 'Cesta úložiska z nastavenia rozšírenia. Je v nej priečinok „videos“.'],
  tapo_camera: ['Live view from go2rtc', 'Živý obraz z go2rtc'],
  tapo_camera_hint: ['A camera that is off or only in go2rtc gets turned on for the live view only. The NVR does not record it.', 'Vypnutá kamera, alebo taká, ktorá je zatiaľ iba v go2rtc, sa zapne iba pre živý obraz. NVR ju nebude nahrávať.'],
  tapo_empty: ['waiting for the first recordings', 'čaká na prvé záznamy'],
  tapo_own: ['None, recordings only', 'Žiadny, iba záznamy'],
  tapo_map_hint: ['Choose the go2rtc camera for each folder. One that is off or not in the NVR yet gets turned on for the live view only.', 'Ku každému priečinku vyberte kameru z go2rtc. Vypnutá, alebo taká, ktorú NVR ešte nemá, sa zapne iba pre živý obraz.'],
  tapo_twice: ['One camera is chosen for two folders.', 'Jedna kamera je vybraná pre dva priečinky.'],
  tapo_since: ['since {time}', 'od {time}'],
  tapo_no_live: ['no live view', 'bez živého obrazu'],
  tapo_remove: ['Do not show', 'Nezobrazovať'],
  tapo_remove_text: ['The recordings of {name} disappear from the NVR. The files stay where they are.', 'Nahrávky {name} zmiznú z NVR. Súbory ostanú, kde sú.'],
  tapo_none: ['No new recordings of Tapo cameras in /media and /share yet.', 'V /media a /share nie sú žiadne ďalšie nahrávky Tapo kamier.'],
  tapo_searching: ['Searching /media and /share…', 'Prehľadávam /media a /share…'],
  tapo_searched: ['{n} folders so far', 'Priečinkov zatiaľ: {n}'],
  tapo_incomplete: ['The search took too long and was not finished. A missing folder can be added by hand.', 'Hľadanie trvalo pridlho a nedokončilo sa. Chýbajúci priečinok môžete pridať ručne.'],
  tapo_make: ['Create a folder', 'Vytvoriť priečinok'],
  tapo_make_do: ['Create', 'Vytvoriť'],
  tapo_make_name: ['Name of the camera', 'Názov kamery'],
  tapo_make_hint: ['The folder is created in /media/tapo_control, where both Home Assistant and the NVR see it.', 'Priečinok vznikne v /media/tapo_control, kde ho vidí Home Assistant aj NVR.'],
  tapo_copy: ['Created. Click to copy the path.', 'Vytvorené. Kliknutím skopírujete cestu.'],
  tapo_copied: ['Path copied', 'Cesta skopírovaná'],
  tapo_step1: ['Create a folder for each camera below. The integration accepts only a folder that exists.', 'Dole vytvorte priečinok pre každú kameru. Rozšírenie prijme iba priečinok, ktorý už existuje.'],
  tapo_step2: ['In Home Assistant open Settings → Devices & services → Tapo: Cameras Control → Configure → Configure media for the camera. Put the path into “Cold storage path” and set the number of hours. The integration moves the existing files by itself.', 'V Home Assistante otvorte Nastavenia → Zariadenia a služby → Tapo: Cameras Control → Konfigurovať → Configure media. Cestu vložte do „Cold storage path“ a nastavte počet hodín. Doterajšie súbory rozšírenie presunie samo.'],
  tapo_step3: ['Then choose Find folders and the camera of go2rtc for each folder.', 'Potom zvoľte Nájsť priečinky a ku každému priečinku kameru z go2rtc.'],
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
  theme_system: ['Same as this device', 'Rovnaká ako v zariadení'],
  theme_light: ['Light', 'Svetlá'],
  theme_dark: ['Dark', 'Tmavá'],
  language: ['Language', 'Jazyk'],
  lang_auto: ['Same as Home Assistant', 'Rovnaký ako v Home Assistante'],
  lang_system: ['Same as this device', 'Rovnaký ako v zariadení'],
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
  storage_hint_docker: ['In Docker this must be a folder mounted into the container. Existing recordings stay in the old folder.', 'V Dockeri to musí byť priečinok pripojený do kontajnera. Existujúce nahrávky zostanú v starom priečinku.'],
  apply_limits: ['Apply limits now', 'Uplatniť limity'],
  clear_disk: ['Clear disk', 'Vyčistiť disk'],
  clear_n: ['Recordings to be deleted: {n} ({size}).', 'Zmaže sa nahrávok: {n} ({size}).'],
  clear_locked: ['Locked recordings that stay: {n}.', 'Zamknuté záznamy, ktoré zostanú: {n}.'],
  clear_final: ['This cannot be undone. Other files on the disk stay.', 'Nedá sa to vrátiť späť. Iné súbory na disku zostanú.'],
  cleared: ['Deleted recordings: {n}, freed {size}', 'Zmazané nahrávky: {n}, uvoľnené {size}'],
  only_locked: ['Only locked recordings are left', 'Zostali iba zamknuté nahrávky'],

  history: ['History', 'História'],
  hist_none: ['Nothing has happened yet.', 'Zatiaľ sa nič nestalo.'],
  hist_started: ['NVR started', 'NVR sa spustilo'],
  hist_offline: ['unreachable', 'nedostupná'],
  hist_snapshot: ['no snapshots for motion detection', 'bez snímok na detekciu pohybu'],
  hist_record: ['recording failed', 'nahrávanie zlyhalo'],
  hist_disk_full: ['Disk full, recording paused', 'Plný disk, nahrávanie pozastavené'],
  hist_deleted: ['Deleted recordings: {n} ({size})', 'Zmazané nahrávky: {n} ({size})'],
  hist_by_limits: ['by the quota or age', 'podľa kvóty alebo veku'],
  hist_by_low_space: ['the disk was running full', 'dochádzalo miesto na disku'],
  hist_by_user: ['by a user', 'používateľom'],
  hist_still: ['still going on', 'stále trvá'],
  hist_for: ['for {time}', 'trvanie {time}'],
  show_all: ['Show all', 'Zobraziť všetko'],
  show_less: ['Show less', 'Zobraziť menej'],

  did_settings: ['Settings changed', 'Zmenené nastavenia'],
  did_notify: ['Notifications changed', 'Zmenené upozornenia'],
  did_folder: ['Tapo recordings of {name} changed', 'Zmenené Tapo nahrávky {name}'],
  did_folder_new: ['Tapo recordings of {name} added', 'Pridané Tapo nahrávky {name}'],
  did_folder_gone: ['Tapo recordings of {name} no longer shown', 'Tapo nahrávky {name} sa už nezobrazujú'],
  did_camera: ['Camera {name} changed', 'Zmenená kamera {name}'],
  did_camera_on: ['Camera {name} enabled', 'Zapnutá kamera {name}'],
  did_camera_off: ['Camera {name} disabled', 'Vypnutá kamera {name}'],
  did_camera_new: ['Camera {name} added', 'Pridaná kamera {name}'],
  did_camera_gone: ['Camera {name} removed', 'Odstránená kamera {name}'],
  did_server: ['Server {name} changed', 'Zmenený server {name}'],
  did_server_new: ['Server {name} added', 'Pridaný server {name}'],
  did_server_gone: ['Server {name} removed', 'Odstránený server {name}'],
  did_user: ['Rights of {name} changed', 'Zmenené práva: {name}'],
  did_user_gone: ['User {name} removed', 'Odobrané práva: {name}'],
  hist_notify: ['notification not sent', 'upozornenie sa neodoslalo'],

  notify: ['Notifications', 'Upozornenia'],
  notify_on: ['Send a message with a picture when something moves', 'Pri pohybe poslať správu s obrázkom'],
  notify_steps: ['Install the free app ntfy on your phone and subscribe to the topic below. It works without Home Assistant.', 'Do telefónu si nainštalujte bezplatnú appku ntfy a prihláste sa v nej na odber témy nižšie. Funguje to aj bez Home Assistanta.'],
  notify_topic: ['Topic of ntfy', 'Téma ntfy'],
  notify_secret: ['Whoever knows the topic also sees the pictures, so keep the name random. A server of your own works, too.', 'Kto pozná tému, uvidí aj obrázky, preto nechajte náhodný názov. Môžete použiť aj vlastný server.'],
  notify_token: ['Access token (optional)', 'Prístupový token (nepovinné)'],
  notify_token_keep: ['Access token (empty = keep)', 'Prístupový token (prázdne = ponechať)'],
  notify_pause: ['Pause between messages (minutes)', 'Pauza medzi správami (minúty)'],
  notify_pause_hint: ['For each camera separately', 'Pre každú kameru zvlášť'],
  notify_link: ['Address of this NVR (optional)', 'Adresa tohto NVR (nepovinné)'],
  notify_link_hint: ['A tap on the message opens the recording here. Use an address that works on your phone.', 'Ťuknutie na správu tu otvorí záznam. Použite adresu, ktorá funguje v telefóne.'],
  notify_test: ['Send a test', 'Poslať skúšobnú'],
  notify_sent: ['Sent, look at your phone', 'Odoslané, pozrite sa do telefónu'],

  saver: ['Save data', 'Šetriť dáta'],
  saver_hint: ['Live view in lower quality. Recordings exist in full quality only.', 'Živý obraz v nižšej kvalite. Záznamy sú uložené iba v plnej kvalite.'],
  saver_auto: ['On mobile data', 'Na mobilných dátach'],
  saver_on: ['Always', 'Vždy'],
  saver_off: ['Never', 'Nikdy'],

  users: ['Users', 'Používatelia'],
  users_hint_ha: ['Administrators of Home Assistant may do everything. Choose what the others may do; until then they see nothing.', 'Správcovia Home Assistanta môžu všetko. Ostatným vyberte, čo smú, dovtedy nevidia nič.'],
  users_hint: ['Everybody signs in with a name and a password of their own.', 'Každý sa prihlasuje vlastným menom a heslom.'],
  users_direct: ['The option ingress_only is off: whoever opens port 8090 directly may do everything, regardless of these rights.', 'Voľba ingress_only je vypnutá: kto otvorí priamo port 8090, môže všetko bez ohľadu na tieto práva.'],
  users_unknown: ['Open the NVR in the sidebar of Home Assistant to see all its users.', 'Všetkých používateľov uvidíte, keď NVR otvoríte v bočnom paneli Home Assistanta.'],
  add_user: ['Add user', 'Pridať používateľa'],
  user_name: ['Name', 'Meno'],
  user_exists: ['This name is already taken', 'Toto meno sa už používa'],
  user_admin: ['Administrator of the NVR', 'Správca NVR'],
  user_admin_hint: ['All cameras, settings and users.', 'Všetky kamery, nastavenia aj používatelia.'],
  user_ha_admin: ['Administrator of Home Assistant', 'Správca Home Assistanta'],
  user_owner: ['Owner, may do everything', 'Vlastník, môže všetko'],
  user_revoke: ['Take away all rights', 'Odobrať všetky práva'],
  confirm_del_user: ['{name} will lose all access to this NVR. Continue?', '{name} stratí celý prístup k tomuto NVR. Pokračovať?'],
  all_level: ['All cameras: {level}', 'Všetky kamery: {level}'],
  others_level: ['Other cameras: {level}', 'Ostatné kamery: {level}'],
  level_same: ['Same as all cameras', 'Rovnako ako všetky'],
  level_none: ['No access', 'Žiadny prístup'],
  level_live: ['Live only', 'Iba naživo'],
  level_view: ['Live and recordings', 'Naživo a záznamy'],
  level_control: ['Watch and control', 'Pozerať a ovládať'],
  level_delete: ['Control and delete', 'Ovládať a mazať'],
  level_none_hint: ['The user does not even see the name of the camera.', 'Používateľ neuvidí ani názov kamery.'],
  level_live_hint: ['Live picture and snapshots, no recordings.', 'Živý obraz a snímky, bez záznamov.'],
  level_view_hint: ['Also play and download recordings.', 'Navyše prehrávanie a sťahovanie záznamov.'],
  level_control_hint: ['Also record by hand, lock clips and mark false alarms.', 'Navyše ručné nahrávanie, zamykanie klipov a označovanie falošných poplachov.'],
  level_delete_hint: ['Also delete recordings. Settings stay with administrators.', 'Navyše mazanie záznamov. Nastavenia ostávajú správcom.'],
  no_access: ['You do not have access', 'Nemáte prístup'],
  no_access_hint: ['Ask an administrator to allow you some cameras in Settings → Users.', 'Požiadajte správcu, aby vám v časti Nastavenia → Používatelia povolil kamery.'],
  old_supervisor: ['Home Assistant does not tell the NVR who you are. Update the Supervisor to version 2026.10.4 or newer.', 'Home Assistant neposiela NVR údaj, kto ste. Aktualizujte Supervisor na verziu 2026.10.4 alebo novšiu.'],
  try_again: ['Try again', 'Skúsiť znova'],

  access: ['Your account', 'Váš účet'],
  access_hint: ['You are signed in as {name}. A new password signs out your other devices.', 'Prihlásený účet: {name}. Nové heslo odhlási vaše ostatné zariadenia.'],
  sign_in: ['Sign in', 'Prihlásiť sa'],
  sign_out: ['Sign out', 'Odhlásiť sa'],
  login_password: ['Password', 'Heslo'],
  login_hint: ['Enter the password of this NVR.', 'Zadajte heslo tohto NVR.'],
  login_hint_accounts: ['Enter your name and password. The owner signs in as admin.', 'Zadajte svoje meno a heslo. Vlastník sa prihlasuje ako admin.'],
  setup_hint: ['Choose a password for this NVR. It needs at least 8 characters.', 'Zvoľte heslo pre toto NVR. Musí mať aspoň 8 znakov.'],
  set_password: ['Continue', 'Pokračovať'],
  change_password: ['Change password', 'Zmeniť heslo'],
  current_password: ['Current password', 'Súčasné heslo'],
  new_password: ['New password', 'Nové heslo'],
  repeat_password: ['Repeat the password', 'Zopakujte heslo'],
  password_rule: ['At least 8 characters', 'Aspoň 8 znakov'],
  passwords_differ: ['The passwords are not the same', 'Heslá sa nezhodujú'],
  wrong_password: ['Wrong password', 'Nesprávne heslo'],
  wrong_login: ['Wrong name or password', 'Nesprávne meno alebo heslo'],
  password_changed: ['Password changed', 'Heslo je zmenené'],

  wizard: ['Set up the NVR', 'Nastavenie NVR'],
  wizard_server: ['The NVR takes its cameras from go2rtc. Where does it run?', 'NVR si berie kamery z go2rtc. Kde beží?'],
  wizard_cameras: ['Which cameras do you want to record?', 'Ktoré kamery chcete nahrávať?'],
  wizard_storage: ['Recordings go to {dir}, {free} free. Everything can be changed in Settings.', 'Nahrávky sa ukladajú do {dir}, voľných {free}. Všetko sa dá zmeniť v Nastaveniach.'],
  wizard_no_streams: ['go2rtc answers, but it has no cameras yet. Add them in go2rtc first.', 'go2rtc odpovedá, ale zatiaľ nemá žiadne kamery. Najprv ich pridajte v go2rtc.'],
  wizard_next: ['Continue', 'Pokračovať'],
  wizard_start: ['Start', 'Spustiť'],
  wizard_done: ['Everything is ready', 'Všetko je pripravené'],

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
  zones: ['Zones and size of motion', 'Zóny a veľkosť pohybu'],
  min_size: ['Ignore small motion', 'Ignorovať malý pohyb'],
  min_size_off: ['off', 'vypnuté'],
  min_size_n: ['below {n} %', 'pod {n} %'],
  min_size_hint: ['The dashed box shows the size, for example of a cat. Close to the camera even a small animal is large. Used by the hybrid and JPEG modes.', 'Čiarkovaný obdĺžnik ukazuje veľkosť, napríklad mačky. Blízko pri kamere je aj malé zviera veľké. Platí pre režimy hybrid a JPEG.'],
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
  live_only: ['Only watch', 'Iba pozerať'],
  mode_live: ['Live view only, no recording', 'Iba naživo, bez nahrávania'],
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
      <li>The slider of the player moves within the current recording, the timeline through the whole day.</li>
      <li>Click the timeline to play from there, or the closest clip. Drag it to move, use the wheel or two fingers to zoom. Drag the time ruler to scrub.</li>
      <li><kbd>I</kbd> and <kbd>O</kbd> mark the start and end of a section to <b>export</b> as one file. <b>Locked</b> clips are never deleted automatically.</li>
      <li>Zoom into the picture with the wheel or two fingers and drag it to move, also in the live view. While the page scrolls, the wheel does not zoom: move the pointer on the picture first.</li>
      <li>Clips close to each other are listed as one <b>event</b>; the arrow next to it shows all of them.</li>
      <li>In Together click <kbd>⤢</kbd> on a camera to enlarge it and keep the time. On a phone, double-tap the side of the picture to skip 10 s.</li>
    </ul>
    <h3>Keyboard</h3>
    <ul>
      <li><kbd>Space</kbd> or a click on the picture: play or pause</li>
      <li><kbd>←</kbd> <kbd>→</kbd> back and forward 10 s, <kbd>↑</kbd> <kbd>↓</kbd> newer and older clip, <kbd>,</kbd> <kbd>.</kbd> frame by frame</li>
      <li><kbd>N</kbd> live picture, <kbd>X</kbd> false alarm, <kbd>+</kbd> <kbd>−</kbd> zoom the timeline, <kbd>F</kbd> fullscreen, <kbd>M</kbd> sound</li>
      <li><kbd>1</kbd>–<kbd>9</kbd> choose a camera, <kbd>0</kbd> all of them, <kbd>S</kbd> save the picture; also in the live view</li>
    </ul>
    <h3>When to record</h3>
    <ul>
      <li><b>By bitrate</b>: a moving object makes compressed frames larger. Nothing is decoded, so there is no load. The threshold adapts to the noise of each camera; see <b>Motion diagnostics</b> in the live view.</li>
      <li><b>Verified by snapshot</b>: a jump in bitrate is confirmed by comparing two snapshots from go2rtc. Fewer false alarms and support for zones.</li>
      <li><b>By snapshots</b>: for cameras with a strictly constant bitrate.</li>
      <li>Mark needless recordings as a <b>false alarm</b>. The NVR then suggests a better setting for that camera.</li>
    </ul>
    <h3>Storage</h3>
    <ul><li>When the quota or the number of days is exceeded, the oldest clips are deleted automatically, and also when the disk itself is running full. Locked clips stay.</li></ul>`,
  sk: `
    <h3>Prehrávanie</h3>
    <ul>
      <li><b>Jedna kamera</b> ukáže jednu kameru na celú plochu, <b>Spolu</b> prehráva viac kamier v tom istom okamihu.</li>
      <li>Posuvník prehrávača posúva v práve prehrávanom zázname, časová os v celom dni.</li>
      <li>Kliknutím na časovú os spustíte daný čas alebo najbližší klip. Ťahaním ju posúvate, kolieskom alebo dvoma prstami približujete. Ťahaním po pravítku s časom prechádzate záznamom.</li>
      <li><kbd>I</kbd> a <kbd>O</kbd> označia začiatok a koniec úseku, ktorý sa dá <b>exportovať</b> ako jeden súbor. <b>Zamknuté</b> klipy sa nikdy nezmažú samé.</li>
      <li>Obraz priblížite kolieskom alebo dvoma prstami a ťahaním ho posúvate, aj v živom pohľade. Kým sa stránka posúva, koliesko nepribližuje: najprv ukážte myšou na obraz.</li>
      <li>Klipy tesne po sebe sú v zozname ako jedna <b>udalosť</b>, šípka pri nej ukáže všetky.</li>
      <li>V režime Spolu kameru zväčšíte tlačidlom <kbd>⤢</kbd>, čas zostane zachovaný. V telefóne dvojitým ťuknutím na okraj obrazu preskočíte 10 s.</li>
    </ul>
    <h3>Klávesnica</h3>
    <ul>
      <li><kbd>medzerník</kbd> alebo kliknutie na obraz: prehrať alebo pozastaviť</li>
      <li><kbd>←</kbd> <kbd>→</kbd> o 10 s dozadu a dopredu, <kbd>↑</kbd> <kbd>↓</kbd> novší a starší klip, <kbd>,</kbd> <kbd>.</kbd> po snímkach</li>
      <li><kbd>N</kbd> živý obraz, <kbd>X</kbd> falošný poplach, <kbd>+</kbd> <kbd>−</kbd> priblíženie časovej osi, <kbd>F</kbd> celá obrazovka, <kbd>M</kbd> zvuk</li>
      <li><kbd>1</kbd> až <kbd>9</kbd> výber kamery, <kbd>0</kbd> všetky, <kbd>S</kbd> uložiť obrázok; aj v živom pohľade</li>
    </ul>
    <h3>Kedy nahrávať</h3>
    <ul>
      <li><b>Podľa bitrate</b>: pohyb v obraze zväčší komprimované snímky. Nič sa nedekóduje, takže bez záťaže. Prah sa prispôsobuje šumu kamery, sledovať ho môžete v živom pohľade cez menu <b>⋮ → Diagnostika pohybu</b>.</li>
      <li><b>Overený snímkou</b>: skok bitrate potvrdí porovnanie dvoch snímok z go2rtc. Menej falošných poplachov a možnosť zón.</li>
      <li><b>Podľa snímok</b>: pre kamery s prísne konštantným bitrate.</li>
      <li>Zbytočné záznamy označte ako <b>falošný poplach</b>. NVR potom navrhne lepšie nastavenie danej kamery.</li>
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

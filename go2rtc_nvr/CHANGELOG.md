# Changelog

## [2.14.0] - 2026-12-28
- **Hold the picture of a recording** and it plays twice as fast until you let go. At 2× and more it doubles the speed, up to 16×.
- **Move the picture aside** to go through time. From edge to edge it is one minute of recordings, and it goes on from clip to clip. The time is shown while you move. An enlarged picture is still moved instead.
- **Fast playback waits less** on a slow or unsteady connection, for example over a VPN. From 4× on whole clips are loaded one after another. Until now one that was not ready in time was fetched again in small pieces, each with its own journey to the server, and loading ahead stopped meanwhile, so playback hardly ever caught up. It also loads further ahead, 45 seconds of watching instead of 20. The turning wheel appears only when a wait is longer than a moment.
- **Speed 1.5×.**
- **Every camera has a colour** on the timeline, in the lists and on its button. It is chosen by itself, or in **Settings → Cameras → a camera**.
- **Keep only a section of a clip**: **⋮ → Export from – to → Keep in the NVR for good** saves the section as a locked clip of its own. Nothing is encoded, so it begins at the keyframe before the chosen time, usually a few seconds earlier. Clips that lie in the section as a whole are just locked. The original longer clips can go to the bin right away.
- **Month in one picture**, at the bottom of the timelapse window: a calendar with a picture of every day from the same time of day. It can be saved, and a tap on a day opens its recordings.

## [2.13.0] - 2026-12-27
- **Swipe a clip in the list of *Live*** on a phone, as in *Playback* and *Events*: to the left it goes into the bin, to the right it is locked or unlocked. The list now also shows which clips are locked.

## [2.12.0] - 2026-12-27
- **Then and now**, at the bottom of the timelapse window: two pictures of a camera lie over each other and you move the edge between them. Choose the two days and the time of day. The pictures are those of the timelapse, so it is no load for the camera or go2rtc.
- **Swipe a picture in Events** on a phone, as in the list of *Playback*: to the left it goes into the bin, to the right it is locked or unlocked. An event of several clips is moved as a whole.
- **What is new in Events is the same on all devices of a user.** Until now every browser remembered it by itself. The number on the tab disappears on the computer as soon as you look at the events on the phone.
- **An event of several clips** shows the picture of the clip with the largest motion, not always the first one.
- **Fixed:** turning **Only watch** off gave a camera the common mode of recording and forgot its own one. Now its own mode comes back. For a camera that was already switched before this version, the old mode is not known.
- **Fixed:** holding a clip at the top of the list in *Playback* scrolled the page away, and a swipe was lost when the list changed under the finger.

## [2.11.0] - 2026-12-27
- **Swipe a clip in the list** of *Playback* on a phone: to the left it goes into the bin, with a button that brings it back, to the right it is locked or unlocked. A clip of a Tapo camera can only be kept, not deleted. Swiping needs the same rights as the buttons.
- **Hold a clip to start choosing**, and move the finger on to choose those on the way; at the edge of the screen the list goes on by itself. The buttons for the chosen clips now stay in sight on a phone.
- **Better picture of a clip**: at the beginning of a motion hardly anybody is in the picture yet. In the modes `hybrid` and `jpeg` the NVR takes a second look after about 2 seconds, if something is still moving, and keeps the picture with the most of what was not there before. That is at most one more picture from go2rtc for a clip. `bitrate` keeps the first one, as it has nothing to compare it with. Notifications still come right away, with the first picture.

## [2.10.0] - 2026-12-27
- **Frame by frame**: when a recording is paused, two arrows in the picture move it by exactly one frame, also on a phone. Holding one goes on, and at the end of a clip it continues in the next one. The keys `,` and `.` do the same; until now they could skip a frame or stay on the same one, depending on the camera.
- **Pull a window down to close it** on a phone, like in other apps. A list that is scrolled down goes back first. Once you have changed something in a form, only pulling its title closes it, so that nothing gets lost by accident.
- **Smooth transitions** in the timelapse, as an option: the pictures melt into each other instead of jumping, on the screen and in a saved video or GIF. Turn it on under **More options** of the timelapse, or when you save it. The browser does it, the NVR has no work with it.

## [2.9.1] - 2026-12-27
- **The Back button works**, on a phone, in the app of Home Assistant and in a browser. It closes what was opened last: a window, a menu, choosing of clips, the full screen or a large camera. Only then does it leave the page. Until now it left the page right away.
- **Finished timelapses**: ⋮ at the top of *Live* and *Playback*, or the button at the bottom of the timelapse, lists the fast timelapses of all cameras with a picture, time and size. Tap one to play or save it, the bin deletes it. Until now they were hidden in the menu *Period* of their camera.
- When a fast timelapse has just been finished, the open page says so, with a button that opens it.

## [2.9.0] - 2026-12-27
- **Go to a time**: tap the time in the player of *Playback*, press `G` or use **⋮ → Go to a time**, and type for example yesterday 14:35. When nothing was recorded then, the closest recording plays and you are told so.
- **Fast timelapse for later**: it can begin up to 30 days ahead, for example before tomorrow's sunrise. A badge on the live picture shows it on the last day before, and it can be called off until it begins. A restart of the NVR does not matter.
- **The microphone shows that it hears you**: while you talk through a camera, the ring around the button grows with your voice. When it hears nothing for 3 seconds, the page says so.
- Fixed: a long name of the day made *Playback* a little wider than the window on some computers.

## [2.8.5] - 2026-12-27
- **A running fast timelapse can be seen**: a badge on the live picture, such as *Timelapse 12/1440*, opens it. The timelapse opens with the one that is running, shows the latest picture as it comes, a progress bar, the time left and when it ends.
- It says so when the camera gives no picture, and why. Until now this was only in the log.
- The latest picture is shown also when it is dark. In a dark room the preview stayed empty.

## [2.8.4] - 2026-12-27
- **Vibration only where it matters**, and even gentler: turning a camera, talking, starting or stopping a recording, a photo and deleting. Other buttons, lists and errors no longer vibrate.

## [2.8.3] - 2026-12-27
- **Vibration is much gentler**: a tiny tap when you press a button, a slightly longer one when recording starts or you take hold of something. In the Android app of Home Assistant it no longer uses the vibrations of the app, which are all as strong as a key press.

## [2.8.2] - 2026-12-27
- **Hold an arrow and the camera goes on turning**, step after step, until you let go.
- **No black picture while a camera connects.** The last picture is shown, dimmed, until the live one is there; if it is older than a minute, with its time. The NVR takes it from the timelapse or the last recording, so go2rtc has no work with it. A lost connection keeps the last picture too.
- **The circle with the arrows hides after a while on a phone** as well, a tap on the picture brings it back.
- **Simpler timelapse**: only the camera, the period and the speed are in sight, the rest is under **More options**, which says what is chosen there.
- **Vibration** when you press a button, turn a camera, start recording, take hold of something or get an error. In the app of Home Assistant it goes through the app, elsewhere through the browser, which only Android can do. Settings → Appearance → Vibration turns it off on this device.

## [2.8.1] - 2026-12-27
- **The arrows that turn a camera are a circle again** on a phone, too. It is almost transparent, at the right edge in the middle of the picture. Drag it wherever you like, on a phone also below the picture; the device remembers the place. The star in the middle has **Put the arrows back**.
- The button next to the microphone hides the arrows on a phone as well.

## [2.8.0] - 2026-12-27
- **Fast timelapse** for a storm, a sunset or building work: a picture every 5 seconds to 5 minutes, for 1 to 72 hours. It ends by itself, and a restart of the NVR does not stop it. ⋮ → Timelapse → Fast timelapse; afterwards it is in the menu Period, where it can be ended early, saved as a video or GIF, and deleted. The dialog says how many pictures and how much space it will take.
- **Timelapse without dark pictures**: those on which nothing can be seen are left out by themselves, in the saved video too. The browser finds them, so the NVR has no work with it. A switch below the timelapse shows them again. Pictures from night vision stay.
- **Czech and German**, in the app, its guide, notifications and the options of the add-on. The app follows the language of Home Assistant, or Settings → Appearance → Language. Czech users had Slovak until now.
- Fixed: the timelapse had an empty title instead of saying that there are no pictures.

## [2.7.1] - 2026-12-27
- **Only cameras that are turned on** appear in the app: Live, Playback, Events, timelapse, rights of users, notifications and the dashboard card. Other streams of go2rtc are only in Settings → Cameras → Not added, where their ⋮ menu offers a preview and Only watch.
- Recordings of a camera that you turn off are hidden, not deleted. They are back once it is turned on again, and Settings → Storage still counts them.
- Open pages notice right away when a camera is turned on or off elsewhere.
- **Recordings without sound**: Settings → Recording and motion is for all cameras, and each can have its own choice. The sound then never gets to the disk, while the live view still has it.
- **Timelapse every 15 or 30 minutes**: Settings → Timelapse is for all cameras, and each can have its own choice. Every hour stays the default. The timelapse can also play only one picture in 30 minutes, an hour or 3 hours.
- Fixed: after switching the camera in the timelapse, a picture of the previous one could appear.

## [2.7.0] - 2026-12-27
- **Export of recordings exactly from – to**: ⋮ → Export from – to in Playback, or the scissors above the timeline. Type both times or move them by seconds; the picture of both ends is shown. The file starts and ends at these moments, not at the nearest keyframe.
- **One file without interruption**: clips with and without sound, and Tapo recordings that differ only in their bitrate, are now joined too. The limit of 3 hours counts the recordings, not the empty time between them.
- **Timelapse with every combination**: a day to all pictures or your own dates; day and night, by day, at night, always at one hour or your own hours; every day, working days, weekends, one day of the week or the first of each month; one camera or all of them side by side; 1 to 50 pictures a second, also repeated.
- **Timelapse as a GIF**, a video or a single picture, in three sizes, with or without the date. The size of a GIF is estimated before it is made.

## [2.6.1] - 2026-12-27
- **Timelapse is easy to find again**: in the ⋮ menu at the top of Live and Playback, and in the ⋮ menu of every camera. Since 2.5.0 it was only there after opening a camera.

## [2.6.0] - 2026-12-27
- **More picture on a phone**: in Playback the day moved into the header and the switch One camera / Together became the chip **All**, so the picture and the timeline are higher. Some of the cameras can be shown with ⋮ → Choose cameras, or with Ctrl and a click.
- **Arrows that turn a camera** are below the picture on a phone, where they cover nothing. On a computer they are smaller.
- **Errors in plain words** on the picture of a camera, such as “go2rtc does not answer”. A tap opens the state of the camera with the details.
- **One scrolling** on a phone: lists of recordings move with the page. A tap on the open tab goes back to the top.
- **The same filter in Playback and Events**: all recordings, or those of one kind. Kinds that you have no recordings of are left out.
- **The playhead shows its time** on the timeline.
- **The NVR as an app** outside of Home Assistant: Settings → Appearance → App on this device. It has its own icon and window, and says so when the NVR cannot be reached. The browser offers it only at an address with https; on an iPhone use Share → Add to Home Screen.
- Fixed: the header left the screen in a long list.

## [2.5.0] - 2026-12-25
- **State of the camera** (⋮ of a camera, for administrators): follows the picture from the camera through go2rtc and the NVR to your device and says where it got stuck. It shows codecs, sound, data rate, who is watching, losses on the way and the size of motion, which replaces Motion diagnostics.
- **Tidier settings**: every part opens with a tap and tells its state even when closed, so the page fits on about one screen of a phone. The settings of a camera and of motion show only what applies to the chosen mode.
- **Shorter menus**: the menu of a camera in the overview went from 14 items to 5 or 6. The rest is there after opening the camera, in Settings, or at one place instead of three.
- Limits of the storage apply as soon as they are saved, and a new folder is checked by itself, so their buttons are gone.
- The NVR tells go2rtc its name, so you can recognize it among the viewers there.

## [2.4.1] - 2026-12-25
- Removed: the return of a Tapo camera to a position after 10 minutes, which came with 2.4.0. With it the add-on no longer has access to the API of Home Assistant. Turning and saved positions work as before.

## [2.4.0] - 2026-12-25
- **Bin**: deleted recordings can be brought back for 24 hours, in Events or Playback → ⋮ → Bin. When the quota or the disk is full, the bin makes room first.
- **Preview in Events**: hold a picture, or leave the mouse on it, and the clip plays right there.
- **Swipe** over a large live picture to get to the next camera.
- **Follow motion** for a tablet on the wall: the camera with motion gets large by itself and goes back when it is quiet. Live → ⋮ → Follow motion.
- **Timelapse as a video**: the arrow at the top of the timelapse saves it as an MP4 file. The browser makes it, without any load for the NVR.
- **More controls of Tapo cameras** in the ⋮ menu of the live view: privacy mode, night vision, light and siren, as far as the camera has them.
- **Return to a position**: a Tapo camera that was turned in the NVR goes back to a saved position after 10 minutes. It is off until you choose the position in the settings of the camera. The add-on may now use the API of Home Assistant, and does so only for this.
- **How long the disk lasts** and which camera takes the most, in Settings → Storage.
- **Backup of settings** into a file and back. Passwords are included only on request.
- **What is new** is shown once after an update.

## [2.3.1] - 2026-12-25
- **New guide** in the panel (⋮ → Guide): short topics with a search, opened at the view that you are in, and a part about what to do when something does not work.
- The documentation is sorted by what you want to do, with first steps at the beginning and solutions of common problems.

## [2.3.0] - 2026-12-25
- **Talk through a camera**: hold the microphone below the live picture and speak. It works with cameras whose two-way audio go2rtc supports, which the NVR finds by itself. It needs https and a direct connection to go2rtc, at home or over a VPN.
- **Turn Tapo cameras** from the live view: arrows, saved positions and the size of a step. The integration “Tapo: Cameras Control” does the turning, with the rights of the Home Assistant user.
- **Keep a Tapo recording for good**: the lock now also works for recordings of Tapo folders. It copies the clip into the NVR, where it stays after the integration deletes the original.
- **Timelapse**: the NVR takes one picture an hour of every camera and plays them as a week, a month or a year, for example always at noon. It is in the ⋮ menu of a camera; a year takes about 400 MB per camera and can be turned off in its settings.
- **Card for a dashboard** of Home Assistant with a live camera and its latest events. A tap opens the recording in the NVR. Add it in Live → ⋮ → Card for a dashboard.

## [2.2.6] - 2026-12-25
- On a phone the controls of playback are never shown twice while scrolling. Once they appear in the picture, those below it are hidden.

## [2.2.5] - 2026-12-25
- Playback has **one player** again. The second one above the list of clips is gone; on a phone its controls appear in the picture, which stays at the top, once the player is scrolled out of sight.
- **A tap on the picture pauses at once** and shows it. It used to wait for a second tap, and an impatient one skipped or opened fullscreen instead.

## [2.2.4] - 2026-12-25
- **Smoother fast playback on a slow or unsteady network**: up to 20 seconds of playback are loaded ahead instead of 6, also while it is paused.
- From 4× on, the next three clips are loaded ahead even when saving mobile data. They used to be opened only one by one.

## [2.2.3] - 2026-12-25
- **Order of cameras**: all of them are sorted at once by dragging, in Live → ⋮ → Order of cameras or in Settings. It applies to the live view, playback and events.
- **Smoother fast playback**: the faster it plays, the more clips are loaded ahead, as long as the network has time for it.
- Scrolling the page no longer zooms the pictures it passes over. The wheel zooms only after the pointer was put on a picture, and two fingers only when they really move apart.
- Searching for folders of Tapo cameras is faster, leaves out archives of other programs and shows how far it is.

## [2.2.2] - 2026-12-25
- Opening or reloading Settings from the address of the panel no longer ends with an empty page and “Cannot read properties of null”.
- Folders of Tapo cameras can be mapped to every camera of go2rtc, also to one that the NVR does not have yet. The names of streams are shown and the right camera is suggested.
- Folders that still wait for the first recordings are found, too.

## [2.2.1] - 2026-12-25
- The NVR can create the folder for recordings of a Tapo camera. The integration refuses a storage path that does not exist, which the guide did not say.

## [2.2.0] - 2026-12-25
- **Recordings of Tapo cameras in the timeline**: clips that the integration “Tapo: Cameras Control” copies from SD cards are shown next to the clips of the NVR, in Playback, Events and exports. Map each folder to its go2rtc camera in Settings → Recordings of Tapo cameras. The NVR only reads the files.
- **Only watch**: a camera can be used just for the live view. Nothing is recorded and its stream is open only while somebody watches.
- **Live view with less delay**: the picture comes through WebRTC straight from go2rtc when the browser can reach it, and as before otherwise. A camera that is not on the screen of the phone is not streamed.
- **The timeline stays where you move it** while a recording plays. It follows the playback again when you bring the playhead back into view, choose a clip or skip.
- **A click into an empty place of the timeline** plays the closest clip. Any click on the timeline starts playing.
- **Player above the list of clips**: slider, pause, skipping and the next clip, the same as in the picture. A click on the clip that plays pauses it.
- **Lists do not jump**: a new clip, another day on the timeline or the next clip no longer move what you are looking at, and pictures do not flicker. Events continue where you left them after you open a recording.
- **Longer clips**: recording goes on for 25 seconds after motion instead of 10, so a clip has at least half a minute and there are fewer of them. A length you have chosen yourself stays; see Settings → Recording and motion to change it.

## [2.1.2] - 2026-12-25
- **Sound of more cameras**: G.711 and PCM sound (PCMA, PCMU) is now recorded and played too. Until now only AAC was. Older recordings of such cameras stay silent.
- **Sound does not stop at the next clip** in the app of Home Assistant and on iPhones.
- **Several cameras together**: you hear the first camera that has a recording with sound at that moment, not only the first one in the list.
- Sound on or off is remembered on each device, for recordings and the live view. If the browser refuses to start with sound, it comes with the first click. The player tells when a recording has none.

## [2.1.1] - 2026-12-25
- Outside of Home Assistant: the pause after several wrong passwords now also works on slow computers, where checking a password takes longer than a second.

## [2.1.0] - 2026-12-25
- **Rights of users** for each camera: no access, live only, live and recordings, control, or also delete. They are set in Settings → Users and the server enforces them.
- **In Home Assistant** the panel is now visible to all users, but those who are not administrators see nothing until you allow them something. See "Users" in the documentation if the panel does not appear for them.
- **Outside of Home Assistant** you can add accounts with a name and password of their own. The owner signs in as `admin` with the existing password; everybody has to sign in once after the update.
- **Picture preview** above the slider of the player, before you jump there.
- **Notifications through ntfy** with a picture when something moves, with or without Home Assistant. See Settings → Notifications.
- **History shows who** deleted recordings or changed settings, cameras, servers and rights.
- **Save data**: on mobile data the live view uses the smaller stream.
- **Playback starts by itself** when you open Playback, another day, a link or the next clip.

## [2.0.0] - 2026-12-24
- **New name in the sidebar**: NVR (go2rtc). Settings and recordings stay.
- **False alarms**: mark a needless clip and the NVR suggests a better setting for that camera.
- **Smallest size of motion** for each camera, for example to ignore cats.
- **New live view** with the layout of Playback and a player for a single camera. The player has a button that goes live.
- **Zoom** into the picture with the wheel or two fingers, live and recorded.
- **Clips close to each other are one event** in the lists.
- **Keys**: `←` `→` skip 10 seconds, `↑` `↓` change the clip, a click on the picture plays and pauses.
- **Clear disk** and a **history** of outages and deletions in Settings.
- The NVR also runs without Home Assistant, in Docker and with its own password.

## [1.9.1] - 2026-12-24
- **The player is now in the picture** and fades out while a recording plays; move the mouse to bring it back. On a phone it stays below the picture.
- The time over the slider is no longer cut off.

## [1.9.0] - 2026-12-24
- **Slider under the picture** to move within a recording without zooming the timeline.
- **Better use of the screen in Playback**: a larger picture without black bars, clips and cameras next to it, sizes that follow the window.
- **Controls in fullscreen**, including the slider.

## [1.8.0] - 2026-12-24
- **Native look**: the NVR now uses the header, tabs, cards, menus, font, language and colors of Home Assistant. Phones show one header instead of two.
- **Camera details** in HD open with a click, with recording, sound, snapshot and the latest clips.
- **Undo** for a deleted recording, **links** to a moment in a recording, **saving a picture** from it.
- **New events** since your last visit are counted and marked, a **calendar** shows the days with recordings.
- **Order of cameras** can be changed from the camera menu.
- The open page updates itself after an update of the add-on.

## [1.7.0] - 2026-12-23
- **Access only through Home Assistant**: port `8090` has no login, so direct access is now refused. If you use `http://<address>:8090`, turn off `ingress_only` on the configuration page.
- **Protection against a full disk**: the oldest recordings are deleted before the disk runs out, even when something else fills it. The last 24 hours and locked clips stay.
- **Locked clips** are never deleted until you unlock them.
- **Export** of a section of the timeline as one MP4 per camera, without loss of quality.

## [1.6.0] - 2026-12-23
- **Playback of all cameras in sync** or one by one, with a new zoomable timeline.
- **Better motion detection**: finds short motion within about a second, adapts to the noise of each camera, zones can be drawn in the camera settings.
- **Lower load**: hybrid mode asks go2rtc for far fewer snapshots.
- **Fixed seeking** in recorded clips, including the old ones, stalled streams, overlapping clips and recording when snapshots fail.
- **New web UI** in the Material style of Home Assistant that follows its theme.
- **Options** on the configuration page no longer overwrite settings from the web UI on every restart.
- **Security**: passwords are no longer returned by the API or visible in the process list.
- **Removed** 32-bit ARM (`armv7`), which Home Assistant no longer supports.

## [1.5.1] - 2026-12-21
- **Storage Path Persistence**: Fixed add-on `run.sh` so WebUI-configured storage folders persist across container restarts when direct SMB isn't configured.
- **Events & Playback Polish**: Added date filter + quick Download/Delete buttons on Events cards, auto-scroll for active Playback clips, and `F` / `M` keyboard shortcuts.

## [1.5.0] - 2026-12-20
- **Auto SD Grid / HD Fullscreen**: Streams lightweight SD `detect_stream` in multi-camera grids and automatically switches to HD in Fullscreen or `1×1` view (`SD`/`HD` badge toggleable per camera).
- **Timeline Scrubbing & Bulk Delete**: Drag/click anywhere along the 24h Playback timeline to seek directly inside clips, plus multi-select checkboxes & bulk delete in the clips list.

## [1.4.0] - 2026-12-20
- **Seamless Home Assistant Panel Layout**: Removed duplicate left sidebar in favor of native HA clean header (`#ffffff` Light / `#111111` Dark) + horizontal underlined HA tabs (`#03a9f4` active bar) and inset filled `ha-textfield` inputs (`#f5f5f5` / `#2a2a2a`) for seamless Ingress integration.

## [1.3.2] - 2026-12-20
- **Authentic Home Assistant UI Styling**: Updated cards (`ha-card`), filled inputs (`ha-textfield`), pill buttons (`ha-button`), 28px dialogs (`ha-dialog`), and Light `#03a9f4` / Dark `#111111`/`#1c1c1c` headers to match native Home Assistant panels.
- **Auto-Stop Playback**: Switching away from the Playback tab now automatically pauses the recording video player.

## [1.3.1] - 2026-12-20
- **Verified `hybrid` Mode (Now Default)**: Upgraded `hybrid` to verify P-frame bitrate spikes against an immediate JPEG pixel-diff frame (`bitrate + JPEG verify`) before recording, rejecting VBR/IR false positives while keeping near-zero idle CPU.

## [1.3.0] - 2026-12-20
- **Home Assistant Default Theme**: Restyled the WebUI to match Home Assistant's native default Light & Dark Material theme (`#03a9f4` accent, `#111111`/`#1c1c1c` dark surfaces, `#fafafa`/`#ffffff` light surfaces, HA toggle switches).
- **Raised Default Motion Thresholds**: Increased default bitrate sensitivity (`1.45` → `1.85`), min P-frame floor (`500` → `900` B), and sustained frames guard (`2` → `5`), plus 2-GOP warmup hardening to eliminate idle false recordings (auto-migrates untouched legacy defaults).
- Added add-on `CHANGELOG.md`.

## [1.2.3] - 2026-12-20
- Enabled `host_network: true` so `http://127.0.0.1:1984` connects directly to `go2rtc` on the Home Assistant host.
- Synced `go2rtc_user`, `go2rtc_password`, and `insecure_tls` from add-on options on every restart and added support for inline URL credentials (`http://user:pass@host:1984`).

## [1.2.2] - 2026-12-20
- Set English as the primary default language (`EN | SK` switcher preserved), added in-app Help & Quick Guide dialog, and added `DOCS.md`.

## [1.2.1] - 2026-12-20
- Added **System / Light / Dark** theme switcher.

## [1.2.0] - 2026-12-20
- Added instant FIFO quota rotation (`max_storage_gb` & `retention_days`), quota usage bar, **Rotate now** button, Material SVG icons, and add-on `icon.png` / `logo.png`.

## [1.1.0] - 2026-12-20
- Added configurable local/NAS/SMB storage selection, responsive mobile/tablet/desktop UI, and clean camera-first live view.

## [1.0.0] - 2026-12-20
- Initial release: zero-transcoding Go NVR over `go2rtc`, GOP-aware motion recording, multi-server support, 24h timeline playback, and Home Assistant Ingress.

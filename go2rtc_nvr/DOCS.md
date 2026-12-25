# Home Assistant Add-on: NVR (go2rtc)

Lightweight NVR that records go2rtc streams without transcoding, detects motion and plays all cameras in sync in the Home Assistant sidebar.

## Configuration

### Options

The name, storage folder, motion mode, retention and quota can also be changed in the web UI. An option from this page is applied on the first start and then whenever you change it here, so it does not overwrite your settings from the web UI on every restart.

- **`server_name`** (`str`, default: `"NVR (go2rtc)"`):
  Name shown in the header and the browser tab. The name in the sidebar belongs to the add-on and stays.
- **`ingress_only`** (`bool`, default: `true`):
  The add-on has no login of its own, so by default port `8090` answers only to Home Assistant, where you are already signed in, and to programs on the same machine. Turn this off if you open the NVR directly at `http://<address>:8090`, for example on a wall tablet. Then everybody in your network can watch and delete recordings, regardless of the rights in **Settings → Users**.
- **`storage_path`** (`str`, default: `"/media/go2rtc-nvr"`):
  Folder where recordings and metadata are stored. To use a NAS mounted via Home Assistant (**Settings → System → Storage → Add network storage**), set `/media/<share_name>/go2rtc-nvr` or select it in the web UI under **Settings → Storage**.
- **`smb_url` / `smb_user` / `smb_password`** (optional):
  Direct CIFS/SMB mount inside the add-on container (e.g. `//192.168.1.50/nvr`). Leave `smb_url` empty if you prefer using Home Assistant's built-in Network Storage.
- **`go2rtc_url`** (`str`, default: `"http://127.0.0.1:1984"`):
  Base URL of your primary `go2rtc` server. Because the add-on uses `host_network: true`, `http://127.0.0.1:1984` connects directly to `go2rtc` running on the Home Assistant host (such as the `AlexxIT/go2rtc` add-on). You can also use a LAN IP (`http://192.168.1.10:1984`) or external HTTPS URL (`https://go2rtc.example.com`). Additional `go2rtc` servers can be added directly in the WebUI.
- **`go2rtc_user` / `go2rtc_password`** (optional):
  HTTP Basic Auth credentials for the primary `go2rtc` server.
- **`insecure_tls`** (`bool`, default: `false`):
  Skip TLS certificate verification for self-signed HTTPS `go2rtc` servers.
- **`motion_mode`** (`hybrid` | `bitrate` | `jpeg` | `continuous` | `off`, default: `hybrid`):
  - `hybrid`: a jump in the size of compressed frames is confirmed by comparing two snapshots. Supports detection zones.
  - `bitrate`: frame sizes only. Nothing is decoded, so this mode costs nothing.
  - `jpeg`: compares snapshots at regular intervals, for cameras with a strictly constant bitrate. Supports detection zones.
  - `continuous`: records everything in segments.
  - `off`: live view and manual recording only.

  go2rtc starts `ffmpeg` for every snapshot of an H.264/H.265 stream. `hybrid` asks for as few as possible, `bitrate` for none except the thumbnail of a clip.
- **`retention_days`** (`int`, default: `14`):
  Automatically delete recordings older than this many days (`0` = keep forever).
- **`max_storage_gb`** (`float`, default: `50`):
  Maximum storage quota in GB (`0` = unlimited). Oldest recordings are automatically rotated out (FIFO) immediately after each new clip is saved. Locked recordings are not counted.
- **`auto_discover`** (`bool`, default: `true`):
  Automatically discover camera streams from `go2rtc` on startup.
- **`enable_active`** (`bool`, default: `false`):
  Automatically enable cameras that already have active producers during initial discovery.

## When the disk is running full

The quota limits only the recordings. If something else fills the disk, the NVR frees space by itself: it keeps 2 % of the disk free (at least 1 GB and at most 10 GB, on small disks 10 %).

- The oldest recordings are deleted first. Those from the last 24 hours and locked ones always stay.
- If that is not enough and only half of the reserve is left, no new recordings start until there is room again, so that Home Assistant can keep running.
- If deleting does not free any space, for example because the NAS moves files to a recycle bin, the NVR waits an hour before it tries again. Turn off the recycle bin for the recordings folder.

## Locking and exporting

- **Lock** a clip in Playback or Events and it is never deleted, neither automatically nor by hand, until you unlock it.
- **Export**: click the scissors above the timeline, drag the ends of the section (or press `I` and `O`) and download one MP4 per camera. Up to 3 hours, joined without the gaps and without loss of quality. The file may start a few seconds earlier, at the nearest keyframe. Nothing is stored on the disk of the NVR.

## Recordings of Tapo cameras

Tapo cameras that record to their own SD card do not have to be recorded a second time. The integration [Tapo: Cameras Control](https://github.com/JurajNyiri/HomeAssistant-Tapo-Control) can copy their recordings to Home Assistant, and the NVR shows them in the same timeline as its own clips.

1. In the NVR open **Settings → Recordings of Tapo cameras → Create a folder** and create one for each camera, for example `/media/tapo_control/garden`. The integration accepts only a folder that already exists. Beware of the File editor: its `homeassistant/media` is a different folder, inside the configuration, which add-ons cannot see.
2. In Home Assistant open **Settings → Devices & services → Tapo: Cameras Control → Configure → Configure media** for the camera. Put the path into **Cold storage path** and set the number of hours to synchronize. The integration moves its existing files by itself.
3. Choose **Find folders** in the NVR and the go2rtc camera for each folder. Folders that are still empty are listed as well. The live view then comes from go2rtc and the recordings from the folder. A camera that was off, or that the NVR did not have yet, is turned on in the mode **Live view only**.

- The NVR never changes or deletes these files, and they do not count to its limits. How long they stay is set in the integration. Locking, deleting and false alarms are therefore not available for them; downloading and export are.
- New recordings appear within a minute after the integration has downloaded them, which can be some time after they were made.
- Rights of users apply to them like to any other recordings of the camera.
- Outside of Home Assistant, give the container read access to the folder and add its path by hand.

## Everyday use

- **Click a camera** in the live view to see it in HD, with recording, sound and its latest clips. The **⋮** menu on a camera changes its position, edits or disables it.
- **Order of cameras** (**⋮** in Live, or Settings → Cameras): drag the cameras into the order in which everybody sees them, live and in playback. With a keyboard use the arrow keys.
- **Only watch** (**⋮** on a camera, or the button on a camera that is off): nothing is recorded and the stream is open only while somebody watches it.
- **Delay of the live view**: the picture starts through the NVR and changes to WebRTC when the browser can reach go2rtc directly, usually at home (port 8555 of go2rtc, UDP or TCP). Away from home it stays with the NVR and needs no open port. WebRTC cannot carry AAC sound, so a camera with it goes through the NVR while its sound is on. **⋮ → Motion diagnostics** tells which way is used. The NVR checks the rights before it lets a browser connect; a browser that is connected learns the address of go2rtc.
- **Live** in the player leaves the recording and shows the same camera live.
- **Zoom** into any picture with the wheel or two fingers and drag it to move. The number in the corner shows the whole picture again. Scrolling the page over a picture does not zoom it: point at the picture first.
- **Sound** is recorded when the camera sends AAC, G.711 (PCMA, PCMU) or PCM. The choice of sound on or off is remembered on each device. With several cameras you hear the first one that has a recording with sound at that moment.
- **Events**: clips less than a minute apart are listed as one event, also from different cameras. The arrow next to it shows all of them. The files stay separate.
- **Move within a recording** with the slider in the picture (below it on a phone), which shows a preview of the place under the cursor or finger, through the day with the timeline below it. A click on the picture or on the clip that plays in the list pauses it. On a phone the picture stays at the top while you scroll and gets the controls once the player is out of sight.
- **Timeline**: a click plays that moment, or the closest clip when there is none. While something plays, the timeline goes along with it, but once you move it away it stays there until you choose a clip, skip or bring the playhead back into view.
- **Length of clips**: 6 seconds before the motion and 25 seconds after it. Both can be changed under **Settings → Recording and motion**, or for a single camera.
- **Copy link to this moment** (**⋮** in Playback) gives an address that you can send to another user of your Home Assistant or use in a dashboard. `/playback/<camera_id>` after the address of the panel opens the latest recording of a camera, `/live/<camera_id>` its live video.
- **A deleted recording** can be brought back for 7 seconds. After that the file is gone.
- The number on **Events** counts recordings of motion since your last visit on this device.
- **Save data** (**Settings → Appearance**): on mobile data the live view uses the detection stream, also for a single camera. HD can be turned on in the **⋮** menu of the camera. An iPhone does not tell the kind of connection, so choose **Always** there if you need it. Recordings exist in full quality only.
- **Theme and language** follow Home Assistant. You can choose others for one device under **Settings → Appearance**.

## Tuning motion detection

The easiest way: open the menu of a needless clip and mark it as a **false alarm** (`X` in Playback). When you have marked a few, choose **Settings → Cameras → ⋮ → Suggestions from false alarms**. The NVR compares them with the other clips of that camera and shows which size of motion, threshold or zone would have avoided them, and how many other clips it would have cost. Nothing changes until you apply it. Clips from versions before 2.0 contain no measurements.

To set it by hand, turn on **⋮ → Motion diagnostics** in the live view. The bar shows the current frame size, the mark the threshold.

- **Alarms without motion**: use `hybrid`, or raise the threshold (for example from 1.85 to 2.2) for that camera under **Settings → Cameras → Advanced**.
- **Missed motion**: lower the threshold (for example to 1.5). If the bar does not move even when somebody walks by, the camera has a constant bitrate: switch it to VBR, or use `jpeg` for it.
- **Cats and other small animals**: set the smallest size of motion under **Settings → Cameras → Zones and size of motion**. A dashed box shows it in the picture. Close to the camera even a cat is large.
- **Only part of the picture matters**: draw detection zones in the same place.

Zones and the size work in the `hybrid` and `jpeg` modes, which compare pictures.

## Clearing the disk

**Settings → Storage → Clear disk** deletes all recordings, or those of one camera, including cameras that you have removed. It shows how much that is and asks first. Locked recordings and other files on the disk stay. **Apply limits now** deletes only what is over the quota or too old.

## Users

Administrators of Home Assistant may do everything. All other users see the panel, but nothing in it until you allow them something in **Settings → Users**. Each user has one level for all cameras, including those added later, and any camera can have a level of its own:

| Level | What it allows |
| :--- | :--- |
| No access | The user does not even see the name of the camera |
| Live only | Live picture and snapshots |
| Live and recordings | Also play, download and export recordings |
| Watch and control | Also record by hand, lock clips and mark false alarms |
| Control and delete | Also delete recordings |

**Administrator of the NVR** adds all settings and users. A change applies within seconds, also to a page that is open.

- **The panel is missing for other users** after the update from an older version: Home Assistant remembers the old setting. Open the add-on and turn **Show in sidebar** off and on again, or restart Home Assistant.
- The rights need **Supervisor 2026.10.4** or newer. Older versions do not tell the NVR who is an administrator, so it lets nobody in through the sidebar.
- The rights apply to the NVR. Camera entities of Home Assistant and go2rtc itself have their own.

## Notifications

The NVR can send a message with a picture to your phone when something moves. It uses [ntfy](https://ntfy.sh) and needs nothing from Home Assistant.

1. Install the app **ntfy** on your phone.
2. Turn on **Settings → Notifications** and subscribe to the topic shown there in the app.
3. Press **Send a test** and save.

- **Pictures leave your home** when you use a topic on ntfy.sh, and whoever knows its name can see them. Keep the random name, or use a server of your own with an access token (`tk_…` or `user:password`).
- There is at most one message per camera within the pause, 5 minutes by default. Cameras can be left out.
- **Address of this NVR** is what a tap on the message opens. It has to work on the phone, also outside of your home if you need it there. While the clip is still being recorded, it shows the live picture.
- A server without support for attachments gets the text only. A message that could not be sent appears in the history.

## History

**Settings → History** shows when a camera was unreachable and for how long, failed recordings, a full disk and deleted recordings. For everything that a user deleted or changed it shows who it was. The log of the add-on has the details.

## Updating from 2.0

- Users who are not administrators of Home Assistant can now get access, see **Users**. Until you allow it, nothing changes for them.

## Updating from 1.9

- The add-on is now called **NVR (go2rtc)**. Settings, recordings and the address of the panel stay. A name that you have chosen yourself stays as well.
- In Playback `←` and `→` skip 10 seconds, `↑` and `↓` change the clip.
- Outside of Home Assistant the NVR now asks for a password, see `-no-login` in the [README](https://github.com/kubonm/go2rtc-nvr#run-without-docker).

## Updating from 1.5

- 32-bit ARM (`armv7`) is no longer supported because Home Assistant dropped it.
- Old recordings stay where they are. Each gets a seek index inside its file when it is first played.
- Direct access to port `8090` is off by default, see `ingress_only`.

## Credits & Links

- Powered by **[AlexxIT/go2rtc](https://github.com/AlexxIT/go2rtc)** — all camera ingestion, streaming, and snapshot frames come directly from `go2rtc`.
- Port of the web UI: `8090`, see `ingress_only`.
- Recordings are stored under `<storage_path>/recordings/<camera_id>/<YYYY-MM-DD>/`.

---
made by [kjubounmedia](https://kjubounmedia.com/) & AI

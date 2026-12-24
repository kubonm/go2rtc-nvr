# Home Assistant Add-on: go2rtc NVR

Lightweight NVR that records go2rtc streams without transcoding, detects motion and plays all cameras in sync in the Home Assistant sidebar.

## Configuration

### Options

The name, storage folder, motion mode, retention and quota can also be changed in the web UI. An option from this page is applied on the first start and then whenever you change it here, so it does not overwrite your settings from the web UI on every restart.

- **`server_name`** (`str`, default: `"Home Assistant NVR"`):
  Name shown in the header and the browser tab.
- **`ingress_only`** (`bool`, default: `true`):
  Port `8090` has no login, so by default it answers only to Home Assistant, where you are already signed in, and to programs on the same machine. Turn this off if you open the NVR directly at `http://<address>:8090`, for example on a wall tablet. Then everybody in your network can watch and delete recordings.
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

## Everyday use

- **Click a camera** in the live view for its details in HD. The **⋮** menu on a camera changes its position, edits or disables it.
- **Copy link to this moment** (**⋮** in Playback) gives an address that you can send to another user of your Home Assistant or use in a dashboard. `/playback/<camera_id>` after the address of the panel opens the latest recording of a camera, `/live/<camera_id>` its live video.
- **A deleted recording** can be brought back for 7 seconds. After that the file is gone.
- The number on **Events** counts recordings of motion since your last visit on this device.
- **Theme and language** follow Home Assistant. You can choose others for one device under **Settings → Appearance**.

## Tuning motion detection

Turn on **⋮ → Motion diagnostics** in the live view. The bar shows the current frame size, the mark the threshold.

- **Alarms without motion**: use `hybrid`, or raise the threshold (for example from 1.85 to 2.2) for that camera under **Settings → Cameras → Advanced**.
- **Missed motion**: lower the threshold (for example to 1.5). If the bar does not move even when somebody walks by, the camera has a constant bitrate: switch it to VBR, or use `jpeg` for it.
- **Only part of the picture matters**: draw detection zones in the camera settings.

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

# Home Assistant Add-on: go2rtc NVR

Ultra-lightweight Go NVR with zero-transcoding fMP4 recording, GOP-aware motion detection, FIFO quota rotation, multi-server `go2rtc` support, and a Material Design 3 web console accessible directly via Home Assistant Ingress.

## Configuration

### Options

- **`server_name`** (`str`, default: `"Home Assistant NVR"`):
  Display name shown in the NVR top bar, navigation rail, and browser tab title. Can also be renamed anytime from the WebUI.
- **`storage_path`** (`str`, default: `"/media/go2rtc-nvr"`):
  Folder where recordings and metadata are stored. To use a NAS mounted via Home Assistant (**Settings → System → Storage → Add network storage**), set `/media/<share_name>/go2rtc-nvr` or select it in the WebUI under **Servers & System → Recordings Storage**.
- **`smb_url` / `smb_user` / `smb_password`** (optional):
  Direct CIFS/SMB mount inside the add-on container (e.g. `//192.168.1.50/nvr`). Leave `smb_url` empty if you prefer using Home Assistant's built-in Network Storage.
- **`go2rtc_url`** (`str`, default: `"http://127.0.0.1:1984"`):
  Base URL of your primary `go2rtc` server. Because the add-on uses `host_network: true`, `http://127.0.0.1:1984` connects directly to `go2rtc` running on the Home Assistant host (such as the `AlexxIT/go2rtc` add-on or HA's built-in `go2rtc`). You can also use a LAN IP (`http://192.168.1.10:1984`) or external HTTPS URL (`https://go2rtc.example.com`). Additional `go2rtc` servers can be added directly in the WebUI.
- **`go2rtc_user` / `go2rtc_password`** (optional):
  HTTP Basic Auth credentials for the primary `go2rtc` server.
- **`insecure_tls`** (`bool`, default: `false`):
  Skip TLS certificate verification for self-signed HTTPS `go2rtc` servers.
- **`motion_mode`** (`hybrid` | `bitrate` | `jpeg` | `continuous` | `off`, default: `hybrid`):
  - `hybrid`: P-frame bitrate spike triggers instant JPEG pixel-diff verification (rejecting false encoder spikes) plus slow periodic JPEG check for CBR streams.
  - `bitrate`: Full-GOP P-frame byte-size anomaly detector (~0% CPU, zero decoding).
  - `jpeg`: Periodic `/api/frame.jpeg` 64×36 luma grid comparison.
  - `continuous`: Continuous segmented recording.
  - `off`: Live view and manual recording only.
- **`retention_days`** (`int`, default: `14`):
  Automatically delete recordings older than this many days (`0` = keep forever).
- **`max_storage_gb`** (`float`, default: `50`):
  Maximum storage quota in GB (`0` = unlimited). Oldest recordings are automatically rotated out (FIFO) immediately after each new clip is saved.
- **`auto_discover`** (`bool`, default: `true`):
  Automatically discover camera streams from `go2rtc` on startup.
- **`enable_active`** (`bool`, default: `false`):
  Automatically enable cameras that already have active producers during initial discovery.

## Credits & Links

- Powered by **[AlexxIT/go2rtc](https://github.com/AlexxIT/go2rtc)** — all camera ingestion, streaming, and snapshot frames come directly from `go2rtc`.
- WebUI supports **EN / SK** languages and **System / Light / Dark** Home Assistant themes.
- Standalone WebUI port (optional when Ingress is used): `8090`.
- Recordings are stored under `<storage_path>/recordings/<camera_id>/<YYYY-MM-DD>/`.

---
made by [kjubounmedia](https://kjubounmedia.com/) & AI

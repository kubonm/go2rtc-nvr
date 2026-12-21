# go2rtc NVR

<p align="center">
  <img src="go2rtc_nvr/logo.png" alt="go2rtc NVR" width="380" />
</p>

<p align="center">
  <strong>Ultra-lightweight pure-Go NVR with zero-transcoding fMP4 recording, smart hybrid motion detection, and a native Home Assistant UI — built on top of <a href="https://github.com/AlexxIT/go2rtc">go2rtc</a>.</strong>
</p>

<p align="center">
  <a href="https://github.com/AlexxIT/go2rtc"><img src="https://img.shields.io/badge/Powered%20by-go2rtc-03a9f4?style=flat-square" alt="Powered by go2rtc" /></a>
  <img src="https://img.shields.io/badge/Go-CGO__ENABLED%3D0-00ADD8?style=flat-square&logo=go" alt="Pure Go" />
  <img src="https://img.shields.io/badge/No%20ffmpeg-Zero%20Transcoding-43a047?style=flat-square" alt="Zero Transcoding" />
  <img src="https://img.shields.io/badge/Home%20Assistant-Add--on%20%26%20Ingress-18BCF2?style=flat-square&logo=homeassistant" alt="Home Assistant Add-on" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-grey?style=flat-square" alt="MIT License" /></a>
</p>

---

**go2rtc NVR** turns one or more existing [`go2rtc`](https://github.com/AlexxIT/go2rtc) instances into a complete Network Video Recorder designed for **minimal CPU and RAM usage** (~10–25 MB RAM, zero `ffmpeg` subprocesses). It integrates seamlessly inside **Home Assistant** (Add-on Store + Ingress UI) or runs as a standalone single binary on Linux, Windows, and macOS.

## Screenshots

| Live View (Home Assistant Dark UI — `2×2` Auto SD Grid) |
| :---: |
| ![Live View Dark](docs/screenshots/live-dark.png) |

| Playback & Interactive 24h Timeline (Home Assistant Light UI) | Servers, Storage & Quota Settings |
| :---: | :---: |
| ![Playback Light](docs/screenshots/playback-light.png) | ![Settings Dark](docs/screenshots/settings-dark.png) |

---

## Key Features

### Zero-Transcoding Recording & Low HW Footprint
- **Direct fMP4 Stream Recording**: Captures fragmented MP4 (`ftyp`/`moov`/`moof`/`mdat`) straight from `go2rtc`'s `/api/stream.mp4` without decoding or re-encoding video.
- **Instant Browser Seeking**: Rewrites `moov` durations (`mvhd`, `mehd`, `tkhd`, `mdhd`) upon clip finalization for fast HTML5 playback.
- **In-Memory Live Fan-Out**: Shares a single `go2rtc` stream across multiple concurrent browser WebSocket MSE viewers.
- **Smart SD / HD Live Switching**: Uses the lighter SD `detect_stream` in multi-camera Live grids (`Auto`, `2×2`, `3×3`, `4×4`) and automatically upgrades to full HD when entering **Fullscreen**, **`1×1` view**, or clicking the `SD`/`HD` badge.
- **Keyframe-Aligned Pre-Buffer**: Keeps a rolling GOP-aligned ring buffer in RAM (default `6 s`) so recordings start cleanly before motion occurs.

### 5 Motion Detection Modes
- **`hybrid` *(default)***: Combines a ~0% CPU full-GOP P-frame bitrate detector with **instant on-demand JPEG pixel-diff verification** (eliminating VBR/IR noise false positives) plus a slow periodic JPEG backup check for strict CBR cameras.
- **`bitrate`**: Pure fMP4 P-frame rolling full-GOP window vs. adaptive quiet EMA (~0% CPU, zero decoding).
- **`jpeg`**: Pure-Go `image/jpeg` 64×36 luma grid comparison on `/api/frame.jpeg` (supports detection zones in backend).
- **`continuous`**: Segmented 24/7 recording (`max_clip_seconds` rotation).
- **`off`**: Live View and one-click manual recording only.

### Playback, Timeline & Events
- **Interactive 24h Timeline Scrubbing**: Click or drag anywhere along the 24h bar to seek straight to exact timestamps inside clips, with camera + timestamp hover tooltips.
- **Multi-Select & Bulk Delete**: Checkboxes, Select All, and one-click bulk deletion (`POST /api/recordings/bulk-delete`).
- **Events Gallery & Speed Controls**: Filter by camera, day, or trigger (`Motion`, `Manual`, `Continuous`), quick MP4 download & delete actions on event cards, `0.5×–8×` playback speed, auto-play next clip, auto-pause when switching tabs, and keyboard shortcuts.

### Multi-Server, Storage & HA Integration
- **Multiple `go2rtc` Servers**: Manage any number of `go2rtc` instances with custom display names, optional Basic Auth (including inline `http://user:pass@host:1984` URLs), self-signed TLS bypass, connection test, and per-server camera discovery.
- **Flexible Storage & Instant FIFO Quota Rotation**: Choose local directories, Home Assistant `/media/...` & `/share/...` network mounts, Windows UNC shares (`\\NAS\share`), or add-on SMB/CIFS mounts. Automatically rotates out oldest clips immediately after each save when exceeding `max_storage_gb` or `retention_days`.
- **Authentic Home Assistant UI**: Clean HA Light & Dark themes (`System` auto-detect, `Light`, `Dark`), **EN / SK** language switcher, horizontal underlined `ha-tabs`, `ha-textfield` inputs, and built-in Help modal.

---

## Home Assistant Add-on Installation

> Requires a running **`go2rtc`** server (such as Home Assistant's built-in `go2rtc`, the official [`AlexxIT/go2rtc`](https://github.com/AlexxIT/go2rtc) add-on, or an external `go2rtc` instance).

### Option A: Add-on Store Repository (Recommended)
1. In Home Assistant, open **Settings → Add-ons → Add-on Store → `⋮` (top right) → Repositories**.
2. Add this repository URL:
   ```text
   https://github.com/kubonm/go2rtc-nvr
   ```
3. Locate **go2rtc NVR** in the store and click **Install**.
4. Configure **`go2rtc_url`** (default `http://127.0.0.1:1984` works directly with `host_network: true`), **`storage_path`** (e.g. `/media/go2rtc-nvr`), and optional credentials.
5. Enable **Show in sidebar** (Ingress) and click **Start**.

### Option B: Local Add-on Folder
1. Copy [`go2rtc_nvr/`](go2rtc_nvr/) into `/addons/go2rtc_nvr` on your Home Assistant host.
2. In **Settings → Add-ons → Add-on Store → `⋮` → Check for updates**, install **go2rtc NVR** under *Local add-ons*.

See [`go2rtc_nvr/DOCS.md`](go2rtc_nvr/DOCS.md) for all add-on options (`amd64`, `aarch64`, `armv7`).

---

## Standalone Quick Start (Linux / Windows / macOS)

No `ffmpeg` or CGo toolchain is required—only Go 1.25+ to build from source:

```bash
git clone https://github.com/kubonm/go2rtc-nvr.git
cd go2rtc-nvr
CGO_ENABLED=0 go build -ldflags="-s -w" -o go2rtc-nvr .

# Start and auto-discover cameras from go2rtc
./go2rtc-nvr -go2rtc http://127.0.0.1:1984 -addr :8090 -discover
```

On Windows PowerShell:

```powershell
$env:CGO_ENABLED="0"
go build -ldflags="-s -w" -o go2rtc-nvr.exe .
.\go2rtc-nvr.exe -go2rtc http://127.0.0.1:1984 -addr :8090 -discover
```

Open **http://localhost:8090** in your browser.

### CLI Flags

| Flag | Default | Description |
| --- | --- | --- |
| `-config` | `config.json` | Path to NVR configuration JSON |
| `-name` | `go2rtc NVR` | Display name of this NVR instance |
| `-addr` | `:8090` | HTTP listen address |
| `-go2rtc` | — | Set/add a `go2rtc` server URL on startup |
| `-data` | `nvr_data` | Base directory for recordings and thumbnails |
| `-discover` | `false` | Discover streams from configured `go2rtc` servers on startup |
| `-enable-active` | `false` | Automatically enable streams with active producers during initial discovery |
| `-ha-options` | — | Path to Home Assistant Supervisor `/data/options.json` |

### Playback Shortcuts

| Key | Action |
| --- | --- |
| `Space` | Play / Pause |
| `J` / `L` | Seek `-10s` / `+10s` |
| `F` | Toggle Fullscreen |
| `M` | Toggle Mute |
| `←` / `→` | Previous / Next clip |
| Double-click video | Toggle Fullscreen (upgrades Live card from SD → HD) |

---

## Credits & Acknowledgements

- Massive credit to **[AlexxIT/go2rtc](https://github.com/AlexxIT/go2rtc)** — the ultimate camera streaming swiss-army knife that powers all camera ingestion, RTSP/ONVIF/WebRTC/HomeKit connectivity, fMP4 muxing, and JPEG snapshots behind this NVR.

## Development Note

Whenever modifying Go or frontend files, sync the self-contained Home Assistant add-on build directory before committing:

```powershell
.\sync-addon.ps1
```

## License

Licensed under the [MIT License](LICENSE).

---

<p align="center">
  made by <a href="https://kjubounmedia.com/">kjubounmedia</a> &amp; AI
</p>

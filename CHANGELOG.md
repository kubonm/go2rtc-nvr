# Changelog

All notable changes to **go2rtc NVR** are documented in this file.

## [1.5.1] - 2026-12-21

### Improved & Fixed
- **Home Assistant Storage Persistence (`run.sh`)**: Stopped unconditionally passing `-data "$STORAGE_PATH"` when SMB isn't active, preserving storage paths selected in the WebUI across add-on restarts.
- **Events Gallery Enhancements**: Added day/date filter (`#ev-filter-date`) plus quick **Download MP4** and **Delete** buttons directly on event cards.
- **Playback Polish**: Auto-scrolls the active clip into view when scrubbing or stepping clips, and adds `F` (fullscreen) & `M` (mute) keyboard shortcuts.
- **GitHub Public Release Readiness**: Added `MIT` [`LICENSE`](LICENSE), scrubbed personal test defaults to `http://127.0.0.1:1984`, credited [`AlexxIT/go2rtc`](https://github.com/AlexxIT/go2rtc), added WebUI screenshots, and cleaned `go.mod` direct dependency markers.

## [1.5.0] - 2026-12-20

### Added
- **Smart SD / HD Live Switching**: Uses lighter SD `detect_stream` automatically in multi-camera Live View grids (`Auto`, `2×2`, `3×3`, `4×4`) and seamlessly upgrades to the full HD `stream` in **Fullscreen**, **`1×1` layout**, or via the interactive `SD`/`HD` badge (`GET /api/cameras/{id}/ws?quality=sd|hd`).
- **Interactive 24h Timeline Scrubbing**: Click or drag directly anywhere along the Playback timeline to seek to exact clip timestamps, with camera + timestamp hover tooltips.
- **Bulk Recording Selection & Delete**: Multi-select checkboxes, Select All, and one-click bulk delete (`POST /api/recordings/bulk-delete`) in the Playback clips panel.

## [1.4.0] - 2026-12-20

### Changed
- **Seamless Home Assistant Panel Layout**: Replaced the duplicate left sidebar and old colored header bar with modern Home Assistant's clean header (`#ffffff` / `#fafafa` Light, `#111111` / `#1c1c1c` Dark) and horizontal underlined `ha-tabs` bar (`#03a9f4` active bottom indicator) so it integrates naturally inside Home Assistant Ingress panels.
- **Native Filled `ha-textfield` Boxes**: Nested labels cleanly inside the grey filled input containers (`#f5f5f5` Light / `#2a2a2a` Dark) with `4px 4px 0 0` top radius and `#03a9f4` active underline, matching Home Assistant dialogs and settings.

## [1.3.2] - 2026-12-20

### Changed & Fixed
- **Authentic Home Assistant Frontend Styling**: Updated WebUI components to closely match Home Assistant (`ha-card` flat 12px cards with hairline divider borders, Material filled `ha-textfield` inputs with bottom active indicator, 9999px pill `ha-button` actions, 28px rounded `ha-dialog` modals, aligned 56px sidebar/app-bar with HA `#03a9f4` light header).
- **Auto-Stop Playback on Tab Switch**: Switching away from the **Playback** tab (`switchTab`) now automatically pauses `#rec-video` so audio and video playback never continue playing in the background.

## [1.3.1] - 2026-12-20

### Changed
- **Verified `hybrid` Motion Mode (Now Default)**: Upgraded `hybrid` so a P-frame bitrate anomaly triggers an immediate on-demand JPEG pixel-diff check (`bitrate + JPEG verify`) rather than blindly starting a recording — keeping near-zero idle CPU while eliminating false recordings caused by VBR/IR encoder spikes, alongside slow periodic JPEG backup for strict CBR cameras (`ConfigVersion: 3` one-time migration from legacy `bitrate` defaults).

## [1.3.0] - 2026-12-20

### Changed
- **Home Assistant Default Theme**: Restyled the WebUI to match Home Assistant's native default Light (`#fafafa` / `#ffffff` / `#03a9f4`) and Dark (`#111111` / `#1c1c1c` / `#03a9f4`) Material theme, including classic HA paper-style toggle switches, `12px` card radius, `6px` buttons, and matching HA sidebar navigation.
- **Raised Default Motion Thresholds**: Increased default bitrate sensitivity (`1.45` → `1.85`), minimum P-frame floor (`500` → `900` bytes), and sustained frames guard (`2` → `5`, max `15`), plus extended initial 2-GOP (`>= 60` frames) baseline warmup to eliminate false motion recordings on idle VBR/IR camera streams (with automatic one-time migration of untouched legacy defaults).
- Added `CHANGELOG.md` and `go2rtc_nvr/CHANGELOG.md` (displayed directly on the Home Assistant Add-on Changelog tab).

## [1.2.3] - 2026-12-20

### Fixed
- Enabled `host_network: true` in `go2rtc_nvr/config.yaml` so `http://127.0.0.1:1984` inside the Home Assistant Add-on reaches `go2rtc` running on the HA host.
- Updated `applyHAOptions` in `main.go` to sync `go2rtc_user`, `go2rtc_password`, `insecure_tls`, and updated URLs from `/data/options.json` on subsequent restarts.
- Added inline URL credential extraction (`http://user:pass@host:1984`) and clear `HTTP 401 Unauthorized` error messages in `TestServer`.

## [1.2.2] - 2026-12-20

### Changed
- Set **English (`EN`)** as the primary default language across WebUI, backend API messages, disk labels, `README.md`, and Home Assistant `DOCS.md`, while keeping the instant `EN | SK` switcher.
- Added an in-app **Help & Quick Guide (`?`)** dialog covering motion modes, storage & FIFO rotation, and playback keyboard shortcuts.

## [1.2.1] - 2026-12-20

### Added
- **System / Light / Dark** theme switcher (`#theme-switch`) in the top bar with automatic `prefers-color-scheme` support.

## [1.2.0] - 2026-12-20

### Added
- **Instant FIFO Quota Rotation**: Enforces `max_storage_gb` (fractional GB supported) and `retention_days` immediately after every saved recording, on config updates, and via the **Rotate now** button; cleans up empty date folders.
- Material SVG icons across all WebUI controls, SVG favicon, plus `icon.png` and `logo.png` for the Home Assistant Add-on Store.
- Timeline hover timestamp tooltip and Play/Pause transport button in Playback.

## [1.1.0] - 2026-12-20

### Added
- Configurable local & network storage paths (`data_dir`) with disk/mount auto-discovery, write test endpoint (`/api/storage/test`), and Home Assistant `/media/...` & optional SMB/CIFS mount support.
- Motion diagnostics hidden by default behind a **Diagnostics** toggle for clean camera-only live cards.
- Responsive layout across desktop, tablet rail, and mobile bottom navigation bar.

## [1.0.0] - 2026-12-20

### Added
- Initial pure-Go (`CGO_ENABLED=0`) zero-transcoding NVR over `go2rtc` (`/api/stream.mp4` fMP4 recording + WebSocket MSE live fan-out).
- GOP-aware full-GOP P-frame motion detector (`bitrate`), `hybrid`, and pure-Go `jpeg` grid diff modes with keyframe-aligned pre-motion ring buffer.
- Multi-server `go2rtc` management, editable NVR server name, 24h playback timeline, events gallery, and Home Assistant Add-on packaging.

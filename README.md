<p align="center">
  <img src="go2rtc_nvr/logo.png" alt="go2rtc NVR" width="360" />
</p>

<p align="center">
  <strong>A network video recorder for <a href="https://github.com/AlexxIT/go2rtc">go2rtc</a> that costs almost no CPU<br />and feels like a part of Home Assistant.</strong>
</p>

<p align="center">
  <a href="https://github.com/AlexxIT/go2rtc"><img src="https://img.shields.io/badge/Powered%20by-go2rtc-009ac7?style=flat-square" alt="Powered by go2rtc" /></a>
  <img src="https://img.shields.io/badge/Home%20Assistant-Add--on-18BCF2?style=flat-square&logo=homeassistant&logoColor=white" alt="Home Assistant add-on" />
  <img src="https://img.shields.io/badge/Pure%20Go-single%20binary-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Pure Go" />
  <img src="https://img.shields.io/badge/Transcoding-none-43a047?style=flat-square" alt="No transcoding" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-grey?style=flat-square" alt="MIT license" /></a>
</p>

<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fkubonm%2Fgo2rtc-nvr"><img src="https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg" alt="Add the repository to my Home Assistant" /></a>
</p>

![Playback of all cameras at the same moment](docs/screenshots/playback-light.png)

- **Next to no load.** Streams are copied to the disk as they come. Six cameras with motion detection take about 3 % of one desktop CPU core and 40 MB of RAM.
- **All cameras at the same moment.** Play them together against one clock, or one by one, on a timeline with a lane for each camera.
- **At home in Home Assistant.** Its header, menus, font, language and your theme, on a computer and on a phone.

**Contents:** [Screenshots](#screenshots) · [Features](#features) · [Install in Home Assistant](#install-in-home-assistant) · [Run standalone](#run-standalone) · [Motion detection](#motion-detection) · [Shortcuts](#shortcuts) · [Security](#security) · [Development](#development)

## Screenshots

| Live view | Camera details |
| :---: | :---: |
| ![Live view](docs/screenshots/live-dark.png) | ![Camera details](docs/screenshots/camera-dark.png) |
| **Events** | **Settings** |
| ![Events](docs/screenshots/events-light.png) | ![Settings](docs/screenshots/settings-dark.png) |

<p align="center">
  <img src="docs/screenshots/phone-live.png" alt="Live view on a phone" width="260" />
  &nbsp;&nbsp;
  <img src="docs/screenshots/phone-playback.png" alt="Playback on a phone" width="260" />
</p>

<p align="center"><sub>The pictures show drawn sample cameras.</sub></p>

## How it works

```mermaid
flowchart LR
  C[Cameras] --> G[go2rtc]
  G -- "one stream per camera, copied" --> N[go2rtc NVR]
  G -. "snapshot, only when needed" .-> N
  N --> D[(MP4 clips on a disk or NAS)]
  N --> H[Home Assistant panel or browser]
```

The NVR keeps one connection per camera and shares it between recording, motion detection and everybody who is watching. It never decodes video: motion shows in the size of the compressed frames.

## Features

**Playback**
- Several cameras in sync, 0.5× to 16×. Enlarge one of them without losing the moment.
- Timeline from days to minutes, with scrubbing, thumbnails and filters. Time without recordings is skipped.
- Export a section as one MP4 per camera, joined from many clips without loss of quality.
- Save a picture, or copy a link to a moment and send it to somebody else in your home.

**Recording**
- A few seconds before the event are always saved with it.
- The oldest clips make room for new ones by size, by age, and when something else fills the disk.
- Locked clips are never deleted. An accidental delete can be undone.
- Clips interrupted by a power cut are repaired on the next start. Stalled streams reconnect by themselves.

**Live view and events**
- Light SD streams in the grid, HD in the camera details. Nothing is streamed into a hidden page.
- Manual recording, sound, snapshots, picture in picture, a camera wall and your own order of cameras.
- Gallery of events with a calendar. New ones since your last visit are counted and marked.

**Servers and storage**
- Any number of go2rtc servers, with a login or a self-signed certificate. Cameras are found automatically.
- Local folders, the network storage of Home Assistant, or an SMB share.
- English and Slovak.

## Install in Home Assistant

You need a running go2rtc, for example its [add-on](https://github.com/AlexxIT/go2rtc), and an `amd64` or `aarch64` machine with Home Assistant OS or Supervised.

1. Click the button at the top of this page, or open the add-on store and add this address under **⋮ → Repositories**:
   ```text
   https://github.com/kubonm/go2rtc-nvr
   ```
2. Install **go2rtc NVR**. Home Assistant builds it on your machine, which takes a few minutes.
3. On the **Configuration** page check `go2rtc_url` (`http://127.0.0.1:1984` is go2rtc on the same machine) and `storage_path`.
4. Start it, turn on **Show in sidebar** and enable your cameras in the live view or in the settings.

All options, tuning and advice for a NAS are in the [documentation of the add-on](go2rtc_nvr/DOCS.md). What is new is in the [changelog](CHANGELOG.md).

## Run standalone

It is a single binary for Linux, Windows and macOS. Building it takes only Go 1.24 or newer:

```bash
git clone https://github.com/kubonm/go2rtc-nvr.git
cd go2rtc-nvr
CGO_ENABLED=0 go build -C go2rtc_nvr/src -ldflags="-s -w" -o ../../go2rtc-nvr .
./go2rtc-nvr -go2rtc http://127.0.0.1:1984 -discover
```

<details>
<summary>Windows PowerShell</summary>

```powershell
$env:CGO_ENABLED="0"
go build -C go2rtc_nvr/src -ldflags="-s -w" -o ../../go2rtc-nvr.exe .
.\go2rtc-nvr.exe -go2rtc http://127.0.0.1:1984 -discover
```

</details>

Then open **http://localhost:8090**.

<details>
<summary>Command line options</summary>

| Option | Default | Description |
| --- | --- | --- |
| `-config` | `config.json` | Configuration file |
| `-data` | `nvr_data` | Folder for recordings (together with `-ha-options` for this run only) |
| `-addr` | `:8090` | Address to listen on |
| `-name` | `go2rtc NVR` | Name shown in the header |
| `-go2rtc` | — | Adds a go2rtc server |
| `-discover` | `false` | Looks for cameras on the go2rtc servers at the start |
| `-enable-active` | `false` | Enables cameras that are in use when they are first found |
| `-ingress-only` | `false` | Accepts only requests from Home Assistant ingress and from this machine |
| `-ha-options` | — | Options of the Home Assistant add-on (`/data/options.json`) |

</details>

## Motion detection

| Mode | How it works | Extra load |
| --- | --- | --- |
| `hybrid` *(default)* | A jump in the size of the compressed frames is confirmed by comparing two snapshots. Supports zones. | a snapshot when needed |
| `bitrate` | Frame sizes only. The detector learns the usual size and noise of each camera. | none |
| `jpeg` | Compares snapshots at regular intervals, for cameras with a strictly constant bitrate. Supports zones. | a snapshot every few seconds |
| `continuous` | Records everything in segments. | none |
| `off` | Manual recording only. | none |

go2rtc starts `ffmpeg` for every snapshot of an H.264 or H.265 stream, and that is the most expensive part of the whole setup. `hybrid` therefore asks for as few as it can. Choose `bitrate` for the lowest possible load.

If a camera records too much or too little, turn on **⋮ → Motion diagnostics** in the live view and see [Tuning motion detection](go2rtc_nvr/DOCS.md#tuning-motion-detection).

## Shortcuts

| Key | In Playback |
| --- | --- |
| `Space` | Play or pause |
| `J` / `L` | 10 seconds back / forward |
| `←` / `→` | Previous / next clip |
| `,` / `.` | One frame back / forward |
| `1`–`9` / `0` | Choose a camera / all of them |
| `I` / `O` | Start / end of the section to export |
| `S` | Save the picture |
| `F` / `M` | Fullscreen / sound |
| `+` / `-` | Zoom the timeline |

Double-click a camera to enlarge it. On a phone, double-tap the side of the picture to skip 10 seconds.

## Security

Port `8090` has no login. The add-on therefore answers only to Home Assistant, where you are already signed in, unless you turn off `ingress_only`. **Never expose the port of a standalone installation to the internet**; anybody who can reach it can watch and delete the recordings.

## Development

All code is in [`go2rtc_nvr/src`](go2rtc_nvr/src). The web UI consists of plain ES modules without a build step.

```bash
go test -C go2rtc_nvr/src ./...
docker build --target test go2rtc_nvr   # all checks including the race detector
```

Home Assistant builds the add-on from this repository. To release a version, raise `version` in [`config.yaml`](go2rtc_nvr/config.yaml), describe it in both changelogs and push to `main`.

## Credits

Everything here stands on **[go2rtc](https://github.com/AlexxIT/go2rtc)** by AlexxIT, which connects to the cameras and serves their streams and snapshots.

Released under the [MIT license](LICENSE). Made by [kjubounmedia](https://kjubounmedia.com/) &amp; AI.

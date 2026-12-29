<p align="center">
  <img src="go2rtc_nvr/logo.png" alt="NVR (go2rtc)" width="360" />
</p>

<p align="center">
  <strong>A network video recorder for <a href="https://github.com/AlexxIT/go2rtc">go2rtc</a> that costs almost no CPU.<br />A part of Home Assistant, or on its own in Docker.</strong>
</p>

<p align="center">
  <a href="https://github.com/AlexxIT/go2rtc"><img src="https://img.shields.io/badge/Powered%20by-go2rtc-009ac7?style=flat-square" alt="Powered by go2rtc" /></a>
  <img src="https://img.shields.io/badge/Home%20Assistant-Add--on-18BCF2?style=flat-square&logo=homeassistant&logoColor=white" alt="Home Assistant add-on" />
  <img src="https://img.shields.io/badge/Docker-amd64%20%7C%20arm64-2496ED?style=flat-square&logo=docker&logoColor=white" alt="Docker for amd64 and arm64" />
  <img src="https://img.shields.io/badge/Pure%20Go-single%20binary-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Pure Go" />
  <img src="https://img.shields.io/badge/Transcoding-none-43a047?style=flat-square" alt="No transcoding" />
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-grey?style=flat-square" alt="MIT license" /></a>
</p>

<p align="center">
  <a href="https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fkubonm%2Fgo2rtc-nvr"><img src="https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg" alt="Add the repository to my Home Assistant" /></a>
</p>

![Playback of all cameras at the same moment](docs/screenshots/playback-light.png)

- **Next to no load.** Streams are copied to the disk as they come. Eight cameras with motion detection, 4 Mbit/s and sound take about 2 % of one core of a Ryzen 5 7600 and 60 MB of RAM, most of it video kept for the seconds before a motion.
- **All cameras at the same moment.** Play them together against one clock, or one by one, on a timeline with a lane for each camera.
- **At home in Home Assistant.** Its header, menus, font, language and your theme, on a computer and on a phone.

**Contents:** [Screenshots](#screenshots) · [How it works](#how-it-works) · [Features](#features) · [Install in Home Assistant](#install-in-home-assistant) · [Run with Docker](#run-with-docker) · [Run without Docker](#run-without-docker) · [Motion detection](#motion-detection) · [Shortcuts](#shortcuts) · [Security](#security) · [Development](#development)

## Screenshots

| Live view | One camera |
| :---: | :---: |
| ![Live view](docs/screenshots/live-dark.png) | ![One camera](docs/screenshots/camera-dark.png) |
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
  G -- "one stream per camera, copied" --> N["NVR (go2rtc)"]
  G -. "snapshot, only when needed" .-> N
  N --> D[(MP4 clips on a disk or NAS)]
  N --> H[Home Assistant panel or browser]
```

The NVR keeps one connection per camera and shares it between recording, motion detection and everybody who is watching. It never decodes video: motion shows in the size of the compressed frames.

## Features

**Playback**
- Several cameras in sync, 0.5× to 16×. Enlarge one of them without losing the moment.
- A state of every camera that says whether a problem is in the camera, go2rtc, the NVR or the network.
- Zoom into the picture with the wheel or two fingers, live and recorded.
- One button from a recording to the live picture of the same camera and back.
- Recordings of Tapo cameras that Home Assistant copies from their SD cards, in the same timeline. Lock one and it stays for good.
- Timelapse from one picture an hour: any period, hours and days, one camera or all, saved as a video or a GIF.
- Fast timelapse of a storm or building work: a picture every few seconds for some hours, at once or planned.
- A slider for the current recording, and a timeline from days to minutes, with scrubbing, thumbnails and filters. Time without recordings is skipped.
- A picture preview above the slider, before you jump there.
- Fullscreen with controls. The layout scales with the window, from a phone to a large monitor.
- Export exactly from – to as one MP4 per camera, joined from many clips without loss of quality.
- Save a picture, or copy a link to a moment and send it to somebody else in your home.

**Recording**
- A few seconds before the event are always saved with it.
- The oldest clips make room for new ones by size, by age, and when something else fills the disk.
- Locked clips are never deleted. Deleted ones wait in a bin for 24 hours, and one button clears the disk.
- An estimate of how many days the disk lasts, and which camera takes the most.
- Clips interrupted by a power cut are repaired on the next start. Stalled streams reconnect by themselves.

**Live view and events**
- Light SD streams in the grid, HD for a single camera. Nothing is streamed into a hidden page.
- Talk through cameras with two-way audio in go2rtc, and turn Tapo cameras, with saved positions.
- Follow motion on a tablet on the wall: the camera with motion gets large.
- A card for the dashboards of Home Assistant with a live camera and its latest events.
- Recognizes people, animals and vehicles with their colour, and shows since when a car is parked. A small model inside the NVR looks at one picture per clip, about 0.2 s of one core of a Ryzen 5 7600: no graphics card, no cloud, [off by default](go2rtc_nvr/DOCS.md#recognition). When it is wrong, one tap corrects it, and it learns by itself.
- An [access for debugging](go2rtc_nvr/DOCS.md#access-for-debugging), off by default and only for reading, also as an MCP server for an AI assistant.
- Messages with a picture to your phone through [ntfy](https://ntfy.sh), also without Home Assistant.
- Less data on a mobile connection: the live view switches to the smaller stream.
- Manual recording, sound, snapshots, picture in picture, a camera wall and your own order of cameras.
- Clips close to each other are one event, also across cameras. Gallery with a calendar. New ones since your last visit are counted and marked.

**Fewer false alarms**
- Zones and a smallest size of motion for each camera, so that a cat does not start a recording.
- Mark needless clips as false alarms. The NVR calculates which setting would have avoided them, and what else it would have missed.

**Servers and storage**
- Rights for each user and camera, from live only to deleting recordings.
- Any number of go2rtc servers, with a login or a self-signed certificate. Cameras are found automatically.
- Local folders, the network storage of Home Assistant, or an SMB share.
- Backup of all settings in one file.
- History of outages, errors and deleted recordings, and of who changed what.
- Installable as an app on a phone or computer, also without Home Assistant.
- English, Slovak, Czech and German.

## Install in Home Assistant

You need a running go2rtc, for example its [add-on](https://github.com/AlexxIT/go2rtc), and an `amd64` or `aarch64` machine with Home Assistant OS or Supervised.

1. Click the button at the top of this page, or open the add-on store and add this address under **⋮ → Repositories**:
   ```text
   https://github.com/kubonm/go2rtc-nvr
   ```
2. Install **NVR (go2rtc)**. Home Assistant builds it on your machine, which takes a few minutes and shows no progress.
3. On the **Configuration** page check `go2rtc_url` (`http://127.0.0.1:1984` is go2rtc on the same machine) and `storage_path`.
4. Start it, turn on **Show in sidebar** and enable your cameras in the live view or in the settings.

All options, tuning and advice for a NAS are in the [documentation of the add-on](go2rtc_nvr/DOCS.md). What is new is in the [changelog](CHANGELOG.md).

## Run with Docker

Home Assistant is not needed. [docker-compose.yml](docker-compose.yml) starts the NVR together with go2rtc, on `amd64` and `arm64`:

```bash
mkdir nvr && cd nvr
curl -O https://raw.githubusercontent.com/kubonm/go2rtc-nvr/main/docker-compose.yml
docker compose up -d
```

1. Add your cameras in go2rtc at **http://localhost:1984**. That page has no password, so it opens only on the computer that runs Docker. If you already have go2rtc, remove the service from the file and enter its address in `GO2RTC_URL`.
2. Open **http://\<address\>:8090** and choose a password. A short guide then finds the cameras and starts recording.

| Variable | Description |
| --- | --- |
| `TZ` | Time zone, for example `Europe/Bratislava` |
| `GO2RTC_URL` | Address of go2rtc, read on the first start only |
| `NVR_PASSWORD` | Sets the password of `admin` at every start. Without it the browser asks for a new one |

Settings are in `/config` and recordings in `/recordings`. Put the second one on a large disk. To update, run `docker compose pull && docker compose up -d`.

**Forgotten password:** start the container once with `NVR_PASSWORD`. Passwords of other users can be changed in **Settings → Users**.

### Install it as an app

**Settings → Appearance → App on this device** gives the NVR its own icon and window on a phone or a computer. Browsers offer this only at an address with `https`, so put the NVR behind a reverse proxy with a certificate. On an iPhone open the page in Safari and choose **Share → Add to Home Screen**. In Home Assistant you do not need it, its app shows the NVR already.

## Run without Docker

It is a single binary for Linux, Windows and macOS. Building it takes only Go 1.24 or newer:

```bash
git clone https://github.com/kubonm/go2rtc-nvr.git
cd go2rtc-nvr
CGO_ENABLED=0 go build -C go2rtc_nvr/src -ldflags="-s -w" -o ../../go2rtc-nvr .
./go2rtc-nvr -go2rtc http://127.0.0.1:1984
```

<details>
<summary>Windows PowerShell</summary>

```powershell
$env:CGO_ENABLED="0"
go build -C go2rtc_nvr/src -ldflags="-s -w" -o ../../go2rtc-nvr.exe .
.\go2rtc-nvr.exe -go2rtc http://127.0.0.1:1984
```

</details>

Then open **http://localhost:8090** and choose a password.

<details>
<summary>Command line options</summary>

The variables of the Docker image work here as well.

| Option | Default | Description |
| --- | --- | --- |
| `-config` | `config.json` | Configuration file |
| `-data` | `nvr_data` | Folder for recordings (together with `-ha-options` for this run only) |
| `-addr` | `:8090` | Address to listen on |
| `-name` | `NVR (go2rtc)` | Name shown in the header |
| `-go2rtc` | — | Adds a go2rtc server |
| `-discover` | `false` | Looks for cameras on the go2rtc servers at every start, not only the first one |
| `-enable-active` | `false` | Enables cameras that are in use when they are first found |
| `-no-login` | `false` | Asks for no password, for example behind a proxy that does (`NVR_NO_LOGIN=1`) |
| `-ingress-only` | `false` | Accepts only requests from Home Assistant ingress and from this machine |
| `-ha-options` | — | Options of the Home Assistant add-on (`/data/options.json`) |
| `-health` | — | Checks a running NVR and ends |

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

If a camera records too much, mark the needless clips as **false alarms** and apply what the NVR suggests. All settings with their defaults are under [When it records](go2rtc_nvr/DOCS.md#when-it-records), and what else takes power under [Load of the computer](go2rtc_nvr/DOCS.md#load-of-the-computer).

## Shortcuts

| Key | In Playback and the live view |
| --- | --- |
| `Space` | Play or pause |
| `←` / `→` | 10 seconds back / forward, also `J` / `L` |
| `↑` / `↓` | Newer / older clip |
| `,` / `.` | One frame back / forward |
| `1`–`9` / `0` | One camera / all of them |
| `G` | Go to a time in the recordings |
| `N` | Live picture of the camera |
| `T` | Hold to talk through the live camera |
| Arrows | Turn the live camera, if it can |
| `X` | Mark or unmark a false alarm |
| `I` / `O` | Start / end of the section to export |
| `S` | Save the picture |
| `F` / `M` | Fullscreen / sound |
| `+` / `-` | Zoom the timeline |

A click on the picture plays and pauses, a double click enlarges a camera or opens fullscreen. The wheel zooms at the cursor and dragging moves the picture. On a phone, double-tap the side of the picture to skip 10 seconds and zoom with two fingers.

## Security

- **In Home Assistant** you are already signed in, so the NVR asks for nothing and answers only to Home Assistant. Its administrators may do everything, other users only what you allow them. If you turn off `ingress_only`, port `8090` opens without a password and with all rights to everybody in your network.
- **Everywhere else** it asks for a name and password. The owner is `admin`; add others in **Settings → Users**. The login protects the NVR in a home network, but the connection is not encrypted. For access from the internet use a VPN, or a reverse proxy with HTTPS.
- **Access for debugging** is off until an administrator lets one computer of the network read for 7 days. It cannot change anything and never returns video or passwords, but it does return thumbnails.
- **go2rtc** has no password by default. Do not open its port `1984` to others.

**Settings → Users** gives each user a level for all cameras and, if needed, another one for a single camera:

| Level | What it allows |
| :--- | :--- |
| No access | The user does not even see the name of the camera |
| Live only | Live picture and snapshots |
| Live and recordings | Also play, download and export recordings |
| Watch and control | Also record by hand, lock clips and mark false alarms |
| Control and delete | Also delete recordings |

## Development

All code is in [`go2rtc_nvr/src`](go2rtc_nvr/src). The web UI consists of plain ES modules without a build step.

```bash
go test -C go2rtc_nvr/src ./...
docker build --target test go2rtc_nvr   # all checks including the race detector
```

Home Assistant builds the add-on from this repository. To release a version, raise `version` in [`config.yaml`](go2rtc_nvr/config.yaml), describe it in both changelogs and push to `main`. A tag such as `v2.0.0` on GitHub publishes the Docker image.

## Credits

Everything here stands on **[go2rtc](https://github.com/AlexxIT/go2rtc)** by AlexxIT, which connects to the cameras and serves their streams and snapshots.

Released under the [MIT license](LICENSE). Made by [kjubounmedia](https://kjubounmedia.com/) &amp; AI.

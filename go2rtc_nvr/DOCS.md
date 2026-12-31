# Home Assistant Add-on: NVR (go2rtc)

Lightweight NVR that records go2rtc streams without transcoding, detects motion and plays all cameras in sync in the Home Assistant sidebar.

**Contents:** [First steps](#first-steps) · [Live view](#live-view) · [Playback](#playback) · [Events](#events) · [Locking and exporting](#locking-and-exporting) · [Talking through a camera](#talking-through-a-camera) · [Turning and controlling Tapo cameras](#turning-and-controlling-tapo-cameras) · [Timelapse](#timelapse) · [Card for a dashboard](#card-for-a-dashboard) · [Recordings of Tapo cameras](#recordings-of-tapo-cameras) · [When it records](#when-it-records) · [Tuning motion detection](#tuning-motion-detection) · [Recognition](#recognition) · [Load of the computer](#load-of-the-computer) · [Disk space](#disk-space) · [Users](#users) · [Notifications](#notifications) · [Backup of settings](#backup-of-settings) · [History](#history) · [State of the camera](#state-of-the-camera) · [When something does not work](#when-something-does-not-work) · [Access for debugging](#access-for-debugging) · [Options of the add-on](#options-of-the-add-on) · [Where things are stored](#where-things-are-stored) · [Notes for updates](#notes-for-updates)

## First steps

1. Install and start the add-on, then open **NVR (go2rtc)** in the sidebar.
2. **Settings → go2rtc servers**: the NVR takes all pictures from [go2rtc](https://github.com/AlexxIT/go2rtc). **Test connection** shows whether it answers. The default address fits a go2rtc add-on on the same machine.
3. **Settings → Cameras**: under **Not added** turn on the cameras that you want to record. Their **⋮** menu shows a preview. Only cameras that are turned on appear in the rest of the app; recordings of the others are hidden until you turn them on again. One that you only want to look at gets **Live view only** in its settings.
4. **Settings → Storage**: choose the folder, the quota and how many days recordings stay.
5. Walk past a camera. Within a minute its clip is in **Events**.

The same guide in short, with a search, is in the panel under **⋮ → Guide**.

## Live view

- **Click a camera** in the live view to see it in HD, with recording, sound and its latest clips. The **⋮** menu on a camera shows its state and opens its settings.
- **Search**: the magnifier at the top, `/` or `Ctrl K`. It finds cameras, days, times and what was seen, also together ("person yesterday", "garden 14:30", "Monday"), and also exports, settings and topics of the guide. Accents and capitals do not matter. The page searches what it knows already, so the NVR has no work with it. **Settings** have a field of their own that shows only the cards with a match.
- **Right click** with a mouse on a camera, a clip, an event, the picture of a recording, the timeline, an export or a row of the settings opens its menu.
- **Arrangement**: with an odd number of cameras the first ones get larger, so that the window is filled, or the last row is in the middle. **⋮ → Layout** sets a fixed number of columns instead.
- **When go2rtc does not answer**, and all cameras have the same problem, one message says so instead of one in each picture.
- **Order of cameras** (**⋮** in Live): drag the cameras into the order in which everybody sees them, live and in playback. With a keyboard use the arrow keys.
- **Only watch** (**⋮** of an open camera, or of one under **Settings → Cameras → Not added**): nothing is recorded and the stream is open only while somebody watches it.
- **Record by hand** with the red button of an open camera, also without motion. A second press ends it. A camera set to **Live view only** records nothing, not even by hand.
- **Next camera**: swipe over a large picture on a phone or tablet.
- **Follow motion** (**⋮** in Live), for a tablet on the wall: the page fills the screen and the camera with motion gets large by itself, until 10 seconds after the motion ends. It works for cameras that the NVR records by motion. The choice is kept on the device, also after a restart.
- **The Back button** of the phone or browser closes what was opened last: a window, a menu, the full screen or a large camera. Only then does it leave the page. On a phone, a window also closes when you pull it down.
- **Zoom** into any picture with the wheel or two fingers and drag it to move. The number in the corner shows the whole picture again. Scrolling the page over a picture does not zoom it: point at the picture first.
- **Delay of the live view**: the picture starts through the NVR and changes to WebRTC when the browser can reach go2rtc directly, usually at home (port 8555 of go2rtc, UDP or TCP). Away from home it stays with the NVR and needs no open port. WebRTC cannot carry AAC sound, so a camera with it goes through the NVR while its sound is on. **⋮ → State of the camera** tells which way is used. The NVR checks the rights before it lets a browser connect; a browser that is connected learns the address of go2rtc.
- **Save data** (**Settings → Appearance**): on mobile data the live view uses the detection stream, also for a single camera. HD can be turned on in the **⋮** menu of the camera. An iPhone does not tell the kind of connection, so choose **Always** there if you need it. Recordings exist in full quality only.
- **Theme and language** follow Home Assistant. The app speaks English, Slovak, Czech and German. You can choose others for one device under **Settings → Appearance**.
- **Width of the panel** next to the picture, on a computer or a tablet: drag its edge in **Live** or **Playback**. A wider panel shows the clips with larger pictures and in more columns, and the cameras get smaller. The small arrow below the edge hides the panel, and brings it back. A double click on the edge makes it automatic again. Each device remembers its own.
- **Animations** are short and move only what the graphics card moves by itself. They are off when your device asks for reduced motion, and **Settings → Appearance** turns them off on one device.
- **Vibration** on a phone: a tiny one for turning, talking, recording, a photo and deleting. **Settings → Appearance** turns it off on that device.

## Playback

- **Cameras**: the chips show one camera, which starts with its latest recording, or **All** at the moment that plays now. For several of your choice click **Choose cameras** beside them (on a phone the icon with ticks) and add or take away cameras, or hold `Ctrl` and click. **Export**, which appears next to it, goes on to the export of just these.
- **Move within a recording** with the slider in the picture (below it on a phone), which shows a preview of the place under the cursor or finger, through the day with the timeline below it. A click on the picture or on the clip that plays in the list pauses it. On a phone the picture stays at the top while you scroll and gets the controls once the player is out of sight.
- **The picture itself**: hold it and it plays twice as fast until you let go. Move it aside to go through time; from edge to edge it is one minute of recordings, across the clips. An enlarged picture is moved instead.
- **Colours**: every camera has its own on the timeline, in Live, in the lists and on its button. **Settings → Cameras → Colours of cameras** changes them for everybody, to one of the offered colours or any other.
- **Loading ahead**: up to 45 seconds of watching, at every speed and as far as the memory of the device allows, so that clips follow each other without a stop and a short failure of the network is not seen. While saving mobile data only the next clip is loaded, two from 4× on. At 8× and 16× it is up to 25 seconds, and what is needed first is loaded first: the picture you are waiting for comes before any clip that plays later.
- **8× and 16×** play whole clips from memory at as many cameras as the connection and the device can manage, those with the least data and pictures first. A camera with 10 pictures a second and 0.5 Mbit/s needs 8 Mbit/s and 160 pictures a second at 16×, one with 25 pictures and 1.5 Mbit/s already 24 Mbit/s and 400 pictures. The player begins with 400 pictures a second in all, tries more once that goes well for 8 seconds, and plays fewer cameras as a whole at once when one shows no new picture for 0.3 seconds or stays uneven. Only that camera changes to its keyframes, the others play on. What it has learned is kept in the browser for 7 days.
- **The other cameras show only keyframes**, the complete pictures that a camera sends every 1 to 6 seconds, with a short soft change between them. So does every clip until the whole one has come. The NVR picks them out of the clip without encoding anything, which usually takes less than half the data. A camera that is late for up to 0.6 seconds keeps its last picture while the others play on. When the line cannot bring all keyframes in time, the player asks for every second to fourth one only, and for more again as soon as it can. Once you pause or slow down, every frame is there again. A device that is set to reduce motion changes the pictures without softening.
- **Timeline**: rest with the mouse on a clip and you see the picture of exactly that moment. A click plays that moment, or the closest clip when there is none. While something plays, the timeline goes along with it, but once you move it away it stays there until you choose a clip, skip or bring the playhead back into view.
- **Latest**, at the top, is there when something newer was recorded than what plays. When clips come meanwhile, it says how many and plays them from the first one.
- **Go to a time**: tap the time in the player, press `G` or use **⋮ → Go to a time**, and type the day and the time. When nothing was recorded in that minute, the closest recording plays and you are told so.
- **Live** in the player leaves the recording and shows the same camera live.
- **Sound** is recorded when the camera sends AAC, G.711 (PCMA, PCMU) or PCM. **Settings → Recording and motion → Sound in recordings** leaves it out for all cameras, and the settings of a camera for that one only; the live view still has it. The choice of sound on or off is remembered on each device. With several cameras you hear the first one that has a recording with sound at that moment.
- **On a phone, swipe a clip in the list** to the left to delete it or to the right to lock it. Hold a clip to start choosing and move on to choose more.
- **Frame by frame**: pause a recording and use the two arrows in the picture, or the keys `,` and `.`. Holding an arrow goes on. The exact time shows for a moment, as neighbouring frames often look the same.
- **Copy link to this moment** (**⋮** in Playback) gives an address that you can send to another user of your Home Assistant or use in a dashboard. `/playback/<camera_id>` after the address of the panel opens the latest recording of a camera, `/live/<camera_id>` its live video.

## Events

- **Events**: clips less than a minute apart are listed as one event, also from different cameras. The arrow next to it shows all of them. The files stay separate.
- **To Exports** (**⋮**, or a right click) stores the original of a clip or of a whole event in the folder [Exports](#locking-and-exporting) with one tap. In **Playback** the same is in the **⋮** menu of the player.
- **Preview**: hold a picture, or leave the mouse on it, and the clip plays right there at double speed.
- **A deleted recording** waits in the bin for 24 hours, see [Disk space](#disk-space).
- **On a phone, swipe a picture** to the left to delete it or to the right to lock it. The lists in **Live** and **Playback** work the same way.
- The number on **Events** counts events with motion since your last visit, joined like in the list. With recognition those in which nothing was recognized do not count. It is the same on all devices where you are signed in as the same user.
- **Length of clips**: 6 seconds before the motion and 25 seconds after it. Both can be changed under **Settings → Recording and motion**, or for a single camera.

## Locking and exporting

- **Lock** a clip in Playback or Events and it is never deleted, neither automatically nor by hand, until you unlock it.
- **Export a section**: click the **scissors** above the timeline, or **⋮ → Export from – to**. The timeline then works like an editor of videos: every camera has its track, and the section has a frame with two handles. Drag them, and the player shows the picture at that place. Drag the middle to move the section as a whole; its length stays. You can also press `I` and `O` at the moment that plays, type both times, or move them by a second. Click cameras above to add them or take them away. The settings are beside the timeline, on a phone below it, and the last section comes back when you open the export again.
  - **Original** downloads one MP4 per camera, in one piece: the clips are joined without the gaps between them and without loss of quality. More files are offered only if the picture format of the camera changed in between, such as its resolution. With several files the browser may ask once whether the page can download them all. **To Exports** stores the same files in the folder below instead, to be played there or downloaded later. It needs the right **Watch and control**.
  - The file plays exactly from – to. The media in front of the start, up to the nearest keyframe, stays in the file but is hidden; a few simple players show it. Up to 3 hours of recordings at once. Nothing is stored on the disk of the NVR.
  - **Video** and **GIF** make one file of all chosen cameras, from 0.25× (slow motion) to 64×. A video can be up to an hour long. A GIF has 10 pictures a second, a video 25. The cameras are **side by side**, **below each other** or in a **grid**: choose two in the preview and they change places. Time without a recording is left out.
  - **Sound** is in videos from 0.5× to 2×, where people can still be understood: of **all cameras together** or of the one you choose. The pitch stays the same. The NVR makes it, so it is missing in files that the browser makes, see below. Originals always have the sound that was recorded.
  - **Cut-out and covering**: click the frame in the corner of a camera in the preview. **Cut-out** enlarges a part of the picture up to 8×; use the slider or the wheel, and drag the bright part. **Cover a part** leaves only a few large squares of each rectangle you draw, for a face, a number plate or a window of a neighbour. What was there cannot be got back from the file. A cover stays in its place and does not follow what moves, so watch the finished video before you share it. Both are only for videos and GIFs, last until the page is closed, and never change the recording.
- **Exports** (**⋮ at the top of Playback → Exports**, or the folder in the panel) is the folder with finished videos and GIFs, also those of timelapses, and with originals you have put there. Each one has a picture; click it and it plays right there, over and over, and the arrows go to the next one. Download them on any device, and rename or delete them in the **⋮** menu. A renamed file has its new name also when it is downloaded.
  - **The NVR makes videos and GIFs of recordings**, with `ffmpeg`, which is a part of the add-on and of the Docker image. You can close the app meanwhile. It works on one file at a time, with the lowest priority and on half of the processor cores at most, so recording always goes first. About 7 minutes of three Full HD cameras at 16× took 18 seconds on two threads of a desktop processor; a small board needs several times longer. `ffmpeg` runs only during that work.
  - **Your browser makes those of timelapses**, and also those of recordings when the NVR runs without `ffmpeg` or you may not control the cameras. Then it sends the file to the NVR. Keep the page open until it is done.
  - A small button at the bottom shows how far it is and opens the list, where you can stop it. More of them wait for each other.
  - Whoever may see all cameras in a file sees it. Storing one needs the right **Watch and control** for all of them; without it, or when the NVR cannot store it, the file is downloaded at once. Deleting needs **Control and delete**, or having made the file.
  - Nothing deletes them by itself. **Settings → Storage** shows how much space they take. All together can have 5 GB, and they do not count to the quota of the recordings.
- **Keep in the NVR**, in the same panel, saves the section as a locked clip instead of downloading it. It begins at the keyframe before the start, as nothing is encoded. A clip that lies in the section as a whole is just locked. Turn on **Move the original longer clips to the bin** to free their space. It needs the right to control the camera.

## Talking through a camera

Open one camera in **Live**, hold the microphone button (or the key `T`) and speak. The ring around the button grows with your voice, and when the microphone hears nothing for 3 seconds, the page says so. The camera is muted while you talk, so that it does not hear itself. Nothing is sent after you let go.

- go2rtc has to support two-way audio of the camera. The NVR finds such cameras by itself: those that offer it in their stream, and those with a second stream called `…_mic`, which is usual for Tapo cameras (`tapo://…`). Another stream can be chosen in the settings of the camera, under **Timelapse, recognition, talking, turning**.
- The browser allows the microphone only on pages with `https`.
- The sound goes by WebRTC straight from the browser to go2rtc. That works at home or over a VPN; from elsewhere port 8555 of go2rtc would have to be reachable.
- Users need at least the right **Watch and control**.

## Turning and controlling Tapo cameras

When Home Assistant has the integration [Tapo: Cameras Control](https://github.com/JurajNyiri/HomeAssistant-Tapo-Control), the live view of a camera that can turn shows arrows. Hold one to go on turning. The star holds the positions saved in the camera, saving the current one, and the size of a step. The circle with the arrows hides after a while, a tap on the picture brings it back. It can be dragged to another place, on a phone also below the picture; the device remembers it, and the menu of the star puts it back. The arrow keys work, too.

The **⋮** menu of the camera has its privacy mode, night vision, light and siren, as far as the camera has them. The siren asks first and stops after 30 seconds.

The page asks Home Assistant itself, with the rights of the user who is signed in, so the add-on needs no additional permission. None of this is available in Docker without Home Assistant. If the camera was not recognized by its name, choose it in its settings under **Timelapse, recognition, talking, turning**.

## Timelapse

The NVR takes a picture of every camera each hour and stores it in the folder `timelapse` next to the recordings. **Settings → Timelapse** changes this for all cameras to every 30 or 15 minutes, or never. A camera follows it unless it has its own choice in its settings, under **Timelapse, recognition, talking, turning**. One without recordings, which is only watched, takes pictures only with its own choice. **⋮ → Timelapse** at the top of Live and Playback, or of a camera, plays them. Everything can be combined:

The time of day, the days, the interval and the dark pictures are under **More options**.

| Choice | Options |
|---|---|
| Camera | One, or all of them side by side |
| Period | The last day, week, month, 3 months or year, everything, or your own dates |
| Time of day | Day and night, by day, at night, always the same hour, or your own hours |
| Days | Every day, working days, weekends, one day of the week, the first day of a month |
| Interval | All pictures, or one in 30 minutes, an hour or 3 hours |
| Speed | 1 to 50 pictures a second, once or repeated |
| Leave out dark pictures | On at first: pictures on which nothing can be seen are skipped, also when the timelapse is saved |

Always the same hour is calmer over a longer time. Pictures older than 30 days are three hours apart, so the closest one is taken.

- **Timelapse of clips** makes one of what was recorded, for example of birds at a feeder: choose it in **⋮** of Playback, or in the timelapse of a camera choose **Motion** instead of **Regular pictures**. The usual timelapse, with a picture every hour, stays as it is.
  - With recognition on, it can take only clips with animals, people or vehicles. Clips marked as false alarms are left out, and so are the seconds before and after the motion.
  - **More options** has the interval: one picture in 2, 5, 15 or 60 seconds, or one of each clip. They are keyframes, so they cannot be closer to each other than the camera sends them, usually 1 to 4 seconds.
  - The pictures have the resolution of the recordings, and nothing is stored. The NVR only picks them out of the clips, which costs it some reading from the disk. At most about 2000 are taken; with more clips the interval grows, or only some of the clips are used, and the window says so.
  - When saving, **Video straight from the clips** is ready at once and in full quality, without the date in the picture. It is offered when all hours and days are chosen. It also works for cameras with H.265 that your browser cannot play.
  - If the resolution of the camera changed in the chosen period, the clips with the one that has more pictures are used.
- **Fast timelapse**, at the bottom of the window, is for a storm, a sunset or building work: a picture every 5 seconds to 5 minutes, for 1 to 72 hours. It begins at once, or up to 30 days ahead when you choose **Begins → Later**. It ends by itself and goes on after a restart of the NVR. A camera has one at a time, and one that has not begun yet can be called off in the same window. While it runs, a badge on the live picture shows the number of pictures. Tap it to see the latest picture, the time left and the reason when pictures do not come. When it has been finished, the open page says so. **⋮ at the top → Finished timelapses** lists those of all cameras; tap one to play or save it, or delete it there. It is also in the menu **Period** of its camera. go2rtc starts `ffmpeg` for every picture, so a short interval is work for the computer that runs go2rtc. The pictures stay in the folder `timelapse` until you delete them. Starting one needs the right **Watch and control**, deleting it **Control and delete**.
- **Then and now**, also at the bottom, lays two pictures of a camera over each other. Choose two days and the time of day, and move the edge between them. When there is no picture of that moment, the closest one is taken.
- **Month in one picture**, next to it, makes a calendar with one picture of every day from the chosen time of day, or up to 2 hours from it. A tap on a day opens its recordings, the arrow at the top saves the calendar as a JPG.
- **The arrow at the top** saves the chosen pictures as a **video**, a **GIF** or just the picture on the screen, in three sizes, with or without the date. Your browser makes the file, so it is no load for the NVR, and videos and GIFs go to [Exports](#locking-and-exporting). You can close the timelapse meanwhile, but not the page. On a page without `https` a video takes as long as playing it.
- **Smooth transitions** under **More options**, or when saving, make the pictures melt into each other. From 25 pictures a second on there is nothing to smooth. A GIF gets several times larger with them.
- A GIF is much larger than a video, so its size is estimated first. It works everywhere, also in messages and e-mails.
- After 30 days one picture in 3 hours stays, after three years all are deleted. A year of one camera takes about 400 MB, with a picture every 15 minutes about 650 MB. This does not count to the quota of the recordings, and **Clear disk** does not delete it.
- Cameras that are only watched take no pictures unless you turn it on in their settings. No picture is taken while the disk is full.

## Card for a dashboard

**Live → ⋮ → Card for a dashboard** adds a card to Home Assistant, which administrators can do. It shows a live camera with its latest events; a tap opens the camera or the recording in the NVR. The picture is streamed only while the card is on the screen, and everybody sees only the cameras that they may see in the NVR.

It adds one entry to the resources of your dashboards, and the same dialog removes it. If your dashboards are managed in YAML mode, Home Assistant does not allow that.

## Recordings of Tapo cameras

Tapo cameras that record to their own SD card do not have to be recorded a second time. The integration [Tapo: Cameras Control](https://github.com/JurajNyiri/HomeAssistant-Tapo-Control) can copy their recordings to Home Assistant, and the NVR shows them in the same timeline as its own clips.

1. In the NVR open **Settings → Recordings of Tapo cameras → Create a folder** and create one for each camera, for example `/media/tapo_control/garden`. The integration accepts only a folder that already exists. Beware of the File editor: its `homeassistant/media` is a different folder, inside the configuration, which add-ons cannot see.
2. In Home Assistant open **Settings → Devices & services → Tapo: Cameras Control → Configure → Configure media** for the camera. Put the path into **Cold storage path** and set the number of hours to synchronize. The integration moves its existing files by itself.
3. Choose **Find folders** in the NVR and the go2rtc camera for each folder. Folders that are still empty are listed as well. The live view then comes from go2rtc and the recordings from the folder. A camera that was off, or that the NVR did not have yet, is turned on in the mode **Live view only**.

- The NVR never changes or deletes these files, and they do not count to its limits. How long they stay is set in the integration. Deleting and false alarms are therefore not available for them; downloading and export are.
- **Lock** such a recording to keep it for good. The NVR copies it to its own storage, and the copy stays when the integration deletes the original. Once unlocked, it is treated like any other clip of the NVR.
- New recordings appear within a minute after the integration has downloaded them, which can be some time after they were made.
- Rights of users apply to them like to any other recordings of the camera.
- Outside of Home Assistant, give the container read access to the folder and add its path by hand.

## When it records

**Settings → Recording and motion** is for all cameras. **Settings → Cameras → a camera** can have its own choice; 0 or an empty field there means the same as for all.

| Mode | When to choose it | What it costs |
| :--- | :--- | :--- |
| Motion by bitrate, verified by snapshot (`hybrid`, default) | For most cameras. Motion makes the compressed frames larger, and two pictures are compared before a clip begins. Zones and the size of motion work. | a snapshot by go2rtc when something seems to move |
| Motion by bitrate (`bitrate`) | For the least load, or many cameras on a weak computer. | one snapshot per clip, for its thumbnail |
| Motion by snapshots (`jpeg`) | For a camera with a constant bitrate, where the first two see nothing. | a snapshot every 2 seconds, all the time |
| Always (`continuous`) | When nothing may be missed. Needs the most space. | one snapshot per clip |
| Only manually (`off`) | Recording with the red button only. | one snapshot per clip |
| Live view only (only for one camera) | For a camera that you just look at, or one that records to its own card. | nothing while nobody watches |

When the snapshot does not come, `hybrid` rather records: a clip too many is better than a missing one.

| Setting | Default | What it does |
| :--- | :--- | :--- |
| Before motion | 6 s | How much from before the motion belongs to the clip. It is kept in memory |
| After motion | 25 s | The clip ends when nothing moves for this long. When something moves again within the time before motion, the same clip goes on. One in which nothing is recognized is [shortened](#recognition) |
| Longest clip | 300 s | A longer recording goes on in the next clip without a gap |
| Sound in recordings | on | Off leaves it out; the live view still has it |
| Bitrate threshold | 1.85× | How many times larger than usual the frames have to be. Lower is more sensitive |
| Smallest P-frame | 900 B | Smaller frames never count as motion |
| Frames above the threshold | 5 | How many in a row are motion |
| Snapshot interval | 2000 ms | How often pictures are compared in the mode `jpeg` |
| Brightness change | 15 | By how much of 255 a spot has to change to count |
| Changed area | 1 % | How much of the picture has to change |
| Change of light alone | does not record | The sun, a lamp or a camera that adapts to the dark, while nothing else changes. See [below](#tuning-motion-detection) |

The last eight are under **Fine tuning** and rarely need a change. Rather mark needless clips as false alarms, as described below. If the camera has a second, smaller stream in go2rtc, choose it as the **detection stream**: it saves work with snapshots and is used in the grid of the live view.

## Tuning motion detection

The easiest way: open the menu of a needless clip and mark it as a **false alarm** (`X` in Playback). When you have marked a few, choose **Settings → Cameras → ⋮ → Suggested settings**. The NVR compares them with the other clips of that camera and shows which size of motion, threshold or zone would have avoided them, and how many other clips it would have cost. With [recognition](#recognition) turned on, it also learns from clips in which nothing was recognized, once there are at least 20 of them and 20 others: it suggests a change that would avoid at least a fifth of them and lose at most one in twenty of the others. Somebody may have been missed in a few of the empty ones, so look at some of them first. Nothing changes until you apply it. Clips from versions before 2.0 contain no measurements.

To set it by hand, open **⋮ → State of the camera** and walk past the camera. The bar at **Motion** shows the current frame size, the mark the threshold.

- **Alarms without motion**: use `hybrid`, or raise the threshold (for example from 1.85 to 2.2) for that camera in the settings of the camera under **Fine tuning**.
- **Missed motion**: lower the threshold (for example to 1.5). If the bar does not move even when somebody walks by, the camera has a constant bitrate: switch it to VBR, or use `jpeg` for it.
- **Cats and other small animals**: set the smallest size of motion under **Settings → Cameras → Zones and size of motion**. A dashed box shows it in the picture. Close to the camera even a cat is large.
- **Only part of the picture matters**: draw detection zones in the same place.
- **The light changes**: when the sun comes out, a lamp turns on or the camera adapts to the dark, things get lighter or darker but keep their shape. The NVR compares the shapes in the changed part of the picture and starts no clip when they are the same. Somebody who walks through changes them, also when the light changes at the same time, and even a cat mostly does. A camera that turns its night vision on or off changes everything at once, so such a pair of pictures is not compared and the next one tells whether somebody is there. Turn **Change of light alone** on where headlights or a torch should start a clip. Something small that comes in the very moment the light changes may start the clip a little later.

Zones, the size and the check of light work in the `hybrid` and `jpeg` modes, which compare pictures.

## Recognition

**Settings → Recognition** marks clips that show a person, an animal or a vehicle. It is off by default, as it is the most demanding thing the NVR does.

- **What it looks at**: only pictures that the NVR has anyway, which are the thumbnails of clips and the timelapse. When the thumbnail shows nobody, for example only a door that moves, it looks at up to four other pictures that the check of motion compared during the clip, and stops at the first one that shows somebody well. The one that shows the most becomes the thumbnail. When nobody is in any of them, the place that changed the most is looked at once more from close up. It asks go2rtc for nothing and decodes no video, except a few pictures of clips from Tapo cameras, see below. Everything stays on your device.
- **What it costs**: about 0.2 s of one core of a Ryzen 5 7600 and 20 MB of memory for a picture in Full HD, less for a smaller one, and nothing in between. A clip that shows nobody costs up to five pictures and the closer look, which takes half as long. A weak computer may need a few seconds for one; when it takes more than half a second, only the thumbnail is looked at.
- **People, Animals, Vehicles**: choose what to look for. It tells that there is a person, not who. Things that are small, far away or half hidden are missed now and then, animals at night more often. A cat seen from behind may still be taken for a person; correct it as described below.
- **Vehicles** mark a clip only when they came, left or move. A parked one is shown with the live picture, with its colour and the time since when it stands there. It counts as gone after three pictures without it. Clips of Tapo cameras come late, so the time is corrected as soon as they arrive.
- **A vehicle behind a fence, a bush or a gate** may not be found at all, not even when you see its colour, as the model needs its shape. A camera that sees it freely helps, a lower limit does not.
- **Close and far**: the picture is looked at twice, large for what is far away and small for somebody right at the camera, which costs only a little more.
- **Every camera learns what it sees.** Where nearly everything small that moves is an animal, a doubtful small person is an animal as well, for example a cat from behind in a cellar. One that is seen clearly stays a person, and so does everybody at a camera that sees people of that size.
- **Doubtful things** get a second look from close up. What moved helps, too: a cat in the dark counts even when it is hard to recognize, if it is the thing that moved. When the whole picture changes, as after turning on a light, only what is clear counts. Something that stands still and only looks a little like a person, for example a chair with a towel, does not count when the motion was elsewhere. A vehicle counts at once only when it is seen clearly, a doubtful one only at a camera that has clearly seen one before. So a shelf in a cellar is no car.
- **The colour** needs a colour picture, by day or under a street lamp. In a black and white night picture the NVR keeps the last known one.
- **What is recognized is not a proof.** Use it to find a clip, not to rely on it: nobody recognized does not mean that nobody was there. The clip itself is recorded in any case.
- **Shorten empty clips** (on): a clip in which nothing is recognized keeps only 10 s after the last motion instead of the whole time set under **After motion**. Whether anything is there is known only at the end, so the file is written whole and then cut, which copies nothing.
- **Look inside of clips** (on): when none of the pictures taken during a clip shows anybody, up to four moments of its video are looked at: from one second before the motion to four seconds after it began. A camera is asked for a picture only every two seconds or so, and a cat is quicker. In a test with 36 clips without a mark somebody was found in 10 of them and nothing was made up, though two cats at the edge were taken for a person. Such a clip takes up to 2 s of one core. Clips of **Tapo cameras** need it most: these cameras start a clip some seconds before somebody comes, and the thumbnail that the integration stores is from the beginning. When it shows nobody, up to four pictures from inside of the clip are looked at, until one shows a person or an animal. In a test with 171 clips of three cameras 95 were marked with a person or an animal instead of 23. After an animal the search goes on, because somebody who bends down looks like one: a person of about that size takes its place, and a much smaller cat or dog stays marked. The picture that shows somebody becomes the thumbnail of the clip. A small copy of it is kept in the folder `tapo-thumbs` next to the recordings until the integration deletes the clip, as its folder is only read. One picture takes `ffmpeg` about 0.1 s, as it decodes a single whole picture, and the recognition 0.2 s, so 160 clips a day cost at most 3 minutes of one core. Only what is seen clearly counts, and nothing that the thumbnail shows as well. A computer that needs more than half a second for a picture leaves it out, and so does one without `ffmpeg`. The add-on and the Docker image have it.
- **Look more closely** (off) always goes through up to five pictures of a clip, also when the first one shows somebody. So it finds a cat next to a person as well.
- Each camera can turn it on or off for itself in **Settings → Cameras → a camera → Timelapse, recognition, talking, turning**.
- When you turn it on, it looks at the clips of the last day, too. A fast computer uses up to 70 % of one core for it and is done with 300 clips in about 2 minutes. A weak one, which needs over half a second for a picture, uses about a tenth of a core and takes its time. The same happens after an update that changes the recognition itself, which the changelog says; other updates and restarts do not repeat it. Clips of **Tapo cameras** are recognized from the pictures that the integration stores with them and from inside, as described above.
- **Vehicles by colour**: choose Vehicle in the filter of Playback or Events and the colours that were seen appear next to it.
- **Find similar** in the menu of a clip with an animal lists up to 60 clips with one that is as dark or as light compared with its surroundings, from all cameras you may see. In a test with a black and a tabby cat nine of ten were right, but two black cats cannot be told apart. It compares a few numbers and looks at no picture again, so it costs nothing. Clips from before version 2.40.0 are included only if they were not older than a day at the update.
- **A wrong mark** is corrected in the menu of a clip with **This is not a person** (an animal, a vehicle). It disappears also from the clips that show the same thing in the same place, and it does not come back. **Undo** takes it back.
- **An animal taken for a person**, or the other way round, is corrected with **This is an animal, not a person**. The clip gets the right mark, and so does the next one with the same thing in the same place.
- **A missing mark** is added in the same menu with **Add a missing mark**. It stays also after an update that looks at the clips again, and it can be taken back there. It says something about this clip only, the recognition learns nothing from it.
- **It learns by itself**, too. What looks exactly the same in four pictures and for two hours, for example a statue or a coat on a hook, is nobody. For this the NVR keeps an imprint of 8 x 8 shades of grey with each find, so it costs next to nothing.
- **Learned mistakes** in Settings → Recognition can be forgotten, all at once or one by one in **Statistics**, where each is shown with its picture. The clips then get their marks back.
- **Statistics** next to it show how many clips are marked and how many of the marks were wrong, for each of the last 14 days and for each camera, who corrected them, how often the NVR saw the same thing again and how many marks were missing and added by hand. A wrong mark counts only when it was corrected or learned, so nobody knows of mistakes that nobody told. It counts what is stored already, so it costs nothing.

**Settings → Notifications → Send a message only about** uses it for messages. While a clip is being recorded, up to four pictures are looked at until one shows what you chose.

The model is [YOLOX-Nano](https://github.com/Megvii-BaseDetection/YOLOX) by Megvii, under the Apache License 2.0.

## Load of the computer

The NVR copies streams as they come. It decodes video only for exports and for a few pictures of Tapo clips with recognition turned on. The bottom of **Settings** shows how much processor and memory it takes. That is the NVR alone, not go2rtc and not the whole computer. From the most demanding:

1. **Snapshots.** go2rtc starts `ffmpeg` for each one of an H.264 or H.265 camera. This load belongs to go2rtc. The mode `bitrate` needs next to none, a detection stream with a low resolution makes each one cheaper, and `jpeg` is the most expensive mode.
2. **A fast timelapse** with an interval of a few seconds, for the same reason.
3. **[Recognition](#recognition)**, off by default: one look at each clip, up to five with **Look more closely** and up to four more for messages about people.
4. **Watching from elsewhere** goes through the NVR and takes the data rate of the camera. At home the browser connects to go2rtc.

Each camera keeps the seconds before a motion in memory: 6 seconds of 4 Mbit/s are 3 MB.

## Disk space

### When the disk is running full

The quota limits only the recordings. If something else fills the disk, the NVR frees space by itself: it keeps 2 % of the disk free (at least 1 GB and at most 10 GB, on small disks 10 %).

- The oldest recordings are deleted first. Those from the last 24 hours and locked ones always stay.
- If that is not enough and only half of the reserve is left, no new recordings start until there is room again, so that Home Assistant can keep running.
- If deleting does not free any space, for example because the NAS moves files to a recycle bin, the NVR waits an hour before it tries again. Turn off the recycle bin for the recordings folder.

### How long it lasts

**Settings → Storage** estimates for how many days the space is enough, from the recordings of the last week, and lists what each camera takes. It needs at least one day of recordings.

### Bin

What a user deletes stays in the bin for 24 hours: **⋮ → Bin** in Events and Playback. There it can be brought back or deleted for good. The bin counts to the quota, but makes room before any other recording is deleted. It is the folder `recordings-bin` next to the recordings. What the limits delete does not go there.

### Clearing the disk

**Settings → Storage → Clear disk** deletes all recordings, or those of one camera, including cameras that you have removed. It shows how much that is and asks first, because these do not go to the bin and the bin is emptied, too. Locked recordings and other files on the disk stay. To delete only the oldest, lower the quota or the number of days: it applies as soon as you save.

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
- **Send a message only about** people, vehicles or animals, when [recognition](#recognition) is on.
- There is at most one message per camera within the pause, 5 minutes by default. Cameras can be left out.
- **Address of this NVR** is what a tap on the message opens. It has to work on the phone, also outside of your home if you need it there. While the clip is still being recorded, it shows the live picture.
- A server without support for attachments gets the text only. A message that could not be sent appears in the history.

## Backup of settings

**Settings → Backup of settings** saves cameras, zones, servers, limits, users, Tapo folders and notifications into one file, and takes them back from it, also on another device.

- Passwords, the token and the topic of ntfy are left out unless you ask for them. When you restore a file without them, those of the same servers and users stay.
- The folder for recordings and the password of the owner are never included, and neither are the recordings.
- A backup of a newer version cannot be restored in an older one.

## History

**Settings → History** shows when a camera was unreachable and for how long, missing snapshots, failed recordings, a full disk and deleted recordings. For everything that a user deleted or changed it shows who it was. The log of the add-on has the details.

## State of the camera

**⋮ → State of the camera**, for administrators, follows the picture from the camera to your device and says in one sentence where the problem is. It updates every 2 seconds while it is open.

- **Camera**: its streams in go2rtc with the codec, sound and data rate, and who is watching them. *NVR* is the recording, *NVR (snapshot)* a single picture that checks the motion, and a browser may come straight or through the NVR. "The camera sends none" at Sound means that the camera offers none to go2rtc; it may be turned off in the camera.
- **go2rtc**: whether it answers, how fast, and its version.
- **NVR**: when it records, what it receives, the last error and the size of motion.
- **This device**: whether the picture comes straight from go2rtc (WebRTC) or through the NVR, its size and how much was lost on the way. Only when opened from the live view.

go2rtc connects to a camera only when somebody needs it, so a camera that is not recorded may rest. Addresses and logins of cameras are never shown.

## When something does not work

| What you see | What to do |
| :--- | :--- |
| No picture or sound, or it stutters | **⋮ → State of the camera** says where the problem is, see [State of the camera](#state-of-the-camera). The NVR tries again by itself; **Settings → History** shows since when. |
| Somebody walked by and there is no clip | Open **⋮ → State of the camera**, walk past the camera and see [Tuning motion detection](#tuning-motion-detection). Check that the camera is not set to **Live view only**. |
| Too many needless clips | Mark a few as a **false alarm** and let the NVR suggest a setting, see [Tuning motion detection](#tuning-motion-detection). |
| No sound | The camera has to send sound to go2rtc as AAC, G.711 or PCM. Clips made without it stay silent. |
| The live picture is delayed or stutters | At home the browser needs port 8555 of go2rtc for the direct connection. Away from home try **Settings → Appearance → Save data**. |
| The microphone button is missing | go2rtc does not know a speaker of the camera, or the user has less than **Watch and control**. The NVR looks for speakers every 5 minutes, and a camera reports its speaker only while it is connected. |
| The arrows for turning are missing | Choose the camera in its settings under **Timelapse, recognition, talking, turning**. |
| A Tapo recording is missing | The integration downloads them one after another. Check in Home Assistant that the synchronization of the camera runs and that its entity for it is not disabled. |
| A Tapo camera makes many clips in which nobody is | The camera itself decides what it records. In the settings of its motion detection in the Tapo app lower the sensitivity, or choose an area without the road and trees. The camera then does not record what is outside of it. |
| The integration refuses the storage path | The folder has to exist: **Settings → Recordings of Tapo cameras → Create a folder**. |
| The card is not in the list of cards | Reload Home Assistant on that device, in the app by closing it completely. |
| Another user sees nothing | Allow them cameras in **Settings → Users**. |
| A clip shows a person and is not marked, or is marked wrongly | Correct a wrong mark or add a missing one in the menu of the clip. What can be missed is under [Recognition](#recognition). When it goes on, [Access for debugging](#access-for-debugging) shows what the model saw. |
| "No snapshots for motion detection" in the history | go2rtc did not make a picture in time. A few seconds now and then do no harm, as the NVR records then even without the check. When it lasts, open `http://<address of go2rtc>:1984/api/frame.jpeg?src=<stream>`; a detection stream with a lower resolution, or the mode `bitrate`, helps. |
| The disk is getting full although recordings are below the quota | Something else takes the space. In Home Assistant look at **Settings → System → Storage**; it is often backups or the database. |
| "Home Assistant does not let this page in" | The login of the page has ended. Open the panel again from the sidebar. |
| After an update the browser shows the old page | Reload it, in the app of Home Assistant by closing it completely. |

### Access for debugging

When something is recognized wrongly or a clip is missing, whoever looks for the reason needs the real data. **Access for debugging** lets **one computer of your network** read them for 7 days. It is off by default, and until you open it the addresses below do not exist.

1. In the NVR open **Settings → Access for debugging** and choose **Let a computer ask**. Three taps on the version at the bottom do the same. For 10 minutes a computer can now ask.
2. On that computer ask with a program that keeps cookies. It has to be the IP address of the NVR, not a name:
   ```
   curl -c nvr.txt -b nvr.txt http://<IP address of the NVR>:8090/debug/state
   ```
   The NVR refuses and answers with a code of 6 digits. A browser works, too.
3. The computer appears in Settings with a code. If it is the same one, choose **Allow for 7 days**.
4. The same command now returns the data:

| Address | What it returns |
| :--- | :--- |
| `/debug/state` | version, load, how each camera is doing and how it is set, what is known about its place, number and size of clips |
| `/debug/problems` | outages, errors and starts of the NVR |
| `/debug/clips?hours=48` | the clips of the last hours: time, size of motion and where, what was recognized |
| `/debug/clips/<id>/thumb.jpg` | the thumbnail of a clip |
| `/debug/mcp` | the same for an AI assistant, see below |

- It works also with `ingress_only` turned on and in Docker.
- It never returns whole videos, passwords, users or addresses of servers. Nothing can be deleted, set or controlled through it.
- Two switches in the same card, on for a computer that you allow, say what an assistant may do besides that: see **pictures from inside of clips** and **correct wrong marks**. You can change them at any time. A computer allowed before version 2.53.0 has both off.
- Only the computer that showed the code is let in: it has to come from the same address and with its cookie. Keep the file with the cookie to yourself.
- Text of errors is given without addresses.
- Requests from the internet, through a proxy or through the gateway of a container are refused.
- **Stop** ends it at once. The history shows who allowed and who ended it.
- The connection is not encrypted, so use it only in a network that you trust.

#### With an AI assistant (MCP)

The same access is a server of the [Model Context Protocol](https://modelcontextprotocol.io) with the transport *Streamable HTTP*. An assistant such as Claude can then find out by itself why a cat was taken for a person or why there is no clip.

1. Pair the computer on which the assistant runs as above. The first answer contains besides `code` also a `key`.
2. After you have allowed it, add the server to the assistant with that key. In Claude Code:
   ```
   claude mcp add --transport http nvr http://<IP address of the NVR>:8090/debug/mcp --header "Authorization: Bearer <key>"
   ```
3. Ask, for example: *Which clips of the last day show a person by mistake, and why?*

| Tool | What it does |
| :--- | :--- |
| `nvr_state` | how the NVR and its cameras are doing and how they are set |
| `camera_stream` | what go2rtc tells about the picture and sound of one camera and who takes them, without names and addresses |
| `list_problems` | outages, errors and starts |
| `list_clips` | clips by time, camera and what they show |
| `clip_pictures` | thumbnails of up to 5 clips with the marks made in them |
| `clip_files` | how the files of up to 5 clips are made: codec, size of the picture, keyframes, and how long the disk needs to read them |
| `playback` | how playing at 4× and faster, and any that had to wait, went in browsers since the start of the NVR: how long it waited and why, and the speed of the line. Pages tell it only while a computer is paired, and it is kept in memory only |
| `recognize_again` | everything the model sees in the thumbnails of up to 10 clips, with scores |
| `clip_frames` | pictures of one clip at up to 6 chosen seconds, and what the model sees in them. Needs ffmpeg, which is in the add-on and in the Docker image. Has a switch |
| `storage` | how much each camera takes and records a day, and for how many days there is room |
| `exports` | sizes of finished videos and GIFs, and why one failed. Without titles that you wrote |
| `false_alarms` | what clips marked as false alarms say about the settings of motion of a camera |
| `log` | the last lines of the log, up to 400, without addresses and names of users |
| `page_errors` | errors of the page in browsers. Pages tell them only while a computer is allowed, and they are kept in memory only |
| `learning` | the statistics of learning, with every learned mistake |
| `correct_mark` | says that a clip shows no person, animal or vehicle, like **This is not a person** in the menu of a clip, and what it is instead. Or that only the marked thing is wrong and the clip shows a person elsewhere. At most 30 times a day. Has a switch |
| `add_mark` | says that a clip does show a person, animal or vehicle that was missed, or takes back such a mark. Counts to the same 30 times a day and has the same switch |
| `undo_correction` | takes back a correction made with `correct_mark` |

All tools but the last three only read. Each change is in the history with the address of the computer, and in the app you can take back all of them in the settings of recognition. **The assistant gets pictures from your cameras**, and most assistants send what they read to the company that runs them, so allow it only when you agree with that. The key works only from the paired computer and ends after 7 days. **7 more days** in Settings → Access for debugging prolongs it before that, afterwards pair it again.

## Options of the add-on

The name, storage folder, motion mode, retention and quota can also be changed in the web UI. An option from this page is applied on the first start and then whenever you change it here, so it does not overwrite your settings from the web UI on every restart.

- **`server_name`** (`str`, default: `"NVR (go2rtc)"`):
  Name shown in the header and the browser tab. The name in the sidebar belongs to the add-on and stays.
- **`ingress_only`** (`bool`, default: `true`):
  The add-on has no login of its own, so by default port `8090` answers only to Home Assistant, where you are already signed in, and to programs on the same machine. Turn this off if you open the NVR directly at `http://<address>:8090`, for example on a wall tablet. Then everybody in your network can watch and delete recordings, regardless of the rights in **Settings → Users**.
- **`storage_path`** (`str`, default: `"/media/go2rtc-nvr"`):
  Folder where recordings and metadata are stored. To use a NAS mounted via Home Assistant (**Settings → System → Storage → Add network storage**), set `/media/<share_name>/go2rtc-nvr` or select it in the web UI under **Settings → Storage**.
- **`smb_url` / `smb_user` / `smb_password`** (optional):
  Direct CIFS/SMB mount inside the add-on container (e.g. `//192.168.1.50/nvr`). Recordings then go to the folder `go2rtc-nvr` in that share instead of `storage_path`; if it cannot be mounted, the log says so and the NVR records to `storage_path`. Leave `smb_url` empty if you prefer using Home Assistant's built-in Network Storage.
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

## Where things are stored

| Place | What is there |
| :--- | :--- |
| `<storage_path>/recordings/<camera_id>/<YYYY-MM-DD>/` | Clips as normal MP4 files, each with its thumbnail and a description |
| `<storage_path>/exports/` | Finished videos and GIFs, each with a description |
| `<storage_path>/recordings-bin/` | Deleted clips, for 24 hours |
| `<storage_path>/timelapse/` | Pictures of the timelapse, also of the fast ones |
| `<storage_path>/tapo-thumbs/` | Thumbnails of Tapo clips from inside of them, about 30 kB each |
| `<storage_path>/recordings-catalog.json.gz` | A copy of the descriptions of all clips for a quick start. It can be deleted at any time; the next start then takes longer and makes it again |
| `config.json` | All settings, with passwords. In Home Assistant in the data of the add-on, so its backup includes it; in Docker in `/config` |
| `certs/` next to it | Certificates from Let's Encrypt with their keys, only [outside of Home Assistant](https://github.com/kubonm/go2rtc-nvr#access-from-the-internet-with-https) |
| `history.json`, `recognized.json`, `seen.json` next to it | The history, what the recognition has learned, and what each user has already seen |

A **backup** of the add-on in Home Assistant holds the settings. Recordings are in `/media` or on the NAS, so whether they are included depends on what you choose there. Uninstalling the add-on leaves the recordings where they are.

## Notes for updates

### From 2.14

- **Recognition** of people, animals and vehicles is new and off. Nothing changes until you turn it on in **Settings → Recognition**.
- When it is on, an update that changes the recognition itself looks at the clips of the last day again. The marks of older clips stay as they were.

### From 2.0

- Users who are not administrators of Home Assistant can now get access, see **Users**. Until you allow it, nothing changes for them.

### From 1.9

- The add-on is now called **NVR (go2rtc)**. Settings, recordings and the address of the panel stay. A name that you have chosen yourself stays as well.
- In Playback `←` and `→` skip 10 seconds, `↑` and `↓` change the clip.
- Outside of Home Assistant the NVR now asks for a password, see `-no-login` in the [README](https://github.com/kubonm/go2rtc-nvr#run-without-docker).

### From 1.5

- 32-bit ARM (`armv7`) is no longer supported because Home Assistant dropped it.
- Old recordings stay where they are. Each gets a seek index inside its file when it is first played.
- Direct access to port `8090` is off by default, see `ingress_only`. The only exception is the [access for debugging](#access-for-debugging), when you allow it.

## Credits & Links

- Powered by **[AlexxIT/go2rtc](https://github.com/AlexxIT/go2rtc)** — all camera ingestion, streaming, and snapshot frames come directly from `go2rtc`.
- Port of the web UI: `8090`, see `ingress_only`.

---
made by [kjubounmedia](https://kjubounmedia.com/) & AI

# Changelog

All notable changes to **NVR (go2rtc)** are documented in this file.

## [2.61.0] - 2026-12-31
The number at Events is worth looking at, and fewer cats are taken for a person.

- **The number at Events** counts events, joined like in the list, and with recognition only those in which something was recognized. It counted every clip before: on a real NVR with five cameras 503 a day, 235 of them empty, so it said 99+ nearly always. Without recognition all events count. Of more than 300 new clips only the newest are counted, which a + after the number shows.
- **A cat at the edge of the picture** is taken for a person less often. The second look at a small person whom the edge cuts off sees more of the surroundings now. In a test with 253 real pictures it corrected 2 of 5 such cats, lost none of the people and found a hand that was missed before. It costs nothing more, as it takes the place of the narrower look, and applies to new clips.
- **Guide:** what to do when a Tapo camera makes many clips in which nobody is.

## [2.60.0] - 2026-12-31
All cameras are seen at once again.

- **Fixed: a hole in Live and Playback.** In some sizes of the window, above all when the browser zooms the page, the last camera of a row slipped into the next one: the pictures had different sizes, there was a gap next to them and the last ones were cut off. The width of the grid was rounded up by a part of a pixel. With five cameras it happened in 22 of 60 tested sizes and zooms, now in none.
- **More cameras fit into the window.** With the automatic layout on a computer the pictures get as small as 160 px instead of 300 px before the view has to be scrolled.

## [2.59.0] - 2026-12-31
Fewer clips without a mark, and a check of the whole app before the next public version.

- **The NVR looks into its own clips, too.** When none of the pictures taken during a clip shows anybody, up to four moments of its video are looked at. A camera is asked for a picture only every two seconds or so, and a cat is quicker. In a test with 36 clips without a mark somebody was found in 10 of them and nothing was made up, though two cats at the edge were taken for a person. Such a clip takes up to 2 s of one core once, when it ends. **Settings → Recognition → Look inside of clips** turns it off, together with the look into Tapo clips; a slow computer leaves it out.
- **Fixed: restoring a backup of an older version** turned off settings that did not exist when it was made, such as shorter empty clips. They keep their default now.
- **Checked: updating** from 2.5, 2.14 and 2.36 keeps cameras, zones, users, storage limits, locks and false alarms.
- **Safer pages.** The browser runs only scripts that came with the app, does not guess the type of a file and tells other sites no addresses from here.
- New screenshots in the README.

## [2.58.0] - 2026-12-31
Two improvements for clips of Tapo cameras, both found in the marks of a real NVR.

- **Somebody who bends down is no animal any more.** The search inside of a Tapo clip ended with the first find, and a person bent over looks like an animal. Now it goes on after an animal, and a person of about that size takes its place. A cat or a dog next to its owner stays marked, as it is much smaller. Of 7 clips of two days with such a mistake 6 are right in a test with the same pictures, and the one with real dogs stayed. Only clips with an animal need the additional pictures, at most three of about 0.3 s.
- **Thumbnails of Tapo clips show who came**, not the empty place some seconds before. The NVR keeps a small copy of the picture in which it found somebody, in its folder `tapo-thumbs`, and removes it when the integration deletes the clip. The folder of the integration is still only read. Marks and their corrections now belong to the picture that you see.
- After the update the clips of the last day are looked at again.

## [2.57.0] - 2026-12-30
Recognition finds much more, above all in clips of Tapo cameras. Everything was measured on real clips of five cameras, and what did not help was left out.

- **It looks inside of Tapo clips.** Their thumbnails are from before somebody comes, so most of these clips had no mark. When the thumbnail shows nobody, up to four pictures from inside are looked at until one shows a person or an animal. Of 171 clips 95 are marked with one now instead of 23. A picture costs about 0.3 s of one core, so 160 clips a day take at most 3 minutes. It needs `ffmpeg`, is left out on a slow computer and can be turned off in **Settings → Recognition**.
- **A closer look.** When nothing is found in a clip, the place that moved is looked at once more from close up. In 249 clips without a mark that was needed 20 times and found a cat in 5 of them, without a mistake.
- **A chair is no person.** Something that stands still and only looks a little like a person does not count any more when the motion was elsewhere.
- **The best picture is the thumbnail**, not the first one in which somebody is found. Who only peeks into the picture counts less.
- After the update the clips of the last day are looked at again.

## [2.56.0] - 2026-12-30
Fewer needless clips, and none of them longer than it has to be. Measured on real clips of two cameras.

- **Night vision is no motion.** A camera that turns its infrared light on or off changes the whole picture. The NVR recognizes that, because night pictures have no colour at all, and starts no clip. Whoever is there is seen in the next picture.
- **A cat while the light changes.** Until now a change that was nearly all light was left out as a whole. Now the light is taken out and what is left counts when it is one thing. Of cats drawn into 171 real changes of light 105 are found.
- **A smaller difference is enough.** **Brightness change** is 15 instead of 20. It finds cats in the shadow that were missed, and as light does not count any more, there are no more needless clips than before. A value that you chose yourself stays.
- **Motion that comes back soon continues the same clip.** One clip in seven began before the last one had ended and repeated its last seconds. Now there is one clip without a gap.
- **Shorter empty clips.** When nothing is recognized, a clip keeps only 10 s after the last motion. On the measured cameras it saves about 15 % of the disk. It can be turned off in **Settings → Recognition**.
- **Suggested settings** (before: suggestions from false alarms) learn also from clips in which nothing was recognized, so nobody has to mark false alarms first.

## [2.55.0] - 2026-12-30
- **Recognition misses less.** The thumbnail is the moment with the largest change, which may be only a door. When it shows nobody, the NVR now looks at up to four other pictures from the same clip, and the one that shows somebody becomes the thumbnail. It has these pictures anyway, so it asks go2rtc for nothing. In a test with 185 real clips from a hallway that had no mark, 62 showed somebody and other pictures found 42 of them, at the price of 2 wrong marks. In a cellar they found 40 more, mostly cats, and marked 8 clips wrongly, always for the same chair. What looks the same again and again it learns to leave out. A weak computer still looks only at the thumbnail.
- **A change of light alone starts no clip any more**, for example when the sun comes out, a lamp turns on or the camera adapts to the dark. The NVR compares shapes, which light does not change. Replayed on pictures from three days of two cameras, 109 of 391 clips without a mark would not have been recorded. Only one of them showed something, a small cat just below the limit for motion, and none of the 274 clips with a mark would have been lost. It is computed from the pictures that are compared anyway and takes a few hundredths of a millisecond. Where headlights or a torch matter, turn on **Change of light alone** in **Settings → Recording and motion** or for one camera. It works in the modes that compare pictures.
- **Add a missing mark** in the menu of a clip, when a person, an animal or a vehicle was missed. The statistics count these as well.
- **Learned mistakes with a picture** in **Statistics**: what was mistaken for what, when, who corrected it and how often it was seen again. Each can be forgotten on its own.
- **The access for debugging** can be prolonged by 7 more days with a button, without pairing again. An assistant that may correct marks can also add a missing one, within the same 30 changes a day.

## [2.54.0] - 2026-12-30
- **Statistics of learning** in **Settings → Recognition**: how many clips are marked, how many of the marks were wrong, for each of the last 14 days and for each camera. It also tells who corrected them, what the NVR learned by itself and how often it saw the same thing again. It only counts what is stored already and looks at no picture.
- **Say what it is instead.** The menu of a clip now offers also **This is an animal, not a person** and the other way round. The clip gets the right mark instead of none, and so does the next one that shows the same.
- **The access for debugging** has these statistics too, as the tool `learning`. An assistant can say what a wrong mark is instead, or that the clip shows a person elsewhere, so that it stays marked. Its corrections can be taken back also after a restart.

## [2.53.0] - 2026-12-30
The access for debugging, which stays off until an administrator allows a computer, helps to find more.

- **Pictures from inside of a clip.** An assistant connected over MCP sees also other moments than the thumbnail, and what the model recognizes in them. It explains why somebody was missed.
- **An assistant can correct wrong marks**, such as a chair taken for a person: only to say that something is not there, at most 30 times a day. Each correction is in the history and can be taken back. It cannot delete, set or control anything.
- Both are on for a computer that you allow from now on, and each has a switch in **Settings → Access for debugging**. A computer allowed before only reads until you turn them on.
- **Also over MCP**: storage and for how many days there is room, exports and why one failed, the log of the NVR, what the false alarms say about the settings of motion, errors of the page in browsers, and a playback that had to wait at any speed.
- The log is given without addresses and names of users. Pages report errors only while a computer is allowed, and it stays in memory.

## [2.52.0] - 2026-12-30
For the NVR in Docker or on its own. In Home Assistant nothing changes: it signs its users in and has its own https.

- **https with a certificate from Let's Encrypt.** Set `NVR_DOMAIN` and forward port 443, and the NVR gets the certificate and renews it by itself, without any other program. Another authority with ACME works, too.
- **https with your own certificate**: `NVR_TLS_CERT` and `NVR_TLS_KEY`. Renewed files are used without a restart.
- **Codes from the phone** as a second step of the sign-in, with any authenticator app. Each user turns them on in **Settings → Your account**. Each code works once, and guessing is slowed down for the whole account.
- **Settings → Your account** shows until when the certificate is valid, or why it does not work. A problem with it never stops the recording.
- The first password cannot be chosen over https, where a stranger could be faster. The access for debugging does not exist there at all.
- **Fixed: the Docker image had no `ffmpeg`**, although 2.47.0 said so. Videos and GIFs of recordings were made by the browser instead of the NVR. The image is larger now and stands on Alpine Linux. The add-on had it all the time.

## [2.51.0] - 2026-12-30
- **Joined videos have sound.** At 0.5× to 2× you can hear all cameras together or the one you choose, in the right place also where time without a recording is left out. The pitch stays the same.
- **Slow motion and normal speed in exports**: 0.25×, 0.5×, 1× and 2×, beside 4× to 64×. The player can do 0.25×, too.
- **Cut-out**: export only a part of the picture of a camera, enlarged up to 8×.
- **Covering**: draw rectangles over a face, a number plate or a window of a neighbour. Only a few large squares are left in the file, and the recording does not change.
- A video of one camera can be made in its full resolution when there are more cameras. Until now it was at most 640 pixels wide then.
- A video that would be longer than an hour is refused before anything begins.

## [2.50.0] - 2026-12-30
- **Search for everything**: the magnifier at the top, `/` or `Ctrl K`. It finds cameras, days, times and what was seen, also together ("person yesterday", "garden 14:30"), and exports, settings and topics of the guide. The page searches what it knows already, so the NVR has no work with it.
- **Search in Settings**: a field above the cards shows only those with a match and marks the line.
- **Right click** on a camera, a clip, an event, the picture of a recording, the timeline, an export or a row of the settings opens its menu.
- **Cameras fill the window without holes.** With an odd number of them the first ones get larger, or the last row is in the middle.
- **The panel next to the cameras hides with one click** on the small arrow, and comes back with another one. When it is made wider, the pictures of the clips grow, too.
- **The timeline shows the picture of exactly that moment** under the mouse. Until now it was always the same picture of the whole clip.
- **The section for an export can be moved as a whole**: drag its middle.
- **One tap stores a clip in Exports**, or all clips of an event: **To Exports** in the menu of Events, of the player and of the lists.
- **Settings → Storage** shows how much space the exports take and opens them.
- When go2rtc does not answer, one message says so instead of two in every camera.
- The latest recordings in Live say how long ago they were.
- On a phone, the marks of an event with several of them are no longer cut off.

## [2.49.0] - 2026-12-30
- **Originals can be stored in Exports, too.** Beside Download there is now **To Exports**: the NVR puts the chosen section of each camera in the folder, without any loss of quality, to be played there or downloaded later.
- **Exports can be renamed** in their **⋮** menu. The file gets the new name also when it is downloaded.
- The space around the cameras has the colour of the cards of your Home Assistant theme instead of a fixed grey.
- The controls over the picture are easier to read where nothing dark is behind them.

## [2.48.0] - 2026-12-30
- **Exports play right in the NVR.** The folder now shows a picture and the length of each video and GIF. Click one and it plays in a window, over and over, and the arrows go to the next one. The message about a finished export offers to play it, too.
- The pictures cost next to nothing: the browser loads only the beginning of a video, and of a GIF the NVR sends one small photo instead of the whole file.
- **The panel next to the cameras can be resized** in Live and in Playback: drag its edge. A wider one shows the clips in more columns and makes the cameras smaller, a double click makes it automatic again. Each device remembers its own width.
- The space around the cameras is dark grey instead of black, so that they stand out from it. The full screen stays black.

## [2.47.0] - 2026-12-30
- **The NVR makes sped-up videos and GIFs of recordings**, not the browser. A phone needed minutes for it; the NVR made a comparable one, about 7 minutes of three Full HD cameras at 16×, in 18 seconds on two threads. You can close the app meanwhile, and any device shows how far it is. It works with the lowest priority on half of the cores at most, one file at a time, so recording is not disturbed. H.265 clips that a browser cannot play work, too.
- The add-on and the Docker image now contain `ffmpeg`, so they are larger. It runs only while such a file is made. Recording and playback still encode nothing. Without `ffmpeg` the browser makes the files as before.
- **Animations in the whole app**: changing tabs, windows, menus, messages, parts of the settings, the panel of the export and zooming the timeline. They are short and cost next to nothing. **Settings → Appearance → Animations** turns them off, and so does reduced motion of the device.
- **Fixed: a finished video or GIF of a timelapse could not be stored in Exports** behind a proxy that refuses larger requests ("HTTP 413"). The file now goes on in smaller parts.
- Fixed: choices in the panel of the export were cut off on some phones.

## [2.46.0] - 2026-12-30
- **Export right on the timeline**, like in an editor of videos. The section has a frame with two handles; drag them and the player shows the picture at that place. The settings are beside the timeline instead of a window over it, and a click on a camera adds it or takes it away. Everything stays set after an export, and the last section comes back when you open it again.
- **New folder Exports** in the menu of Playback. Finished videos and GIFs, also those of timelapses, wait there for you on every device. The browser makes the file and sends it to the NVR in small parts, so the NVR has almost no work with it. Users see only files whose cameras they all may see.
- **Videos and GIFs are made in the background.** You can close the panel, watch other recordings and start more of them. A small button shows how far they are and opens the list. Until now a window that was closed stopped the work.
- **Fixed: on a computer, cameras could not be reached** when their buttons did not fit in one row. They now go on in another row.
- **Fixed: starting a sped-up video closed its settings**, so everything had to be set again.

## [2.45.0] - 2026-12-30
- **Choose several cameras in Playback.** The button **Choose cameras** is now right beside them: tap cameras to add them or take them away. **Export** next to it goes on with just these. Until now this was hidden in a menu.
- **A GIF or a sped-up video of any section**, 4× to 64× as fast, in **Export from – to**. Several cameras are side by side, below each other or in a grid. A preview shows the result, and two cameras chosen in it change places. The layout and order are remembered.
- **Download all** gets the files of all chosen cameras with one click.
- The export of several cameras begins with the section that covers the current clips of all of them, not only of the first one.
- Timelapses and recordings are now saved by the same code. Nothing changes in the window of the timelapse.

## [2.44.0] - 2026-12-30
- **Fixed: at 16× a camera could stand still and then run off.** Whole clips of several cameras were too much for the decoder of the computer, mostly those with 25 pictures a second. The browser says so only after seconds, and until then the time of the clip goes on without a picture. Now the player looks at the pictures themselves, and gives the decoder less to do after 0.3 seconds. The worst of several tests with five cameras at 16× on three processor cores:

  | | Before | Now |
  | :--- | :--- | :--- |
  | Longest time without a new picture | 2.3 s | 0.9 s |
  | A camera was off from the others by up to | 35 s of the recording | 9 s |
- **One camera that cannot be decoded no longer stops the others.** It changes to its keyframes at once, right where the others are.
- A camera that stays behind is brought back sooner. At 16× no browser can play faster to catch up, so it was off by up to 24 seconds of the recording before.
- What the computer can do is remembered for 7 days instead of 6 hours, so it is not tried again every day.
- The clock goes slower for a moment instead of standing still when the cameras are not in step.
- Access for debugging also tells how long a picture stood still.

## [2.43.0] - 2026-12-29
- **16× is smooth again where that is possible.** The player finds out how much the line and the device can manage, and plays every picture of as many cameras as it can, beginning with those that need the least. In a test with two cameras of 15 pictures a second one of them showed 29 instead of 2 pictures a second, without waiting any longer. The second one follows after 8 seconds, once it is certain that the device can do that.
- **The change between keyframes is much less visible.** Two pictures lay over each other nearly all the time, so whoever moved was seen twice. Now the old one is gone after a tenth of a second at most: in a test 24 instead of 81 % of the time.
- The browser remembers for the next time what a camera sends and what the device can do.
- **Fixed:** a line was sometimes taken for much faster than it is when a clip came out of the memory of the browser.

## [2.42.0] - 2026-12-29
- **16× with several cameras starts at once and does not stop.** What is needed first is loaded first, and nothing is loaded twice. Until now clips for later took the line from those that should play right away. In a test with five cameras at the same time:

  | Line | Until all cameras play: before | now | Standing still in 10 s: before | now |
  | :--- | :--- | :--- | :--- | :--- |
  | 25 Mbit/s | 4.8 s | 0.6 s | 0.9 s | 0 s |
  | 60 Mbit/s | 0.2 s | 0.2 s | 3.4 s | 0 s |
  | 134 Mbit/s that fails for 1 s out of 7 | 0.1 s | 0.1 s | 1.1 s | 0.3 s |
- **One camera that is late no longer stops the others.** It keeps its last picture for a moment and goes on where the others are.
- **A slow line gets fewer pictures instead of waiting**, and more again as soon as enough is loaded ahead. Five cameras at 16× now play over 12 Mbit/s, though not without stops. Before, they did not start at all.
- Playing that begins in the middle of a clip no longer loads what was before.
- Less data: at a high speed 25 instead of 45 seconds are loaded ahead.

## [2.41.0] - 2026-12-29
- The filter **Animal** no longer offers cats, dogs and birds, which came with 2.40.0. The model takes a cat for a dog too often, above all in the dark. **Find similar** stays.

## [2.40.0] - 2026-12-29
- **Find similar** in the menu of a clip with an animal shows other clips in which one that looks alike was seen, mostly the same cat, also at other cameras. It compares how dark the animal is with what is around it, which costs nothing. In a test with 38 clips of a black and a tabby cat nine of ten were right. It is not offered for people, whose clothes and light change too much for that.
- The filter **Animal** opens and offers cats, dogs and birds where they could be told apart. It is an estimate, and what is not sure stays only under Animal. A timelapse of clips can use it, too.
- An arrow at a filter shows that there is more inside, for example the colours of vehicles.
- After the update the clips of the last day are looked at once more, on a fast computer in a few minutes.

## [2.39.0] - 2026-12-29
- **At 16× the pictures melt into each other**, like in a timelapse. Only keyframes are played at that speed, a few a second, and instead of jumping from one to the next the old picture fades into the new one. Whole clips, which 2.38.0 tried to play, were too much for some lines and computers.
  - In a test over a line with 30 Mbit/s a camera played without a single wait after the start, and four cameras together did so with 100 Mbit/s.
  - The graphics card does the fading, so it is no load for the computer.
- 8× plays whole clips where the line and the computer can keep up, and melting keyframes elsewhere.
- **Access for debugging has two new tools**: `playback` tells how playing at a high speed went and why it waited, `clip_files` how the files of clips are made and how fast the disk reads them. Pages send the numbers only while a computer is paired.

## [2.38.0] - 2026-12-29
- **16× is smooth again, and still does not wait.** Version 2.37.0 played only a few pictures a second at that speed. Now a clip begins with these at once, and changes to the whole one as soon as it has come, usually within a second. The next clips are loaded as a whole ahead of time, so they are smooth from the beginning.
  - In a test with a clip like those of Tapo cameras, over a line with 300 Mbit/s and a delay of 40 ms, about 70 pictures a second were shown and the longest wait for a clip was 0.08 seconds.
  - A connection or a computer that cannot keep up with whole clips gets keyframes only, which the player finds out by itself. While saving mobile data it is always so.
  - The same is true for 8×.

## [2.37.0] - 2026-12-29
- **16× plays without waiting**, also over a VPN, with Tapo clips and with several cameras. In a test over a line with 300 Mbit/s and a delay of 40 ms, a clip that was not loaded yet did not get through within 9 seconds; now its picture is there within 0.2 seconds and it plays to the end. Four cameras together waited 55 % of the time, now they do not wait.
  - Only keyframes are played at 16×, and at 8× with several cameras. The picture changes a few times a second instead of being smooth. Pausing or a lower speed brings back every frame at the same moment.
  - The NVR sends them in one go. Until now the player asked for a clip in pieces of 1 MB, each of which had to travel to the NVR and back.
  - Less work for the browser and less data. Nothing is encoded, and the files stay as they are.
- A clip that is opened at a high speed no longer loads its slow version first.

## [2.36.0] - 2026-12-29
- **Timelapse of clips**: **Playback → ⋮ → Timelapse of clips** plays what was recorded on motion as a timelapse, for example a day of birds on a balcony. It can also take only clips with animals, people or vehicles, one picture in 2 to 60 seconds or one of each clip, and be saved like any other timelapse. The usual one, with a picture every hour, stays as it is.
  - The NVR only picks keyframes out of the clips. Nothing is decoded, encoded or stored, and the pictures have the full quality of the recordings.
  - **Video straight from the clips** is a new format for saving it: ready at once, also for cameras with H.265 that the browser cannot play.
- **Changing the camera in Playback plays its latest recording.** Until now the moment stayed, and most of the time the other camera had nothing recorded then. **All** cameras together, and choosing a section to export, keep the moment.

## [2.35.0] - 2026-12-29
- **One camera does not hold up the others any more** when several play together. A video that is over sooner than its clip says, as Tapo cameras save them, was asked for its end again and again, and all cameras waited each time. It now stays at its last picture while the others go on, and the clock follows one that still plays.
- **A camera that is behind catches up by playing a little faster.** Until now it jumped, which made it load anew and fall behind once more.
- The next clips of all cameras are loaded ahead even while one of them waits for the network.
- **Less work for phones**: the next clip of a camera waits in memory and is opened just 5 seconds before it is needed, so fewer videos are open at once.
- **Colours of cameras in one place**: **Settings → Cameras → Colours of cameras**. Any colour can be chosen, not only the seven offered ones.

## [2.34.0] - 2026-12-29
Playback of recordings one after another, for all cameras and Tapo clips, too.

- **The change from clip to clip cannot be seen any more** when one camera plays. The next clip begins to play behind the current one just before that ends, and takes its place with the first picture ready. Until now the picture stood still for about 150 ms.
- **The next clip is loaded as a whole ahead of time at every speed**, not only from 4× on, up to 45 seconds of watching. It comes in pieces that give way to what plays now. A connection that stops for a moment, for example a VPN, is then not seen.
- **Clips open faster over a slow connection**, about 0.3 instead of 0.5 seconds with a delay of 80 ms. The NVR sends the index of a clip first, wherever it lies in the file. Files on the disk stay as they are, and nothing is encoded.
- **Fewer stops at 16×**: in a test the longest was 0.2 instead of 0.9 seconds.
- Clips that overlap, which Tapo cameras sometimes save, change at the right moment.

## [2.33.0] - 2026-12-29
The documentation was compared with what the app does.

- **New in the documentation**: when the NVR records, with all modes, settings and their defaults; what loads the computer and what to do about it; where everything is stored and what a backup holds; notes for the update from 2.14.
- **More answers when something does not work**, also in the guide of the app: wrong marks, missing snapshots in the history, and a disk that gets full although the recordings are small.
- Names of menus and settings that had changed are correct again, and the contents list all sections.
- New screenshots.

## [2.32.0] - 2026-12-29
- **Older clips are recognized about seven times faster on a fast computer**, with up to 70 % of one core instead of 10 %: some 300 clips in 2 minutes. It happens only when recognition is turned on or when an update changes the recognition itself. A weak computer, which needs over half a second for a picture, still uses only a tenth of a core.

## [2.31.0] - 2026-12-29
- **State of the camera reads the sound of go2rtc 1.11 properly.** That version writes the sample rate in another way, so the NVR threw away what it told about every track with sound. The window now shows its codec, profile and sample rate again. Recordings always had their sound.
- G.722 and PCM have readable names there, too.

## [2.30.0] - 2026-12-29
Three things that were wrong on a real installation.

- **A parked vehicle no longer marks clip after clip.** A picture for the timelapse could come in between while older clips were being recognized, for example after an update. From then on every clip showed the parked vehicle as a new one, and the time since when it stands there was wrong. On a real day with 116 clips it marked 38 of them, now the 2 in which a vehicle came.
- **Since when a vehicle stands there** is more exact with Tapo cameras. Their clips come late, and now they still correct the time.
- **State of the camera tells the truth about sound.** It said that a camera sends none when the sound came from a second source of the stream, or when nobody was taking it.
- **It tells who takes the stream**: a snapshot for the NVR and a browser that watches through the NVR are no longer both called NVR.
- The word *null* at the end of that window is gone.
- The access for debugging has one more tool, `camera_stream`, with what go2rtc tells about the streams of a camera.

## [2.29.0] - 2026-12-29
Recognition was compared with 2.28.0 on 559 clips of three days from two cameras. Two of those days were not used for tuning.

- **People right at the camera are found.** The model sees somebody who fills most of the picture much better in a small one, so it looks at that, too: 19 more clips with a person, and one that it no longer finds.
- **30 more clips with an animal**, mostly cats that sleep in the dark or are only half in the picture.
- **A cat seen from behind is a person less often** (8 clips). Where a camera nearly always sees animals of that size, a doubtful small person is an animal as well. What the model is certain about stays a person.
- **The hair of somebody seen from above** is no longer an animal, and a chair of which the model sees more or less each time is learnt sooner.
- One look takes about a tenth longer, some 30 ms of one core for each clip.
- After the update the clips of the last day are looked at again, slowly and with about a tenth of a core.

## [2.28.0] - 2026-12-29
Recognition was checked with the clips of a real day.

- **Many more animals are recognized in the dark**: 29 instead of 17 of the 46 clips with a cat in that day. What the model only suspects now counts when it is the thing that moved. It costs nothing more, as the NVR knows the place of the motion anyway.
- **Somebody who bends down close to the camera** is no longer taken for an animal.
- **A chair that looks like a person** does not count when only the light changed.
- **Access for debugging** is a normal card in Settings with the button **Let a computer ask**. Three taps on the version still work, a tooltip says so and each tap tells how many are left.
- After the update the clips of the last day are looked at again, slowly and with about a tenth of a core.

## [2.27.0] - 2026-12-29
Everything was measured and made lighter, for weak computers and for phones.

- **The app opens almost twice as fast.** A phone asks for one file instead of 63 when it opens the app again, and what it needs from the NVR is on the way before the scripts start. Behind a connection with a delay of 80 ms this took 1.1 s instead of 2 s.
- **Playing costs a phone much less**: the page around the video did nine times less work in the measurement, because the timeline is redrawn only when something on it moves.
- **A quick start with a large archive.** The NVR remembers the descriptions of clips in one file, so a start reads only the days that have changed instead of opening every clip. With 20 000 clips it took 2 s instead of 5 s on a fast disk; on a memory card or a network share the difference is larger.
- **Less memory**: with eight cameras 57 MB instead of 78 MB.
- **An open page is quiet.** It got the state of every camera each second, now only when something changes.
- Small buttons over the timeline and the link to the state of a camera are easier to hit with a finger. A white vehicle can be seen in the light theme, and the lists on a wide screen have rounded rows.
- **Fixed:** on a slow phone, closing a window could also close the one under it, or leave the app.
- A damaged stream or file can no longer make the NVR ask for much memory at once. The part that reads them was tested with thousands of damaged ones, and new tests cover servers, moving of the storage, fast timelapses and events.

## [2.26.0] - 2026-12-29
- **The access for debugging is an MCP server**, so an AI assistant such as Claude can look for the reason of a mistake itself. It has five tools and all of them only read: the state of the NVR and its cameras, outages and errors, the list of clips, their thumbnails, and what the model sees when it looks at a thumbnail once more, with scores. The pairing, the limit of 7 days and everything else that protects it stay the same, and it stays off by default. See *Access for debugging* in the documentation.
- `/debug/state` also tells how the cameras are doing, the load and the memory, and `/debug/problems` lists outages and errors. Addresses and names of users are left out.

## [2.25.0] - 2026-12-29
- **Cats are taken for people less often.** What may be both is decided by its size, a second look from close up is now given to every small person, and somebody who bends down over the whole picture is no longer an animal. A chair that always looks like a person counts only when something moved there. The clips of the last day are looked at once more, slowly in the background.
- **The arrows for single frames work on every phone**: where the browser does not report frames of a paused video, they did nothing or moved the wrong way. They also show the exact time now, as neighbouring frames often look the same.
- **Access for debugging**, off by default and hidden until you tap the version at the bottom of Settings three times: when something is recognized wrongly, an administrator can let one computer of the own network read the list of clips, the thumbnails and what was recognized for 7 days. The computer is paired with a code. It sees no video, passwords or users and changes nothing.
- **The colour of a camera is a very light background** everywhere: in the lists, in Events, on the timeline and under the name in the picture. The dots are gone.
- **Fixed:** the guide of the first start could not be finished, and **Find cameras** in an empty Live view did nothing (since 2.9.1).
- **Fixed:** a clip whose description was damaged, for example by a power cut, was lost for the NVR. It is now recovered from the video.
- **Fixed:** messages about changes told every user of the page in which part of the picture of a clip something was found, also of cameras that they may not see.
- **Less load while playing**: the clock and the timeline are redrawn at most 20 times a second.
- The whole code was gone through: settings are written the same safe way everywhere, repeated parts are shared and large ones divided. New tests find a function that is used but not loaded, and a request of the page that the server does not know.

## [2.24.0] - 2026-12-29
- **The evening does not disappear at midnight**: Recordings show the last 24 hours in the list and on the timeline instead of an empty new day. Older days are shown whole, as before.
- **Fixed:** when loading the history again failed, for example right after coming back to the app, a day that was just being loaded stayed empty until the page was opened anew.

## [2.23.0] - 2026-12-28
- **Fixed:** playback stopped and the history was loaded from the beginning again and again, every minute while recognition was looking at older clips and after each return to the app. Now everything stays where it is and only what is different changes, also in Events.
- **Fixed:** the card History and the last line of Settings were exchanged under the finger while the numbers were changing.
- **The buttons of the cameras are tinted** softly with their colour instead of having a dot.

## [2.22.0] - 2026-12-28
- **Recognition is wrong much less often**, above all it does not take a person or a shelf for a vehicle. In 216 test pictures made of real scenes it made 2 mistakes instead of 13 and found nearly as much as before (71 instead of 75 of 108).
- **A second look**: what it is not sure about it looks at once more from close up. That adds about a third to the time of a picture on average, and nothing when everything is clear.
- **Vehicles only where they are expected**: a camera that has never clearly seen one does not believe a doubtful one. What is much taller than wide is no vehicle.
- After this update the clips of the last day are looked at once more, slowly in the background, so wrong marks disappear.

## [2.21.0] - 2026-12-28
- **Vehicles by colour**: choose Vehicle in Playback or Events and the colours that were seen appear next to it.
- **This is not a person** (or an animal, a vehicle) in the menu of a clip corrects a wrong mark with one tap, also in all clips that show the same thing in the same place. It is not marked again, and the tap can be taken back.
- **It learns by itself**: what looks exactly the same in four pictures and for two hours is nobody, because people and animals move at least a little. Clips marked because of it are corrected, too.
- This costs next to nothing: with every find the NVR keeps an imprint of 8 x 8 shades of grey and compares only these. No picture is looked at twice.
- **Settings → Recognition** tells how many mistakes it has learned and can forget them.
- After this update the clips of the last day are looked at once more, slowly in the background, to get their imprints.

## [2.20.0] - 2026-12-28
- **The numbers in Settings are live.** The processor, memory, clips, disk and what recognition does change every 3 seconds, the history every 15 seconds. Until now the last line changed once in 30 seconds and the rest only after the page was opened again.

## [2.19.0] - 2026-12-28
- **Recognition takes its time with older clips.** After an update or after it is turned on it looks at the clips of the last day. That took a whole core for minutes, now it takes about a tenth of one and lasts longer. The last line of Settings tells how many clips are left.
- **Fixed:** new clips of Tapo cameras did not appear until it had finished.

## [2.18.0] - 2026-12-28
- **Settings show how much of the processor the NVR takes**, at the very bottom: now and on average since its start, as a part of one core. It counts only the NVR, not the rest of the computer.
- **Fixed:** after a return to the app only `401: Unauthorized` was sometimes left of it. Home Assistant lets a page in for 15 minutes and after that has to do so again. The NVR now waits for it, stays where it was and loads what was refused, including pictures and the recording that plays.

## [2.17.0] - 2026-12-28
- **The timeline has the colours of the cameras.** Until now all bars were orange. Manual and continuous recordings stay red and blue.
- **Live has the colours too**: on the buttons of the cameras, at their names and in the list of recordings.
- **What a clip shows is an icon** instead of an orange dot: a person, a vehicle in its colour, an animal or motion.
- **Recognition sees much more.** It looks at a finer picture when there is one, so a person far away in a garden is found (83 % instead of 10 %) and empty places are mistaken for a person less often. A picture of a camera in Full HD now takes about 0.2 s of one core instead of 0.1 s.
- Things that are less sure count when something moved there. What looks like a person in every picture, for example a coat on a hook, does not.
- Clips of the last day are looked at also for cameras that the NVR records itself, not only for Tapo cameras. After this update it looks at all of them again.
- **Fixed:** the colour of a vehicle was missing at night although the camera sees colours under a street lamp.

## [2.16.0] - 2026-12-28
- **Recognition of people, animals and vehicles** (*Settings → Recognition*, off by default). The NVR looks at the thumbnail that every clip has anyway and marks the clip. *Playback* and *Events* get a filter for each. It is a small model inside the NVR, without a library, a graphics card or the internet. A picture takes about 0.1 s of one core of a Ryzen 5 7600 and 10 MB of memory for that moment, nothing between the clips. The add-on is 4 MB larger.
- **The colour of a vehicle**, as far as the camera sees colours. At night the one seen by day stays.
- **A parked vehicle** marks no clips. It is shown with the live picture, with the time since when it stands there. The pictures of the timelapse keep it up to date.
- **Messages only about people**, vehicles or animals (*Settings → Notifications*).
- **Look more closely**, off by default, goes through up to five pictures of a clip instead of one.
- Every camera can have its own choice in its settings. Clips of Tapo cameras are recognized too, from the pictures that the integration stores with them.
- **Explanations** are now below every setting of recording and cameras.

## [2.15.0] - 2026-12-28
- **A click on an event opens just its camera** in *Playback*. Until now all cameras stayed if they had been shown before. An event of several cameras shows those that took part in it.
- **The button *Latest*** at the top of *Playback* is there only when it leads somewhere. It hides at the latest recording. When clips come while the page is open, it says how many, for example *New: 3*, and plays them from the first one.
- **Recordings of Tapo cameras are motion**: they have the colour of motion on the timeline and are found with the filter *Motion*. The separate filter *Tapo* is gone.
- **The colours of cameras** no longer look like the colours of the recordings next to them. A colour that you have chosen yourself stays.
- **Fixed:** in the app of Home Assistant on Android, a camera without a recording showed a large grey play symbol.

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

### Added
- **Runs without Home Assistant**: a small Docker image for `amd64` and `arm64`, a `docker-compose.yml` with go2rtc, a password chosen on the first start and a guide that connects go2rtc and enables the cameras. Nothing changes for the add-on, Home Assistant signs its users in.
- **False alarms**: mark a needless clip, and the NVR suggests a size of motion, a threshold or a zone for that camera, with the number of clips it would avoid and lose.
- **Smallest size of motion** for each camera, shown as a box in the picture.
- **Events**: clips close to each other are listed as one, also from several cameras.
- **Zoom** into the picture with the wheel or two fingers, in Playback and live.
- **Live** button in the player.
- **Clear disk**: deletes all recordings or those of one camera, except locked ones.
- **History** of outages, errors and deleted recordings in Settings.

### Changed
- **New name**: NVR (go2rtc). The slug, image, folders and addresses stay `go2rtc-nvr`.
- **Live view** has the layout of Playback: the picture gets all the space, cameras and latest clips stand next to it, and a single camera has a player in the picture instead of a dialog.
- `←` and `→` skip 10 seconds, `↑` and `↓` change the clip. A click on the picture plays and pauses.
- "Clean up now" is called "Apply limits now".
- A standalone installation asks for a password. `-no-login` turns it off.

### Fixed
- Live streams of a page that has been left could stay open for a while, and pages opened after it had to wait.

## [1.9.1] - 2026-12-24

### Changed
- **The player lies in the picture**, not across the whole window: slider and buttons fade out while a recording plays and return with the mouse. The picture is larger again. On a phone the player stays below it.
- Names of cameras are on the right side of the picture, away from the date and the player.

### Fixed
- The time shown over the slider was cut off.

## [1.9.0] - 2026-12-24

### Added
- **Slider of the recording** under the picture: drag it to any moment of the clip without zooming the timeline. With several cameras it covers the whole event.
- **Controls in fullscreen**: slider and buttons lie over the picture and fade out while it plays.

### Changed
- **Playback adapts to the window**: the picture gets all the height, the day, cameras and clips stand next to it instead of black bars, and the slider, controls and timeline share one panel. Everything scales with the window.
- The name of a camera no longer covers the date printed by the camera, and long names fit next to the timeline.
- While dragging, every step shows its picture before the next one is loaded.

## [1.8.0] - 2026-12-24

### Added
- **Camera details**: a click on a camera opens it in HD with recording, sound, snapshot, picture in picture and its latest clips.
- **Undo** for a deleted recording. Deleting several still asks first.
- **Links to a moment**: copy the address of a camera and time and open or send it. The browser address follows the open view.
- **New events** since the last visit are counted on the tab and marked in the gallery.
- **Calendar** that marks the days with recordings, in Playback and Events.
- **Save picture** from the recording, for one camera or all of them together.
- **Order of cameras** can be changed from the camera menu. It is stored in the NVR and used everywhere.
- What fills the disk is shown in the settings. The screen stays on while a video is playing.
- Keys `1`–`9` and `0` choose cameras, `S` saves the picture. A double tap on the side of the picture skips 10 s.

### Changed
- **The web UI is a native panel of Home Assistant**: its header, tabs, cards, menus, dialogs, font, language and current colors, light and dark. On phones there is one header with the Home Assistant menu instead of two.
- Rarely used buttons moved into menus. The settings are one column of cards like the pages of Home Assistant.
- An open page reloads itself after the NVR is updated.

### Fixed
- After a longer outage the page reloaded its data once for every failed attempt to reconnect.

## [1.7.0] - 2026-12-23

### Added
- **Access only through Home Assistant** (`ingress_only`, on by default in the add-on, `-ingress-only` standalone): requests that do not come from ingress or the same machine are refused, because the port has no login.
- **Protection against a full disk**: 2 % of the disk (1 to 10 GB) stays free. The oldest clips are deleted first, those of the last 24 hours never. With half of the reserve left, recording pauses. Deleting stops for an hour if it does not free any space, as on a NAS with a recycle bin.
- **Locked clips** survive the quota, retention and deleting by hand. They have their own filter in Events.
- **Export** of up to 3 hours of the timeline as one MP4 per camera. The media is copied, not transcoded, and nothing is written to the disk of the NVR.

### Changed
- The age limit and free space are checked every minute instead of every ten.

## [1.6.0] - 2026-12-23

### Added
- **Synchronized playback**: several cameras play together against one clock, or each one separately. Enlarge a camera without losing the moment, skip gaps across all of them, 0.5× to 16×.
- **New timeline**: a lane per camera, zoom by wheel or fingers, scrubbing, thumbnails, trigger filter.
- **Detection zones** can be drawn in the camera settings.
- Interrupted clips are repaired after a crash. The phone layout has bottom navigation.

### Changed
- **Motion detection by bitrate** reacts within about a second instead of averaging a whole GOP, and its threshold adapts to the noise of each camera. Short and weak motion that used to be missed is found.
- **Far fewer snapshots in hybrid mode**: every 30 s instead of 4 s once a camera has proved that its bitrate reveals motion, and fewer while recording. Each one starts ffmpeg in go2rtc.
- **Snapshot comparison** ignores changes of overall brightness and isolated spots such as rain.
- The web UI is rewritten as small modules in the Material style of Home Assistant and follows its active theme.
- Add-on options no longer overwrite settings from the web UI on every restart.
- All code lives in `go2rtc_nvr/src`; the duplicate in the root and `sync-addon.ps1` are gone.

### Fixed
- Browsers could not seek in recorded clips. Older clips are fixed when they are first played.
- Stalled streams were never noticed, and reconnecting became slower and slower.
- Continuous clips overlapped, and manual recording did not resume after a reconnect.
- Hybrid mode recorded nothing when snapshots failed.
- Files that could not be deleted were forgotten in the quota.
- Live video stayed corrupted after a slow connection dropped packets.
- Editing a camera in the live view erased its own detection settings.
- The SMB password was visible in the process list and could not contain a comma.

### Security
- The API no longer returns camera and server passwords, `config.json` is readable only by its owner, and requests from foreign web pages are rejected.

### Removed
- 32-bit ARM (`armv7`), which Home Assistant no longer supports.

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

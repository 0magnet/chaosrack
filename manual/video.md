# Video

## Video

<!-- key: video -->
Video — a monitor for pictures of every kind: public TV stations, videos of your own, a screen or a window, the camera, and a folder of the server's. What is on is there for the whole rack, as video: the Video model, which is the picture on a plane, BEHIND, SKIN, SRC's video, the Rutt-Etra, the shaders and the Mod matrix's br, mv, cx and cy.
Its sound is played where the Radio's is, so the Effects are on it and every model can draw it. One of the two sounds at a time: whichever was put on last.
TV is from the public list of iptv-org. The rack asks for the list when the band is first chosen, plays each station from where it is, and copies none. Every channel the list marks as adult is left out, whatever the controls say. ALL has the rest.
Some stations let no page read their picture. It is shown on the monitor all the same, without sound, and the models go without; the line under the status says so.
TV streams are in a form (HLS) that Chrome, Edge, Brave and Safari play and Firefox does not. The other bands work in all of them.
A native rack plays the folder given with --videos on HOST, through ffmpeg, and has the camera on CAM. TV, FILE and SCREEN are for the page in a browser.

### Band

<!-- key: video-band -->
Band — where the picture comes from: TV, public stations; FILE, videos of your own; SCREEN, a screen, a window or a tab; CAM, the camera; HOST, the folder of chaosrack serve --videos. What is on stays on until something is put on from the new band. The rack opens on FILE

<!-- key: rst-video-band -->
Reset — FILE. Of the three buttons, + and − turn to the next band and the one before, and 0 goes to FILE

### Country

<!-- key: video-country -->
Country — the country whose stations TUNE has, or all of them. Click its display for the list, which says how many there are in each. With ALL on, its last place is for the streams that have no entry in the list of channels

<!-- key: rst-video-country -->
Reset — the United States. Of the three buttons, + and − turn to the next country and the one before

### Kind

<!-- key: video-kind -->
Kind — what the stations show, as the list has it: news, music, education, weather and so on, or all of them. Click its display for the list

<!-- key: rst-video-kind -->
Reset — every kind

### Monitor

<!-- key: video-screen -->
The monitor — what is on, whole. A video that has just been chosen takes over once it has a picture

<!-- key: video-now -->
The name of the station or the video

<!-- key: video-status -->
How it is doing: the time, the size of the picture and what the station shows, or why it does not play. A station that gives no picture within 8 seconds is passed over, and left out until the page is opened again

<!-- key: video-note -->
What to know of the picture on: that it is only shown here, that the Radio has the sound, or why a shared screen is silent

<!-- key: video-tuned -->
Tuned — lit while there is a picture, and blinking while one is on its way

<!-- key: video-count -->
How many stations or videos TUNE has, up to 999

<!-- key: video-all -->
All — on, TV has the grown-up channels too, such as Adult Swim and Music Box Sexy, and the streams with no entry in the list, for which nothing says what they show. The channels the list marks as adult stay out. It is off as the rack opens, no link or scene can turn it on, and Reset All turns it off

<!-- key: video-sound -->
Sound — the video is heard, in place of the Radio. Off, it plays silently and the Radio can play along. Putting a station on the Radio turns it off

<!-- key: video-share -->
Share — asks the browser for a screen, a window or a tab to show. The browser has you choose, and shows that it is shared until POWER is off. A tab's sound comes with it if the browser can silence the tab itself; the sound of a window or of the whole screen is left out, as the rack's own would be in it

### Load

<!-- key: video-load -->
Load — videos of your own on the FILE band, in place of those loaded before. They stay on this device: nothing is sent anywhere, and no link names them. Videos or folders dropped on the page do the same

<!-- key: video-load-files -->
Videos — pick one video or several on this device

<!-- key: video-load-folder -->
Folder — pick a folder: every video in it and in the folders inside it, up to 10,000

### Tune

<!-- key: video-tune -->
Tune — the station or the video. It goes on when the knob rests

<!-- key: rst-video-list -->
Reset — the first one. Of the three buttons, + and − go to the next one and the one before, and 0 is the power, lit while something is on

<!-- key: video-list -->
The stations, in order of name, or the videos, folder by folder

### Position

<!-- key: video-pos -->
Position — where in the video it is, on the ring and on the display in minutes and seconds. Turn it to go somewhere else, which it does once the knob rests. It does nothing for a station, a screen or the camera

<!-- key: rst-video-pos -->
Reset — the start of the video

### Find

<!-- key: video-find -->
Find — on TV, words of a station's name: Search leaves TUNE only those. On FILE and HOST, Search goes to the next video with this in its name

<!-- key: video-search -->
Search — look for what FIND says

### Seek

<!-- key: video-seek -->
Seek — the station or video before or after the one on

<!-- key: video-prev -->
Prev — the one before

<!-- key: video-next -->
Next — the one after

### Power

<!-- key: video-power -->
Power — off, nothing is on and the camera is let go of. On, it plays what TUNE stands on, a video from where it was turned off, or on CAM opens the camera

<!-- key: video-loop -->
Loop — on, the video plays again and again. Off, the next one starts when one ends, and after the last the first. It is for videos, not stations

## Picture

<!-- key: picture -->
Picture — four effects on whatever the camera has: a station, a video, a screen or the camera itself. Each has a switch of its own, and is off as the rack opens. With all of them off the picture is as it came.
What they make is on the monitor and is what the models get: the Video model, BEHIND, SKIN, SRC's video, the Rutt-Etra and the shaders.
The picture goes through them from left to right, and then through the Feedback module.
While an effect is on, its knobs are on the Mod matrix, by its first letters: mir, key, col and edg here, fbk and trl on the Feedback module.
A station that lets no page read its picture is shown as it is, without them. The line under the monitor says so.

### Mirror

<!-- key: vfx-mir-on -->
Mirror — on, the picture is folded about its middle, as in a kaleidoscope.

### Fold

<!-- key: vfx-mir-fold -->
Fold — how many mirrors there are. With 1 the right half is seen on the left as well. With 6 there are twelve pieces round the middle.

### Mirror angle

<!-- key: vfx-mir-angl -->
Mirror angle — how far round the mirrors stand, in degrees. It chooses which part of the picture is folded.

### Key

<!-- key: vfx-key-on -->
Key — on, one color of the picture becomes transparent, as the green behind a weather map does. BEHIND and SKIN show what is behind it. Anywhere else it is dark.

### Key hue

<!-- key: vfx-key-hue -->
Key hue — which color goes, in degrees round the color circle: 0 is red, 60 yellow, 120 green, 180 cyan, 240 blue and 300 magenta.

### Key width

<!-- key: vfx-key-wide -->
Key width — how far from HUE a color may be and still go. Greys always stay.

### Color

<!-- key: vfx-col-on -->
Color — on, the colors are turned round the color circle, and red and blue are pulled apart. Everything stays as bright as it was.

### Color hue

<!-- key: vfx-col-hue -->
Color hue — how far the colors are turned, in degrees. At 120 red is green, green is blue and blue is red.

### Color split

<!-- key: vfx-col-splt -->
Color split — how far red goes to one side and blue to the other. At 0 they are where they were.

### Edges

<!-- key: vfx-edg-on -->
Edges — on, only the outlines are left, in the colors of what they are round.

### Edge gain

<!-- key: vfx-edg-gain -->
Edge gain — how bright the outlines are. Turned up, faint ones are seen too.

### Edge mix

<!-- key: vfx-edg-mix -->
Edge mix — how much of the picture is left under its outlines.

## Feedback

<!-- key: feedback -->
Feedback — two effects made of the pictures before this one: a camera that films its own monitor, and trails. Each has a switch of its own, and is off as the rack opens.
They come after the Picture module's. They go by the picture's own time, so they stand still when the video is paused.
However far they are turned up, they never get brighter than the picture has been, and they die out once it is gone.

### Feedback switch

<!-- key: vfx-fbk-on -->
Feedback — on, the last picture is seen in this one, wherever it is brighter, and the one before in that, as when a camera is pointed at its own monitor.

### Feedback gain

<!-- key: vfx-fbk-gain -->
Feedback gain — how much of the last picture is left in the next. The more, the deeper the tunnel.

### Feedback hue

<!-- key: vfx-fbk-hue -->
Feedback hue — how fast the colors turn as they go round, in degrees a second.

### Feedback zoom

<!-- key: vfx-fbk-zoom -->
Feedback zoom — how fast the picture before grows, in doublings a second. Below 0 it shrinks into the middle.

### Feedback turn

<!-- key: vfx-fbk-turn -->
Feedback turn — how fast the picture before turns, in degrees a second. With ZOOM it makes a spiral.

### Feedback side

<!-- key: vfx-fbk-side -->
Feedback side — how fast the picture before goes to the side, in widths of the picture a second.

### Trails

<!-- key: vfx-trl-on -->
Trails — on, what is bright and moves leaves a trail where it was.

### Trail time

<!-- key: vfx-trl-time -->
Trail time — how long a trail takes to fade to half, in seconds.

### Trail hue

<!-- key: vfx-trl-hue -->
Trail hue — how fast the colors of a trail turn as it fades, in degrees a second.

# Video

## Video

<!-- key: video -->
Video — a monitor for pictures of every kind: public TV stations, videos of your own, a screen or a window, the camera, a folder of the server's, and test patterns.
It shares its bay with the Radio, as one receiver. Each has controls of its own and works without the other, so the Radio can play while the monitor shows a camera or a test pattern.
What is on is there for the whole rack, as video: the Video model, which is the picture on a plane, BEHIND, SKIN, SRC's video, the Rutt-Etra, the shaders and the Mod matrix's br, mv, cx and cy.
Its sound is played where the Radio's is, so the Effects are on it and every model can draw it. One of the two sounds at a time: whichever was put on last.
TV is from the public list of iptv-org. The rack asks for the list when the band is first chosen, plays each station from where it is, and copies none. Every channel the list marks as adult is left out, whatever the controls say. ALL has the rest.
Some stations let no page read their picture. It is shown on the monitor all the same, without sound, and the models go without; the line under the status says so.
TV streams are in a form (HLS) that Chrome, Edge, Brave and Safari play and Firefox does not. The other bands work in all of them.
A native rack plays the folder given with --videos on HOST, through ffmpeg, has the camera on CAM and the test patterns on TEST. TV, FILE and SCREEN are for the page in a browser.

### Band

<!-- key: video-band -->
Band — where the picture comes from: TV, public stations; FILE, videos of your own; SCREEN, a screen, a window or a tab; CAM, the camera; HOST, the folder of chaosrack serve --videos;
TEST, test patterns made by the rack itself, for the Video scopes and the picture's effects. What is on stays on until something is put on from the new band. The rack opens on FILE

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
The name of the station or the video, or of the test pattern, on two lines under the monitor. The Radio's name is beside it. The pointer resting on it shows a longer one whole

<!-- key: video-status -->
How it is doing: the time, the size of the picture and what the station shows, or why it does not play. For a test pattern it is what the pattern is for, in full when the pointer rests on it. A station that gives no picture within 8 seconds is passed over, and left out until the page is opened again

<!-- key: video-note -->
What to know of the picture on: that it is only shown here, that the Radio has the sound, or why a shared screen is silent. With nothing to say of it, the rest of a long status

<!-- key: video-monitor -->
Monitor — the screen of the bay. Off, the screen is dark and nothing is drawn on it. What is on stays on: its sound, the skin, the models and the Video scopes go on with it, and so does the Radio. It is on as the rack opens, and links and presets keep it off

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

<!-- key: video-tuned -->
Tuned — lit while there is a picture, and blinking while one is on its way

<!-- key: video-count -->
How many stations or videos TUNE has, up to 999

### Tune

<!-- key: video-tune -->
Tune — the station, the video or the test pattern. It goes on when the knob rests

<!-- key: rst-video-list -->
Reset — the first one. Of the three buttons, + and − go to the next one and the one before, and 0 is the power, lit while something is on

<!-- key: video-list -->
The stations, in order of name, or the videos, folder by folder, or the test patterns

### Position

<!-- key: video-pos -->
Position — where in the video it is, on the ring and on the display in minutes and seconds. Turn it to go somewhere else, which it does once the knob rests. It does nothing for a station, a screen or the camera

<!-- key: rst-video-pos -->
Reset — the start of the video

### Find

<!-- key: video-find -->
Find — on TV, words of a station's name: Search leaves TUNE only those. On FILE and HOST, Search goes to the next video with this in its name.
Or paste the address of a video, such as https://example.com/clip.mp4, or of an HLS stream, which ends in .m3u8, and press Enter. It plays on the FILE band, after the videos loaded there, with its sound if SOUND is on. No link carries it.
An address goes to its own site and to no search. If that site lets no other page read it, the page of chaosrack serve on your own machine gets it through its server. Elsewhere the monitor may show it alone, without sound, effects or models. The address of a web page, as a YouTube page's, does not play, and the status line says so

<!-- key: video-search -->
Search — look for what FIND says, or play the address in it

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
Picture — six effects for the video, whatever the camera has: a station, a video, a screen or the camera itself. The effects for sound are in the Effects bays.
There are no switches. The first knob of each effect has its name and turns it on: at the end of its travel its readout says off. MIRROR, KEY, COLOR, EDGES and TRAILS have a column each, and FEEDBACK has the row at the bottom. With all of them off the picture is as it came.
What they make is on the monitor and is what the models get: the Video model, BEHIND, SKIN, SRC's video, the Rutt-Etra and the shaders.
The picture goes through MIRROR, KEY, COLOR and EDGES, and then through FEEDBACK and TRAILS. These two are made of the pictures before this one. They go by the picture's own time, so they stand still when the video is paused. However far they are turned up, they never get brighter than the picture has been, and they die out once it is gone.
While an effect is on, its knobs are on the Mod matrix, by its first letters: mir, key, col, edg, fbk and trl. A route never turns on an effect that is off.
A station that lets no page read its picture is shown as it is, without them. The line under the monitor says so.

### Mirror

<!-- key: vfx-mir-fold -->
Mirror — folds the picture about its middle, as in a kaleidoscope. The knob is how many mirrors there are. With 1 the right half is seen on the left as well. With 6 there are twelve pieces round the middle. Below 1 it is off.

### Mirror angle

<!-- key: vfx-mir-angl -->
Mirror angle — how far round the mirrors stand, in degrees. It chooses which part of the picture is folded.

### Key hue

<!-- key: vfx-key-hue -->
Key hue — which color goes, in degrees round the color circle: 0 is red, 60 yellow, 120 green, 180 cyan, 240 blue and 300 magenta.

### Key

<!-- key: vfx-key-wide -->
Key — makes one color of the picture transparent, as the green behind a weather map is. BEHIND and SKIN show what is behind it. Anywhere else it is dark. The knob is how far from HUE a color may be and still go, and below 0 it is off. Greys always stay.

### Color hue

<!-- key: vfx-col-hue -->
Color hue — how far the colors are turned, in degrees. At 120 red is green, green is blue and blue is red.

### Color

<!-- key: vfx-col-splt -->
Color — turns the colors round the color circle by HUE, and pulls red and blue apart. The knob is how far red goes to one side and blue to the other. At 0 they are where they were, and below that it is off. Everything stays as bright as it was.

### Edges

<!-- key: vfx-edg-gain -->
Edges — leaves only the outlines, in the colors of what they are round. The knob is how bright they are: turned up, faint ones are seen too. Below 0 it is off.

### Edge mix

<!-- key: vfx-edg-mix -->
Edge mix — how much of the picture is left under its outlines.

### Feedback

<!-- key: vfx-fbk-gain -->
Feedback — shows the last picture in this one, wherever it is brighter, and the one before in that, as when a camera is pointed at its own monitor. The knob is how much of the last picture is left in the next. The more, the deeper the tunnel. At 0 it is off.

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

<!-- key: vfx-trl-time -->
Trails — what is bright and moves leaves a trail where it was. The knob is how long a trail takes to fade to half, in seconds. At 0 it is off.

### Trail hue

<!-- key: vfx-trl-hue -->
Trail hue — how fast the colors of a trail turn as it fades, in degrees a second.

## Video scopes

<!-- key: video-scopes -->
Video scopes — the two instruments that a television studio looks at its picture with, and the picture itself beside them. They show what the Video bay has on, whatever band it is from, as the effects of the Picture module leave it.
The waveform monitor, on the left, shows how bright the picture is. Across is across the picture, and up is brighter: the line at 0 is black and the one at 100 is white. The vectorscope, in the middle, shows which colors there are: the hue is the direction from the middle and the strength is the distance. Grays are all at the middle.
The knobs under each screen are that screen's. LEVEL and RATE are the test patterns', which are on the Video bay's band TEST. While that band is chosen the two are on the Mod matrix as tst lvl and tst rate.
A film from the web has no sync and no color burst, as a signal on a cable has. The scopes show its numbers: 0 is the darkest that the screen can show and 100 the brightest, so nothing is ever beyond them until GAIN or POS moves it there.
Nothing is worked out while the bay is out of sight or no picture is on.

### Waveform screen

<!-- key: vsc-wf-screen -->
The waveform — each column has all the brightnesses that there are at that place across the picture. The more pixels there are of one, the brighter the trace is.

### Vectorscope screen

<!-- key: vsc-vs-screen -->
The vectorscope — all the picture's colors round the middle. The small boxes are where the colors of the 75% bars belong: R red, MG magenta, B blue, CY cyan, G green and YL yellow. The cross beyond each is where the color is at 100%. The line near I is where skin lies, whoever's it is.

### Picture screen

<!-- key: vsc-picture -->
The picture that is read, whole. With LINE on one line, that line is marked and the rest is darker.

### Show

<!-- key: vsc-wf-show -->
Show — what the waveform monitor shows

- <!-- key: vsc-wf-show=luma --> luma — how bright the picture is to the eye
- <!-- key: vsc-wf-show=parade --> parade — red, green and blue side by side, each the whole picture wide. A picture with a tint has one higher than the others
- <!-- key: vsc-wf-show=overlay --> overlay — red, green and blue over each other. Where they meet the trace is white, and the picture is gray

### Waveform gain

<!-- key: vsc-wf-gain -->
Waveform gain — how tall the waveform is drawn, from black up. With 5 the darkest fifth of the picture fills the screen

### Waveform position

<!-- key: vsc-wf-pos -->
Waveform position — how far up the waveform is moved: at 1, black is on the line of white. With GAIN it brings any part of the picture's tones to the middle

### Waveform beam

<!-- key: vsc-wf-beam -->
Waveform beam — how bright the waveform's trace is. At 0 it is dark, and only the lines are left

### Vectorscope gain

<!-- key: vsc-vs-gain -->
Vectorscope gain — how far from the middle the colors are drawn. Turn it up for a pale picture. The boxes and crosses are right at 1

### Vectorscope turn

<!-- key: vsc-vs-turn -->
Vectorscope turn — turns the colors on the screen about the middle, in degrees against the clock. It is the phase of a studio's vectorscope: only the trace turns, not the picture

### Vectorscope beam

<!-- key: vsc-vs-beam -->
Vectorscope beam — how bright the vectorscope's trace is. At 0 it is dark, and only the lines are left

### Tint

<!-- key: vsc-vs-tint -->
Tint — the color of the vectorscope's trace

- <!-- key: vsc-vs-tint=green --> green — one color, as on a tube
- <!-- key: vsc-vs-tint=picture --> picture — each place has the color that it stands for

### Line

<!-- key: vsc-line -->
Line — which one line of the picture both scopes read, counted from the top as in a television picture of 480 lines. At the bottom of its travel it reads all of them. The line is marked on the picture

### Matrix

<!-- key: vsc-matrix -->
Matrix — how red, green and blue are added up to brightness and color. The two differ a little in where a color lies, and the boxes move with it

- <!-- key: vsc-matrix=sd --> sd — as television in standard definition has it (BT.601)
- <!-- key: vsc-matrix=hd --> hd — as high definition has it (BT.709)

### Level

<!-- key: vsc-level -->
Level — how bright the test pattern is, in percent. It turns nothing else down, and does nothing for a video

### Rate

<!-- key: vsc-rate -->
Rate — how fast the test pattern slides to the right, in pictures a second, or to the left below 0. At 0 it stands where it was drawn. The orbit's disk goes round all the same, and RATE has it go faster or the other way. It does nothing for a video

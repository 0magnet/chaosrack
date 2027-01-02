# Video

## Video

<!-- key: video -->
Video — a monitor for pictures of every kind: public TV stations, videos and photos of your own, a screen or a window, the camera, a folder of the server's, and test patterns.
It shares its bay with the Radio, as one receiver. Each has controls of its own and works without the other, so the Radio can play while the monitor shows a camera or a test pattern.
What is on is there for the whole rack, as video: the Video model, which is the picture on a plane, BEHIND, SKIN, SRC's video, the Rutt-Etra, the shaders and the Mod matrix's br, mv, cx and cy.
Its sound is played where the Radio's is, so the Effects are on it and every model can draw it. One of the two sounds at a time: whichever was put on last.
TV is from the public list of iptv-org. The rack asks for the list when TV is first chosen, plays each station from where it is, and copies none. Every channel the list marks as adult is left out, whatever the controls say. ALL has the rest.
Some stations let no page read their picture. It is shown on the monitor all the same, without sound, and the models go without; the line under the status says so.
TV streams are in a form (HLS) that Chrome, Edge, Brave and Safari play and Firefox does not. The other sources work in all of them.
A still picture stands in for a video wherever one is used. It stays until TUNE turns, so a folder of photos can be gone through with the knob. It is a PNG, JPEG, WebP or GIF, or an AVIF where the browser reads it.
A photo is upright as its camera noted. One longer than 2048 pixels is scaled down to that. Its transparent parts are black, and of one that moves the first picture is shown.
What follows movement rests on a still picture: the Mod matrix has mv at 0 and cx and cy in the middle. FEEDBACK and TRAILS go on all the same, until they have come to rest.
A native rack has TV through ffmpeg, which has to be installed, the folder given with --videos on HOST, videos by ffmpeg, the camera on CAM, the test patterns on TEST and the rack's models on MODEL. Pictures are at most 640 by 480 there, and AVIF needs ffmpeg too.
Its LOAD opens the desktop's file chooser for FILE, and its SCREEN shows the whole screen or a window through ffmpeg, under X11 and not under Wayland. The page at /canvas/ has TEST and MODEL alone.

### Source

<!-- key: video-band -->
Source — where the picture comes from: TV, public stations; FILE, videos and pictures of your own; SCREEN, a screen, a window or a tab; CAM, the camera; HOST, the folder of chaosrack serve --videos;
TEST, test patterns made by the rack itself, for the Video scopes and the picture's effects; MODEL, a model of the rack, drawn out of sight, which the Inside module turns and sizes. What is on stays on until something is put on from the new source. The rack opens on FILE

<!-- key: rst-video-band -->
Reset — FILE. Of the three buttons, + and − turn to the next source and the one before, and 0 goes to FILE

### Country

<!-- key: video-country -->
Country — the country whose stations TUNE has, or all of them. Click its display for the list, which says how many there are in each. With ALL on, its last place is for the streams that have no entry in the list of channels

<!-- key: rst-video-country -->
Reset — the United States. Of the three buttons, + and − turn to the next country and the one before

### Kind

<!-- key: video-kind -->
Kind — what the stations show, as the list has it: news, music, education, weather and so on, or all of them. With SOURCE on MODEL it is the category whose models TUNE has. Click its display for the list

<!-- key: rst-video-kind -->
Reset — every kind

### Monitor

<!-- key: video-screen -->
The monitor — what is on, whole. What has just been chosen takes over once it has a picture

With SOURCE on MODEL a drag on the screen turns the model there, and one that begins near the edge of the picture rolls it, whatever LAYER says. Video stays flat.
The Monitor of bay 2, the Record module's and bay 1's take a drag as the scene does: it turns the model that LAYER says.
While the Magnet has any strength, a drag on this screen moves the magnet instead.

<!-- key: video-now -->
The name of the station, the video, the picture or the test pattern, on two lines under the monitor. The Radio's name is beside it. The pointer resting on it shows a longer one whole

<!-- key: video-status -->
How it is doing: the time, the size of the picture and what the station shows, or why it does not play. For a still picture it is its own size, and the pointer resting on it says what a large one was scaled to.
For a test pattern it is what the pattern is for, in full when the pointer rests on it.
A station that gives no picture within 15 seconds is passed over for three minutes, and one that refuses for an hour. When five of one site refuse and none plays, the rest of its stations are passed over too. One that stops is asked for once more. TUNE by hand tries any of them

<!-- key: video-note -->
What to know of the picture on: that it is only shown here, that the Radio has the sound, or why a shared screen is silent. With nothing to say of it, the rest of a long status

<!-- key: video-monitor -->
Monitor — the screen of the bay. Off, the screen is dark and nothing is drawn on it. What is on stays on: its sound, the skin, the models and the Video scopes go on with it, and so does the Radio. It is on as the rack opens, and links and presets keep it off

<!-- key: video-all -->
All — on, TV has the grown-up channels too, such as Adult Swim and Music Box Sexy, and the streams with no entry in the list, for which nothing says what they show. The channels the list marks as adult stay out. It is off as the rack opens, no link or scene can turn it on, and Reset All turns it off

<!-- key: video-sound -->
Sound — the video is heard, in place of the Radio. Off, it plays silently and the Radio can play along. A still picture has no sound and leaves the Radio on. Putting a station on the Radio turns it off

<!-- key: video-share -->
Share — asks the browser for a screen, a window or a tab to show. The browser has you choose, and shows that it is shared until POWER is off. A tab's sound comes with it if the browser can silence the tab itself; the sound of a window or of the whole screen is left out, as the rack's own would be in it
On a native rack SHARE turns SOURCE to SCREEN, TUNE chooses the whole screen or a window, and SHARE shows it without its sound

### Load

<!-- key: video-load -->
Load — videos and pictures of your own with SOURCE on FILE, in place of those loaded before. They stay on this device: nothing is sent anywhere, and no link names them. Each is read only when TUNE comes to it.
Videos, pictures or folders dropped on the page do the same, but a folder with songs in it goes to the Radio, its covers left out. SVG pictures are not taken, as they can hold script

<!-- key: video-load-files -->
Files — pick one video or picture or several on this device

<!-- key: video-load-folder -->
Folder — pick a folder: every video and picture in it and in the folders inside it, up to 10,000

<!-- key: video-tuned -->
Tuned — lit while there is a picture, and blinking while one is on its way

<!-- key: video-count -->
How many stations, or videos and pictures, TUNE has, up to 999

### Tune

<!-- key: video-tune -->
Tune — the station, the video, the picture, the test pattern or the model. It goes on when the knob rests

<!-- key: rst-video-list -->
Reset — the first one. Of the three buttons, + and − go to the next one and the one before, and 0 is the power, lit while something is on

<!-- key: video-list -->
The stations, in order of name, or the videos and pictures, folder by folder, or the test patterns, or the models

### Position

<!-- key: video-pos -->
Position — where in the video it is, on the ring and on the display in minutes and seconds. Turn it to go somewhere else, which it does once the knob rests. It does nothing for a station, a screen or the camera, and on a still picture it goes back to 0

<!-- key: rst-video-pos -->
Reset — the start of the video

### Find

<!-- key: video-find -->
Find — on TV, words of a station's name: Search leaves TUNE only those. On FILE and HOST, Search goes to the next video or picture with this in its name.
Or paste the address of a video or a picture, such as https://example.com/clip.mp4, or of an HLS stream, which ends in .m3u8, and press Enter. It plays with SOURCE on FILE, after the videos loaded there, with its sound if SOUND is on. No link carries it.
An address goes to its own site and to no search. If that site lets no other page read it, the page of chaosrack serve on your own machine gets it through its server. Elsewhere the monitor may show it alone, without sound, effects or models.
The address of a web page, as a YouTube page's, plays only with --page-links, given to chaosrack serve or to a native rack, which finds the video on it. Elsewhere the status line says that it is a page

<!-- key: video-search -->
Search — look for what FIND says, or play the address in it

### Seek

<!-- key: video-seek -->
Seek — the station, video or picture before or after the one on

<!-- key: video-prev -->
Prev — the one before

<!-- key: video-next -->
Next — the one after

### Power

<!-- key: video-power -->
Power — off, nothing is on and the camera is let go of. On, it plays what TUNE stands on, a video from where it was turned off, or on CAM opens the camera

<!-- key: video-loop -->
Loop — on, the video plays again and again. Off, the next video starts when one ends, and after the last the first. Pictures between them are passed over, as one would stay for good. It is for videos, not stations or pictures

## Inside

<!-- key: inside -->
Inside — a model of the rack as the picture of the Video bay, and how it is turned there.
The model is drawn out of sight and is then what a station or a video is: it is on the monitor and on the Video model's plane, the Rutt-Etra scans it, as the model or BEHIND another, and the Broadcast, the Picture's effects, KEY, BEHIND, SKIN, SRC's video, the shaders and the Video scopes have it.
It is a second model, apart from the one on the screen, with knobs of its own.
With Video or Rutt-Etra on the screen and the bay's SOURCE on MODEL they are in the bank beside MODEL, with the module's own.
They stand where the model has them at first until they are turned, links have them, and routes on the Mod matrix turn them. The spectrogram has the rack's own settings.
TRAIL, SPEED, PAUSE and the LINE of the Display module are for both: a line inside is as thick on the Video plane as LINE says where the picture fills the view, and thinner as the plane is smaller.
It moves only as the model itself does, as these knobs and their routes on the Mod matrix turn it, and as the rack turns what shows it. A model that is drawn from the sound listens to the rack, whatever the model on the screen does.
The bay's SOURCE on MODEL has the same models on TUNE, and KIND picks their category.
The Spectrogram, the Recurrence Plot, the RTA and the Transfer Function are there as flat pictures of the rack's sound, seen straight on: at SIZE 100 the first fills the picture to its edges, time across and pitch up.
The Colors module colors the model inside, as it would by itself, while the Video model shows it, and while the Rutt-Etra does with its COLOR on model. SRC and MAP then follow that model until they are turned.
SRC on VIDEO colors it by the picture of the next of the twenty channels that has one on, and that channel is heard.
Put the globe on channel 1, turn CHAN to 2, put a station or a test picture on, and turn CHAN back to 1.
The picture stands still behind the model, whose lines are what it is seen through. On WRAP it is over the model's front, turns with it and is on all the faces the same.
With TRAIL's + or PERSIST's M on the lines are kept, and as the model turns they open a porthole on the video, which plays on all over it.
PERIOD is then the size of the picture: below 1 it is larger, above 1 smaller and repeated. SHIFT moves it sideways. The edges of the Video Solids keep a color of their own.
With nothing on the other channels the model has the colors it opens with. It has those too with any other model on the screen, with COLOR on lines, and in a grid of several views. What is behind it is always black.
MAP colors the flat pictures by level, with FREQ, SHIFT and REV, and what is on them already too. SRC does not change them. The spectrogram opens on heat, and the others are in one color until MAP is on a colormap.
The Rutt-Etra lifts its lines by the level itself, so the relief is the same on every MAP. Each point has the loudest level in its part of the picture, and on the spectrogram it keeps its height all the way across.
When the flat picture is turned or sized, or an effect or the magnet is on, the lines are lifted by how bright the colors are, as with any other picture. The spectrogram has the settings of the rack's own (AXIS, MIN, MAX and the rest).
What there can be only one of is not among them, such as a game, a terminal or the desk, and neither are the models drawn from this very picture: Video, Rutt-Etra, Color Cloud, Waveform 3-D, Oscilloscope and Slow-scan TV. Popcorn is not there either, as it walks out of any picture. Scanimate is there with its text.
It is drawn while something shows it. Its sound is not heard; Model Out plays the model on the screen.

### Inside model

<!-- key: inside-model -->
Model — which model is the picture. Turned from off it puts the Video bay's SOURCE on MODEL and takes the place of what is on. It goes back to off when something else is put on there, or with the bay's POWER

- <!-- key: inside-model=off --> off — the picture is what the Video bay has on

<!-- key: rst-inside-model -->
Reset — off

### Inside zoom

<!-- key: inside-size -->
Zoom — how large the model is in the picture, in percent. At 100 all of it fits. The wheel or a pinch turns it too, with LAYER on inner

<!-- key: rst-inside-size -->
Reset — 100

### Frame

<!-- key: inside-frame -->
Frame — what the model inside is turned against, while the Video plane or the Rutt-Etra shows it and is turned itself. With any other model on the screen the two are the same

- <!-- key: inside-frame=rack --> rack — the model inside stands still in the rack while the plane or the relief turns round it, and the picture is the model as seen straight from the plane's face. A flat picture of the sound, as the spectrogram, is always as on picture
- <!-- key: inside-frame=picture --> picture — the model inside is fixed to the picture and turns with it

<!-- key: rst-inside-frame -->
Reset — rack

### Layer

<!-- key: inside-layer -->
Layer — which model the knobs and the mouse have while the one on the screen shows a model inside it.
It stands in bay 1 too, in TUNE's place, with SOURCE on MODEL: only then is there a model inside, and only the Video, the Video Cube and the Rutt-Etra show one.
It turns the View, the model's knobs in bay 1 and the hand in the scene over together. It changes nothing in the picture.
The right button on the model, or a finger that rests on it, has the same two to choose from

- <!-- key: inside-layer=outer --> 1 outer — the model on the screen, the plane, the cube or the relief
- <!-- key: inside-layer=inner --> 2 inner — the model inside: a drag turns it, the wheel or a pinch zooms it, and a drag with Shift or with two fingers moves it

<!-- key: rst-inside-layer -->
Reset — outer

### Pos

<!-- key: inside-pos-x -->
Pos X — how far to the right of the middle the model inside is, in percent of half the picture's height. Below 0 it is to the left

<!-- key: rst-inside-pos-x -->
Reset — 0

<!-- key: inside-pos-y -->
Pos Y — how far above the middle the model inside is. Below 0 it is under it

<!-- key: rst-inside-pos-y -->
Reset — 0

### Inside turn

<!-- key: inside-x -->
X — turns the model inside about the line across, in degrees: at 0 on all three it is square to the picture. The knob goes round and round, and the cap in its middle and the small knob are the speed, as at X of the View

<!-- key: rst-inside-x -->
Reset — 0, and still

<!-- key: inside-rate-x -->
X speed — how fast the model inside goes on turning about the line across. A hand on the angle stops it

<!-- key: inside-y -->
Y — turns the model inside about the upright, in degrees: at 0 on all three it is square to the picture. The knob goes round and round, and the cap in its middle and the small knob are the speed, as at Y of the View

<!-- key: rst-inside-y -->
Reset — 0, and still

<!-- key: inside-rate-y -->
Y speed — how fast the model inside goes on turning about the upright. A hand on the angle stops it

<!-- key: inside-z -->
Z — turns the model inside about the line toward you, in degrees: at 0 on all three it is square to the picture. The knob goes round and round, and the cap in its middle and the small knob are the speed, as at Z of the View

<!-- key: rst-inside-z -->
Reset — 0, and still

<!-- key: inside-rate-z -->
Z speed — how fast the model inside goes on turning about the line toward you. A hand on the angle stops it

## Broadcast

<!-- key: broadcast -->
Broadcast — sends the video as television was sent, and receives it again.
The picture of whatever source is on is made into one real signal, NTSC, the color television of North America and Japan: 525 lines, the brightness and on top of it the color on a carrier of 3.58 MHz, with a sync pulse and a burst of the carrier before each line.
The signal goes through the air, and a receiver has to find the lines, the fields and the colors in it again. So nothing here is drawn onto the picture. Each fault is what the receiver makes of a signal that has something the matter with it.
There is no switch. With every knob at its rest nothing is sent, and the picture is as it came. One knob turned is one fault, and any of them go together.
The knobs of the first column and CUTOFF are the air's. H HOLD, V HOLD, TINT and COLOR are the receiver's, as on the sets of the time. The Picture module's effects come after it, and the Video scopes show what is left of the picture after both.
Put the test bars on, SOURCE at TEST, to see on the scopes what a fault does.
Some things come by themselves. The edges of strong colors have dots that crawl along them, and fine stripes get colors that are not there, since both are at the carrier's frequency. DECODER says how much of that there is.
The signal has 29.97 pictures a second, whatever the video has. It goes on while the video is paused, as a station that sends a still picture does.
While the module is on its knobs are on the Mod matrix as air snow, air ghst, air dely, air cut, air hhld, air vhld, air tint and air colr. A route never turns it on by itself.
The levels, the times and the colors of the signal are those of the standard, SMPTE 170M-2004, which is part A of ITU-R BT.1700.
It leaves the receiver to its maker, so how firmly this one holds, how soon it gives the color up and how it tells color from brightness are ours, chosen to be like a plain set's.
An echo is taken to be in step with the carrier or right against it, and the receiver to keep the peak of the carrier where it was, as a gain control does. So there is no knob for a weak signal by itself: what is left of that to see is the snow. There is no PAL.
The Video scopes read the picture after the receiver, so the sync and the burst are not on them.

### Snow

<!-- key: air-snow -->
Snow — noise on the signal, as of a station too far away. The number is how strong it is, in the units of the waveform monitor, where the picture goes from 7.5 to 100. At 10 there is grain, and it has color, since the receiver takes some of it for color.
At 30 the lines no longer begin at the same place, because the sync is hard to find, and the color goes. Near 100 nothing holds. The waveform monitor's trace gets as wide as the snow is strong, and the vectorscope's dots become clouds. At 0 there is none

### Ghost

<!-- key: air-ghost -->
Ghost — a second, weaker picture beside the first, from a signal that came a longer way round, off a hill or a tall building. The knob is how strong the echo is.
Below 0 it is upside down, dark where the picture is bright, as an echo is that comes out of step with the station's carrier. The echo has a sync and a burst of its own: a strong one pulls the lines aside and turns the colors.
The picture stays as bright as it was, since the receiver keeps the signal at one strength. On the waveform monitor the bars have a second set of steps. At 0 there is none

### Delay

<!-- key: air-delay -->
Delay — how much later the echo comes, in millionths of a second. One of them is about 300 meters of a longer way, and 1/53 of the picture's width. It does nothing while GHOST is at 0

### Cutoff

<!-- key: air-cutoff -->
Cutoff — how high the frequencies are that get through, in MHz. Turned down, the finest detail goes first. Below about 3.5 the color goes, because its carrier is there, and at 1 only the large shapes are left. At the top, 4.2, all of a station's signal gets through

### Horizontal hold

<!-- key: air-hhold -->
Horizontal hold — how far off the receiver's own line oscillator runs, in lines a second. There should be 15734. The sync pulls it right as long as it can, and the picture only moves a little to the side.
Past about 500 either way it cannot, and the picture tears into slanted bars. The color goes with it, since the burst is no longer where the receiver looks for it. To get the picture back, turn the knob to within about 350. At 0 the oscillator is right

### Vertical hold

<!-- key: air-vhold -->
Vertical hold — how far off the receiver's field oscillator runs, in fields a second. At 0 it is a little slow, as it should be, so that the sync ends each field early. Above about 3.4 it no longer waits for the sync and the picture rolls, faster the further the knob is.
Below about -3.7 it is so slow that it misses the sync, and rolls the other way. The dark bar that goes by is the time between two pictures

### Decoder

<!-- key: air-decoder -->
Decoder — how the receiver tells the color from the brightness, which come in one signal

- <!-- key: air-decoder=auto --> auto — nothing is sent until another knob is turned, and then it is notch
- <!-- key: air-decoder=notch --> notch — what is near the color's carrier is color, and all the rest is brightness. The edges of colors have crawling dots, and fine stripes have false colors. Most sets did it this way
- <!-- key: air-decoder=comb --> comb — each line is compared with the ones above and below, where the carrier is the other way round. Upright edges are clean and there are fewer false colors. What is left is where the picture changes from one line to the next

### Tint

<!-- key: air-tint -->
Tint — the phase of the color burst, in degrees. The receiver has nothing but the burst to know the hues by, so one that is late turns every color by as much, and grays stay gray: at 40 yellow is green and red is orange.
On the vectorscope all the dots go round together, away from their boxes. Turned far, some come nearer to the middle too, because the screen has no color that strong of that hue. This is what a tint knob was there to put right.
The Video scopes' TURN turns only their trace, and the Picture module's COLOR comes after the receiver

### Color

<!-- key: air-color -->
Color — how strong the receiver makes the colors. At 0 the picture is black and white, and at 2 the vectorscope's dots are twice as far out, where the screen has colors that strong. It is right at 1

## Slow scan

<!-- key: slow-scan -->
Slow scan — sends the picture as sound, and draws it again from the sound. Radio amateurs have sent pictures to each other like this since 1958, and the space station now and then does too. It is off as the rack opens.
SEND takes one picture of what the Video bay has on, with its effects, and sends it line by line. A bright spot is a high tone and a dark one a low tone, with a short lower tone to mark each line. After the picture there is a short pause and then the next one, of what is on by then. With nothing on it sends the test picture.
The sound is on the Mixer's SOUNDS column, so it is heard, and the scopes, the embeddings and the spectrogram draw it.
The receiver hears only the sound of the rack, not the picture that was sent. So whatever happens to the sound on the way is seen: noise is snow, an echo leaves streaks, the crusher a grain, the tape's wobble makes the edges zigzag and the frequency shifter changes all the colors. Turn SOURCE of the Effects to all for that.
It finds pictures of others too, played on this machine or into the microphone. Each begins with a header that says its mode, and one that is joined halfway is known by its line pulses.
The model Slow-scan TV shows the received picture large. The receiver works while something is sent, while that model is on, or while RECEIVE is not at auto; otherwise nothing is worked out.
The times and the tones are those of JL Barber's Proposal for SSTV Mode Specifications of 2000. PD 50 to PD 180, Robot 12 and Robot 24 are as its tables and real transmissions have them.

### Received picture

<!-- key: slow-screen -->
The picture as it comes in, line by line, over the one before it. Under it is the mode and how much of the picture is there, and how far the signal is off its right place, in Hz, where it is. On standby nothing is listened to

### Send

<!-- key: slow-send -->
Send — sends the picture as sound, in the mode the knob stands at, over and over. The fastest mode is the first and the slowest the last. The faster it is the smaller the picture, or the easier it is spoiled

- <!-- key: slow-send=off --> off — nothing is sent
- <!-- key: slow-mode=robot8 --> robot8 — Robot 8: black and white, 160 by 120, 9 seconds
- <!-- key: slow-mode=robot12 --> robot12 — Robot 12: black and white, 160 by 120, 13 seconds
- <!-- key: slow-mode=robot24 --> robot24 — Robot 24: color, 160 by 120, 25 seconds
- <!-- key: slow-mode=robot36 --> robot36 — Robot 36: color, 320 by 240, 37 seconds. The quickest of the large ones
- <!-- key: slow-mode=pd50 --> pd50 — PD 50: color, 320 by 256, 51 seconds
- <!-- key: slow-mode=martin2 --> martin2 — Martin 2: color, 320 by 256, 59 seconds
- <!-- key: slow-mode=scottie2 --> scottie2 — Scottie 2: color, 320 by 256, 72 seconds
- <!-- key: slow-mode=robot72 --> robot72 — Robot 72: color, 320 by 240, 73 seconds
- <!-- key: slow-mode=pd90 --> pd90 — PD 90: color, 320 by 256, 91 seconds
- <!-- key: slow-mode=scottie1 --> scottie1 — Scottie 1: color, 320 by 256, 111 seconds. The one most heard on short wave in America
- <!-- key: slow-mode=martin1 --> martin1 — Martin 1: color, 320 by 256, 115 seconds. The one most heard on short wave in Europe
- <!-- key: slow-mode=pd120 --> pd120 — PD 120: color, 640 by 496, 127 seconds. The one the space station sends in
- <!-- key: slow-mode=pd160 --> pd160 — PD 160: color, 512 by 400, 162 seconds
- <!-- key: slow-mode=pd180 --> pd180 — PD 180: color, 640 by 496, 188 seconds
- <!-- key: slow-mode=scottiedx --> scottiedx — Scottie DX: color, 320 by 256, 270 seconds. The slowest, for a signal that is hardly there

### Level

<!-- key: slow-level -->
Level — how loud the picture is sent, in percent. The receiver does not mind: only how loud it is beside everything else in the sound counts

### Receive

<!-- key: slow-receive -->
Receive — how the receiver knows what it hears

- <!-- key: slow-receive=auto --> auto — by the header, or without one by the line pulses. Each line begins where its pulse is, so a sound that is a little too fast still gives a straight picture
- <!-- key: slow-receive=free --> free — by the header too, but then it goes by its own clock and not by the pulses. A sound that is a little fast or slow leans to one side, as on the machines of the time

At any mode it takes all it hears for a picture in that mode, so music, a voice or noise is drawn as one as well

### Tune

<!-- key: slow-tune -->
Tune — how much higher the receiver takes the sound to be than it is, in Hz, as when a radio is not quite on the station. Away from 0 the picture gets too bright or too dark and its colors go wrong, and far away it is lost

## Drawn sound

<!-- key: drawn-sound -->
Drawn sound — plays the picture. Left to right is time, low to high is pitch, and bright is loud, so a line that rises is a tone that rises, and a spot is a short note. It is off as the rack opens.
This is how the ANS works, the synthesizer that Evgeny Murzin finished in Moscow in the 1950s: its score is scratched in a coated glass plate, and light through the scratches lets its 720 pure tones through, 72 to the octave. Its composers played it by moving the plate by hand, as POSITION does here.
The picture is what the Video bay has on, with the bay's effects: a picture or a video of your own, a station, the camera or the test bars. A video is played as it moves. With nothing on it plays the test picture. The place that is played is a line on the PICTURE screen of the Video scopes.
It is the Spectrogram the other way round. Play a picture with ROWS at hertz and the model Spectrogram draws the picture again from the sound.
The sound is on the Mixer's SOUNDS column, and that column's speaker pins are how loud it is heard: with them out it is only drawn. The Mod matrix has rows for TIME, POSITION, LOW, HIGH, FLOOR and LEVEL while it plays.

### Play

<!-- key: drawn-play -->
Play — how the place that is played goes across the picture

- <!-- key: drawn-play=off --> off — nothing is played
- <!-- key: drawn-play=scan --> scan — from left to right, and again from the left
- <!-- key: drawn-play=back --> back — from right to left
- <!-- key: drawn-play=swing --> swing — there and back
- <!-- key: drawn-play=beat --> beat — from left to right in time with the rack's clock: in a bar, or in two, four or more bars or a half or a quarter of one, whichever is nearest TIME. While the clock stands still it goes at the same pace
- <!-- key: drawn-play=hold --> hold — it stays where it is, and that one column sounds on as a chord. POSITION moves it

### Time

<!-- key: drawn-time -->
Time — how long one pass across the picture takes, in seconds

### Position

<!-- key: drawn-pos -->
Position — how far from the left edge it plays, in percent. With PLAY at hold this moves it by hand, or by a route of the Mod matrix. In the other positions it is added to where the pass is

### Low

<!-- key: drawn-low -->
Low — the pitch of the bottom of the picture, in Hz. Above HIGH, the picture is played standing on its head

### High

<!-- key: drawn-high -->
High — the pitch of the top of the picture, in Hz

### Rows

<!-- key: drawn-rows -->
Rows — how the pitches are spread over the picture's height

- <!-- key: drawn-rows=notes --> notes — an octave is as high everywhere, as on the ANS. The tones are the ANS's too, 72 to the octave
- <!-- key: drawn-rows=hertz --> hertz — so many Hz to each row, as the Spectrogram draws them with its AXIS at hertz: it shows the picture as it is

### Ink

<!-- key: drawn-ink -->
Ink — what in the picture sounds

- <!-- key: drawn-ink=light --> light — what is bright
- <!-- key: drawn-ink=dark --> dark — what is dark, for a drawing on white paper

### Floor

<!-- key: drawn-floor -->
Floor — how bright a spot has to be before it sounds, in percent. With INK at dark, how dark. Turn it up when a gray background is a wall of noise

### Level

<!-- key: drawn-level -->
Level — how loud it is, in percent. The loudest place in a picture is about as loud whatever the picture, so a dark one is not lost

## Picture

<!-- key: picture -->
Picture — six effects for the video, whatever the camera has: a station, a video, a screen or the camera itself. The effects for sound are in the Effects bays.
There are no switches. The first knob of each effect has its name and turns it on: at the end of its travel its readout says off. MIRROR, KEY, COLOR, EDGES and TRAILS have a column each, and FEEDBACK has the row at the bottom. With all of them off the picture is as it came.
What they make is on the monitor and is what the models get: the Video model, BEHIND, SKIN, SRC's video, the Rutt-Etra and the shaders.
The picture goes through MIRROR, KEY, COLOR and EDGES, and then through FEEDBACK and TRAILS. In the last bay, the Levels change it before all of them, and the Magnet bends what comes out.
FEEDBACK has three more knobs on the Feedback module there.
These two are made of the pictures before this one. They go by the video's own time and stand still while it does. On a still picture they go by the clock, until they have come to rest. However far they are turned up, they never get brighter than the picture has been, and they die out once it is gone.
With NEGATIVE on the Feedback module neither is so.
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

## Feedback

<!-- key: feedback -->
Feedback — three more knobs for FEEDBACK of the Picture module, which has to be on for them to do anything.
A camera at its own monitor is a thing that grows patterns: cells, stripes, mazes and spirals. James Crutchfield described them in 1984 (Space-time dynamics in video feedback). FOCUS and NEGATIVE are what they grow by.
Put a picture on, turn FEEDBACK up and NEGATIVE to the middle. ZOOM and TURN wind the pattern into a spiral, inward with ZOOM below 0. With ZOOM, TURN and SIDE at 0 it stands.
[A spiral](https://chaosrack.magnetosphere.net/#video&ivm=lorenz&xfo=1&xfn=0.5&xff=0.4&xfz=-0.5&xft=180) and [a maze](https://chaosrack.magnetosphere.net/#video&ivm=globe&xfo=1&xfg=0.95&xfn=0.7&xff=0.5&xfz=0&xft=0) that it grows out of a model inside.
It feeds on the picture, and once there it goes on by itself, on a still picture too.
The pattern moves, but the picture as a whole does not flash: what comes back is never the picture's own negative, only a gray between the two. SNOW on the Broadcast flickers under it as ever.

### Feedback focus

<!-- key: vfx-fbk-foc -->
Focus — how blurred the picture before comes back. At 0 it is sharp. With NEGATIVE up it is also how large the cells and how wide the stripes are.

### Feedback negative

<!-- key: vfx-fbk-neg -->
Negative — how much of a negative of the picture before, blurred twice as wide, is laid over it. A bright patch then gains on what is round it and darkens it. A little leaves a few rings round what is bright, and from about 0.4 on they fill the picture. At 0 it is off. What was black comes back gray.

### Feedback up

<!-- key: vfx-fbk-up -->
Up — how fast the picture before rises, in heights of the picture a second. Below 0 it sinks. It is to the height what SIDE is to the width.

## Magnet

<!-- key: magnet -->
Magnet — a bar magnet held to the picture tube, as on Nam June Paik's Magnet TV of 1965. It bends the beams, so that the picture turns and stretches about it, and has them land on the wrong dots of color.
It works on the picture of the Video bay, after all the effects, so that all that shows the picture has it bent: the monitor, the Video model, the Rutt-Etra, BEHIND, SKIN, SRC's video and the Video scopes. On the Rutt-Etra it is the picture that is bent and not the lines.
Drag on the bay's monitor to take the magnet along by hand, while it has any strength.
[The globe with a magnet at it](https://chaosrack.magnetosphere.net/#video&ivm=globe&xgs=25&xgx=60&xgy=60) opens with one, to drag.
Near the magnet the colors go round and round, as each beam is thrown over one dot after another. Where the beam does not get to the tube stays dark.
With STRENGTH up its knobs are on the Mod matrix, by mag. It never moves by itself.

### Magnet strength

<!-- key: vfx-mag-str -->
Strength — how strong the magnet is. Above 0 its north pole is at the glass, which turns the picture clockwise, and below 0 the south pole, which turns it the other way. At 0 there is no magnet.

### Magnet distance

<!-- key: vfx-mag-dist -->
Distance — how far the magnet is from the inside of the glass, in percent of half the picture's height. Near, it does much to a small place. Farther off, it does less, to more of the picture.

### Magnet tilt

<!-- key: vfx-mag-tilt -->
Tilt — how far the magnet is laid over, in degrees. At 0 one pole is at the glass and the other behind it. At 90 it lies along the glass with a pole at each end, and the two turn the picture opposite ways. In between is a bit of both.

### Magnet place

<!-- key: vfx-mag-x -->
X — where the magnet is, from left to right: 0 is the middle and 100 the right edge of the picture. Past the edge it still reaches in.

<!-- key: vfx-mag-y -->
Y — where the magnet is, up and down: 100 is the upper edge of the picture. Paik's lay on top of the set, a little above 100.

### Magnet turn

<!-- key: vfx-mag-turn -->
Turn — which way the magnet lies, in degrees counterclockwise. It matters with TILT up.

## Levels

<!-- key: levels -->
Levels — how bright and how colorful the picture of the Video bay is, and its negative. With all six at rest the picture is as it came.
They come first, before MIRROR, KEY and the rest of the Picture module. So a key finds its color in the leveled picture, and EDGES, FEEDBACK, TRAILS and the Rutt-Etra work on it. The FEEDBACK does not go through them again, as INVERT would then turn it over at every picture.
Among themselves they go COLOR, CONTRAST, BRIGHT, GAMMA, STEPS and then INVERT. What KEY makes transparent stays transparent, in the negative as well.
[The Rutt-Etra from a negative](https://chaosrack.magnetosphere.net/#ruttetra&ivm=mandelbulb&gc=8&p.rutt-paints=1&lw=2&rot=-40,0,0&xli=1) opens with INVERT up, so that the dark is what stands out.
With any of them off its rest they are on the Mod matrix, by lev. However fast a route turns them, the picture goes there and back at most three times a second, as more can bring on a seizure in photosensitive epilepsy. A turn by hand is followed as it is.

### Invert

<!-- key: vfx-lev-inv -->
Invert — from the picture, at 0, to its full negative, at 1. Light is dark there, and each color its opposite. Halfway all of it is one gray.

### Bright

<!-- key: vfx-lev-brt -->
Bright — how much light is added to all of the picture, and below 0 taken away. At 0 it is as it came, at 1 white and at -1 black.

### Contrast

<!-- key: vfx-lev-con -->
Contrast — how far light and dark are apart. At 1 it is as it came, at 0 one gray. Above 1 they go apart, and at 2 each of red, green and blue is all or nothing.

### Gamma

<!-- key: vfx-lev-gam -->
Gamma — how bright the middle is, with black and white left as they are. Above 1 it brings out what is in the dark, and below 1 it deepens it.

### Steps

<!-- key: vfx-lev-stp -->
Steps — how many shades are left of each of red, green and blue. With few of them the picture lies in flat patches with an edge between them, and the lines of the Rutt-Etra go up in stairs. At the end of its travel it is off and has them all.

### Color amount

<!-- key: vfx-lev-col -->
Color — how strong the colors are. At 1 they are as they came, at 0 the picture is black and white, and above 1 they are stronger than they were.

## Reveal

<!-- key: reveal -->
Reveal — what the lines of a model open on the pictures of the Video bay's channels: a wipe from one to another, a film on each half of the model, older pictures in its depth, paint that dries.
It works on a model by itself, as the globe or the Lorenz, and on the model inside where Inside's picture is on the Video model or the Video Cube. SRC of the Colors module does not matter to it: with an effect on, the lines are a window on the picture and have no colors of their own.
FROM and TO are two of the six channels, which the Video Cube's CHAN has one after another at the Video bay's knobs. With nothing on any of them yet each gets a model, as on the Video Cube.
What the lines open stays for TIME. TRAIL's persist keeps it for good, and PERSIST's M for as long as its knob says where that is longer.
SRC's N has the far half of the model in negative here too.
It needs the one view with no Grid, Fore at either end and no CRT glow. Otherwise the model is as it is without it.
With an effect on, its knobs are on the Mod matrix, by rev.

### Reveal effect

<!-- key: reveal-effect -->
Effect — what the lines do

- <!-- key: reveal-effect=off --> off — nothing, and it takes no time
- <!-- key: reveal-effect=iris --> iris — the picture of FROM fills the screen and the lines are not seen. S beside TIME has the model wipe it away: the picture of TO shows where the lines have been, the hole grows over TIME until it is all there is, and then that channel is the one that is on. AMOUNT is how softly it comes
- <!-- key: reveal-effect=films --> films — the near part of the model shows the picture of FROM and the far part that of TO. AMOUNT is how much of it is near: at 50 it is the front half
- <!-- key: reveal-effect=depth --> depth — the farther a part of the model is, the older the picture on it. The nearest has it as it is now and the farthest as it was TIME ago. AMOUNT is how softly one of the 24 pictures that it keeps goes over to the next
- <!-- key: reveal-effect=burn --> burn — the lines open only where the picture is bright as they pass. AMOUNT is how bright it has to be: at 0 they open everywhere
- <!-- key: reveal-effect=sound --> sound — the louder the rack is, the longer what the lines open stays, up to TIME, and on a beat the hole jumps open. In silence the lines are as thin as ever. AMOUNT is how well it hears
- <!-- key: reveal-effect=glass --> glass — the model is made of glass, and its surface bends the picture behind it. A globe is a ball that turns the picture upside down with AMOUNT up, and a plate or a film bends it by its waves. AMOUNT is how much it bends
- <!-- key: reveal-effect=brush --> brush — the lines paint. What they paint stays as the picture was at that moment, and dries away over TIME. AMOUNT is how long it stays wet before it fades

<!-- key: rst-reveal-effect -->
Reset — off

### Reveal channels

<!-- key: reveal-from -->
From — the channel of the first picture

- <!-- key: reveal-from=video --> video — the one at the Video bay's knobs, or for a model inside, which is that one itself, the next that has a picture

<!-- key: rst-reveal-from -->
Reset — video

<!-- key: reveal-to -->
To — the channel of the second picture, which iris and films have

- <!-- key: reveal-to=next --> next — the next after FROM that has a picture, so that one iris after another goes through all of them. With a channel's number, TO goes to where the iris came from, and the next goes back

<!-- key: rst-reveal-to -->
Reset — next

- <!-- key: reveal-channel=N --> {number} — channel {number}, where it has a picture

### Reveal amount

<!-- key: reveal-amount -->
Amount — how strong the effect is. What it is, EFFECT says at each position

### Reveal width

<!-- key: reveal-width -->
Width — how far beside itself each line opens, or how wide the brush is. At 0 the lines are as wide as LINE has them

### Reveal time

<!-- key: reveal-time -->
Time — in seconds: how long the iris takes, how long what the lines opened stays, how old the picture is in the farthest depth, and how long paint takes to dry

- <!-- key: trio.reveal-time=0 --> S — start: the iris opens, from FROM to TO. Pressed again it goes back to where it began

<!-- key: reveal-start -->
Start — the iris opens, as with S beside TIME. It is off again when the iris is open

## Video scopes

<!-- key: video-scopes -->
Video scopes — the two instruments that a television studio looks at its picture with, and the picture itself beside them. They show what the Video bay has on, whatever source it is from, as the Broadcast and the effects of the Picture module leave it.
The waveform monitor, on the left, shows how bright the picture is. Across is across the picture, and up is brighter: the line at 0 is black and the one at 100 is white. The vectorscope, in the middle, shows which colors there are: the hue is the direction from the middle and the strength is the distance. Grays are all at the middle.
The knobs under each screen are that screen's. LEVEL and RATE are the test patterns', which are with the Video bay's SOURCE on TEST. While that source is chosen the two are on the Mod matrix as tst lvl and tst rate.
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
The picture that is read, whole. With LINE on one line, that line is marked and the rest is darker. While the Drawn sound plays, an upright line is the place that it plays.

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

## Camera

<!-- key: cubecam -->
Camera — the camera at the Video Solids. With FACES on held it films the model inside, and its picture is thrown on the faces from where it stands. So the model seems to be inside the cube from there, and is paint on the faces from anywhere else.
It starts from where you look as FACES comes to held. X, Y and Z move it about the cube, and their speeds keep it moving, while the View turns the cube in the room. Whenever it comes past your own eye, the picture falls into place.
The TV's monitor has what it films. SCREEN puts its view of the cube on the scene.
With the Inside module's FRAME on rack it films the same side of the model wherever it goes. On picture the model stands fixed in the cube, and the camera goes round it.
With any other FACES it does nothing.

### Screen

<!-- key: cubecam-screen -->
Screen — whose view the scene has, yours or the camera's

- <!-- key: cubecam-screen=room --> room — yours: the cube as it turns in the room
- <!-- key: cubecam-screen=camera --> camera — the camera's: the cube goes round before it, and the picture on it is always right. A drag on the scene moves the camera

<!-- key: rst-cubecam-screen -->
Reset — room

### Camera turn

<!-- key: cubecam-x -->
X — moves the camera over and under the cube, in degrees. The knob goes round and round, and the cap in its middle and the small knob are the speed, as at X of the View

<!-- key: rst-cubecam-x -->
Reset — 0, and still

<!-- key: cubecam-rate-x -->
X speed — how fast the camera goes on over the cube. A hand on the angle stops it

<!-- key: cubecam-y -->
Y — moves the camera around the cube, in degrees. The knob goes round and round, and the cap in its middle and the small knob are the speed, as at Y of the View

<!-- key: rst-cubecam-y -->
Reset — 0, and still

<!-- key: cubecam-rate-y -->
Y speed — how fast the camera goes on around the cube. A hand on the angle stops it

<!-- key: cubecam-z -->
Z — tips the camera to its side, in degrees. The knob goes round and round, and the cap in its middle and the small knob are the speed, as at Z of the View

<!-- key: rst-cubecam-z -->
Reset — 0, and still

<!-- key: cubecam-rate-z -->
Z speed — how fast the camera goes on tipping. A hand on the angle stops it

## Input

<!-- key: input-select -->
Input — what the knobs have: the scene, or one of the rack's twenty inputs by itself. An input is a channel of the Video bay, with its own SOURCE: a station, a file, a camera, a test picture or a model.
On an input the Monitor above shows it alone, bay 1 has its SOURCE, KIND and TUNE and the knobs of the model on it, and the View turns that model. The model on the scene stays as it is.
So several streams are opened one after the other, each on an input. The Video Solids put them on their faces, in a row or in a ring, the Reveal module goes from one to another, and SRC on VIDEO colors a model with one.

- <!-- key: input-select=scene --> scene — the model on the screen, with everything on it. LAYER goes to outer

<!-- key: rst-input-select -->
Reset — the scene

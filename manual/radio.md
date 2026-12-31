# Radio

## Radio

<!-- key: radio -->
Radio — a tuner for internet radio stations from the Radio Browser directory (radio-browser.info), played into the rack in place of what it was listening to, together with the rack's own instruments, so every model draws them.
Choose a country and an area, and optionally a name or genre. The stations found stand on the dial: on FM or AM at the frequency their name gives, as WRR 101.1 FM does, and the rest on NET in order of name. Tuning to one puts it on air.
A station plays here only if it lets other sites read its sound (CORS), as most do; one that does not says so, and chaosrack serve --stream relays it from the page's own site.
Served by chaosrack serve, the page asks the directory through its own server, which waits out the directory's busy spells and keeps its answers for every page it serves.
The station on air is in the page's link, as station= and its directory id, so a link opens on that station.
FIND also takes the address of a sound or of a stream, and plays it as a station.
It shares its bay with the Video, as one receiver. Each has controls of its own and works without the other, but one of the two is heard at a time: whichever was put on last.
FILE plays songs of your own in place of stations: press LOAD, or drop songs or a folder on the page. They stay on this device, and no link ever names one. chaosrack serve --music FOLDER has that folder's songs on the dial on every visit. Give --music again for more folders.
A native rack plays stations and addresses through ffmpeg, which has to be installed. Without it the status line says so. Its FILE band has the folders given with --music and what LOAD opens, wav files played by itself and other kinds by ffmpeg. Files and folders dropped on the window load too, on X11.
A rack that draws its own panel in a browser (/canvas/ and /gio/) shows the stations on the dial and plays none.

### Band

<!-- key: radio-band -->
Band — FM, AM, NET or FILE: the band on the dial. FM and AM hold the stations whose names give a frequency, as WRR 101.1 FM does; NET holds the internet-only stations; FILE holds songs of your own. Click its display for the list, which says how many were found on each. A preset or a link on another band turns it there

<!-- key: rst-radio-band -->
Reset — the first band with stations found. Of the three buttons, + and − turn to the next band and the one before, and 0 goes to the first band with stations found

### Country

<!-- key: radio-country -->
Country — the country to look in. Turn it, or click its display for the list, which says how many stations the directory has in each

<!-- key: rst-radio-country -->
Reset — the United States, where the directory has the most stations. Of the three buttons, + and − turn to the next country and the one before, and 0 goes to the United States

<!-- key: radio-state -->
Area — narrow the country to one state or region, or all of it. The directory's states are typed in by whoever added each station, so only those with a few stations are offered

<!-- key: rst-radio-state -->
Reset — every area, the whole country. Of the three buttons, + and − turn to the next area and the one before, and 0 goes back to every area

### Find

<!-- key: radio-find -->
Find — a station's name, or a genre such as jazz or news. A name is tried first, then a genre. Enter searches.
Or paste the address of a sound, such as https://example.com/song.mp3 or a station's stream, and press Enter: it goes on air, by itself on the dial. A file has POS and LOOP and goes off at its end. A stream runs on. MEM stores it on a preset, and the page's link carries it as radio=. A link's address waits until POWER is pressed.
An address goes to its own site and to no search. If that site lets no other page read it, the page of chaosrack serve on your own machine gets it through its server.
The address of a web page, as a SoundCloud, Bandcamp or YouTube page's, plays only with --page-links, given to chaosrack serve or to a native rack, which finds the sound on it. An album's tracks then stand on the dial in their order and play one after another. Elsewhere the status line says that it is a page

<!-- key: radio-search -->
Search — look for stations in the country and area, matching what Find says, or play the address in Find

### Dial

<!-- key: radio-dial -->
Dial — the band from the bottom up, and the needle across it. The station's name and how it is doing are on the lines under the monitor, beside the Video's

<!-- key: radio-now -->
The station the needle is on, or the song, on two lines. The pointer resting on it shows a longer name whole

<!-- key: radio-scale -->
The dial — the band BAND is on, from the bottom up, with a tick for each station. FM and AM are printed in MHz and kHz, with each station at its frequency. NET, for stations with none, is lettered where the names that start with each letter begin. FILE is numbered, song by song.
Press or drag along it to tune to the nearest station, or turn the wheel over it a station at a time, up the dial as it turns up

<!-- key: radio-status -->
How the station on air is doing: tuning, on air with its bit rate and codec, or why it will not play here. For a song, how far it is and how long. A song this browser cannot play says so, and after two seconds the next one starts

<!-- key: radio-presets -->
Presets — six stations kept in this browser, from anywhere in the directory

<!-- key: radio-mem -->
MEM — press it, then a preset key, to store the station on air there. Songs cannot be stored

<!-- key: radio-preset -->
A preset — puts the station stored here on air. Its tooltip names it

### Load

<!-- key: radio-load -->
Load — songs of your own on the FILE band, in place of those loaded before. The first starts at once, or any of them with Shuffle on. Songs and folders dropped anywhere on the page load too. A page cannot keep them: load them again on the next visit

<!-- key: radio-load-songs -->
Songs — pick one song or several on this device

<!-- key: radio-load-folder -->
Folder — pick a folder: every song in it and in the folders inside it, up to 10,000

<!-- key: radio-tuned -->
Tuned — lit while a station is on air, blinking while it is tuning

<!-- key: radio-count -->
How many songs are on the dial, up to 999, or how many stations: those found on the band shown that this page can play. Plain http streams on an https page are left out, and HLS streams in a browser that does not play them, such as Firefox

### Tune

<!-- key: radio-tune -->
Tune — turn to move the needle along the dial a station at a time; its display reads the frequency, the name on NET, or the song's number on FILE. The station or song is put on air when the knob rests on it

<!-- key: rst-radio-list -->
Reset — the first station on the band. Of the three buttons, + and − seek the next station and the one before, and 0 is the power, lit while a station is on air

<!-- key: radio-list -->
The stations on the dial, in order of name, or the songs, folder by folder

### Position

<!-- key: radio-pos -->
Position — where the song on air is, on the ring and on the display in minutes and seconds. Turn it to go somewhere else in the song, which moves once the knob rests. It does nothing for a station

<!-- key: rst-radio-pos -->
Reset — the start of the song

<!-- key: radio-seek -->
Seek — the station or song before or after the one on air

<!-- key: radio-prev -->
Prev — the station or song before this one on the dial. With Shuffle on, back through the songs that were played

<!-- key: radio-next -->
Next — the station or song after this one on the dial. With Shuffle on, the next in its order

<!-- key: radio-power -->
Power — off takes the station off air and gives the rack back what it was listening to; on puts the last one back on. On FILE it plays the song the needle is on, and goes on from where it was turned off

<!-- key: radio-loop -->
Loop — on, the song on air plays again and again. Off, the next song starts when one ends, and after the last one the Radio goes off. It is for songs, not stations

<!-- key: radio-shuffle -->
Shuffle — on, the songs play in a random order without end: each comes once before any comes again. The song on air plays on. Prev goes back through what was played, and Power starts with any song. TUNE and its + and − still go along the dial, and Loop still repeats the one song. Off, the dial's order goes on from the song on air

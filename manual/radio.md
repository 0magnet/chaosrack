# Radio

## Radio

<!-- key: radio -->
Radio — internet radio stations from the Radio Browser directory (radio-browser.info), played into the rack in place of the microphone, so every model draws them.
Pick where, and optionally a name or genre; the stations found are listed most listened to first, and choosing one puts it on air.
A station plays here only if it lets other sites read its sound (CORS), as most do; one that does not says so, and chaosrack serve --stream relays it from the page's own site.
Served by chaosrack serve, the page asks the directory through its own server, which waits out the directory's busy spells and keeps its answers for every page it serves.
The station on air is in the page's link, as station= and its directory id, so a link opens on that station.

### Where

<!-- key: radio-country -->
Country — where to look. The number beside each is how many stations the directory lists there

<!-- key: radio-state -->
State — narrow the country to one state or region, or any state. The directory's states are typed in by whoever added each station, so only those with a few stations are offered

### Find

<!-- key: radio-find -->
Find — a station's name, or a genre such as jazz or news. A name is tried first, then a genre. Enter searches

<!-- key: radio-search -->
Search — look for stations where the lists say, matching what Find says

### Stations

<!-- key: radio-count -->
How many stations were found that this page can play. Plain http streams on an https page are left out, and HLS streams in a browser that does not play them, such as Firefox

<!-- key: radio-list -->
Stations — the ones found, most listened to first, with their bit rate and codec. Choose one to put it on air

### On air

<!-- key: radio-air -->
On air — the station playing, and how it is doing

<!-- key: radio-now -->
The station on air

<!-- key: radio-status -->
How the station on air is doing: tuning, on air, or why it will not play here

<!-- key: radio-tune -->
Tune — step through the stations found, or stop

<!-- key: radio-prev -->
Prev — the station before this one in the list

<!-- key: radio-next -->
Next — the station after this one in the list

<!-- key: radio-stop -->
Stop — take the station off air, leaving silence

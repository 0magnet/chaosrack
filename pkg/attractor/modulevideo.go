package attractor

// VideoScreen is the Video bay's monitor.
const VideoScreen = "video-screen"

// The Video bay's switches.
const (
	videoAll   = "video-all"
	videoSound = "video-sound"
	videoLoop  = "video-loop"
	videoPower = "video-power"
	// VideoMonitor is the screen's own, and what is on goes on without it.
	VideoMonitor = "video-monitor"
)

// moduleVideo is the Video, whose panel is in the markup with the Radio's: the two
// share a bay as one receiver.
// ALL is in no link, and Reset All puts it off. SOUND stays, as putting it on may
// take a station off the air.
var moduleVideo = RackModule{
	Title: "Video", Section: secVideo, Page: "play", InAudioRack: true,
	Screen: ModuleScreen{ID: VideoScreen},
	Switches: []ModuleSwitch{{ID: videoAll, Label: "all"}, {ID: videoSound, Label: "sound", Kept: true}, {ID: videoLoop, Label: "loop", LinkKey: "vlp"},
		{ID: VideoMonitor, Label: "monitor", LinkKey: "vmn", FirstOn: true}},
	Presses: []ModulePress{{ID: "video-share", Label: "share"}},
}

// VideoControls begins the ids of the bay's controls. A scene sets none of them:
// a link can name a scene, and what is on the monitor is a hand's to choose.
const VideoControls = "video-"

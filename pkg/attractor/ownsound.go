package attractor

// MixEchoID is the Mixer's ECHO switch: whether what the rack plays itself is
// in the capture a second time, as it comes back from the speakers.
const MixEchoID = "mixer-echo"

// DrawnAheadMostMS is how much sooner than it is heard a sound of the rack's
// own may be drawn, in milliseconds. It is known as long before it is heard as
// the output takes: some 40 ms on a computer's speakers, more on Bluetooth. A
// picture that leads its sound by less than 45 ms is not noticed
// (ITU-R BT.1359-1).
const DrawnAheadMostMS = 40

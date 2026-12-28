// The player in an audio thread, or without one on the page's: what it is sent, and where
// it says it is.
class DrawnSoundCore {
	constructor(rate, tell) { this.player = NewPlayer(rate); this.tell = tell; this.on = true; this.said = 0; }
	hear(m) {
		if (m.end) this.on = false;
		if (m.set) this.player.Set(Object.assign(new Settings(), m.set));
		if (m.heard) this.player.Hear(Object.assign(new Heard(), m.heard));
		if (m.by) this.player.Follow(this.player.Run() + m.by);
	}
	run(out, when) {
		if (this.on && this.player.Sounding()) {
			this.player.Next(out);
			if ((this.said += out.length) >= 1024) {
				this.said = 0;
				this.tell({ at: this.player.At(), run: this.player.Run(), when });
			}
		}
		return this.on;
	}
}

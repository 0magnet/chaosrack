// The microphone recorded sample by sample beside one sweep on out. A recording may be
// late, so each piece says which frame of the context it begins at.
const line = { error: "", rate: 0, have: 0, left: null, right: null };
let at = -1, stream, source, node, sounding, gain, closed = false;
const fail = (why) => { line.error = line.error || why; };
const hear = (frame, l, r) => {
	line.rate = ctx.sampleRate;
	if (at < 0 || line.have >= line.left.length) return;
	const from = frame - at, skip = Math.max(0, -from);
	if (skip >= l.length) return;
	if (from > line.have) { fail("the sound broke off"); return; }
	const n = Math.min(l.length - skip, line.left.length - from - skip);
	line.left.set(l.subarray(skip, skip + n), from + skip);
	line.right.set(r.subarray(skip, skip + n), from + skip);
	line.have = from + skip + n;
};
const earNew = async () => {
	if (!ctx.audioWorklet || typeof AudioWorkletNode === "undefined") {
		const n = ctx.createScriptProcessor(4096, 2, 1);
		let frame = -1;
		n.onaudioprocess = (e) => {
			if (frame < 0) frame = Math.round(e.playbackTime * ctx.sampleRate);
			hear(frame, e.inputBuffer.getChannelData(0).slice(), e.inputBuffer.getChannelData(e.inputBuffer.numberOfChannels - 1).slice());
			frame += e.inputBuffer.length;
		};
		return n;
	}
	if (!ctx.chaosrackRoomEar) {
		const url = URL.createObjectURL(new Blob([worklet], { type: "application/javascript" }));
		ctx.chaosrackRoomEar = ctx.audioWorklet.addModule(url).finally(() => URL.revokeObjectURL(url));
	}
	await ctx.chaosrackRoomEar;
	const n = new AudioWorkletNode(ctx, "chaosrack-room-ear", { outputChannelCount: [1] });
	n.port.onmessage = (e) => hear(e.data.frame, e.data.left, e.data.right);
	return n;
};
const open = async () => {
	if (!navigator.mediaDevices) { fail("no microphone here"); return; }
	const plain = { echoCancellation: false, noiseSuppression: false, autoGainControl: false };
	stream = await navigator.mediaDevices.getUserMedia({ audio: { ...plain, channelCount: 2 }, video: false });
	if (closed) { line.close(); return; }
	const track = stream.getAudioTracks()[0];
	if (track && track.getSettings().echoCancellation) { fail("input cancels echoes"); return; }
	const ear = await earNew();
	if (closed) return;
	node = ear;
	source = ctx.createMediaStreamSource(stream);
	source.connect(node);
	node.connect(ctx.destination); // silent, and has it run
	setTimeout(() => { if (!line.rate) fail("no sound comes in"); }, 4000);
};
line.play = (samples, seconds) => {
	const buffer = ctx.createBuffer(1, samples.length, ctx.sampleRate);
	buffer.copyToChannel(samples, 0);
	line.left = new Float32Array(Math.ceil(seconds * ctx.sampleRate));
	line.right = new Float32Array(line.left.length);
	line.have = 0;
	at = Math.ceil((ctx.currentTime + 0.1) * ctx.sampleRate);
	sounding = ctx.createBufferSource();
	sounding.buffer = buffer;
	gain = ctx.createGain();
	sounding.connect(gain).connect(out);
	sounding.start(at / ctx.sampleRate);
};
line.bytes = (samples) => new Uint8Array(samples.buffer);
line.close = () => {
	closed = true;
	at = -1;
	if (stream) stream.getTracks().forEach((t) => t.stop());
	if (source) source.disconnect();
	if (node) node.disconnect();
	if (sounding) {
		gain.gain.setTargetAtTime(0, ctx.currentTime, 0.003);
		sounding.stop(ctx.currentTime + 0.03);
	}
	stream = source = node = sounding = undefined;
};
if (listen) open().catch((e) => fail({ NotAllowedError: "microphone not allowed", NotFoundError: "no microphone" }[e.name] || "microphone: " + e.name));
return line;

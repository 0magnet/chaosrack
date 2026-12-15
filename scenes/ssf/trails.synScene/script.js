// The point's place and hue, worked out once a frame: it circles the
// middle, and jumps to a new angle on each beat or on the scatter bang.

var angle = 0;
var target = 0;
var hue = 0;

function jump() {
  target = angle + Math.PI * (0.5 + Math.random());
}

function onScatter(value, previous) {
  jump();
}

function setup() {
  onOffToOn("scatter", "onScatter");
  onOffToOn("syn_OnBeat", "onScatter");
  setUniform("dot_pos", 0, 0);
  setUniform("dot_hue", 0);
  setUniform("trail_fade", fade);
}

function update(dt) {
  angle += (target - angle) * Math.min(1, dt * 6) + dt * 0.5;
  target += dt * 0.5;
  hue += dt * hue_speed;
  var r = orbit * (0.8 + 0.4 * syn_BassLevel);
  setUniform("dot_pos", [Math.cos(angle) * r, Math.sin(angle) * r]);
  setUniform("dot_hue", hue);
  // fade is what a frame keeps at 60 a second.
  setUniform("trail_fade", Math.pow(fade, dt * 60));
}

/* The boot preview: something to watch while the rack loads.

   The page takes seconds to come up, nearly all of it the Go program building
   the panel, and until now those seconds were a black screen. This draws the
   rack's own kind of picture in the meantime -- a strange attractor, a map or
   a figure, one at a time in a random order, each held for a few seconds --
   in plain JavaScript, so it is running before the WebAssembly has even
   arrived. Only models that need no audio: there is no sound yet.

   Two places, as the pointer decides. Over the page, the pointer becomes the
   preview: a CSS cursor image, which the browser moves with the mouse even
   while the main thread is busy. Anywhere else, the preview is drawn in the
   middle of the page instead. That one is drawn by a worker on an
   OffscreenCanvas, because the Go program holds the main thread for long
   stretches while it builds, and a picture drawn from the main thread would
   stand still exactly when it is wanted. The cursor's picture can only change
   when the main thread is free, so between those moments it holds still --
   still a picture of the model, and still following the hand.

   Both draw the same model at the same moment without talking: the order is
   shuffled from one seed and the model is chosen by the clock.

   Under the picture is how far the loading is: how much of the program has
   arrived, counted by __crBootWatch, then which of its steps the program has
   reached, which it says through __crBootStep (pkg/attractor's bootMark). The
   worker writes it, so it moves while the main thread is held.

   The Go program calls __crBootDone when the rack is up, and the preview is
   gone with the rack's first frame. */
(function () {
  'use strict';
  if (window.__crBootDone) return;

  // models is shared with the worker by its source text, so it may use
  // nothing from outside itself.
  function models() {
    function flow(name, f, p0, dt, steps) {
      return { name: name, kind: 'flow', f: f, p0: p0, dt: dt, steps: steps || 4 };
    }
    function map2(name, g, p0) {
      return { name: name, kind: 'map', g: g, p0: p0 };
    }
    return [
      flow('Lorenz', function (x, y, z) { return [10 * (y - x), x * (28 - z) - y, x * y - 8 / 3 * z]; }, [0.1, 0, 0], 0.005),
      flow('Rössler', function (x, y, z) { return [-y - z, x + 0.2 * y, 0.2 + z * (x - 5.7)]; }, [0.1, 0, 0], 0.012),
      flow('Aizawa', function (x, y, z) {
        return [(z - 0.7) * x - 3.5 * y, 3.5 * x + (z - 0.7) * y,
          0.6 + 0.95 * z - z * z * z / 3 - (x * x + y * y) * (1 + 0.25 * z) + 0.1 * z * x * x * x];
      }, [0.1, 0, 0], 0.01),
      flow('Thomas', function (x, y, z) {
        var b = 0.208186;
        return [Math.sin(y) - b * x, Math.sin(z) - b * y, Math.sin(x) - b * z];
      }, [0.1, 0, 0], 0.06),
      flow('Halvorsen', function (x, y, z) {
        var a = 1.89;
        return [-a * x - 4 * y - 4 * z - y * y, -a * y - 4 * z - 4 * x - z * z, -a * z - 4 * x - 4 * y - x * x];
      }, [-1.48, -1.51, 2.04], 0.005),
      flow('Chen', function (x, y, z) { return [35 * (y - x), (28 - 35) * x - x * z + 28 * y, x * y - 3 * z]; }, [-10, 0, 37], 0.002, 12),
      flow('Dadras', function (x, y, z) { return [y - 3 * x + 2.7 * y * z, 1.7 * y - x * z + z, 2 * x * y - 9 * z]; }, [1, 1, 0], 0.006),
      flow('Sprott B', function (x, y, z) { return [y * z, x - y, 1 - x * y]; }, [0.1, 0, 0], 0.02),
      flow('Lissajous', null, null, 0),
      map2('Clifford', function (x, y) { return [Math.sin(-1.4 * y) + Math.cos(-1.4 * x), Math.sin(1.6 * x) + 0.7 * Math.cos(1.6 * y)]; }, [0.1, 0.1]),
      map2('de Jong', function (x, y) { return [Math.sin(1.4 * y) - Math.cos(-2.3 * x), Math.sin(2.4 * x) - Math.cos(-2.1 * y)]; }, [0.1, 0.1])
    ];
  }

  // preview draws the models on a canvas. It is shared with the worker by its
  // source text too. seed and t0 make every copy pick the same model at the
  // same time; trail is how many points a flow's trail keeps.
  function preview(ctx, seed, t0, trail, caption) {
    var ms = models(), HOLD = 3600, FADE = 450, TILT = 0.35;
    // The order: ms shuffled by a small seeded generator.
    var order = ms.map(function (_, i) { return i; }), s = seed >>> 0;
    function rnd() { s = (s * 1664525 + 1013904223) >>> 0; return s / 4294967296; }
    for (var i = order.length - 1; i > 0; i--) { var j = Math.floor(rnd() * (i + 1)), t = order[i]; order[i] = order[j]; order[j] = t; }

    var cur = -1, m = null, pts = [], state = null, box = null, born = 0;

    // fit runs a model on past its transient and measures it, so each is
    // drawn to fill the canvas whatever its own scale.
    function start(k, now) {
      cur = k; m = ms[order[k % order.length]]; pts = []; born = now;
      if (m.kind === 'map') {
        state = m.p0.slice();
        for (var i = 0; i < 100; i++) state = m.g(state[0], state[1]);
        box = measure(function () { state = m.g(state[0], state[1]); return [state[0], state[1], 0]; }, 4000, false);
      } else if (m.f) {
        state = m.p0.slice();
        for (var n = 0; n < 3000; n++) step();
        box = measure(function () { step(); return state; }, 24000, true);
        // The trail whole from the start, not grown a few points a frame.
        for (var q = 0; q < trail; q++) { step(); pts.push(state[0], state[1], state[2]); }
      } else {
        var u = 0;
        box = measure(function () { u += 0.002; return lissajous(u * Math.PI * 2, u * 3); }, 2000, true);
        state = [0];
      }
    }
    function lissajous(t, ph) { return [Math.sin(3 * t + ph), Math.sin(2 * t), Math.sin(5 * t + ph / 2)]; }
    function step() {
      // Midpoint (RK2): stable enough at these steps, and cheap.
      var x = state[0], y = state[1], z = state[2], h = m.dt;
      var k = m.f(x, y, z);
      var k2 = m.f(x + k[0] * h / 2, y + k[1] * h / 2, z + k[2] * h / 2);
      state = [x + k2[0] * h, y + k2[1] * h, z + k2[2] * h];
      if (!isFinite(state[0]) || Math.abs(state[0]) > 1e4) state = m.p0.slice();
    }
    // measure fits the model's points to the canvas. A turning picture is
    // fitted to how far a point can reach at ANY turn: out to its distance
    // from the axis across, and up and down to its height tipped by TILT
    // plus that distance tipped the other way. The box's half-width alone let
    // a corner swing a third again past it, off the edge of the canvas.
    function measure(next, n, turn) {
      var lo = [1e9, 1e9, 1e9], hi = [-1e9, -1e9, -1e9], ps = [];
      for (var i = 0; i < n; i++) {
        var p = next();
        ps.push(p[0], p[1], p[2]);
        for (var a = 0; a < 3; a++) { if (p[a] < lo[a]) lo[a] = p[a]; if (p[a] > hi[a]) hi[a] = p[a]; }
      }
      var c = [(lo[0] + hi[0]) / 2, (lo[1] + hi[1]) / 2, (lo[2] + hi[2]) / 2];
      var r = Math.max(hi[0] - lo[0], hi[1] - lo[1]) / 2;
      if (turn) {
        var ct = Math.cos(TILT), st = Math.sin(TILT);
        r = 0;
        for (var j = 0; j < ps.length; j += 3) {
          var d = Math.hypot(ps[j] - c[0], ps[j + 1] - c[1]);
          r = Math.max(r, d, Math.abs(ps[j + 2] - c[2]) * ct + d * st);
        }
      }
      return { c: c, r: (r || 1) * 1.1 };
    }

    // done names the model under it, where there is room for a caption:
    // drawn with it, so the name is the picture's whichever thread draws.
    function done(w, h, far, bare) {
      if (caption) {
        ctx.globalAlpha = 1;
        ctx.globalCompositeOperation = 'source-over';
        ctx.font = Math.round(h / 40) + 'px monospace';
        ctx.textAlign = 'center';
        ctx.fillStyle = '#8ab';
        // Spaced out with hair spaces, as the panel's own legends are.
        var words = (far ? far.words : 'loading') + (bare ? '' : ' · ' + m.name);
        ctx.fillText(words.toUpperCase().split('').join(' '), w / 2, h - h / 60);
        if (far && far.part >= 0) {
          var top = h - h / 20 - h / 60, wide = Math.max(1, Math.round(h / 260));
          ctx.fillStyle = '#1c2733';
          ctx.fillRect(w / 4, top, w / 2, wide);
          ctx.fillStyle = '#4a90c0';
          ctx.fillRect(w / 4, top, w / 2 * Math.min(1, far.part), wide);
        }
      }
      return m.name;
    }

    // frame draws the picture at time now (ms) on a w by h canvas, with far,
    // how far the loading is: {words, part}, part from 0 to 1 or -1 when it
    // is not known. bare leaves the picture out and keeps the words.
    return function frame(now, w, h, far, bare) {
      // Never before the first model: a frame's timestamp is when the frame
      // began, which can be a little before t0 was read, and k = -1 is cur's
      // starting value, so nothing was started and box was still null.
      var k = Math.max(0, Math.floor((now - t0) / HOLD));
      if (k !== cur) start(k, now);
      if (bare) {
        ctx.clearRect(0, 0, w, h);
        return done(w, h, far, bare);
      }
      var age = now - born, life = HOLD - (now - t0 - k * HOLD);
      var alpha = Math.min(1, age / FADE, life / FADE);
      var size = Math.min(w, h), sc = size / 2 / box.r, cx = w / 2, cy = h / 2;
      ctx.clearRect(0, 0, w, h);
      ctx.globalAlpha = Math.max(0, alpha);
      ctx.globalCompositeOperation = 'lighter';
      ctx.lineWidth = Math.max(1.2, size / 170);
      ctx.lineJoin = 'round';

      if (m.kind === 'map') {
        // A map has no path between iterates: points, gathering.
        var per = trail > 600 ? 600 : 120, cap = trail > 600 ? 20000 : 2500;
        for (var i = 0; i < per && pts.length < cap; i++) { state = m.g(state[0], state[1]); pts.push(state[0], state[1]); }
        var d = Math.max(1, size / 300);
        for (var p = 0; p < pts.length; p += 2) {
          var u = p / pts.length;
          ctx.fillStyle = 'hsla(' + (200 + 140 * u) + ',100%,70%,' + (trail > 600 ? 0.7 : 0.95) + ')';
          ctx.fillRect(cx + (pts[p] - box.c[0]) * sc, cy - (pts[p + 1] - box.c[1]) * sc, d, d);
        }
        return done(w, h, far);
      }

      // A flow, or the figure: a trail, turning slowly about the vertical.
      if (m.f) {
        for (var n = 0; n < m.steps; n++) { step(); pts.push(state[0], state[1], state[2]); }
        if (pts.length > trail * 3) pts.splice(0, pts.length - trail * 3);
      } else {
        // Lissajous: a 3:2:5 figure whose phase drifts, drawn whole.
        pts = [];
        var ph = (now - born) / 2000;
        for (var q = 0; q <= trail; q++) {
          var L = lissajous(q / trail * Math.PI * 2, ph);
          pts.push(L[0], L[1], L[2]);
        }
      }
      var th = (now - t0) / 5000, co = Math.cos(th), si = Math.sin(th);
      var ct = Math.cos(TILT), st = Math.sin(TILT);
      var nPts = pts.length / 3, seg = Math.max(1, Math.ceil(nPts / 48));
      for (var a = 0; a + 1 < nPts; a += seg) {
        ctx.beginPath();
        for (var b = a; b <= Math.min(a + seg, nPts - 1); b++) {
          var X = pts[b * 3] - box.c[0], Y = pts[b * 3 + 1] - box.c[1], Z = pts[b * 3 + 2] - box.c[2];
          // Turn about z (the flows' long axis stands up), then tilt.
          var x1 = X * co - Y * si, y1 = X * si + Y * co;
          var sx = cx + x1 * sc, sy = cy - (Z * ct - y1 * st) * sc;
          if (b === a) ctx.moveTo(sx, sy); else ctx.lineTo(sx, sy);
        }
        var v = a / nPts;
        ctx.strokeStyle = 'hsla(' + (340 - 150 * v) + ',100%,' + (58 + 17 * v) + '%,' + (0.6 + 0.4 * v) + ')';
        ctx.stroke();
      }
      return done(w, h, far);
    };
  }

  var seed = (Math.random() * 4294967296) >>> 0, t0 = performance.now();
  var root = document.documentElement;

  // The layer: the whole window, over everything, so the pointer is the
  // preview wherever it is on the page. The page under it is not usable yet.
  var layer = document.createElement('div');
  layer.id = 'cr-boot';
  layer.setAttribute('aria-label', 'Loading');
  layer.style.cssText = 'position:fixed;inset:0;z-index:2147483646;cursor:progress;transition:opacity .35s;';
  var stage = document.createElement('div');
  stage.style.cssText = 'position:absolute;left:50%;top:50%;width:min(60vmin,520px);height:min(60vmin,520px);transform:translate(-50%,-50%);pointer-events:none;';
  var big = document.createElement('canvas');
  big.style.cssText = 'width:100%;height:100%;display:block;';
  stage.appendChild(big);
  layer.appendChild(stage);
  (document.body || root).appendChild(layer);

  var dpr = Math.min(2, window.devicePixelRatio || 1);
  var px = Math.round(Math.min(Math.min(innerWidth, innerHeight) * 0.6, 520) * dpr);
  big.width = big.height = px;

  // The page's preview: in a worker where there is one, so it keeps moving
  // while the main thread builds the rack; here otherwise.
  var worker = null, bigFrame = null;
  if (big.transferControlToOffscreen && window.Worker && window.Blob) {
    try {
      var src = models.toString() + '\n' + preview.toString() + '\n' +
        'var draw = null, c = null, on = true, live = true, ticking = false, far = null;\n' +
        'function tick() {\n' +
        '  ticking = false;\n' +
        '  if (!live) return;\n' +
        '  draw(performance.now(), c.width, c.height, far, !on);\n' +
        '  ticking = true;\n' +
        '  requestAnimationFrame(tick);\n' +
        '}\n' +
        'onmessage = function (e) {\n' +
        '  var d = e.data;\n' +
        '  if (d.canvas) {\n' +
        '    c = d.canvas;\n' +
        '    draw = preview(c.getContext("2d"), d.seed, d.t0 - performance.timeOrigin + d.origin, 3000, true);\n' +
        '  }\n' +
        '  if (d.on !== undefined) on = d.on;\n' +
        '  if (d.far) far = d.far;\n' +
        '  if (d.live !== undefined) live = d.live;\n' +
        '  if (live && draw && !ticking) { ticking = true; requestAnimationFrame(tick); }\n' +
        '};\n';
      var off = big.transferControlToOffscreen();
      worker = new Worker(URL.createObjectURL(new Blob([src], { type: 'text/javascript' })));
      // The worker's clock starts at its own timeOrigin: t0 and the page's
      // origin go with the canvas so both clocks name the same moment.
      worker.postMessage({ canvas: off, seed: seed, t0: t0, origin: performance.timeOrigin, live: !document.hidden }, [off]);
      // A worker's frames are not throttled with a hidden page, so the
      // preview stops itself while nobody can see it.
      document.addEventListener('visibilitychange', function () {
        if (worker) worker.postMessage({ live: !document.hidden });
      });
    } catch (e) {
      worker = null;
    }
  }
  if (!worker) bigFrame = preview(big.getContext('2d'), seed, t0, 3000, true);

  // The cursor: the same picture, small, made into a cursor image a few times
  // a second whenever the main thread has a moment.
  var CUR = 64, small = document.createElement('canvas');
  small.width = small.height = CUR;
  var smallFrame = preview(small.getContext('2d'), seed, t0, 420), lastCur = 0;

  // Over the page the pointer is the preview, and the middle of the page
  // keeps only the words; off it, the middle shows the picture too.
  var over = false;
  function setOver(v) {
    if (v === over) return;
    over = v;
    if (worker) worker.postMessage({ on: !v });
  }
  layer.addEventListener('pointermove', function () { setOver(true); });
  layer.addEventListener('pointerenter', function () { setOver(true); });
  document.addEventListener('pointerleave', function () { setOver(false); });
  document.addEventListener('mouseout', function (e) { if (!e.relatedTarget) setOver(false); });

  var running = true;
  function tick(now) {
    if (!running) return;
    if (bigFrame) bigFrame(now, big.width, big.height, far, over);
    // Only while it is the cursor, and encoded off this thread (toBlob): a
    // PNG a few times a second from here was a sixth of a second of the
    // main thread over a boot, taken from the rack it is waiting for.
    if (over && !encoding && now - lastCur > 90 && small.toBlob) {
      lastCur = now;
      smallFrame(now, CUR, CUR);
      encoding = true;
      small.toBlob(function (b) {
        encoding = false;
        if (!b || !running) return;
        var url = URL.createObjectURL(b);
        layer.style.cursor = 'url(' + url + ') ' + CUR / 2 + ' ' + CUR / 2 + ', progress';
        if (curURL) URL.revokeObjectURL(curURL);
        curURL = url;
      });
    }
    requestAnimationFrame(tick);
  }
  var encoding = false, curURL = null;
  requestAnimationFrame(tick);

  var far = null;
  function farSay(words, part) {
    far = { words: words, part: part };
    if (worker) worker.postMessage({ far: far });
  }

  // __crBootWatch counts what arrives of the program in res, the answer to
  // the fetch of url, and gives res back for the browser to compile. The
  // count is of a second reader of the same bytes, which leaves the
  // browser's compiled copy for the next visit working.
  //
  // The size is asked for by a range of one byte: a compressed answer's
  // length is not the program's, and a range is never compressed. With no
  // answer to that the count is in megabytes alone. By an address of its own:
  // asked by the program's, the browser drops the compiled copy it keeps.
  window.__crBootWatch = function (res, url) {
    if (!running || !res.ok || !res.body || !res.body.getReader) return res;
    var size = 0, got = 0, said = 0;
    fetch(url + (url.indexOf('?') < 0 ? '?size' : '&size'), { headers: { Range: 'bytes=0-0' } }).then(function (r) {
      var all = /\/(\d+)$/.exec(r.headers.get('Content-Range') || '');
      if (all) size = +all[1];
      if (r.body) r.body.cancel();
    }).catch(function () {});
    var from = res.clone().body.getReader();
    (function next() {
      from.read().then(function (piece) {
        if (piece.done || !running) {
          if (running && !stepped) farSay('starting', -1);
          from.cancel().catch(function () {});
          return;
        }
        got += piece.value.length;
        var now = performance.now();
        if (now - said > 60) {
          said = now;
          if (size >= got) farSay('downloading ' + Math.floor(100 * got / size) + '%', got / size);
          else farSay('downloading ' + (got / 1e6).toFixed(1) + ' MB', -1);
        }
        next();
      }, function () {});
    })();
    return res;
  };

  // __crBootStep is the program reaching the boot mark called name; SAYS is what
  // comes after each. pkg/attractor's TestBootSteps holds the two together.
  var SAYS = {
    'fonts': 'loading the lettering',
    'knobs-start': 'making the knobs',
    'knobs-done': 'wiring the controls',
    'params': "making the model's knobs",
    'rack-start': 'putting up the rack',
    'rack-done': 'wiring the view',
    'quantize': 'lining up the modules',
    'commit': 'mounting the panel',
    'permalink': 'setting the knobs',
    'bg-start': 'starting the monitors',
    'run-end': 'switching on'
  };
  var STEPS = Object.keys(SAYS).length, stepped = 0;
  window.__crBootStep = function (name) {
    stepped++;
    farSay(SAYS[name] || 'building the panel', Math.min(stepped / STEPS, 1));
  };

  // __crBootDone is the rack saying it is up: the preview is gone at once,
  // in the same commit that first shows the rack. It used to wait two frames
  // and then fade, but the rack's first frames are its slowest — over a
  // second for the two — and the worker drew the preview on over a rack that
  // was already there for all of it.
  function gone() {
    running = false;
    if (worker) worker.terminate();
    worker = null;
    if (curURL) URL.revokeObjectURL(curURL);
    layer.remove();
  }
  window.__crBootDone = function () {
    window.__crBootDone = function () {};
    gone();
  };
})();

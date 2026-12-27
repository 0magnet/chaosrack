// The panel of /hybrid/ on canvases (docs/hybrid.md). Go paints a rectangle
// of it when asked (sheet.paint); this keeps what is painted under the panel's
// own elements, which are there unseen, for hands, fields and screen readers.
(function (sheet, caretPlace) {
  var R = window.__rackpaint;
  // The size of a tile, in the screen's pixels.
  var WIDE = 512, HIGH = 256;
  // How far past what shows tiles are painted ahead, and kept, in tiles.
  var AHEAD = 1, KEPT = 2;
  // How long a frame goes on painting tiles, in ms, where others stand in.
  var BUDGET = 10;
  // How long a size holds before the panel is painted at it, and how often
  // fields are read that nothing tells of, in ms.
  var SETTLED = 160, FIELDS = 100;
  // How long after a press nothing is painted ahead of need: the press comes first.
  var PRESSED = 400;
  // What looks another way under a hand.
  var HAND = "button,input,select,a,.knob,.knob-fine,.stepknob,.ctrl-btn,.pushbtn,.drm-pad,.loop-press,.pslot,.mxpin,.rst,.rhythm-tab,.trio-btn,.recbtn,.clickable,.sect-hdr";

  var host = document.createElement("div");
  host.className = "panel-canvas";
  host.setAttribute("aria-hidden", "true");
  // A painting is the sheet at one scale: its tiles by "column,row". The one
  // before stays under it until what shows is painted anew.
  var painting = null, before = null;
  var screens = new Map();  // item -> {el, g}
  var holes = [];           // [item, x, y, w, h] in the sheet's pixels
  var wantScale = 0, wantAt = 0, fieldsAt = 0, pressedAt = -PRESSED, shown = false;
  var stats = { paints: 0, pixels: 0, paintMs: 0, reads: 0, readMs: 0, copies: 0, longest: 0 };

  function dpr() { return window.devicePixelRatio || 1; }
  function css(v) { return v + "px"; }
  // interfaceScale is the picture's pixels a pixel of the frame's layout.
  function interfaceScale() {
    return parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--kscale")) || 1;
  }

  // clipOf is the frame's clip-path in its own pixels, [top, right, bottom,
  // left], where a phone's layout shows one module of it (phone_js.go).
  function clipOf(frame) {
    var m = /^inset\(([^)]*)\)/.exec(frame.style.clipPath || "");
    if (!m) return null;
    var p = m[1].split(/\s+/).map(parseFloat);
    return [p[0], p.length > 1 ? p[1] : p[0], p.length > 2 ? p[2] : p[0], p.length > 3 ? p[3] : p.length > 1 ? p[1] : p[0]];
  }

  // place keeps the host where the frame is, and answers where the frame is
  // in it, how big it is drawn, and what of it shows, from the frame's corner.
  function place(frame) {
    if (host.parentNode !== frame.parentNode || host.nextSibling !== frame) frame.parentNode.insertBefore(host, frame);
    var fr = frame.getBoundingClientRect();
    if (!frame.offsetWidth || !fr.width) return null;
    var z = fr.width / frame.offsetWidth, clip = clipOf(frame), st = host.style;
    if (clip) {
      st.position = "fixed";
      st.left = css(fr.left + clip[3] * z); st.top = css(fr.top + clip[0] * z);
      st.width = css(fr.width - (clip[1] + clip[3]) * z); st.height = css(fr.height - (clip[0] + clip[2]) * z);
    } else if (st.position) {
      st.position = st.left = st.top = "";
    }
    var hr = host.getBoundingClientRect(), d = dpr();
    // Whole pixels of the screen, or every line of the panel would be soft.
    var x = Math.round(fr.left * d) / d - hr.left, y = Math.round(fr.top * d) / d - hr.top;
    if (!clip) {
      // As far as the frame reaches: a tile past its end would be room to scroll.
      var wide = css(fr.right - hr.left), high = css(fr.bottom - hr.top);
      if (st.width !== wide || st.height !== high) { st.width = wide; st.height = high; }
    }
    var see = { top: 0, bottom: innerHeight, left: 0, right: innerWidth };
    var within = function (r) {
      see.top = Math.max(see.top, r.top); see.bottom = Math.min(see.bottom, r.bottom);
      see.left = Math.max(see.left, r.left); see.right = Math.min(see.right, r.right);
    };
    if (clip) { within(hr); } else {
      for (var e = frame.parentElement; e && e !== document.body; e = e.parentElement) {
        if (getComputedStyle(e).overflowY !== "visible") within(e.getBoundingClientRect());
      }
    }
    return { x: x, y: y, z: z, left: see.left - fr.left, right: see.right - fr.left, top: see.top - fr.top, bottom: see.bottom - fr.top };
  }

  // put paints r, [x, y, w, h] of the sheet, onto the tiles it touches.
  function put(p, r) {
    for (var row = Math.floor(r[1] / HIGH); row * HIGH < r[1] + r[3]; row++) {
      for (var col = Math.floor(r[0] / WIDE); col * WIDE < r[0] + r[2]; col++) {
        var t = p.tiles.get(col + "," + row);
        if (!t) continue;
        var x0 = Math.max(r[0], t.x), x1 = Math.min(r[0] + r[2], t.x + t.el.width);
        var y0 = Math.max(r[1], t.y), y1 = Math.min(r[1] + r[3], t.y + t.el.height);
        if (x1 <= x0 || y1 <= y0) continue;
        var from = performance.now();
        t.g.putImageData(sheet.paint(x0, y0, x1 - x0, y1 - y0), x0 - t.x, y0 - t.y);
        var took = performance.now() - from;
        stats.paints++; stats.pixels += (x1 - x0) * (y1 - y0); stats.paintMs += took; stats.longest = Math.max(stats.longest, took);
      }
    }
  }

  // tilesStock has as many tiles as p will need, before a hand scrolls to them:
  // the browser lays out its layers again for any new canvas.
  function tilesStock(p, count) {
    while (p.spare.length && p.tiles.size + p.spare.length > count) free(p.spare.pop().el);
    while (p.tiles.size + p.spare.length < count) {
      var el = document.createElement("canvas");
      el.width = WIDE; el.height = HIGH;
      p.layer.appendChild(el);
      p.spare.push({ el: el, g: el.getContext("2d") });
    }
  }

  // tileAdd paints the tile at col, row of p, on one that is to spare.
  function tileAdd(p, col, row) {
    if (!p.spare.length) tilesStock(p, p.tiles.size + 1);
    var t = p.spare.shift();
    t.x = col * WIDE; t.y = row * HIGH; t.col = col; t.row = row;
    t.g.clearRect(0, 0, WIDE, HIGH);
    p.tiles.set(col + "," + row, t);
    put(p, [t.x, t.y, Math.min(WIDE, p.width - t.x), Math.min(HIGH, p.height - t.y)]);
  }

  // free gives up a canvas's memory at once, which WebKit counts.
  function free(el) { el.width = el.height = 0; el.remove(); }

  function dropPainting(p) {
    if (!p) return;
    p.tiles.forEach(function (t) { free(t.el); });
    p.spare.forEach(function (t) { free(t.el); });
    p.layer.remove();
  }

  function paintingNew(scale) {
    var size = sheet.scaleSet(scale);
    var p = { scale: scale, width: size[0], height: size[1], tiles: new Map(), spare: [], layer: document.createElement("div") };
    host.appendChild(p.layer);
    return p;
  }

  // boxSet lays el where x, y, w, h of a painting is, k to its pixel.
  function boxSet(el, at, k, x, y, w, h) {
    var key = [at.x, at.y, k, x, y, w, h].join(" ");
    if (el.boxKey === key) return;
    el.boxKey = key;
    // Scaled by the transform, not by its size: a third of a pixel is not kept
    // there, and shows as a seam between tiles.
    el.style.transform = "translate(" + css(at.x + x * k) + "," + css(at.y + y * k) + ") scale(" + k + ")";
    el.style.width = css(w); el.style.height = css(h);
  }

  function tilesPlace(p, at, want) {
    var k = want / p.scale / dpr();
    p.tiles.forEach(function (t) { boxSet(t.el, at, k, t.x, t.y, t.el.width, t.el.height); });
  }

  // tilesPaint paints the tiles of p that show and are not yet, then a few
  // round them, and spares those out of reach. It answers whether all shown are.
  function tilesPaint(p, at, k) {
    if (at.right <= at.left || at.bottom <= at.top) return true;
    var cols = Math.ceil(p.width / WIDE), rows = Math.ceil(p.height / HIGH);
    var c0 = Math.floor(at.left / k / WIDE), c1 = Math.floor((at.right - 0.01) / k / WIDE);
    var r0 = Math.floor(at.top / k / HIGH), r1 = Math.floor((at.bottom - 0.01) / k / HIGH);
    // As many as the view can touch wherever it is, so scrolling makes none.
    var across = function (from, to, size, all) { return Math.min(all, Math.ceil((to - from) / k / size) + 1 + 2 * KEPT); };
    var enough = across(at.left, at.right, WIDE, cols) * across(at.top, at.bottom, HIGH, rows);
    var until = performance.now() + BUDGET;
    for (var ring = 0; ring <= AHEAD; ring++) {
      if (ring > 0 && performance.now() - pressedAt < PRESSED) break;
      if (ring === 1 && !before) tilesStock(p, enough);
      for (var row = Math.max(0, r0 - ring); row <= Math.min(rows - 1, r1 + ring); row++) {
        for (var col = Math.max(0, c0 - ring); col <= Math.min(cols - 1, c1 + ring); col++) {
          if (p.tiles.has(col + "," + row)) continue;
          // With nothing standing in for it, a tile that shows is not put off.
          if (performance.now() > until && (ring > 0 || before)) return ring > 0;
          tileAdd(p, col, row);
          if (ring > 0) return true;
        }
      }
    }
    p.tiles.forEach(function (t, key) {
      if (t.col < c0 - KEPT || t.col > c1 + KEPT || t.row < r0 - KEPT || t.row > r1 + KEPT) { p.tiles.delete(key); p.spare.push(t); }
    });
    return true;
  }

  // monitorOf is the Video monitor that src is the screen of, or null. What is on
  // lies over that canvas as an element of its own (panel.css .video-face).
  function monitorOf(src) { return src && src.closest ? src.closest(".video-face") : null; }

  // monitorDraw draws what lies over the monitor's screen, which fills g: the
  // picture that is on, whole and in the middle, or the glass put dark.
  function monitorDraw(face, g, w, tall) {
    if (face.classList.contains("monitor-off")) {
      g.fillStyle = "#05070a";
      g.fillRect(0, 0, w, tall);
      return;
    }
    var on = face.querySelector("video,img,.video-pattern");
    var wide = on && (on.videoWidth || on.naturalWidth || on.width), high = on && (on.videoHeight || on.naturalHeight || on.height);
    if (!wide || !high) return;
    var k = Math.min(w / wide, tall / high);
    g.drawImage(on, (w - wide * k) / 2, (tall - high * k) / 2, wide * k, high * k);
  }

  // screenSize is how big the canvas under hole h is: a large one no bigger than
  // the page's own, whose pixels are all there is to show.
  function screenSize(h) {
    var src = R.els[h[0]], k = h[3] * h[4] < 250000 || !src || monitorOf(src) ? 1 : Math.min(1, Math.max(src.width / h[3], src.height / h[4], 0.25));
    return [Math.ceil(h[3] * k), Math.ceil(h[4] * k)];
  }

  // screensStock has a canvas for every hole, and for nothing else. All are made
  // at once, seen or not, as for the tiles.
  function screensStock() {
    var kept = new Set(holes.map(function (h) { return h[0]; }));
    screens.forEach(function (s, item) { if (!kept.has(item)) { free(s.el); screens.delete(item); } });
    holes.forEach(function (h) {
      var s = screens.get(h[0]);
      if (!s) {
        s = { el: document.createElement("canvas") };
        s.g = s.el.getContext("2d");
        host.insertBefore(s.el, host.firstChild);
        screens.set(h[0], s);
      }
      var size = screenSize(h);
      if (s.el.width !== size[0] || s.el.height !== size[1]) { s.el.width = size[0]; s.el.height = size[1]; s.back = null; }
    });
  }

  // backOf is what the panel has behind the screen of hole h, which its clear
  // parts show: a color where it is all one, or else a canvas.
  function backOf(h) {
    var img = sheet.paintBehind(h[0], h[1], h[2], h[3], h[4]), pix = new Uint32Array(img.data.buffer);
    var c = img.data, one = pix.every(function (p) { return p === pix[0]; });
    if (one) return "rgb(" + c[0] + "," + c[1] + "," + c[2] + ")";
    var el = document.createElement("canvas");
    el.width = img.width; el.height = img.height;
    el.getContext("2d").putImageData(img, 0, 0);
    return el;
  }

  // screensDraw copies the panel's screens that show, as the page last drew
  // them, under the holes left for them.
  function screensDraw(at, k) {
    var off = document.body.classList.contains("rack-unpowered");
    holes.forEach(function (h) {
      var s = screens.get(h[0]), src = R.els[h[0]];
      boxSet(s.el, at, k, h[1], h[2], h[3], h[4]);
      if (h[1] * k > at.right || (h[1] + h[3]) * k < at.left || h[2] * k > at.bottom || (h[2] + h[4]) * k < at.top) return;
      if (!s.back) s.back = backOf(h);
      var w = s.el.width, tall = s.el.height;
      if (typeof s.back === "string") { s.g.fillStyle = s.back; s.g.fillRect(0, 0, w, tall); } else s.g.drawImage(s.back, 0, 0, w, tall);
      if (off || !src || !src.isConnected || !src.width || !src.height) return;
      var face = monitorOf(src);
      try {
        s.g.drawImage(src, 0, 0, w, tall);
        if (face) monitorDraw(face, s.g, w, tall);
      } catch (e) { return; }
      stats.copies++;
    });
  }

  function holesTake() {
    holes = sheet.holes().filter(function (h) { return h[3] > 1 && h[4] > 1; });
    screensStock();
  }

  // panelRead takes in what changed, and is whether all is to be painted anew.
  function panelRead(now) {
    if (!R.stale() && now - fieldsAt < FIELDS) return false;
    fieldsAt = now;
    var from = performance.now(), rects = sheet.read();
    stats.reads++; stats.readMs += performance.now() - from;
    if (rects === true) return true;
    if (rects && rects.length && painting) {
      holesTake();
      for (var i = 0; i < rects.length; i += 4) {
        var r = rects.slice(i, i + 4);
        put(painting, r);
        holes.forEach(function (h) {
          if (r[0] < h[1] + h[3] && h[1] < r[0] + r[2] && r[1] < h[2] + h[4] && h[2] < r[1] + r[3]) screens.get(h[0]).back = null;
        });
      }
    }
    return false;
  }

  // step brings the canvases up to the panel, once a frame.
  function step(now) {
    requestAnimationFrame(step);
    caretPlace(now);
    var frame = document.querySelector(".rack-frame");
    if (!frame || !frame.parentNode || document.hidden) return;
    var at = place(frame);
    if (!at) return;

    var anew = panelRead(now);
    var want = at.z * dpr() * interfaceScale();
    if (want !== wantScale) { wantScale = want; wantAt = now; }
    if (!painting || anew || (want !== painting.scale && now - wantAt > SETTLED)) {
      if (before && painting) dropPainting(painting); else before = painting;
      // A size the hand is still changing is not painted at.
      painting = paintingNew(painting && now - wantAt <= SETTLED ? painting.scale : want);
      holesTake();
    }
    // A pixel of the painting on the screen, which is less or more than one
    // while the panel's size changes under two fingers.
    var k = want / painting.scale / dpr();
    if (tilesPaint(painting, at, k) && before) { dropPainting(before); before = null; }
    if (before) tilesPlace(before, at, want);
    tilesPlace(painting, at, want);
    screensDraw(at, k);
    if (!shown) {
      shown = true;
      document.documentElement.classList.add("panel-drawn");
    }
  }

  document.fonts.ready.then(function () { R.full = true; });
  // A field typed in or set by a hand is read in the same frame.
  ["input", "change"].forEach(function (name) {
    document.addEventListener(name, function () { fieldsAt = 0; }, true);
  });
  ["pointerdown", "pointerup", "touchstart", "touchend"].forEach(function (name) {
    document.addEventListener(name, function () { pressedAt = performance.now(); }, { capture: true, passive: true });
  });
  // What a hand is on looks another way (:hover, :active, :focus), which no
  // mutation tells of: the part it came to and the one it left are read again.
  var handOn = null;
  function handAt(e) {
    var el = e.target && e.target.closest && e.target.closest(HAND);
    if (el === handOn && e.type === "pointerover") return;
    [handOn, el].forEach(function (p) {
      if (!p || !p.closest(".rack-frame")) return;
      R.dirty.add(p);
      if (p.childElementCount && p.childElementCount < 12) Array.prototype.forEach.call(p.children, function (c) { R.dirty.add(c); });
    });
    handOn = el;
  }
  ["pointerover", "pointerdown", "pointerup", "pointercancel", "focusin", "focusout"].forEach(function (name) {
    document.addEventListener(name, handAt, { capture: true, passive: true });
  });
  window.chaosrackPanelStats = function () { return JSON.stringify(stats); };
  // chaosrackPanelUnseen names the parts that look another way than they are
  // painted, which nothing told of (uitool panelsame).
  window.chaosrackPanelUnseen = function () {
    fieldsAt = 0;
    // What only moved is found in a few seconds: here at once.
    R.settle = true;
    var anew = panelRead(performance.now());
    R.settle = false;
    if (anew) { R.full = true; return "[]"; }
    var named = function (e) {
      var at = e.closest("[id]");
      return (at && at !== e ? "#" + at.id + " " : "") + e.tagName.toLowerCase() + (e.id ? "#" + e.id : "") + "." + e.className;
    };
    var out = sheet.unseen().map(function (u) { return named(R.els[u[0]]) + ": " + u[1]; });
    return JSON.stringify(out.concat(R.unindexed.map(function (e) { return named(e) + ": not known"; })));
  };
  requestAnimationFrame(step);
})

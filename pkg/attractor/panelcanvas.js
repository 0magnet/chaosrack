// The panel of /hybrid/ on canvases (docs/hybrid.md). Go paints a rectangle
// of it when asked (sheet.paint); this keeps what is painted under the panel's
// own elements, which are there unseen, for hands, fields and screen readers.
(function (sheet, caretPlace) {
  var R = window.__rackpaint;
  // A band is as wide as the panel and this deep, in the screen's pixels.
  var BAND = 256;
  // How far past what shows bands are painted ahead, and kept, in screenfuls.
  var AHEAD = 1, KEPT = 3;
  // How long a size holds before the panel is painted at it, and how often
  // fields are read that nothing tells of, in ms.
  var SETTLED = 160, FIELDS = 100;
  // What looks another way under a hand.
  var HAND = "button,input,select,a,.knob,.knob-fine,.stepknob,.ctrl-btn,.pushbtn,.drm-pad,.loop-press,.pslot,.mxpin,.rst,.rhythm-tab,.trio-btn,.recbtn,.clickable,.sect-hdr";

  var host = document.createElement("div");
  host.className = "panel-canvas";
  host.setAttribute("aria-hidden", "true");
  var bands = new Map();    // number -> {el, top}
  var screens = new Map();  // item -> {el, box, at}
  var holes = [];           // [item, x, y, w, h] in the sheet's pixels
  var width = 0, height = 0, scale = 0;
  var wantScale = 0, wantAt = 0, fieldsAt = 0, shown = false;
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

  // place keeps the host where the frame is, and answers where the frame is on
  // screen, how big it is drawn, and what part of the window it shows in.
  function place(frame) {
    if (host.parentNode !== frame.parentNode || host.nextSibling !== frame) frame.parentNode.insertBefore(host, frame);
    var fr = frame.getBoundingClientRect();
    if (!frame.offsetWidth || !fr.width) return null;
    var z = fr.width / frame.offsetWidth, clip = clipOf(frame), st = host.style;
    if (clip) {
      st.position = "fixed"; st.overflow = "hidden";
      st.left = css(fr.left + clip[3] * z); st.top = css(fr.top + clip[0] * z);
      st.width = css(fr.width - (clip[1] + clip[3]) * z); st.height = css(fr.height - (clip[0] + clip[2]) * z);
    } else if (st.position) {
      st.position = st.overflow = st.left = st.top = st.width = st.height = "";
    }
    var hr = host.getBoundingClientRect(), d = dpr();
    // Whole pixels of the screen, or every line of the panel would be soft.
    var x = Math.round(fr.left * d) / d - hr.left, y = Math.round(fr.top * d) / d - hr.top;
    var see = { top: 0, bottom: innerHeight, left: 0, right: innerWidth };
    if (clip) { see.top = hr.top; see.bottom = hr.bottom; } else {
      for (var e = frame.parentElement; e && e !== document.body; e = e.parentElement) {
        var o = getComputedStyle(e).overflowY;
        if (o === "auto" || o === "scroll" || o === "hidden") {
          var r = e.getBoundingClientRect();
          see.top = Math.max(see.top, r.top); see.bottom = Math.min(see.bottom, r.bottom);
        }
      }
    }
    return { x: x, y: y, z: z, see: [see.top - fr.top, see.bottom - fr.top] };
  }

  // put paints r, [x, y, w, h] of the sheet, onto the bands it touches.
  function put(r) {
    for (var n = Math.floor(r[1] / BAND); n * BAND < r[1] + r[3]; n++) {
      var b = bands.get(n);
      if (!b) continue;
      var y0 = Math.max(r[1], n * BAND), y1 = Math.min(r[1] + r[3], n * BAND + b.el.height);
      if (y1 <= y0) continue;
      var t = performance.now();
      var px = sheet.paint(r[0], y0, r[2], y1 - y0);
      b.g.putImageData(px, r[0], y0 - n * BAND);
      var took = performance.now() - t;
      stats.paints++; stats.pixels += r[2] * (y1 - y0); stats.paintMs += took; stats.longest = Math.max(stats.longest, took);
    }
  }

  function bandAdd(n) {
    var el = document.createElement("canvas");
    el.width = width; el.height = Math.min(BAND, height - n * BAND);
    host.appendChild(el);
    bands.set(n, { el: el, g: el.getContext("2d"), n: n });
    put([0, n * BAND, width, el.height]);
  }

  // drop frees a canvas's memory at once, which WebKit counts.
  function drop(map, key) {
    var c = map.get(key);
    c.el.width = c.el.height = 0;
    c.el.remove();
    map.delete(key);
  }
  function dropAll() {
    Array.from(bands.keys()).forEach(function (n) { drop(bands, n); });
    Array.from(screens.keys()).forEach(function (n) { drop(screens, n); });
  }

  // boxSet lays c where x, y, w, h of the sheet is.
  function boxSet(el, at, k, x, y, w, h) {
    var key = [at.x, at.y, k, x, y, w, h].join(" ");
    if (el.boxKey === key) return;
    el.boxKey = key;
    el.style.left = css(at.x + x * k); el.style.top = css(at.y + y * k);
    el.style.width = css(w * k); el.style.height = css(h * k);
  }

  // screensDraw copies the panel's screens that show, as the page last drew
  // them, under the holes left for them.
  function screensDraw(at, k, see) {
    var off = document.body.classList.contains("rack-unpowered");
    holes.forEach(function (h) {
      var s = screens.get(h[0]), src = R.els[h[0]];
      if (!src || !src.isConnected || !src.width || !src.height || h[3] < 2 || h[4] < 2 ||
          h[2] * k > see[1] || (h[2] + h[4]) * k < see[0]) {
        if (s) drop(screens, h[0]);
        return;
      }
      if (!s) {
        s = { el: document.createElement("canvas") };
        s.el.width = h[3]; s.el.height = h[4];
        s.g = s.el.getContext("2d");
        host.insertBefore(s.el, host.firstChild);
        screens.set(h[0], s);
      }
      boxSet(s.el, at, k, h[1], h[2], h[3], h[4]);
      s.g.fillStyle = "#000";
      s.g.fillRect(0, 0, h[3], h[4]);
      if (off) return;
      try { s.g.drawImage(src, 0, 0, h[3], h[4]); } catch (e) { return; }
      stats.copies++;
    });
  }

  // step brings the canvases up to the panel, once a frame.
  function step(now) {
    requestAnimationFrame(step);
    caretPlace(now);
    var frame = document.querySelector(".rack-frame");
    if (!frame || !frame.parentNode || document.hidden) return;
    var at = place(frame);
    if (!at) return;

    if (R.stale() || now - fieldsAt >= FIELDS) {
      fieldsAt = now;
      var t = performance.now(), rects = sheet.read();
      stats.reads++; stats.readMs += performance.now() - t;
      if (rects === true) { width = 0; } else if (rects) {
        if (rects.length) holes = sheet.holes();
        for (var i = 0; i < rects.length; i += 4) put(rects.slice(i, i + 4));
      }
    }

    var want = at.z * dpr() * interfaceScale();
    if (want !== wantScale) { wantScale = want; wantAt = now; }
    if (!width || (want !== scale && (!shown || now - wantAt > SETTLED))) {
      scale = want;
      var size = sheet.scaleSet(scale);
      width = size[0]; height = size[1];
      holes = sheet.holes();
      dropAll();
    }
    // A pixel of the sheet on the screen, which is less or more than one while
    // the panel's size changes under two fingers.
    var k = want / scale / dpr();
    var first = Math.floor(at.see[0] / k / BAND), last = Math.floor((at.see[1] - 0.01) / k / BAND);
    var most = Math.ceil(height / BAND) - 1, deep = last - first + 1;
    if (deep > 0) {
      for (var n = Math.max(first, 0); n <= Math.min(last, most); n++) if (!bands.has(n)) bandAdd(n);
      // One a frame ahead of the hand, the nearest first.
      for (var d = 1; d <= deep * AHEAD; d++) {
        var next = [last + d, first - d].find(function (n) { return n >= 0 && n <= most && !bands.has(n); });
        if (next !== undefined) { bandAdd(next); break; }
      }
      Array.from(bands.keys()).forEach(function (n) {
        if (n < first - deep * KEPT || n > last + deep * KEPT) drop(bands, n);
      });
    }
    bands.forEach(function (b, n) { boxSet(b.el, at, k, 0, n * BAND, width, b.el.height); });
    screensDraw(at, k, at.see);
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
  requestAnimationFrame(step);
})

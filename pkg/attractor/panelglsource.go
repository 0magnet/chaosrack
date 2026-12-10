package attractor

// panelGLSource is the GPU layer over the bank's knobs (panelgl_js.go). It
// is here, outside the js build, so panelgl_test.go can hold it and
// panel.css to each other.
const panelGLSource = `(function (sheet) {
  var doc = globalThis.document, win = globalThis.window;
  if (!doc || !win || /[?&]panelgl=off\b/.test(win.location.search)) return null;
  var KNOBS = ":is(.dmdcell,.ledsel,.ledring) .knob.knobb";
  // panel.css: the ring's dark rule, the lit and under colors and their
  // fallbacks, the inset band and the glow. panelgl_test.go holds the
  // stylesheet to these.
  var DARK = ".modules .dmdcell:is(.cell-blank,.dormant,.cell-off,[data-mode]:not(.live)) .value-dial";
  var LED_BAND = 1, LED_GLOW = 4;
  var DEFAULTS = {"--led-bg": "#170000", "--led-bd": "#3a0000", "--led-col": "#ff3b30", "--led-glow": "#ff2a20"};

  // What the layer has done, for a test or a person at the console: frameMs
  // is the time spent in it, and layoutCause the last change that had it
  // measure the panel again.
  var stats = {measures: 0, draws: 0, sheetUploads: 0, knobs: 0, sprites: 0, frameMs: 0, layoutCause: ""};
  var box = null, canvas = null, gl = null, prog = null, buf = null, tex = null;
  var lost = false, failed = false;
  var entries = [], byDial = new Map(), byKnob = new Map();
  var layoutDirty = true, stateDirty = new Set(), allStateDirty = true, frameAsked = false;
  var hoverKnob = null, hoverFine = null;
  var sprites = new Map(), sheetDirty = true, sheetScale = 0;
  var view = {left: 0, top: 0, w: 0, h: 0, dpr: 1}, extent = {w: 0, h: 0};
  var verts = new ArrayBuffer(1 << 16), vf = new Float32Array(verts), vb = new Uint8Array(verts), nverts = 0;
  var probe = null, colorCache = new Map();

  function ask() {
    if (frameAsked) return;
    frameAsked = true;
    win.requestAnimationFrame(frame);
  }

  function describe(t) { return t.tagName + (t.id ? "#" + t.id : "") + (t.className && t.className.baseVal === undefined ? "." + String(t.className).split(" ").join(".") : ""); }

  // holdsKnob is whether n is a knob or has one in it. A change anywhere
  // else, a readout's class or text say, cannot move a knob except by
  // resizing a module, which the ResizeObserver sees, and measuring the
  // panel again for it cost a frame 20 ms: the readouts change every frame.
  function holdsKnob(n) {
    return n.nodeType === 1 && n !== canvas && (n.classList.contains("knobb") || n.getElementsByClassName("knobb").length > 0);
  }

  // Which mutations move knobs and which only change what is lit.
  function noticed(records) {
    for (var i = 0; i < records.length; i++) {
      var r = records[i], t = r.target;
      if (t === canvas) continue;
      if (r.type === "childList") {
        var nodes = [r.addedNodes, r.removedNodes];
        for (var k = 0; k < 2; k++)
          for (var j = 0; j < nodes[k].length; j++)
            if (holdsKnob(nodes[k][j])) { layoutDirty = true; stats.layoutCause = "children of " + describe(t); }
        continue;
      }
      var cl = t.classList;
      if (r.attributeName === "data-lit" || r.attributeName === "data-under" ||
          (r.attributeName === "style" && cl && cl.contains("value-dial"))) {
        stateDirty.add(t);
        continue;
      }
      if (cl && r.attributeName === "class" && (cl.contains("knob") || cl.contains("knob-fine"))) {
        stateDirty.add(t);
        continue;
      }
      if (!holdsKnob(t)) continue;
      layoutDirty = true;
      stats.layoutCause = r.attributeName + " of " + describe(t);
    }
    ask();
  }
  var observer = new win.MutationObserver(noticed);
  var resizes = new win.ResizeObserver(function () { layoutDirty = true; ask(); });

  // The scroll box the visible rack is in.
  function findBox() {
    var frames = doc.querySelectorAll(".modules.rack-frame"), best = null, area = 0;
    for (var i = 0; i < frames.length; i++) {
      var r = frames[i].getBoundingClientRect();
      var w = Math.min(r.right, win.innerWidth) - Math.max(r.left, 0);
      var h = Math.min(r.bottom, win.innerHeight) - Math.max(r.top, 0);
      if (w > 0 && h > 0 && w * h > area) { area = w * h; best = frames[i]; }
    }
    if (!best) return null;
    for (var e = best.parentElement; e && e !== doc.body; e = e.parentElement) {
      var cs = win.getComputedStyle(e);
      if (/(auto|scroll)/.test(cs.overflowY + cs.overflowX) && cs.position !== "static") return e;
    }
    return null;
  }

  function attach(b) {
    if (box === b) return;
    detach();
    box = b;
    if (!box) return;
    if (!canvas) makeCanvas();
    if (!gl) return;
    box.appendChild(canvas);
    box.classList.add("panelgl");
    observer.observe(box, {subtree: true, childList: true, attributes: true,
      attributeFilter: ["class", "style", "hidden", "data-lit", "data-under"]});
    resizes.observe(box);
    var mods = box.querySelectorAll(".sect, .runit, .modules");
    for (var i = 0; i < mods.length; i++) resizes.observe(mods[i]);
    box.addEventListener("scroll", scrolled, {passive: true});
    box.addEventListener("pointerover", hovered, {passive: true});
    box.addEventListener("pointerleave", unhovered, {passive: true});
  }

  function detach() {
    if (!box) return;
    observer.disconnect();
    resizes.disconnect();
    box.removeEventListener("scroll", scrolled);
    box.removeEventListener("pointerover", hovered);
    box.removeEventListener("pointerleave", unhovered);
    box.classList.remove("panelgl");
    for (var i = 0; i < entries.length; i++) entries[i].wrap.removeAttribute("data-gl");
    entries = []; byDial.clear(); byKnob.clear();
    if (canvas && canvas.parentElement) canvas.parentElement.removeChild(canvas);
    box = null;
  }

  function scrolled() {
    var top = box.scrollTop, left = box.scrollLeft;
    if (top < view.top || top + box.clientHeight > view.top + view.h ||
        left < view.left || left + box.clientWidth > view.left + view.w) {
      allStateDirty = true;
      ask();
    }
  }

  function hovered(e) {
    var t = e.target, k = t.closest ? t.closest(".knob.knobb") : null, f = t.closest ? t.closest(".knob-fine") : null;
    if (k !== hoverKnob || f !== hoverFine) {
      if (hoverKnob) stateDirty.add(hoverKnob);
      hoverKnob = k; hoverFine = f;
      if (k) stateDirty.add(k);
      ask();
    }
  }
  function unhovered() { hovered({target: box}); }

  function makeCanvas() {
    canvas = doc.createElement("canvas");
    canvas.className = "panelgl-layer";
    canvas.setAttribute("aria-hidden", "true");
    canvas.style.cssText = "position:absolute;left:0;top:0;width:0;height:0;pointer-events:none;";
    canvas.addEventListener("webglcontextlost", function (e) {
      e.preventDefault(); lost = true; gl = null;
      if (box) box.classList.remove("panelgl");
    });
    canvas.addEventListener("webglcontextrestored", function () {
      lost = false; initGL();
      if (gl && box) { box.classList.add("panelgl"); sheetDirty = true; allStateDirty = true; ask(); }
    });
    initGL();
  }

  function initGL() {
    gl = canvas.getContext("webgl", {alpha: true, premultipliedAlpha: true, antialias: false, depth: false, stencil: false});
    if (!gl) { failed = true; return; }
    function shader(type, src) {
      var s = gl.createShader(type);
      gl.shaderSource(s, src);
      gl.compileShader(s);
      return s;
    }
    prog = gl.createProgram();
    gl.attachShader(prog, shader(gl.VERTEX_SHADER,
      "attribute vec2 p; attribute vec2 uv; attribute vec4 c; uniform vec2 view; uniform vec2 sheet;" +
      "varying vec2 vuv; varying vec4 vc;" +
      "void main(){ gl_Position = vec4(p.x / view.x * 2.0 - 1.0, 1.0 - p.y / view.y * 2.0, 0.0, 1.0); vuv = uv / sheet; vc = c; }"));
    gl.attachShader(prog, shader(gl.FRAGMENT_SHADER,
      "precision mediump float; uniform sampler2D t; varying vec2 vuv; varying vec4 vc;" +
      "void main(){ gl_FragColor = texture2D(t, vuv) * vc; }"));
    gl.linkProgram(prog);
    if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) { failed = true; gl = null; return; }
    gl.useProgram(prog);
    buf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buf);
    var at = function (n) { return gl.getAttribLocation(prog, n); };
    gl.enableVertexAttribArray(at("p"));
    gl.vertexAttribPointer(at("p"), 2, gl.FLOAT, false, 20, 0);
    gl.enableVertexAttribArray(at("uv"));
    gl.vertexAttribPointer(at("uv"), 2, gl.FLOAT, false, 20, 8);
    gl.enableVertexAttribArray(at("c"));
    gl.vertexAttribPointer(at("c"), 4, gl.UNSIGNED_BYTE, true, 20, 16);
    tex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    gl.enable(gl.BLEND);
    gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
    sheetDirty = true;
  }

  // A color as the browser computes it, as four bytes, premultiplied.
  function rgba(s) {
    var c = colorCache.get(s);
    if (c) return c;
    if (!probe) { probe = doc.createElement("span"); probe.style.display = "none"; doc.body.appendChild(probe); }
    probe.style.color = "";
    probe.style.color = s;
    var m = win.getComputedStyle(probe).color.match(/[\d.]+/g) || [0, 0, 0, 0];
    var a = m.length > 3 ? +m[3] : 1;
    c = [Math.round(m[0] * a), Math.round(m[1] * a), Math.round(m[2] * a), Math.round(a * 255)];
    colorCache.set(s, c);
    return c;
  }

  function cssVar(cs, name, fallback) {
    var v = cs.getPropertyValue(name).trim();
    return v || fallback;
  }

  // An element's border box width in CSS pixels, unrounded: offsetWidth is
  // a whole number, and at three device pixels to one a rounded half pixel
  // moves an LED by more than a pixel.
  function boxWidth(el) {
    var cs = win.getComputedStyle(el), w = parseFloat(cs.width) || 0;
    if (cs.boxSizing !== "border-box")
      w += (parseFloat(cs.paddingLeft) || 0) + (parseFloat(cs.paddingRight) || 0) +
        (parseFloat(cs.borderLeftWidth) || 0) + (parseFloat(cs.borderRightWidth) || 0);
    return w;
  }

  function measure() {
    stats.measures++;
    attach(findBox());
    if (!box || !gl) return;
    // How far the box scrolls, read with the canvas out of the way: an
    // absolute child counts in it, and would hold it at a size the rack has
    // shrunk from.
    canvas.style.width = canvas.style.height = "0px";
    canvas.style.left = canvas.style.top = "0px";
    extent = {w: box.scrollWidth, h: box.scrollHeight};
    view = {left: -1, top: -1, w: 0, h: 0, dpr: 0};
    var keep = new Set();
    var b = box.getBoundingClientRect();
    var ox = b.left + box.clientLeft - box.scrollLeft, oy = b.top + box.clientTop - box.scrollTop;
    var knobs = box.querySelectorAll(KNOBS), out = [];
    byDial.clear(); byKnob.clear();
    var panel = knobs.length ? knobs[0].closest(".cp-ctx, #controls-panel") : null;
    var skin = ((panel && panel.className.match(/\bks-[\w-]+/)) || ["ks-std"])[0];
    for (var i = 0; i < knobs.length; i++) {
      var k = knobs[i], wrap = k.parentElement, dial = wrap && wrap.querySelector(":scope > .value-dial");
      if (!dial) continue;
      var r = k.getBoundingClientRect();
      if (r.width < 1 || !k.offsetWidth) continue;
      // The wrap, not the cap: a drawn cap is at opacity 0 (panel.css).
      if (wrap.checkVisibility && !wrap.checkVisibility({visibilityProperty: true, opacityProperty: true})) continue;
      var kw = boxWidth(k), s = r.width / kw;
      var fine = k.querySelector(":scope > .knob-fine"), fr = fine && fine.getBoundingClientRect();
      var dr = dial.getBoundingClientRect(), dx = dr.left - ox, dy = dr.top - oy;
      var ticks = dial.querySelectorAll(":scope > .vdial-tick"), leds = new Float32Array(2 * ticks.length);
      for (var j = 0; j < ticks.length; j++) {
        var px = ticks[j].style.left, py = ticks[j].style.top;
        leds[2 * j] = /%$/.test(px) ? dx + parseFloat(px) / 100 * dr.width : dx + ticks[j].offsetLeft * s;
        leds[2 * j + 1] = /%$/.test(py) ? dy + parseFloat(py) / 100 * dr.height : dy + ticks[j].offsetTop * s;
      }
      var e = {knob: k, fine: fine, dial: dial, wrap: wrap, scale: s, skin: skin,
        x: r.left + r.width / 2 - ox, y: r.top + r.height / 2 - oy, w: kw,
        fx: fr ? fr.left + fr.width / 2 - ox : 0, fy: fr ? fr.top + fr.height / 2 - oy : 0, fw: fine ? boxWidth(fine) : 0,
        leds: leds, ledW: ticks.length ? boxWidth(ticks[0]) : 0, lit: null, colors: null};
      out.push(e);
      byDial.set(dial, e); byKnob.set(k, e);
      if (fine) byKnob.set(fine, e);
      keep.add(wrap);
      if (!wrap.hasAttribute("data-gl")) wrap.setAttribute("data-gl", "");
    }
    for (var n = 0; n < entries.length; n++)
      if (!keep.has(entries[n].wrap)) entries[n].wrap.removeAttribute("data-gl");
    entries = out;
    stats.knobs = out.length;
    allStateDirty = true;
  }

  function readState(e) {
    var lit = e.dial.getAttribute("data-lit"), under = e.dial.getAttribute("data-under");
    var n = e.leds.length / 2, st = new Uint8Array(n);
    if (!e.dial.matches(DARK)) {
      var mark = function (list, v) {
        if (!list) return;
        var p = list.split(" ");
        for (var i = 0; i < p.length; i++) { var x = +p[i]; if (p[i] !== "" && x >= 0 && x < n) st[x] = v; }
      };
      mark(under, 2);
      mark(lit, 1);
    }
    var cs = win.getComputedStyle(e.dial);
    var col = cssVar(cs, "--led-col", DEFAULTS["--led-col"]), glow = cssVar(cs, "--led-glow", DEFAULTS["--led-glow"]);
    e.lit = st;
    e.colors = {
      bg: rgba(cssVar(cs, "--led-bg", DEFAULTS["--led-bg"])), bd: rgba(cssVar(cs, "--led-bd", DEFAULTS["--led-bd"])),
      col: rgba(cssVar(cs, "--lap-col", col)), glow: rgba(cssVar(cs, "--lap-glow", glow)),
      ucol: rgba(cssVar(cs, "--under-col", "transparent")), uglow: rgba(cssVar(cs, "--under-glow", "transparent"))};
  }

  // A sprite from the cache, drawn by make the first time. A sprite this
  // layer cannot draw hands every knob back to the browser.
  function cached(key, make) {
    var sp = sprites.get(key);
    if (sp !== undefined) return sp;
    sp = make();
    if (!sp) {
      failed = true;
      detach();
      return null;
    }
    sprites.set(key, sp);
    sheetDirty = true;
    stats.sprites++;
    return sp;
  }

  // Where a sprite centered at x, y goes: its top left corner on a whole
  // device pixel, and the quarter of a pixel past it its center is drawn at,
  // so a part between two pixels is drawn between them as the browser does.
  function phased(x, y, w, h) {
    var tx = x - w / 2, ty = y - h / 2, bx = Math.floor(tx), by = Math.floor(ty);
    var qx = Math.round((tx - bx) * 4) / 4, qy = Math.round((ty - by) * 4) / 4;
    if (qx >= 1) { bx++; qx = 0; }
    if (qy >= 1) { by++; qy = 0; }
    return {x: bx, y: by, qx: qx, qy: qy};
  }

  // The sprite of a cap in its state, drawn from its computed style. The
  // style is read with the element's [data-gl] taken off, so the cascade is
  // the page's own.
  function capQuad(e, el, which, scale, x, y) {
    var hover = which === "fine" ? hoverFine === el : hoverKnob === el;
    var key = which + "|" + e.skin + "|" + (which === "fine" ? e.fw : e.w) + "|" + hover + "|" + el.classList.contains("knob-grab") + "|" + scale.toFixed(4);
    var look = null;
    var make = function (qx, qy) {
      return function () {
        if (!look) {
          e.wrap.removeAttribute("data-gl");
          var cs = win.getComputedStyle(el);
          look = [boxWidth(el), parseFloat(cs.borderTopWidth) || 0, cs.borderTopColor, cs.backgroundColor, cs.backgroundImage, cs.boxShadow];
          e.wrap.setAttribute("data-gl", "");
        }
        return sheet.round(scale, qx, qy, look[0], look[1], look[2], look[3], look[4], look[5]);
      };
    };
    var whole = cached(key + "|0|0", make(0, 0));
    if (!whole) return;
    var at = phased(x, y, whole[2], whole[3]);
    var sp = at.qx || at.qy ? cached(key + "|" + at.qx + "|" + at.qy, make(at.qx, at.qy)) : whole;
    if (sp) quad(at.x, at.y, sp, 0, WHITE);
  }

  function ledQuads(e, scale, x, y, st) {
    var key = "led|" + e.ledW + "|" + scale.toFixed(4);
    var make = function (qx, qy) { return function () { return sheet.led(scale, qx, qy, e.ledW, LED_BAND, LED_GLOW); }; };
    var whole = cached(key + "|0|0", make(0, 0));
    if (!whole) return;
    var at = phased(x, y, whole[2], whole[3]);
    var sp = at.qx || at.qy ? cached(key + "|" + at.qx + "|" + at.qy, make(at.qx, at.qy)) : whole;
    if (!sp) return;
    var cols = e.colors;
    if (st === 0) { quad(at.x, at.y, sp, 0, cols.bg); quad(at.x, at.y, sp, 4, cols.bd); }
    else if (st === 1) { quad(at.x, at.y, sp, 8, cols.glow); quad(at.x, at.y, sp, 0, cols.col); }
    else { quad(at.x, at.y, sp, 8, cols.uglow); quad(at.x, at.y, sp, 0, cols.ucol); }
  }

  // quad adds sprite rectangle o of sp with its top left at x, y, tinted c.
  function quad(x, y, sp, o, c) {
    if (nverts * 20 + 120 > verts.byteLength) {
      var grown = new ArrayBuffer(verts.byteLength * 2);
      new Uint8Array(grown).set(vb);
      verts = grown; vf = new Float32Array(verts); vb = new Uint8Array(verts);
    }
    var w = sp[o + 2], h = sp[o + 3], u = sp[o], v = sp[o + 1];
    var xs = [x, x + w, x, x + w, x, x + w], ys = [y, y, y + h, y, y + h, y + h];
    var us = [u, u + w, u, u + w, u, u + w], vs = [v, v, v + h, v, v + h, v + h];
    for (var i = 0; i < 6; i++) {
      var f = nverts * 5;
      vf[f] = xs[i]; vf[f + 1] = ys[i]; vf[f + 2] = us[i]; vf[f + 3] = vs[i];
      var bi = f * 4 + 16;
      vb[bi] = c[0]; vb[bi + 1] = c[1]; vb[bi + 2] = c[2]; vb[bi + 3] = c[3];
      nverts++;
    }
  }
  var WHITE = [255, 255, 255, 255];

  function place() {
    var dpr = win.devicePixelRatio || 1;
    var cw = box.clientWidth, ch = box.clientHeight, over = Math.round(ch / 4);
    var bottom = extent.h, right = extent.w;
    var h = Math.max(1, Math.min(ch + 2 * over, bottom)), w = Math.max(1, Math.min(cw, right));
    var top = Math.max(0, Math.min(box.scrollTop - over, bottom - h));
    var left = Math.max(0, Math.min(box.scrollLeft, right - w));
    if (top !== view.top || left !== view.left || w !== view.w || h !== view.h || dpr !== view.dpr) {
      view = {left: left, top: top, w: w, h: h, dpr: dpr};
      canvas.style.left = left + "px"; canvas.style.top = top + "px";
      canvas.style.width = w + "px"; canvas.style.height = h + "px";
      canvas.width = Math.round(w * dpr); canvas.height = Math.round(h * dpr);
    }
  }

  function frame() {
    var t0 = win.performance.now();
    try { draw(); } finally { stats.frameMs += win.performance.now() - t0; }
  }

  function draw() {
    frameAsked = false;
    if (failed || lost) return;
    if (layoutDirty) { layoutDirty = false; measure(); }
    if (!box || !gl) return;
    if (!allStateDirty && stateDirty.size === 0) return;
    place();
    var dpr = view.dpr;
    if (allStateDirty) {
      for (var i = 0; i < entries.length; i++) readState(entries[i]);
    } else {
      stateDirty.forEach(function (t) { var e = byDial.get(t) || byKnob.get(t); if (e) readState(e); });
    }
    allStateDirty = false; stateDirty.clear();
    var scale0 = entries.length ? entries[0].scale * dpr : 0;
    if (Math.abs(scale0 - sheetScale) > 1e-4) {
      sheet.reset(); sprites.clear(); sheetScale = scale0; sheetDirty = true;
    }
    nverts = 0;
    var x0 = view.left, y0 = view.top, vw = view.w, vh = view.h;
    for (var n = 0; n < entries.length; n++) {
      var e = entries[n], reach = e.w * e.scale;
      if (e.x + reach < x0 || e.x - reach > x0 + vw || e.y + reach < y0 || e.y - reach > y0 + vh) continue;
      var scale = e.scale * dpr;
      for (var j = 0; j < e.lit.length && !failed; j++)
        ledQuads(e, scale, (e.leds[2 * j] - x0) * dpr, (e.leds[2 * j + 1] - y0) * dpr, e.lit[j]);
      if (!failed) capQuad(e, e.knob, "knob", scale, (e.x - x0) * dpr, (e.y - y0) * dpr);
      if (e.fine && !failed) capQuad(e, e.fine, "fine", scale, (e.fx - x0) * dpr, (e.fy - y0) * dpr);
      if (failed) return;
    }
    gl.viewport(0, 0, canvas.width, canvas.height);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT);
    if (sheetDirty) {
      var px = sheet.pixels();
      gl.bindTexture(gl.TEXTURE_2D, tex);
      gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, px.width, px.height, 0, gl.RGBA, gl.UNSIGNED_BYTE, px.pixels);
      gl.uniform2f(gl.getUniformLocation(prog, "sheet"), px.width, px.height);
      sheetDirty = false;
      stats.sheetUploads++;
    }
    gl.uniform2f(gl.getUniformLocation(prog, "view"), canvas.width, canvas.height);
    gl.bufferData(gl.ARRAY_BUFFER, new Uint8Array(verts, 0, nverts * 20), gl.STREAM_DRAW);
    gl.drawArrays(gl.TRIANGLES, 0, nverts);
    stats.draws++;
  }

  win.addEventListener("resize", function () { layoutDirty = true; ask(); });
  // A page zoom or a move to another screen changes the ratio and not
  // always the window's size.
  (function watchRatio() {
    var q = win.matchMedia("(resolution: " + (win.devicePixelRatio || 1) + "dppx)");
    var once = function () { q.removeEventListener("change", once); layoutDirty = true; ask(); watchRatio(); };
    q.addEventListener("change", once);
  })();
  // A rack built, moved or docked somewhere the observers do not see, or a
  // knob moved by a change they let pass: once a second, look.
  function moved() {
    if (!box || !box.isConnected || !box.contains(canvas) || box.getBoundingClientRect().width === 0) return "box";
    var b = box.getBoundingClientRect();
    var ox = b.left + box.clientLeft - box.scrollLeft, oy = b.top + box.clientTop - box.scrollTop;
    for (var i = 0; i < entries.length; i++) {
      var e = entries[i];
      if (!e.knob.isConnected) return "a knob gone";
      var r = e.knob.getBoundingClientRect();
      if (Math.abs(r.left + r.width / 2 - ox - e.x) > 0.01 || Math.abs(r.top + r.height / 2 - oy - e.y) > 0.01) return "a knob moved";
    }
    return "";
  }
  win.setInterval(function () {
    var why = moved();
    if (why) { stats.layoutCause = why; layoutDirty = true; ask(); }
  }, 1000);
  ask();
  return {stats: stats, redraw: function () { layoutDirty = true; ask(); }};
})`

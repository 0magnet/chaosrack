package attractor

// panelGLSource is the GPU layer over the bank's knobs (panelgl_js.go). It
// is here, outside the js build, so panelgl_test.go can hold it and
// panel.css to each other.
const panelGLSource = `(function (sheet) {
  var doc = globalThis.document, win = globalThis.window;
  // The parts catalog (parts_js.go) copies the elements with their computed
  // style, so its page is left to the browser.
  if (!doc || !win || /[?&](panelgl=off|parts)\b/.test(win.location.search)) return null;
  var KNOBS = ":is(.dmdcell,.ledsel,.ledring) .knob.knobb";
  // panel.css: the ring's dark rule, the lit and under colors and their
  // fallbacks, the inset band and the glow. panelgl_test.go holds the
  // stylesheet to these.
  var DARK = ".modules .dmdcell:is(.cell-blank,.dormant,.cell-off,[data-mode]:not(.live)) .value-dial";
  // A rack without power has every ring dark (panel.css, .rack-unpowered).
  var UNPOWERED = ".rack-unpowered .value-dial";
  var LED_BAND = 1, LED_GLOW = 4;
  var DEFAULTS = {"--led-bg": "#170000", "--led-bd": "#3a0000", "--led-col": "#ff3b30", "--led-glow": "#ff2a20"};

  // What the layer has done, for a test or a person at the console: frameMs
  // is the time spent in it, and layoutCause the last change that had it
  // measure the panel again.
  var stats = {measures: 0, draws: 0, sheetUploads: 0, sheetHeight: 0, knobs: 0, turns: 0, bars: 0, displays: 0, texts: 0, sprites: 0, frameMs: 0, layoutCause: ""};
  var box = null, canvas = null, gl = null, prog = null, buf = null, tex = null;
  // The program's uniforms, and the canvas size the viewport and view were
  // last set for: a frame of the same size sets neither again.
  var uView = null, uSheet = null, uLegends = null, viewW = -1, viewH = -1;
  var lost = false, failed = false;
  var entries = [], byDial = new Map(), byKnob = new Map();
  // The dot displays drawn here, by their .dmdwin element.
  var shows = [], byWin = new Map(), restyled = new Set();
  // The other knobs with pointers, by knob and by pointer.
  var turns = [], byTurn = new Map();
  // The rack's frame and how it was fitted when last measured, whether only
  // how far the box scrolls has changed since, and whether the
  // ResizeObserver's first report is still to come.
  var fitted = null, fittedLook = "", extentDirty = false, resizesFirst = false;
  var layoutDirty = true, stateDirty = new Set(), allStateDirty = true, frameAsked = false;
  var hoverKnob = null, hoverFine = null;
  var sprites = new Map(), looks = new Map(), sheetDirty = true, sheetScale = 0;
  var view = {left: 0, top: 0, w: 0, h: 0, dpr: 1}, extent = {w: 0, h: 0};
  // A vertex: its place, its place on the sheet, two colors, four numbers
  // and a length a pointer or a bar is drawn from, and what the quad is:
  // QUAD_SPRITE (a sprite, or a pointer where the length is set), QUAD_BAR
  // or QUAD_LEGEND.
  var FLOATS = 12, STRIDE = FLOATS * 4;
  var QUAD_SPRITE = 0, QUAD_BAR = 1, QUAD_LEGEND = 2;
  // The mini knobs' legends (legendQuad): a texture of cells, one a knob,
  // each written when its legend turns, and the canvas it is drawn on.
  var legendTex = null, legendsMade = "", legendCell = 0, legendCols = 1, legendW = 1, legendH = 1;
  var legendKeys = [], legendPaper = null;
  var verts = new ArrayBuffer(1 << 16), vf = new Float32Array(verts), vb = new Uint8Array(verts), nverts = 0;
  var probe = null, colorCache = new Map();

  function ask() {
    if (frameAsked) return;
    frameAsked = true;
    win.requestAnimationFrame(frame);
  }

  function describe(t) { return t.tagName + (t.id ? "#" + t.id : "") + (t.className && t.className.baseVal === undefined ? "." + String(t.className).split(" ").join(".") : ""); }

  // holdsDrawn is whether n is a knob or a dot display or has one in it. A
  // change anywhere else cannot move one except by resizing a module, which
  // the ResizeObserver sees, and measuring the panel again for it cost a
  // frame 20 ms. A display's writes come through text and change no element.
  function holdsDrawn(n) {
    if (n.nodeType !== 1 || n === canvas) return false;
    var cl = n.classList;
    return cl.contains("knobb") || cl.contains("dmdwin") || cl.contains("dmd") ||
      n.getElementsByClassName("knobb").length > 0 || n.getElementsByClassName("dmdwin").length > 0;
  }

  // Which mutations move what is drawn and which only change what is lit.
  function noticed(records) {
    for (var i = 0; i < records.length; i++) {
      var r = records[i], t = r.target;
      if (t === canvas) continue;
      if (r.type === "childList") {
        var nodes = [r.addedNodes, r.removedNodes];
        for (var k = 0; k < 2; k++)
          for (var j = 0; j < nodes[k].length; j++)
            if (holdsDrawn(nodes[k][j])) { layoutDirty = true; stats.layoutCause = "children of " + describe(t); }
        continue;
      }
      var cl = t.classList;
      if (r.attributeName === "data-lit" || r.attributeName === "data-under") {
        stateDirty.add(t);
        continue;
      }
      if (r.attributeName === "style" && cl && cl.contains("value-dial")) {
        var d = byDial.get(t);
        if (d) d.recolor = true;
        stateDirty.add(t);
        continue;
      }
      // A turn sets --a on the pointer.
      if (r.attributeName === "style" && byTurn.has(t)) {
        stateDirty.add(t);
        continue;
      }
      if (cl && r.attributeName === "class" && (cl.contains("knob") || cl.contains("knob-fine"))) {
        var kn = byKnob.get(t);
        if (kn) kn.recolor = true;
        stateDirty.add(t);
        continue;
      }
      // A display's own class or style can change its colors and not its
      // place: the Lyapunov readouts change class every frame.
      if (cl && cl.contains("dmdwin") && byWin.has(t)) {
        restyled.add(t);
        stateDirty.add(t);
        continue;
      }
      if (!holdsDrawn(t)) continue;
      // The frame's bottom margin follows its height, and moves nothing on it.
      if (t === fitted && r.attributeName === "style" && frameLook(t) === fittedLook) {
        extentDirty = true;
        continue;
      }
      layoutDirty = true;
      stats.layoutCause = r.attributeName + " of " + describe(t);
    }
    ask();
  }
  function frameLook(f) { var s = f.style; return [s.width, s.transform, s.marginLeft, s.marginRight, f.className].join("|"); }
  var observer = new win.MutationObserver(noticed);
  // It reports every size once when it is first asked to watch, in the frame
  // that measured them.
  var resizes = new win.ResizeObserver(function () {
    if (resizesFirst) { resizesFirst = false; return; }
    layoutDirty = true; ask();
  });
  // The page's LED color and skin are set on the box's ancestors, which
  // the observer above does not see.
  // A window only moved, as it is dragged or a scene raises it, takes what is
  // drawn along: it is measured once it stops.
  function windowMoved(r) {
    if (r.attributeName !== "style") return false;
    var still = /\s*transform:\s*translate[^;]*;?/;
    return (r.oldValue || "").replace(still, "").trim() === (r.target.getAttribute("style") || "").replace(still, "").trim();
  }
  var movedTimer = 0;
  var outside = new win.MutationObserver(function (records) {
    if (records.every(windowMoved)) {
      win.clearTimeout(movedTimer);
      movedTimer = win.setTimeout(function () { layoutDirty = true; stats.layoutCause = "a move"; ask(); }, 150);
      return;
    }
    layoutDirty = true; stats.layoutCause = "an ancestor's style"; ask();
  });

  // The scroll box the visible rack is in.
  function findBox() {
    var frames = doc.querySelectorAll(".modules.rack-frame"), best = null, area = 0;
    for (var i = 0; i < frames.length; i++) {
      var r = frames[i].getBoundingClientRect();
      // A panel a scene has below the window (scenerack_js.go) counts whole.
      var below = doc.body.classList.contains("rack-below");
      var w = Math.min(r.right, win.innerWidth) - Math.max(r.left, 0);
      var h = below ? r.height : Math.min(r.bottom, win.innerHeight) - Math.max(r.top, 0);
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
    resizesFirst = true;
    resizes.observe(box);
    var mods = box.querySelectorAll(".sect, .runit, .modules");
    for (var i = 0; i < mods.length; i++) resizes.observe(mods[i]);
    for (var a = box.parentElement; a; a = a.parentElement)
      outside.observe(a, {attributes: true, attributeOldValue: true, attributeFilter: ["class", "style"]});
    box.addEventListener("scroll", scrolled, {passive: true});
    box.addEventListener("pointerover", hovered, {passive: true});
    box.addEventListener("pointerleave", unhovered, {passive: true});
  }

  function detach() {
    if (!box) return;
    observer.disconnect();
    resizes.disconnect();
    outside.disconnect();
    box.removeEventListener("scroll", scrolled);
    box.removeEventListener("pointerover", hovered);
    box.removeEventListener("pointerleave", unhovered);
    box.classList.remove("panelgl");
    for (var i = 0; i < entries.length; i++) entries[i].wrap.removeAttribute("data-gl");
    entries = []; byDial.clear(); byKnob.clear();
    for (var t = 0; t < turns.length; t++) turns[t].knob.removeAttribute("data-gl");
    turns = []; byTurn.clear();
    showsRelease(shows);
    shows = []; byWin.clear();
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
    var t = e.target, k = t.closest ? t.closest(".knob") : null, f = t.closest ? t.closest(".knob-fine") : null;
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
      showsRelease(shows);
      shows = []; byWin.clear();
      if (box) box.classList.remove("panelgl");
    });
    canvas.addEventListener("webglcontextrestored", function () {
      lost = false; initGL();
      if (gl && box) { box.classList.add("panelgl"); sheetDirty = true; layoutDirty = true; ask(); }
    });
    initGL();
  }

  function initGL() {
    gl = canvas.getContext("webgl2", {alpha: true, premultipliedAlpha: true, antialias: false, depth: false, stencil: false});
    if (!gl) { failed = true; return; }
    viewW = viewH = -1;
    function shader(type, src) {
      var s = gl.createShader(type);
      gl.shaderSource(s, src);
      gl.compileShader(s);
      return s;
    }
    prog = gl.createProgram();
    gl.attachShader(prog, shader(gl.VERTEX_SHADER,
      "#version 300 es\n" +
      "in vec2 p; in vec2 uv; in vec4 c; in vec4 g; in vec4 q; in float l; in float k;" +
      "uniform vec2 view; uniform vec2 sheet; uniform vec2 legends;" +
      "out vec2 vuv; out vec4 vc; out vec4 vg; out vec4 vq; out float vl; out float vk;" +
      "void main(){ gl_Position = vec4(p.x / view.x * 2.0 - 1.0, 1.0 - p.y / view.y * 2.0, 0.0, 1.0);" +
      " vuv = uv / (k > 1.5 ? legends : sheet); vc = c; vg = g; vq = q; vl = l; vk = k; }"));
    // A quad with a length is a pointer, painted as panel.css paints
    // .knob-ptr, at each pixel's center: vq is the pixel across and along
    // the pointer from the knob's middle, half the bar's width and the
    // glow's, vc the bar's color and vg the glow's at the bar's edge.
    // A bar is a rounded rectangle: vq is the pixel across and along from
    // its middle and its half width and length, vl the corners' radius, and
    // a pixel is covered as far as its center is inside, plus half a pixel.
    // A legend is a cell of the legends' texture, drawn already turned.
    gl.attachShader(prog, shader(gl.FRAGMENT_SHADER,
      "#version 300 es\n" +
      "precision highp float; uniform sampler2D t; uniform sampler2D legend;" +
      "in vec2 vuv; in vec4 vc; in vec4 vg; in vec4 vq; in float vl; in float vk; out vec4 fragColor;" +
      "void main(){" +
      " if (vk > 1.5) { fragColor = texture(legend, vuv) * vc; return; }" +
      " if (vk > 0.5) { vec2 e = abs(vq.xy) - vq.zw + vl;" +
      "  float sd = length(max(e, 0.0)) + min(max(e.x, e.y), 0.0) - vl;" +
      "  fragColor = vc * clamp(0.5 - sd, 0.0, 1.0); return; }" +
      " if (vl <= 0.0) { fragColor = texture(t, vuv) * vc; return; }" +
      " if (vq.y < 0.0) discard;" +
      " float r = length(vq.xy), d = abs(vq.x);" +
      " float m = vq.w > 0.0 ? clamp((vl + vq.w - r) / vq.w, 0.0, 1.0) : step(r, vl);" +
      " vec4 col = d <= vq.z ? vc : (d < vq.z + vq.w ? vg * (1.0 - (d - vq.z) / vq.w) : vec4(0.0));" +
      " fragColor = col * m; }"));
    gl.linkProgram(prog);
    if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) { failed = true; gl = null; return; }
    gl.useProgram(prog);
    buf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buf);
    var at = function (n) { return gl.getAttribLocation(prog, n); };
    gl.enableVertexAttribArray(at("p"));
    gl.vertexAttribPointer(at("p"), 2, gl.FLOAT, false, STRIDE, 0);
    gl.enableVertexAttribArray(at("uv"));
    gl.vertexAttribPointer(at("uv"), 2, gl.FLOAT, false, STRIDE, 8);
    gl.enableVertexAttribArray(at("c"));
    gl.vertexAttribPointer(at("c"), 4, gl.UNSIGNED_BYTE, true, STRIDE, 16);
    gl.enableVertexAttribArray(at("g"));
    gl.vertexAttribPointer(at("g"), 4, gl.UNSIGNED_BYTE, true, STRIDE, 20);
    gl.enableVertexAttribArray(at("q"));
    gl.vertexAttribPointer(at("q"), 4, gl.FLOAT, false, STRIDE, 24);
    gl.enableVertexAttribArray(at("l"));
    gl.vertexAttribPointer(at("l"), 1, gl.FLOAT, false, STRIDE, 40);
    gl.enableVertexAttribArray(at("k"));
    gl.vertexAttribPointer(at("k"), 1, gl.FLOAT, false, STRIDE, 44);
    gl.uniform1i(gl.getUniformLocation(prog, "t"), 0);
    gl.uniform1i(gl.getUniformLocation(prog, "legend"), 1);
    uView = gl.getUniformLocation(prog, "view");
    uSheet = gl.getUniformLocation(prog, "sheet");
    uLegends = gl.getUniformLocation(prog, "legends");
    gl.clearColor(0, 0, 0, 0);
    gl.activeTexture(gl.TEXTURE1);
    legendTex = gl.createTexture();
    gl.bindTexture(gl.TEXTURE_2D, legendTex);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
    gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
    gl.activeTexture(gl.TEXTURE0);
    legendsMade = "";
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

  // extentMeasure is how far the box scrolls, read with the canvas out of the
  // way: an absolute child counts in it, and would hold it at a size the rack
  // has shrunk from.
  function extentMeasure() {
    extentDirty = false;
    canvas.style.width = canvas.style.height = "0px";
    canvas.style.left = canvas.style.top = "0px";
    extent = {w: box.scrollWidth, h: box.scrollHeight};
    view = {left: -1, top: -1, w: 0, h: 0, dpr: 0};
    allStateDirty = true;
  }

  function measure() {
    stats.measures++;
    attach(findBox());
    if (!box || !gl) return;
    extentMeasure();
    fitted = box.querySelector(".modules.rack-frame");
    fittedLook = fitted ? frameLook(fitted) : "";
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
    // The rest is read with the box's panelgl class taken off, so their
    // computed style is the page's own and not panel.css's hidden one.
    box.classList.remove("panelgl");
    turnsMeasure(ox, oy, skin);
    legendsPlace();
    showsMeasure(ox, oy);
    box.classList.add("panelgl");
    var mine = observer.takeRecords().filter(function (r) { return r.target !== box || r.attributeName !== "class"; });
    if (mine.length) noticed(mine);
    allStateDirty = true;
  }

  // The other knobs with a pointer (panel.css, "8. Knobs"): a value knob,
  // a selector and the rings and middles of a stack, each a cap and a
  // pointer painted at --a, and then the minis and step knobs, whose
  // pointer is a bar (barsMeasure). Not a knob the bank's family draws.
  function turnsMeasure(ox, oy, skin) {
    var ks = box.getElementsByClassName("knob"), out = [], keep = new Set(), alphas = new Map();
    byTurn.clear();
    for (var i = 0; i < ks.length; i++) {
      var k = ks[i], ptr = k.querySelector(":scope > .knob-ptr");
      if (!ptr || byKnob.has(k) || k.closest(".miniknob")) continue;
      var r = k.getBoundingClientRect();
      if (r.width < 1 || !k.offsetWidth) continue;
      // The parent, not the knob: a drawn knob is at opacity 0 (panel.css).
      var p = k.parentElement;
      if (p.checkVisibility && !p.checkVisibility({visibilityProperty: true, opacityProperty: true})) continue;
      if (win.getComputedStyle(k).visibility !== "visible") continue;
      var kw = boxWidth(k), look = pointerLook(ptr), alpha = chainAlpha(p, alphas);
      if (!look || !(alpha > 0)) continue;
      // The cap's sprites are shared by the knobs that look alike.
      var ks2 = win.getComputedStyle(k);
      var kind = [k.className.replace(/\s*knob-grab\b/, ""), ks2.backgroundImage, ks2.backgroundColor, ks2.borderTopWidth, ks2.borderTopColor, ks2.boxShadow].join("|");
      var e = {knob: k, ptr: ptr, wrap: k, scale: r.width / kw, skin: skin, kind: kind, tint: scaled(WHITE, alpha),
        x: r.left + r.width / 2 - ox, y: r.top + r.height / 2 - oy, w: kw, look: look, angle: 0};
      var fine = k.querySelector(":scope > .knob-fine");
      if (fine) {
        var fr = fine.getBoundingClientRect();
        e.fine = fine; e.fw = boxWidth(fine);
        e.fx = fr.left + fr.width / 2 - ox; e.fy = fr.top + fr.height / 2 - oy;
        byTurn.set(fine, e);
      }
      if (!look.none) { look.bar = scaled(look.bar, alpha); look.halo = scaled(look.halo, alpha); }
      turnAngle(e);
      out.push(e);
      byTurn.set(k, e); byTurn.set(ptr, e);
      keep.add(k);
      if (!k.hasAttribute("data-gl")) k.setAttribute("data-gl", "");
    }
    barsMeasure(ox, oy, skin, out, keep, alphas);
    for (var n = 0; n < turns.length; n++)
      if (!keep.has(turns[n].knob)) turns[n].knob.removeAttribute("data-gl");
    turns = out;
    stats.turns = out.length;
  }

  // The knobs whose pointer is a bar of its own (panel.css): a step knob,
  // its bar the <i> in it, and a mini, its bar the pointer's ::before and
  // its legend the .knob-cap in the pointer, turning with it. They go with
  // the other knobs in turns, each with its bar and legend.
  function barsMeasure(ox, oy, skin, out, keep, alphas) {
    var ks = box.querySelectorAll(".stepknob, .miniknob > .knob");
    stats.bars = 0;
    for (var i = 0; i < ks.length; i++) {
      var k = ks[i], ptr = k.firstElementChild;
      if (!ptr || ptr.nextElementSibling || byKnob.has(k)) continue;
      if (k.classList.contains("stepknob") ? ptr.tagName !== "I" : !ptr.classList.contains("knob-ptr")) continue;
      var r = k.getBoundingClientRect();
      if (r.width < 1 || !k.offsetWidth || ptr.offsetParent !== k) continue;
      var p = k.parentElement;
      if (p.checkVisibility && !p.checkVisibility({visibilityProperty: true, opacityProperty: true})) continue;
      var ks2 = win.getComputedStyle(k);
      if (ks2.visibility !== "visible" || ks2.transform !== "none") continue;
      var kw = boxWidth(k), bar = barLook(ptr), alpha = chainAlpha(p, alphas);
      if (!bar || !(alpha > 0)) continue;
      var legend = null, cap = ptr.firstElementChild;
      if (cap) {
        if (cap.nextElementSibling || !cap.classList.contains("knob-cap") || !(legend = legendLook(ptr, cap))) continue;
      }
      var s = r.width / kw;
      var kind = [k.className.replace(/\s*knob-grab\b/, ""), ks2.backgroundImage, ks2.backgroundColor, ks2.borderTopWidth, ks2.borderTopColor, ks2.boxShadow].join("|");
      var at = pivotSnapped(k, r.left + (parseFloat(ks2.borderLeftWidth) + bar.left) * s, r.top + (parseFloat(ks2.borderTopWidth) + bar.top) * s);
      if (!at) continue;
      bar.color = scaled(bar.color, alpha);
      var e = {knob: k, ptr: ptr, wrap: k, scale: s, skin: skin, kind: kind, tint: scaled(WHITE, alpha),
        x: r.left + r.width / 2 - ox, y: r.top + r.height / 2 - oy, w: kw, bar: bar, legend: legend, angle: 0,
        px: at.x - ox, py: at.y - oy};
      turnAngle(e);
      out.push(e);
      byTurn.set(k, e); byTurn.set(ptr, e);
      keep.add(k);
      stats.bars++;
      if (!k.hasAttribute("data-gl")) k.setAttribute("data-gl", "");
    }
  }

  // barLook is how a pointer whose box turns by a transform is painted, from
  // its computed style, or null for one the layer does not draw. The box is
  // turned about its bottom middle by translate(-50%,-100%) rotate(--a), so
  // that point stays at its left and top, which are the pivot. Its bar is
  // the box itself where the box has a background, or its ::before.
  function barLook(ptr) {
    var cs = win.getComputedStyle(ptr);
    if (cs.position !== "absolute" || !plainBox(cs) || cs.backgroundImage !== "none") return null;
    var w = parseFloat(cs.width), h = parseFloat(cs.height), origin = cs.transformOrigin.split(" ").map(parseFloat);
    if (!(w > 0) || !(h > 0) || Math.abs(origin[0] - w / 2) > 0.01 || Math.abs(origin[1] - h) > 0.01) return null;
    var m = /^matrix\(([^)]*)\)$/.exec(cs.transform);
    if (!m) return null;
    var n = m[1].split(",").map(Number);
    if (Math.abs(n[4] + w / 2) > 0.01 || Math.abs(n[5] + h) > 0.01 || Math.abs(n[0] - n[3]) > 1e-4 || Math.abs(n[1] + n[2]) > 1e-4 ||
        Math.abs(Math.hypot(n[0], n[1]) - 1) > 1e-4) return null;
    var after = win.getComputedStyle(ptr, "::after").content;
    if (after !== "none" && after !== "normal") return null;
    var before = win.getComputedStyle(ptr, "::before"), x0, y0, bw, bh, from;
    if (rgba(cs.backgroundColor)[3] > 0) {
      if (before.content !== "none" && before.content !== "normal") return null;
      x0 = 0; y0 = 0; bw = w; bh = h; from = cs;
    } else {
      if (before.content === "none" || before.content === "normal" || before.position !== "absolute" || before.transform !== "none" ||
          !plainBox(before) || before.backgroundImage !== "none") return null;
      x0 = parseFloat(before.left); y0 = parseFloat(before.top); bw = parseFloat(before.width); bh = parseFloat(before.height);
      from = before;
    }
    var radius, color = rgba(from.backgroundColor);
    if (!(bw > 0) || !(bh > 0) || isNaN(x0 + y0) || !(color[3] > 0)) return null;
    // Blink paints the box with its edges on whole layout pixels, which are
    // device pixels before any scale: 1.5 by 6.3 is painted 2 by 6.
    var d = win.devicePixelRatio || 1, snap = function (v) { return Math.round(v * d) / d; };
    var sx = snap(x0), sy = snap(y0), sw = snap(x0 + bw) - sx, sh = snap(y0 + bh) - sy;
    radius = cornerRadius(from, sw, sh);
    if (!(sw > 0) || !(sh > 0) || radius < 0) return null;
    // In the pointer's own frame: across from the pivot, and out from it.
    return {left: parseFloat(cs.left), top: parseFloat(cs.top), rest: Math.atan2(n[1], n[0]),
      u: sx + sw / 2 - w / 2, v: h - sy - sh / 2, hu: sw / 2, hv: sh / 2, radius: radius, color: color};
  }

  // pivotSnapped is where Blink puts the pivot of a turned box at x, y on
  // the screen: on a whole layout pixel of the nearest space that is scaled
  // and not only moved, or of the box's content. A turned box keeps no
  // fraction of a pixel. Null in a space that is turned or skewed.
  function pivotSnapped(el, x, y) {
    var ox, oy, s = 1;
    for (var a = el.parentElement; a && a !== box; a = a.parentElement) {
      var m = /^matrix\(([^)]*)\)$/.exec(win.getComputedStyle(a).transform);
      if (!m) continue;
      var n = m[1].split(",").map(Number);
      if (n[0] === 1 && n[1] === 0 && n[2] === 0 && n[3] === 1) continue;
      if (n[1] !== 0 || n[2] !== 0 || n[0] !== n[3] || !(n[0] > 0)) return null;
      var r = a.getBoundingClientRect();
      ox = r.left; oy = r.top; s = r.width / boxWidth(a);
      break;
    }
    if (ox === undefined) {
      var b = box.getBoundingClientRect();
      ox = b.left + box.clientLeft - box.scrollLeft; oy = b.top + box.clientTop - box.scrollTop;
    }
    var d = win.devicePixelRatio || 1;
    // Layout is in 64ths of a pixel, and a pivot on a half rounds up.
    var whole = function (v) { return Math.round(Math.round(v * 64) / 64); };
    return {x: ox + whole((x - ox) / s * d) / d * s, y: oy + whole((y - oy) / s * d) / d * s};
  }

  // plainBox is whether a box paints nothing but its background: no
  // border, shadow, filter, mask, or opacity of its own.
  function plainBox(cs) {
    return cs.display !== "none" && cs.visibility === "visible" && cs.opacity === "1" && cs.filter === "none" &&
      cs.boxShadow === "none" && (cs.maskImage || cs.webkitMaskImage || "none") === "none" &&
      parseFloat(cs.borderTopWidth) === 0 && parseFloat(cs.borderRightWidth) === 0 &&
      parseFloat(cs.borderBottomWidth) === 0 && parseFloat(cs.borderLeftWidth) === 0;
  }

  // cornerRadius is the radius of a w by h box's corners where all four are
  // the same circle, cut down as CSS cuts radii that do not fit (CSS
  // Backgrounds 3, 5.5), or -1 for corners the layer does not draw.
  function cornerRadius(cs, w, h) {
    var cs4 = [cs.borderTopLeftRadius, cs.borderTopRightRadius, cs.borderBottomRightRadius, cs.borderBottomLeftRadius];
    for (var i = 1; i < 4; i++) if (cs4[i] !== cs4[0]) return -1;
    if (!/^[\d.]+px$/.test(cs4[0])) return -1;
    var r = parseFloat(cs4[0]);
    return r > 0 ? r * Math.min(1, w / (2 * r), h / (2 * r)) : 0;
  }

  // legendLook is a mini's legend from its computed style: one line of
  // text, its box centered on its left and top in the pointer, or null for
  // one the layer does not draw.
  function legendLook(ptr, cap) {
    var cs = win.getComputedStyle(cap), pc = win.getComputedStyle(ptr);
    if (cs.position !== "absolute" || !plainBox(cs) || cs.backgroundImage !== "none" || rgba(cs.backgroundColor)[3] !== 0 ||
        cs.textShadow !== "none" || cs.letterSpacing !== "normal" || cs.textTransform !== "none" || cs.fontStretch !== "100%" ||
        cs.webkitTextStrokeWidth !== "0px" || cap.children.length) return null;
    var w = parseFloat(cs.width), h = parseFloat(cs.height), lh = parseFloat(cs.lineHeight), size = parseFloat(cs.fontSize);
    var m = /^matrix\(([^)]*)\)$/.exec(cs.transform);
    if (!m || !(w > 0) || !(h > 0) || !(lh > 0) || Math.abs(h - lh) > 0.01 || parseFloat(cs.paddingTop) || parseFloat(cs.paddingLeft)) return null;
    var n = m[1].split(",").map(Number);
    if (n[0] !== 1 || n[1] !== 0 || n[2] !== 0 || n[3] !== 1 || Math.abs(n[4] + w / 2) > 0.01 || Math.abs(n[5] + h / 2) > 0.01) return null;
    var text = cap.textContent;
    if (!text || /\s/.test(text)) return null;
    var left = parseFloat(cs.left), top = parseFloat(cs.top), pw = parseFloat(pc.width), ph = parseFloat(pc.height);
    return {text: text, font: [cs.fontStyle, cs.fontWeight, cs.fontSize, cs.fontFamily].join(" "), color: cs.color,
      w: w, h: h, lineHeight: lh, size: size, u: left - pw / 2, v: ph - top};
  }

  // pointerLook is a pointer's lengths and colors from its computed style:
  // its box is twice the length and the glow, and its custom properties
  // hold the rest. Null for a pointer the layer does not draw.
  function pointerLook(ptr) {
    var cs = win.getComputedStyle(ptr);
    if (cs.display === "none" || cs.visibility !== "visible") return {none: true};
    var side = parseFloat(cs.width), pw = parseFloat(cssVar(cs, "--pw", "")), pg = parseFloat(cssVar(cs, "--pg", ""));
    if (!(side > 0) || !(pw >= 0) || !(pg >= 0) || Math.abs(parseFloat(cs.height) - side) > 0.01 || cs.opacity !== "1") return null;
    var col = cssVar(cs, "--pcol", ""), glow = cssVar(cs, "--pglow", "");
    if (!col || !glow) return null;
    return {length: side / 2 - pg, width: pw, glow: pg, bar: rgba(col), halo: scaled(rgba(glow), 0.55)};
  }

  // turnAngle reads where a pointer points, from the --a its turns set. A
  // bar never turned points where its transform did when it was measured.
  function turnAngle(e) {
    var a = parseFloat(e.ptr.style.getPropertyValue("--a"));
    if (isNaN(a) && e.bar) { e.angle = e.bar.rest; return; }
    if (isNaN(a)) a = parseFloat(win.getComputedStyle(e.ptr).getPropertyValue("--a")) || 0;
    e.angle = a * Math.PI / 180;
  }

  function turnQuads(e, x0, y0, dpr) {
    var scale = e.scale * dpr, x = (e.x - x0) * dpr, y = (e.y - y0) * dpr;
    if (!capQuad(e, e.knob, "turn|" + e.kind, scale, x, y, true)) {
      // A cap the sheet cannot draw, a conic hue ring say, is the browser's.
      e.knob.removeAttribute("data-gl");
      e.dom = true;
      return;
    }
    if (e.fine && !capQuad(e, e.fine, "fine|" + e.kind, scale, (e.fx - x0) * dpr, (e.fy - y0) * dpr, true)) {
      e.knob.removeAttribute("data-gl");
      e.dom = true;
      return;
    }
    var b = e.bar;
    if (b) {
      var cs = Math.cos(e.angle), sn = Math.sin(e.angle), px = (e.px - x0) * dpr, py = (e.py - y0) * dpr;
      quadBar(px, py, cs, sn, b.u * scale, b.v * scale, b.hu * scale, b.hv * scale, b.radius * scale, b.color);
      if (e.legend) legendQuad(e, px, py, cs, sn, scale);
      return;
    }
    var l = e.look;
    if (l.none) return;
    quadPointer(x, y, e.angle, l.length * scale, l.width / 2 * scale, l.glow * scale, l.bar, l.halo);
  }

  // The dot displays (rackbank_js.go, dotSVG): an SVG in dot units, the
  // dark dots and then the lit ones with a drop shadow. The window round
  // them stays the browser's, and the layer draws the dots. A display it
  // draws is written through text and its paths are left as they were, to
  // be brought up to date when it hands the display back.
  function showsMeasure(ox, oy) {
    var wins = box.getElementsByClassName("dmdwin"), out = [], keep = new Set(), alphas = new Map();
    var old = byWin;
    byWin = new Map();
    for (var i = 0; i < wins.length; i++) {
      var w = wins[i], svg = w.firstElementChild;
      if (!svg || svg.nextElementSibling || !svg.classList.contains("dmd")) continue;
      var off = svg.firstElementChild, on = off && off.nextElementSibling;
      if (!on || on.nextElementSibling || !off.classList.contains("dmd-off") || !on.classList.contains("dmd-on")) continue;
      var r = svg.getBoundingClientRect(), vb = svg.viewBox && svg.viewBox.baseVal;
      if (r.width < 1 || r.height < 1 || !vb || !vb.width || !vb.height || svg.hasAttribute("preserveAspectRatio")) continue;
      if (w.checkVisibility && !w.checkVisibility({visibilityProperty: true, opacityProperty: true})) continue;
      var look = showLook(svg, on, off, alphas);
      if (!look) continue;
      var vertical = w.classList.contains("dmdv");
      var n = vertical ? (vb.height + 1) / 8 : (vb.width + 1) / 6;
      if (n !== Math.round(n) || n < 1) continue;
      var sw = r.width, sh = r.height, p = Math.min(sw / vb.width, sh / vb.height);
      var was = old.get(w);
      var e = {win: w, svg: svg, on: on, off: off, n: n, vertical: vertical, pitch: p,
        inX: (sw - vb.width * p) / 2, inY: (sh - vb.height * p) / 2,
        clip: {l: r.left - ox, t: r.top - oy, r: r.right - ox, b: r.bottom - oy},
        text: was ? was.text : svg.getAttribute("aria-label") || "", chars: null, stale: was ? was.stale : false, look: look};
      out.push(e);
      byWin.set(w, e);
      keep.add(w);
      if (!w.hasAttribute("data-gl")) w.setAttribute("data-gl", "");
    }
    var gone = [];
    for (var k = 0; k < shows.length; k++) if (!keep.has(shows[k].win)) gone.push(shows[k]);
    showsRelease(gone);
    shows = out;
    stats.displays = out.length;
    restyled.clear();
  }

  // showLook is a display's colors as its computed style paints them, each
  // with the opacity of the path and of everything between it and the box,
  // or null for a style the layer does not draw.
  function showLook(svg, on, off, alphas) {
    var cn = win.getComputedStyle(on), cf = win.getComputedStyle(off);
    if (!/^rgba?\(/.test(cn.fill) || !/^rgba?\(/.test(cf.fill) || cn.stroke !== "none" || cf.stroke !== "none" || cf.filter !== "none") return null;
    var glow = null, dev = 0;
    if (cn.filter !== "none") {
      var m = cn.filter.match(/^drop-shadow\((rgba?\([^)]*\)) 0px 0px ([\d.]+)px\)$/);
      if (!m) return null;
      glow = m[1]; dev = +m[2];
    }
    var a = chainAlpha(svg, alphas);
    if (!(a >= 0)) return null;
    var lit = a * cn.opacity, dark = a * cf.opacity;
    return {lit: scaled(rgba(cn.fill), lit), glow: glow ? scaled(rgba(glow), lit) : null, dark: scaled(rgba(cf.fill), dark), dev: dev};
  }

  // chainAlpha is the opacity el is drawn with, its own and its ancestors'
  // up to the box, or NaN where one of them has a filter or a blend the
  // layer cannot copy.
  function chainAlpha(el, alphas) {
    if (!el || el === box) return 1;
    var v = alphas.get(el);
    if (v !== undefined) return v;
    var cs = win.getComputedStyle(el);
    v = cs.filter !== "none" || cs.mixBlendMode !== "normal" ? NaN : cs.opacity * chainAlpha(el.parentElement, alphas);
    alphas.set(el, v);
    return v;
  }

  function scaled(c, k) {
    return [Math.round(c[0] * k), Math.round(c[1] * k), Math.round(c[2] * k), Math.round(c[3] * k)];
  }

  // showsRestyle reads the colors again of the displays whose class or
  // style changed, each with its own [data-gl] taken off for the read.
  function showsRestyle() {
    var alphas = new Map(), gone = [];
    restyled.forEach(function (w) {
      var e = byWin.get(w);
      if (!e) return;
      w.removeAttribute("data-gl");
      e.look = showLook(e.svg, e.on, e.off, alphas);
      w.setAttribute("data-gl", "");
      if (!e.look) gone.push(e);
    });
    restyled.clear();
    if (!gone.length) return;
    showsRelease(gone);
    shows = shows.filter(function (e) { return byWin.get(e.win) === e && gone.indexOf(e) < 0; });
    for (var i = 0; i < gone.length; i++) byWin.delete(gone[i].win);
    stats.displays = shows.length;
  }

  // showsRelease hands displays back to the browser, their paths redrawn
  // for what they say now.
  function showsRelease(list) {
    for (var i = 0; i < list.length; i++) {
      var e = list[i];
      e.win.removeAttribute("data-gl");
      if (!e.stale) continue;
      var d = sheet.dotPaths(e.text, e.vertical, e.n);
      e.on.setAttribute("d", d[0]);
      e.off.setAttribute("d", d[1]);
      e.stale = false;
    }
  }

  // text is a display's new words, from setDotText. It is false for a
  // display the layer does not draw, which the caller then writes itself.
  function text(w, t) {
    var e = byWin.get(w);
    if (!e || !gl || lost || failed) return false;
    stats.texts++;
    if (e.text === t) return true;
    e.text = t; e.chars = null; e.stale = true;
    e.svg.setAttribute("aria-label", t);
    stateDirty.add(w);
    ask();
    return true;
  }

  function charsOf(t, n) {
    var a = Array.from(t), out = [];
    for (var i = 0; i < n; i++) out.push(i < a.length ? a[i] : " ");
    return out;
  }

  // showQuads draws a display: every character's dark dots, then the glow
  // of its lit ones, then the lit ones, as the paths paint them.
  var showAt = [], showSprites = [];
  // at is where the box's content origin and the canvas are on the screen,
  // as frame reads them for the displays.
  function showQuads(e, dpr, x0, y0, vw, vh, at) {
    var c = e.clip;
    if (c.r < x0 || c.l > x0 + vw || c.b < y0 || c.t > y0 + vh) return;
    if (!e.chars) e.chars = charsOf(e.text, e.n);
    // Blink draws an SVG from its box's corner put on a whole device pixel,
    // and the canvas is on one too.
    var left = Math.round((at.ox + c.l) * dpr) - at.cx, top = Math.round((at.oy + c.t) * dpr) - at.cy;
    var clip = {l: left, t: top, r: Math.round((at.ox + c.r) * dpr) - at.cx, b: Math.round((at.oy + c.b) * dpr) - at.cy};
    var sx = e.vertical ? 0 : 6 * e.pitch, sy = e.vertical ? 8 * e.pitch : 0, look = e.look;
    for (var i = 0; i < e.n; i++) {
      var x = left + (e.inX + i * sx) * dpr, y = top + (e.inY + i * sy) * dpr;
      // A quarter of a pixel apart, or a half at two pixels to one and more,
      // where the dots are big enough not to show it and the sheet would
      // grow by the square of the ratio.
      var steps = dpr >= 2 ? 2 : 4;
      var bx = Math.floor(x), by = Math.floor(y), qx = Math.round((x - bx) * steps) / steps, qy = Math.round((y - by) * steps) / steps;
      if (qx >= 1) { bx++; qx = 0; }
      if (qy >= 1) { by++; qy = 0; }
      var sp = glyphSprite(e.chars[i], e.pitch, look.dev, dpr, qx, qy);
      if (!sp) return;
      showSprites[i] = sp;
      showAt[2 * i] = bx - sp[12]; showAt[2 * i + 1] = by - sp[12];
      quadClipped(showAt[2 * i], showAt[2 * i + 1], sp, 8, look.dark, clip);
    }
    for (var j = 0; look.glow && j < e.n; j++)
      if (!showSprites[j][13]) quadClipped(showAt[2 * j], showAt[2 * j + 1], showSprites[j], 4, look.glow, clip);
    for (var k = 0; k < e.n; k++)
      if (!showSprites[k][13]) quadClipped(showAt[2 * k], showAt[2 * k + 1], showSprites[k], 0, look.lit, clip);
  }

  function glyphSprite(ch, pitch, dev, dpr, qx, qy) {
    var key = "dot|" + ch + "|" + (pitch * dpr).toFixed(4) + "|" + dev + "|" + qx + "|" + qy;
    return cached(key, function () { return sheet.glyph(dpr, qx, qy, ch, pitch, dev); });
  }

  function readState(e) {
    var lit = e.dial.getAttribute("data-lit"), under = e.dial.getAttribute("data-under");
    var n = e.leds.length / 2, st = new Uint8Array(n);
    if (!e.dial.matches(DARK) && !e.dial.matches(UNPOWERED)) {
      var mark = function (list, v) {
        if (!list) return;
        var p = list.split(" ");
        for (var i = 0; i < p.length; i++) { var x = +p[i]; if (p[i] !== "" && x >= 0 && x < n) st[x] = v; }
      };
      mark(under, 2);
      mark(lit, 1);
    }
    e.lit = st;
    // Reading the colors is most of the cost of a redraw, and only a
    // change to the dial's or the knob's style or class, or a measure, can
    // change them: an LED lighting changes data-lit.
    if (e.colors && !e.recolor) return;
    e.recolor = false;
    var cs = win.getComputedStyle(e.dial);
    var col = cssVar(cs, "--led-col", DEFAULTS["--led-col"]), glow = cssVar(cs, "--led-glow", DEFAULTS["--led-glow"]);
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

  function cachedSoft(key, make) {
    var sp = sprites.get(key);
    if (sp !== undefined) return sp;
    sp = make();
    sprites.set(key, sp);
    if (sp) { sheetDirty = true; stats.sprites++; }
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
  // the page's own, and once for a look: each read restyles the cap.
  // A sprite this layer cannot draw is null in soft, which the caller then
  // leaves to the browser, and hands every knob back otherwise. capQuad is
  // whether it drew the cap.
  function capQuad(e, el, which, scale, x, y, soft) {
    var fineCap = which.lastIndexOf("fine", 0) === 0, hover = fineCap ? hoverFine === el : hoverKnob === el;
    var key = which + "|" + e.skin + "|" + (fineCap ? e.fw : e.w) + "|" + hover + "|" + el.classList.contains("knob-grab") + "|" + scale.toFixed(4);
    var from = soft ? cachedSoft : cached;
    var look = looks.get(key);
    if (!look) {
      e.wrap.removeAttribute("data-gl");
      var cs = win.getComputedStyle(el);
      look = [boxWidth(el), parseFloat(cs.borderTopWidth) || 0, cs.borderTopColor, cs.backgroundColor, cs.backgroundImage, cs.boxShadow];
      e.wrap.setAttribute("data-gl", "");
      look.push(sheet.roundSide(scale, look[0], look[5]));
      looks.set(key, look);
    }
    var at = phased(x, y, look[6], look[6]);
    var sp = from(key + "|" + at.qx + "|" + at.qy, function () {
      return sheet.round(scale, at.qx, at.qy, look[0], look[1], look[2], look[3], look[4], look[5]);
    });
    if (!sp) return false;
    quad(at.x, at.y, sp, 0, e.tint || WHITE);
    return true;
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
    quadRect(x, y, sp[o + 2], sp[o + 3], sp[o], sp[o + 1], c);
  }

  // quadClipped is quad cut to the device pixel rectangle clip, as an SVG
  // cuts its drawing to its own box.
  function quadClipped(x, y, sp, o, c, clip) {
    var l = Math.max(x, clip.l), t = Math.max(y, clip.t);
    var r = Math.min(x + sp[o + 2], clip.r), b = Math.min(y + sp[o + 3], clip.b);
    if (r > l && b > t) quadRect(l, t, r - l, b - t, sp[o] + l - x, sp[o + 1] + t - y, c);
  }

  // quadRect adds the w by h rectangle of the sheet at u, v with its top
  // left at x, y, tinted c, from the legends' texture where kind is
  // QUAD_LEGEND.
  function quadRect(x, y, w, h, u, v, c, kind) {
    room();
    var xs = [x, x + w, x, x + w, x, x + w], ys = [y, y, y + h, y, y + h, y + h];
    var us = [u, u + w, u, u + w, u, u + w], vs = [v, v, v + h, v, v + h, v + h];
    for (var i = 0; i < 6; i++) {
      var f = nverts * FLOATS;
      vf[f] = xs[i]; vf[f + 1] = ys[i]; vf[f + 2] = us[i]; vf[f + 3] = vs[i];
      var bi = f * 4 + 16;
      vb[bi] = c[0]; vb[bi + 1] = c[1]; vb[bi + 2] = c[2]; vb[bi + 3] = c[3];
      vf[f + 10] = 0; vf[f + 11] = kind || QUAD_SPRITE;
      nverts++;
    }
  }
  var WHITE = [255, 255, 255, 255];

  // room grows the vertex buffer to hold another quad.
  function room() {
    if ((nverts + 6) * STRIDE <= verts.byteLength) return;
    var grown = new ArrayBuffer(verts.byteLength * 2);
    new Uint8Array(grown).set(vb);
    verts = grown; vf = new Float32Array(verts); vb = new Uint8Array(verts);
  }

  // quadPointer adds a pointer centered at x, y and turned rad clockwise
  // from straight up, its lengths in device pixels: the bar length out,
  // half wide and colored bar, and a glow glow wide colored halo.
  function quadPointer(x, y, rad, length, half, glow, bar, halo) {
    room();
    var s = length + glow + 1, cs = Math.cos(rad), sn = Math.sin(rad);
    var cx = [-s, s, -s, s, -s, s], cy = [-s, -s, s, -s, s, s];
    for (var i = 0; i < 6; i++) {
      var f = nverts * FLOATS;
      vf[f] = x + cx[i] * cs - cy[i] * sn; vf[f + 1] = y + cx[i] * sn + cy[i] * cs;
      vf[f + 2] = 0; vf[f + 3] = 0;
      var bi = f * 4 + 16;
      vb[bi] = bar[0]; vb[bi + 1] = bar[1]; vb[bi + 2] = bar[2]; vb[bi + 3] = bar[3];
      vb[bi + 4] = halo[0]; vb[bi + 5] = halo[1]; vb[bi + 6] = halo[2]; vb[bi + 7] = halo[3];
      vf[f + 6] = cx[i]; vf[f + 7] = -cy[i]; vf[f + 8] = half; vf[f + 9] = glow; vf[f + 10] = length;
      vf[f + 11] = QUAD_SPRITE;
      nverts++;
    }
  }

  // quadBar adds a bar turned about the pivot x, y by the angle whose
  // cosine and sine are cs and sn, clockwise from straight up. Its middle
  // is u across and v out from the pivot, it is 2 hu wide and 2 hv long
  // with corners of radius r, all in device pixels, and colored c.
  function quadBar(x, y, cs, sn, u, v, hu, hv, r, c) {
    room();
    var pu = hu + 1, pv = hv + 1;
    var lu = [-pu, pu, -pu, pu, -pu, pu], lv = [pv, pv, -pv, pv, -pv, -pv];
    for (var i = 0; i < 6; i++) {
      var f = nverts * FLOATS, a = u + lu[i], b = v + lv[i];
      vf[f] = x + a * cs + b * sn; vf[f + 1] = y + a * sn - b * cs;
      vf[f + 2] = 0; vf[f + 3] = 0;
      var bi = f * 4 + 16;
      vb[bi] = c[0]; vb[bi + 1] = c[1]; vb[bi + 2] = c[2]; vb[bi + 3] = c[3];
      vb[bi + 4] = vb[bi + 5] = vb[bi + 6] = vb[bi + 7] = 0;
      vf[f + 6] = lu[i]; vf[f + 7] = lv[i]; vf[f + 8] = hu; vf[f + 9] = hv; vf[f + 10] = r;
      vf[f + 11] = QUAD_BAR;
      nverts++;
    }
  }

  // legendsPlace sizes the legends' texture for the knobs that have one:
  // a square cell each, wide enough for its legend at any angle.
  function legendsPlace() {
    var n = 0, cell = 0, dpr = win.devicePixelRatio || 1;
    for (var i = 0; i < turns.length; i++) {
      var e = turns[i], g = e.legend;
      if (!g) continue;
      e.slot = n++;
      var reach = Math.hypot(Math.max(g.w, g.size), Math.max(g.h, g.size)) / 2;
      cell = Math.max(cell, 2 * Math.ceil(reach * e.scale * dpr + 2));
    }
    legendCell = cell;
    legendCols = cell ? Math.max(1, Math.floor(2048 / cell)) : 1;
    legendW = n ? Math.min(n, legendCols) * cell : 1;
    legendH = n ? Math.ceil(n / legendCols) * cell : 1;
    legendKeys = [];
  }

  // legendQuad draws a mini knob's legend, which turns with its pointer
  // about the pivot x, y. The browser's own text is drawn turned into the
  // knob's cell, again only when the angle or the pixel phase changes, so
  // it is copied to the screen pixel for pixel and never resampled.
  function legendQuad(e, x, y, cs, sn, scale) {
    var g = e.legend, cell = legendCell;
    var cx = x + (g.u * cs + g.v * sn) * scale, cy = y + (g.u * sn - g.v * cs) * scale;
    var bx = Math.floor(cx), by = Math.floor(cy);
    var fx = Math.round((cx - bx) * 64) / 64, fy = Math.round((cy - by) * 64) / 64;
    var sx = (e.slot % legendCols) * cell, sy = Math.floor(e.slot / legendCols) * cell;
    var key = g.text + "|" + g.font + "|" + g.color + "|" + e.angle.toFixed(5) + "|" + fx + "|" + fy + "|" + scale.toFixed(4);
    if (legendKeys[e.slot] !== key) {
      legendKeys[e.slot] = key;
      if (!legendPaper) legendPaper = doc.createElement("canvas");
      if (legendPaper.width !== cell) { legendPaper.width = cell; legendPaper.height = cell; }
      var c = legendPaper.getContext("2d");
      c.setTransform(1, 0, 0, 1, 0, 0);
      c.clearRect(0, 0, cell, cell);
      c.setTransform(scale * cs, scale * sn, -scale * sn, scale * cs, cell / 2 + fx, cell / 2 + fy);
      c.font = g.font; c.fillStyle = g.color; c.textAlign = "left"; c.textBaseline = "alphabetic";
      // The line box's baseline: half the leading, then the ascent.
      var m = c.measureText(g.text);
      var base = (g.lineHeight - m.fontBoundingBoxAscent - m.fontBoundingBoxDescent) / 2 + m.fontBoundingBoxAscent;
      c.fillText(g.text, -g.w / 2, -g.h / 2 + base);
      gl.activeTexture(gl.TEXTURE1);
      gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true);
      gl.texSubImage2D(gl.TEXTURE_2D, 0, sx, sy, gl.RGBA, gl.UNSIGNED_BYTE, legendPaper);
      gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false);
      gl.activeTexture(gl.TEXTURE0);
    }
    quadRect(bx - cell / 2, by - cell / 2, cell, cell, sx, sy, e.tint, QUAD_LEGEND);
  }

  // legendsMake gives the legends' texture the size legendsPlace asked
  // for, blank, before the first legend is drawn into it.
  function legendsMake() {
    var size = legendW + "x" + legendH;
    if (legendsMade === size) return;
    legendsMade = size;
    legendKeys = [];
    gl.activeTexture(gl.TEXTURE1);
    gl.bindTexture(gl.TEXTURE_2D, legendTex);
    gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, legendW, legendH, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
    gl.activeTexture(gl.TEXTURE0);
    gl.uniform2f(uLegends, legendW, legendH);
  }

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
    // A scene has the panel out of sight (scenerack_js.go), which asks when it
    // comes.
    if (doc.body.classList.contains("rack-still")) {
      if (!canvas) makeCanvas(); // the slow part, before anything plays
      return;
    }
    if (failed || lost) return;
    if (layoutDirty) { layoutDirty = false; measure(); }
    if (!box || !gl) return;
    if (extentDirty) extentMeasure();
    if (!allStateDirty && stateDirty.size === 0) return;
    place();
    var dpr = view.dpr;
    if (allStateDirty) {
      // A scroll redraws everything without a measure, and takes the turns
      // owed in stateDirty with it, so every pointer is read again here.
      for (var i = 0; i < entries.length; i++) readState(entries[i]);
      for (var m = 0; m < turns.length; m++) turnAngle(turns[m]);
    } else {
      stateDirty.forEach(function (t) {
        var e = byDial.get(t) || byKnob.get(t);
        if (e) readState(e);
        else if ((e = byTurn.get(t)) && t === e.ptr) turnAngle(e);
      });
    }
    allStateDirty = false; stateDirty.clear();
    if (restyled.size) showsRestyle();
    var scale0 = entries.length ? entries[0].scale * dpr : 0;
    if (Math.abs(scale0 - sheetScale) > 1e-4) {
      sheet.reset(); sprites.clear(); looks.clear(); sheetScale = scale0; sheetDirty = true;
    }
    nverts = 0;
    legendsMake();
    var x0 = view.left, y0 = view.top, vw = view.w, vh = view.h;
    if (shows.length) {
      var b = box.getBoundingClientRect(), cr = canvas.getBoundingClientRect();
      var at = {ox: b.left + box.clientLeft - box.scrollLeft, oy: b.top + box.clientTop - box.scrollTop,
        cx: Math.round(cr.left * dpr), cy: Math.round(cr.top * dpr)};
      for (var s = 0; s < shows.length && !failed; s++) showQuads(shows[s], dpr, x0, y0, vw, vh, at);
    }
    if (failed) return;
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
    for (var m = 0; m < turns.length && !failed; m++) {
      var t = turns[m], tr = t.w * t.scale;
      if (t.dom || t.x + tr < x0 || t.x - tr > x0 + vw || t.y + tr < y0 || t.y - tr > y0 + vh) continue;
      turnQuads(t, x0, y0, dpr);
    }
    if (failed) return;
    if (viewW !== canvas.width || viewH !== canvas.height) {
      viewW = canvas.width; viewH = canvas.height;
      gl.viewport(0, 0, viewW, viewH);
      gl.uniform2f(uView, viewW, viewH);
    }
    gl.clear(gl.COLOR_BUFFER_BIT);
    if (sheetDirty) {
      var px = sheet.pixels();
      stats.sheetHeight = px.height;
      if (px.height > gl.getParameter(gl.MAX_TEXTURE_SIZE)) { failed = true; detach(); return; }
      gl.bindTexture(gl.TEXTURE_2D, tex);
      gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, false);
      gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, px.width, px.height, 0, gl.RGBA, gl.UNSIGNED_BYTE, px.pixels);
      gl.uniform2f(uSheet, px.width, px.height);
      sheetDirty = false;
      stats.sheetUploads++;
    }
    gl.bufferData(gl.ARRAY_BUFFER, new Uint8Array(verts, 0, nverts * STRIDE), gl.STREAM_DRAW);
    gl.drawArrays(gl.TRIANGLES, 0, nverts);
    stats.draws++;
  }

  win.addEventListener("resize", function () { layoutDirty = true; ask(); });
  // A legend drawn before its font loaded is drawn again in it.
  if (doc.fonts) doc.fonts.addEventListener("loadingdone", function () { legendKeys = []; layoutDirty = true; ask(); });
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
    for (var m = 0; m < turns.length; m++) {
      var t = turns[m];
      if (!t.knob.isConnected) return "a knob gone";
      var tr = t.knob.getBoundingClientRect();
      if (Math.abs(tr.left + tr.width / 2 - ox - t.x) > 0.01 || Math.abs(tr.top + tr.height / 2 - oy - t.y) > 0.01) return "a knob moved";
    }
    for (var j = 0; j < shows.length; j++) {
      var d = shows[j];
      if (!d.svg.isConnected) return "a display gone";
      var q = d.svg.getBoundingClientRect();
      if (Math.abs(q.left - ox - d.clip.l) > 0.01 || Math.abs(q.top - oy - d.clip.t) > 0.01 || Math.abs(q.right - ox - d.clip.r) > 0.01) return "a display moved";
    }
    return "";
  }
  win.setInterval(function () {
    var why = moved();
    if (why) { stats.layoutCause = why; layoutDirty = true; ask(); }
  }, 1000);
  ask();
  return {stats: stats, text: text, redraw: function () { layoutDirty = true; ask(); }};
})`

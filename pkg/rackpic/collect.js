// The rack's panel as a picture, for a front end that is not a browser.
//
// Evaluated in the page; defines window.__rackpic and nothing else. See
// rackpic.go for what the picture is and why it is taken this way.
(function () {
  // The version is the script's own hash, put in by rackpic.go: a page that
  // has an older one drops it, observer and all.
  var V = "__RACKPIC_VERSION__";
  if (window.__rackpic) {
    if (window.__rackpic.v === V) return;
    if (window.__rackpic.obs) window.__rackpic.obs.disconnect();
    if (window.__rackpic.later && window.__rackpic.later.worker) window.__rackpic.later.worker.terminate();
  }

  var R = {
    v: V,
    gen: 0,
    els: [],              // every element of the frame, by index, at this gen
    rects: [],            // their boxes, in frame pixels, for hit tests
    inputs: [],           // indexes of the inputs and selects, read every time
    texts: [],            // the text last sent for each of those
    places: [],           // where in the order those put in later are painted
    at: new WeakMap(),    // element -> index
    dirty: new Set(),     // elements whose look changed since the last read
    rescan: new Set(),    // elements whose children changed
    full: true,           // the next read starts again
    frame: null,
    key: "",              // size and scale of the frame at the last full read
    settle: false         // the next read looks at where every part is
  };
  window.__rackpic = R;

  // PAINT is a collector for the page's own canvas (PaintScript), which leaves
  // out what is not drawn: titles, the controls' places, the frame's fit.
  var PAINT = "__RACKPIC_USE__" === "paint";
  R.stale = function () { return R.full || R.dirty.size > 0 || R.rescan.size > 0; };
  // WATCHED are the attributes a part's look follows: those the panel's
  // stylesheet asks for (TestCollectorWatchesTheStylesheet), and what it says.
  var WATCHED = ["data-bank-spot", "data-cursor", "aria-selected", "class", "style", "hidden", "disabled", "placeholder", "type", "aria-label", "data-lit", "data-under",
    "data-mode", "data-param", "data-bay", "data-section", "data-doc"];

  function frameEl() { return document.querySelector(".rack-frame"); }
  // kscale is the screen's pixels per picture pixel: the interface scale,
  // times any transform the frame is drawn under from OUTSIDE it — a terminal
  // laying the real panel over its cells scales it so, and the picture must
  // not change with it. The frame's own transform (frameFit's, fitting it to
  // its window) is part of the picture: the page look's scale is the page as
  // it is shown. layoutKey is the frame's size and both of its own scales.
  function cssScale() {
    return parseFloat(getComputedStyle(document.documentElement).getPropertyValue("--kscale")) || 1;
  }
  // turned reports whether e is drawn rotated by its own transform.
  function turned(e) {
    var m = /^matrix\(([-\d.e]+), ([-\d.e]+)/.exec(getComputedStyle(e).transform || "");
    return !!m && Math.abs(parseFloat(m[2])) > 1e-6;
  }
  function ownScale(f) {
    if (PAINT) return 1;
    var m = /^matrix\(([-\d.e]+)/.exec(getComputedStyle(f).transform || "");
    return m ? parseFloat(m[1]) || 1 : 1;
  }
  function kscale(f) {
    var k = cssScale();
    f = f || R.frame || frameEl();
    if (f && f.offsetWidth) {
      var w = f.getBoundingClientRect().width;
      if (w > 0) k *= w / (f.offsetWidth * ownScale(f));
    }
    return k;
  }
  // styleAbove is what the page sets on the panel round the frame for all in it:
  // the knobs' and the LEDs' looks, as classes and custom properties.
  function styleAbove(f) {
    var p = PAINT && f.closest("#controls-panel,.cp-ctx");
    if (!p) return "";
    var key = " " + p.className.replace(/\bdk-\w+/g, "");
    for (var i = 0; i < p.style.length; i++) if (p.style[i].indexOf("--") === 0) key += " " + p.style[i] + p.style.getPropertyValue(p.style[i]);
    return key;
  }
  function layoutKey(f) {
    return f.offsetWidth + "x" + f.offsetHeight + "@" + cssScale() + "/" + ownScale(f) + (unpowered() ? " off" : "") + styleAbove(f) +
      (PAINT ? f.style.getPropertyValue("--open-w") + " " + f.style.getPropertyValue("--ear-w") : "");
  }
  // unpowered reports whether the rack is without power (the page's
  // rackpower_js.go): every item is read again as that changes.
  function unpowered() { return document.body.classList.contains("rack-unpowered"); }

  // A CSS color as 0xRRGGBB, or -1 for none (absent, or all but transparent).
  // A color with some transparency is mixed with the ground of a module at its alpha,
  // which is what nearly all of them are drawn over.
  function rgb(s) {
    var m = /rgba?\(([^)]+)\)/.exec(s || "");
    if (!m) return -1;
    var p = m[1].split(",").map(Number);
    var a = p.length === 4 ? p[3] : 1;
    if (a < 0.1) return -1;
    var over = function (at, ground) { return Math.round(p[at] * a + ground * (1 - a)); };
    return over(0, 13) << 16 | over(1, 16) << 8 | over(2, 19);
  }
  // The fill of a gradient: its second stop, which for the panel's knob
  // bodies (a highlight, the body, a shadow) is the body.
  function gradient(s) {
    var m = (s || "").match(/rgba?\([^)]+\)/g);
    if (!m) return -1;
    return rgb(m[Math.min(1, m.length - 1)]);
  }

  // conicStops reads a conic-gradient(from Fdeg, c1 [d1deg], c2 ...) as
  // [F, c1, d1, c2, d2, ...]: colors as rgb gives them, -1 for clear, and
  // each stop's degrees, filled in evenly where the page left them out.
  function conicStops(img) {
    var body = img.slice(img.indexOf("conic-gradient(") + 15);
    var from = /^from ([-\d.]+)deg/.exec(body);
    var re = /(rgba?\([^)]+\))((?: [-\d.]+deg)*)/g, st = [], m;
    while ((m = re.exec(body))) {
      var ds = (m[2].match(/[-\d.]+/g) || []).map(Number);
      if (!ds.length) ds = [NaN];
      for (var j = 0; j < ds.length; j++) st.push([rgb(m[1]), ds[j]]);
    }
    if (st.length < 2) return null;
    if (isNaN(st[0][1])) st[0][1] = 0;
    if (isNaN(st[st.length - 1][1])) st[st.length - 1][1] = 360;
    for (var i = 1; i < st.length; i++) {
      if (!isNaN(st[i][1])) continue;
      var k = i; while (isNaN(st[k][1])) k++;
      for (var q = i; q < k; q++) st[q][1] = st[i - 1][1] + (st[k][1] - st[i - 1][1]) * (q - i + 1) / (k - i + 1);
    }
    var out = [from ? parseFloat(from[1]) : 0];
    for (var n = 0; n < st.length; n++) out.push(st[n][0], round1(st[n][1]));
    return out;
  }

  // conicTicks reads each repeating-conic-gradient(c 0deg, c Wdeg, transparent
  // Wdeg, transparent Pdeg) as [period P, width W, color].
  function conicTicks(img) {
    var out = [], parts = img.split("repeating-conic-gradient(").slice(1);
    for (var i = 0; i < parts.length; i++) {
      var c = /^(rgba?\([^)]+\)) ([\d.]+)deg/.exec(parts[i]);
      var ds = (parts[i].match(/([\d.]+)deg/g) || []).slice(0, 4);
      if (!c || ds.length < 4) continue;
      var col = rgb(c[1]), width = parseFloat(ds[1]), period = parseFloat(ds[3]);
      if (col >= 0 && period > 0) out.push([period, width, col]);
    }
    return out;
  }

  function box(e, fr, k) {
    var r = e.getBoundingClientRect();
    return [(r.left - fr.left) / k, (r.top - fr.top) / k, r.width / k, r.height / k];
  }
  function round1(v) { return Math.round(v * 10) / 10; }
  function round2(v) { return Math.round(v * 100) / 100; }
  // shadowsOf splits a computed box-shadow into its shadows.
  function shadowsOf(s) { return !s || s === "none" ? [] : s.split(/,(?![^(]*\))/); }

  // textOf is what an element shows as text of its own: an input's value, a
  // select's choice, or the text directly inside it (not its children's).
  function textOf(e) {
    var tag = e.tagName;
    if (tag === "INPUT") {
      var ty = e.type;
      return ty === "checkbox" || ty === "radio" || ty === "range" || ty === "hidden" || ty === "color" ? "" : e.value;
    }
    if (tag === "SELECT") {
      var o = e.selectedOptions && e.selectedOptions[0];
      return o ? o.textContent : "";
    }
    if (tag === "OPTION" || tag === "path" || tag === "svg" || tag === "STYLE" || tag === "SCRIPT") return "";
    var t = "";
    for (var n = e.firstChild; n; n = n.nextSibling) if (n.nodeType === 3) t += n.data;
    return t.trim();
  }

  // hintOf is what an empty field says in its own place.
  function hintOf(e) { return e.tagName === "INPUT" && !e.value ? e.placeholder || "" : ""; }

  // screenUnseen is whether e is a picture laid over the Video monitor's screen,
  // which the screen's own item stands for (attractor panelcanvas.js).
  function screenUnseen(e) { return PAINT && e.classList.contains("video-pattern"); }

  // svgPart is whether e is inside a drawing, whose shapes no item is made of.
  function svgPart(e) { return !!e.ownerSVGElement && e.tagName !== "text"; }

  // readingOf is what a field stands at, which no mutation tells of.
  function readingOf(e) {
    if (PAINT && e.type === "checkbox") return String(e.checked);
    return PAINT && e.type === "color" ? e.value : textOf(e);
  }

  // fadeOf is how opaque e is drawn in the frame, whatever fades the frame.
  // Each element's is worked out once a read, as its parts ask for it again.
  function fadeOf(e) {
    if (!e || e === R.frame) return 1;
    var a = R.fades.get(e);
    if (a === undefined) {
      a = parseFloat(getComputedStyle(e).opacity) * fadeOf(e.parentElement);
      R.fades.set(e, a);
    }
    return a;
  }

  // turnOf is how far e is drawn turned in the frame, in degrees clockwise: by
  // its own transform and by those of what it stands in.
  function turnOf(e) {
    if (!e || e === R.frame) return 0;
    var a = R.turns.get(e);
    if (a === undefined) {
      var m = /^matrix\(([-\d.e]+), ([-\d.e]+)/.exec(getComputedStyle(e).transform);
      a = (m ? Math.atan2(parseFloat(m[2]), parseFloat(m[1])) * 180 / Math.PI : 0) + turnOf(e.parentElement);
      R.turns.set(e, a);
    }
    return a;
  }

  // wordStart is where the words of text node n start across the picture.
  function wordStart(n, fr, k) {
    var range = document.createRange();
    range.selectNodeContents(n);
    return (range.getBoundingClientRect().left - fr.left) / k;
  }

  // over is color a of 1 on color b.
  function over(color, a, b) {
    var mix = function (shift) { return Math.round(((color >> shift) & 255) * a + ((b >> shift) & 255) * (1 - a)) << shift; };
    return mix(16) | mix(8) | mix(0);
  }

  // inlaysOf is what the stylesheet lays in e by ::before and ::after, u of the
  // picture's pixels to one of e's: a transport key's shape, a meter's segments.
  function inlaysOf(e, cs, u) {
    var out = [], w = e.offsetWidth, h = e.offsetHeight;
    var put = function (x, y, iw, ih, round, color) { out.push(round2(x * u), round2(y * u), round2(iw * u), round2(ih * u), round, color); };
    if (e.classList.contains("recbtn")) {
      var a = getComputedStyle(e, "::after"), c = rgb(a.backgroundColor), aw = parseFloat(a.width), ah = parseFloat(a.height);
      if (c >= 0 && aw > 0 && ah > 0) put((w - aw) / 2, (h - ah) / 2, aw, ah, a.borderRadius.indexOf("50%") >= 0 ? 1 : 0, c);
    }
    if (e.classList.contains("lad-bar")) {
      var bw = e.clientWidth - 4, bh = e.clientHeight - 4, ground = rgb(cs.backgroundColor);
      for (var i = 0; bh > 40 && i < 20; i++) {
        var lit = i < 14 ? 0x37d457 : i < 18 ? 0xf0b429 : 0xff3b2f;
        put(e.clientLeft + 2, e.clientTop + 2 + bh * (1 - (i + 1) / 20) + 2, bw, bh / 20 - 2, 0, over(lit, 0.12, ground));
      }
    }
    // A border at a side and not on top, as a key's, which no item has.
    if (cs.borderTopStyle === "none") {
      var line = function (name) {
        var wide = parseFloat(cs["border" + name + "Width"]), color = rgb(cs["border" + name + "Color"]);
        return wide >= 1 && color >= 0 && cs["border" + name + "Style"] !== "none" ? [wide, color] : null;
      };
      var left = line("Left"), right = line("Right"), foot = left && right && line("Bottom");
      if (left) put(0, 0, left[0], h, 0, left[1]);
      if (right) put(w - right[0], 0, right[0], h, 0, right[1]);
      if (foot) put(0, h - foot[0], w, foot[0], 0, foot[1]);
    }
    return out;
  }

  // pressShade is a push-button's shaded cap as the two colors of a shade down it.
  function pressShade(img) {
    var c = img.indexOf("radial-gradient") === 0 && img.match(/rgba?\([^)]+\)/g);
    return c && c.length > 2 ? [over(rgb(c[0]), 0.6, rgb(c[1])), over(rgb(c[1]), 0.7, rgb(c[2]))] : null;
  }

  // item is what one element contributes to the picture, or null.
  function item(e, fr, k) {
    // The page's own controls, as the TinyGo switch: no other front end has them.
    if (!PAINT && e.closest && e.closest("[data-page-only]")) return null;
    if (PAINT && (svgPart(e) || screenUnseen(e))) return null;
    var b = box(e, fr, k);
    if (b[2] < 0.5 || b[3] < 0.5) return null;
    var cs = getComputedStyle(e);
    // The Video monitor put dark is a dark screen, not a hole in the panel.
    var dark = PAINT && e.tagName === "CANVAS" && !!e.closest(".monitor-off");
    if (cs.visibility === "hidden" && !dark || cs.display === "none" || (e !== R.frame && parseFloat(cs.opacity) === 0)) return null;
    var it = { x: round1(b[0]), y: round1(b[1]), w: round1(b[2]), h: round1(b[3]) };
    // How faded the page draws it: its own opacity and its parents' in the frame.
    var op = fadeOf(e);
    if (PAINT && op < 0.01) return null;
    if (op < 0.99) it.op = Math.round(op * 100) / 100;
    var any = false;

    var bg = rgb(cs.backgroundColor);
    var img = cs.backgroundImage, mask = cs.maskImage || cs.webkitMaskImage || "none";
    if (img.indexOf("conic-gradient") >= 0) {
      // Tick marks: a repeating conic gradient, a thin colored wedge every
      // so many degrees, masked to a ring. Sent as what they are.
      var ticks = conicTicks(img);
      if (ticks.length) {
        it.k = ticks;
        var mi = /rgba?\(0, 0, 0, 0\) ([\d.]+)%/.exec(mask);
        it.ki = mi ? round1(parseFloat(mi[1]) / 100) : 0.7;
        // The ring they are masked to, its edges halfway along each ramp.
        var tr = /rgba\(0, 0, 0, 0\) ([\d.]+)%, rgb\(0, 0, 0\) ([\d.]+)%, rgb\(0, 0, 0\) ([\d.]+)%, rgba\(0, 0, 0, 0\) ([\d.]+)%/.exec(mask);
        if (tr) {
          it.ri = Math.round((parseFloat(tr[1]) + parseFloat(tr[2])) * 5) / 1000;
          it.ro = Math.round((parseFloat(tr[3]) + parseFloat(tr[4])) * 5) / 1000;
        }
        any = true;
      }
      // A color dial: a whole conic gradient masked to a ring (panel.css
      // .ck-hue, .ck-level), sent as its stops and the ring's radii.
      var cg = !ticks.length && img.indexOf("repeating") < 0 ? conicStops(img) : null;
      var mr = /rgba\(0, 0, 0, 0\) ([\d.]+)%, rgb\(0, 0, 0\) ([\d.]+)%, rgb\(0, 0, 0\) ([\d.]+)%/.exec(mask);
      if (cg && mr) {
        it.cg = cg;
        it.ri = round1(parseFloat(mr[2])) / 100;
        it.ro = round1(parseFloat(mr[3])) / 100;
        any = true;
      }
    } else if (bg < 0 && img.indexOf("gradient") >= 0 && (mask === "none" || e.classList.contains("knob-ptr"))) {
      bg = gradient(img);
    }
    if (bg >= 0) { it.b = bg; any = true; }
    // One too clear to stand for what is under it is laid over that.
    var veil = bg < 0 && /^rgba\((\d+), (\d+), (\d+), ([\d.]+)\)$/.exec(cs.backgroundColor);
    if (veil && +veil[4] > 0) { it.vl = [veil[1] << 16 | veil[2] << 8 | +veil[3], +veil[4]]; any = true; }
    if (cs.borderRadius.indexOf("50%") >= 0 || parseFloat(cs.borderRadius) >= Math.min(b[2], b[3]) * k / 2) it.r = 1;
    if (parseFloat(cs.borderTopWidth) >= 1 && cs.borderTopStyle !== "none") {
      var bo = rgb(cs.borderTopColor);
      if (bo >= 0 && bo !== bg) { it.o = bo; any = true; }
    }
    // The rest of a box's look, in the picture's pixels (u of them a CSS
    // pixel of the element): a background shaded top to bottom, rounded
    // corners, a rule along the bottom only, and a lit top edge inside.
    // A narrow or turned element measures its scale badly (offsetWidth is
    // whole pixels, a turn widens the box): its nearest wide upright parent's.
    var ue = e;
    while (ue.parentElement && (ue.offsetWidth < 20 || turned(ue))) ue = ue.parentElement;
    var u = ue.offsetWidth ? ue.getBoundingClientRect().width / k / ue.offsetWidth : 1 / cssScale();
    var lg = /^linear-gradient\((rgba?\([^)]+\)), (rgba?\([^)]+\))\)$/.exec(img);
    if (lg && rgb(lg[1]) >= 0 && rgb(lg[2]) >= 0) { it.g = [rgb(lg[1]), rgb(lg[2])]; any = true; }
    var cap = /pushbtn|recbtn/.test(e.className) ? pressShade(img) : null;
    if (cap) { it.g = cap; any = true; }
    var rad = parseFloat(cs.borderTopLeftRadius);
    if (!it.r && rad >= 1) it.rr = round1(rad * u);
    if (parseFloat(cs.borderBottomWidth) >= 1 && cs.borderBottomStyle !== "none" && !(parseFloat(cs.borderTopWidth) >= 1)) {
      var ob = rgb(cs.borderBottomColor);
      if (ob >= 0) { it.ob = ob; any = true; }
    }
    var hi = /(rgba?\([^)]+\)) 0px 1px 0px 0px inset/.exec(cs.boxShadow || "");
    if (hi && rgb(hi[1]) >= 0) { it.hi = rgb(hi[1]); any = true; }
    // A disc's glow round it and its rim inside (a ring's LED lit and dark):
    // box-shadow 0 0 B and inset 0 0 0 S.
    if (it.r) {
      var shs = shadowsOf(cs.boxShadow);
      for (var si = 0; si < shs.length; si++) {
        var sg = /^\s*(rgba?\([^)]+\)) 0px 0px ([\d.]+)px(?: 0px)?\s*$/.exec(shs[si]);
        var ir = /^\s*(rgba?\([^)]+\)) 0px 0px 0px ([\d.]+)px inset\s*$/.exec(shs[si]);
        if (sg && parseFloat(sg[2]) > 0 && rgb(sg[1]) >= 0) { it.sg = rgb(sg[1]); it.sb = round2(parseFloat(sg[2]) * u); any = true; }
        if (ir && rgb(ir[1]) >= 0) { it.ir = rgb(ir[1]); it.iw = round2(parseFloat(ir[2]) * u); any = true; }
      }
    }
    // Rules across a box (panel.css .punit-grid): a repeating gradient to
    // the right, sent as its period and its colored bands from the box's
    // left edge, the padding box being where it starts.
    var rl = /^repeating-linear-gradient\(to right, (.*)\)$/.exec(img);
    if (rl) {
      var stops = rl[1].split(/,(?![^(]*\))/), pos = [], st = [];
      for (var q2 = 0; q2 < stops.length; q2++) {
        var sm = /^\s*(rgba?\([^)]+\)) ([\d.]+)px\s*$/.exec(stops[q2]);
        if (!sm) { pos = null; break; }
        pos.push([rgb(sm[1]), parseFloat(sm[2])]);
      }
      if (pos && pos.length > 1) {
        var bl = parseFloat(cs.borderLeftWidth) || 0;
        st.push(round2(pos[pos.length - 1][1] * u));
        for (var q3 = 0; q3 + 1 < pos.length; q3++) {
          if (pos[q3][0] >= 0 && pos[q3][0] === pos[q3 + 1][0] && pos[q3 + 1][1] > pos[q3][1]) {
            st.push(round2((bl + pos[q3][1]) * u), round2((bl + pos[q3 + 1][1]) * u), pos[q3][0]);
          }
        }
        if (st.length > 1 && st[0] > 0) { it.st = st; any = true; }
      }
    }

    if (PAINT) {
      if (cs.outlineStyle !== "none" && cs.outlineStyle !== "auto" && parseFloat(cs.outlineWidth) > 0 && rgb(cs.outlineColor) >= 0) {
        it.ol = rgb(cs.outlineColor);
        any = true;
      }
      var inlays = inlaysOf(e, cs, u);
      if (inlays.length) { it.in = inlays; any = true; }
    }

    var t = textOf(e);
    // The sound key's wave is its ::after's, a letter no face here has.
    var wave = PAINT && e.classList.contains("recbtn-wav");
    if (wave) t = "~";
    var hint = t ? "" : hintOf(e);
    if (hint) t = hint;
    // DSEG7, the LED displays' face, spells an unlit digit "!".
    if (t && cs.fontFamily.indexOf("DSEG") >= 0) t = t.replace(/!/g, " ");
    var dmdInk = -1;
    if (e.classList.contains("dmdwin")) {
      // A dot-matrix display draws its words in SVG dots; what it says is on
      // the SVG for screen readers, and its color is its lit dots'.
      var svg = e.querySelector("svg");
      t = svg ? svg.getAttribute("aria-label") || "" : "";
      // A marquee's label is the whole of what scrolls through it; the
      // display shows data-chars of it.
      var nch = parseInt(e.getAttribute("data-chars"), 10);
      if (nch > 0 && t.length > nch) t = t.slice(0, nch);
      t = t.replace(/\u00a0/g, " ").replace(/\s+$/, "");
      var on = e.querySelector(".dmd-on");
      if (on) dmdInk = rgb(getComputedStyle(on).fill);
      // The lit dots' glow (panel.css .dmd-on drop-shadow).
      var dsh = on && /drop-shadow\((rgba?\([^)]+\))/.exec(getComputedStyle(on).filter || "");
      if (dsh && rgb(dsh[1]) >= 0) it.tg = rgb(dsh[1]);
      var off = e.querySelector(".dmd-off");
      if (dmdInk < 0 && off) dmdInk = rgb(getComputedStyle(off).fill);
      // A dormant cell's display dims its lit dots to nothing (panel.css
      // .dormant .dmd .dmd-on): it shows no words.
      if (on && parseFloat(getComputedStyle(on).opacity) < 0.5) t = "";
      if (e.classList.contains("dmdv")) it.v = 1;
      // The display's size: its dots' pitch in the picture's pixels, and
      // how many characters it holds.
      if (svg) {
        var sb = svg.getBoundingClientRect();
        var dp = it.v ? sb.width / k / 5 : sb.height / k / 7;
        if (dp > 0) it.dp = Math.round(dp * 100) / 100;
        it.dn = nch > 0 ? nch : t.length;
      }
    }
    if (t) {
      // As the page prints it: a module's name is in capitals by its style.
      // A dot-matrix display draws its own dots, which no text-transform reaches.
      var tt = e.classList.contains("dmdwin") ? "none" : cs.textTransform;
      if (tt === "uppercase") t = t.toUpperCase();
      else if (tt === "lowercase") t = t.toLowerCase();
      var fg = dmdInk >= 0 ? dmdInk : rgb(wave ? getComputedStyle(e, "::after").color : hint ? getComputedStyle(e, "::placeholder").color : cs.color);
      if (fg >= 0) {
        it.t = t.slice(0, 40);
        it.f = fg;
        // A cell's label is written down it, upright (panel.css .plabel).
        if (/^vertical/.test(cs.writingMode) && cs.textOrientation === "upright") {
          it.v = 1;
          var letters = document.createRange();
          letters.selectNodeContents(e);
          it.lp = round2(letters.getBoundingClientRect().height / k / Array.from(t).length);
        }
        if (cs.textAlign === "right" || cs.textAlign === "end") it.al = "r";
        else if (cs.textAlign === "center") it.al = "c";
        // A left-aligned text sits in by its padding (a module's name, 8px).
        var pl = parseFloat(cs.paddingLeft);
        if (!it.al && !it.v && pl >= 1) it.pl = round1(pl * u);
        // A word before parts of its own is where the page sets it, not after them.
        var first = PAINT && !it.v && e.firstElementChild && e.firstChild.nodeType === 3 && e.firstChild.data.trim() ? wordStart(e.firstChild, fr, k) : null;
        if (first !== null) { it.al = "l"; it.pl = Math.max(0, round1(first - it.x)); }
        // A right-aligned one stops short by its padding and border (a
        // readout's 5px and 1px).
        var pr = parseFloat(cs.paddingRight) + (parseFloat(cs.borderRightWidth) || 0);
        if (it.al === "r" && pr >= 1) it.pr = round1(pr * u);
        // The face it is printed in, as a front end has them: the LEDs'
        // seven segments, the panel's Chakra Petch and B612 Mono, and the
        // dot-matrix displays' dots.
        var fam = cs.fontFamily;
        var ff = dmdInk >= 0 || e.classList.contains("dmdwin") ? "dmd" : /DSEG/.test(fam) ? "dseg" : /Chakra/.test(fam) ? "chakra" : /B612/.test(fam) ? "b612" : /^\s*monospace\s*$/.test(fam) ? "mono" : "";
        if (ff) it.ff = ff;
        it.fs = round1(parseFloat(cs.fontSize) * u);
        if (parseInt(cs.fontWeight, 10) >= 600) it.fw = 1;
        var ls = parseFloat(cs.letterSpacing);
        if (ls) it.ls = round1(ls * u);
        var tg = /(rgba?\([^)]+\)) 0px 0px ([\d.]+)px/.exec(cs.textShadow || "");
        if (tg && parseFloat(tg[2]) > 0 && rgb(tg[1]) >= 0) it.tg = rgb(tg[1]);
        var tk = parseFloat(cs.webkitTextStrokeWidth);
        if (tk > 0) it.tk = Math.round(tk * u * 100) / 100;
        // A letter on a knob's cap turns with its pointer (.knob-ptr>.knob-cap).
        // Any other text drawn turned, as a dial's degrees, says so too.
        var kp = e.closest && e.closest(".knob-ptr"), tn = turnOf(e);
        var ka = PAINT && kp ? parseFloat(kp.style.getPropertyValue("--a")) : NaN;
        if (kp || Math.abs(tn) > 0.05) it.tt = round1(isNaN(ka) ? tn : ka);
        // The box of a turned text is about its middle, as large as it is unturned.
        if (Math.abs(tn) > 0.05 && e.offsetWidth) {
          var ow = e.offsetWidth * u, oh = e.offsetHeight * u;
          it.x = round1(it.x + (it.w - ow) / 2); it.y = round1(it.y + (it.h - oh) / 2);
          it.w = round1(ow); it.h = round1(oh);
        }
        any = true;
      }
    }

    // A dot-matrix display that says nothing still shows its unlit dots.
    if (!it.t && it.dn > 0 && dmdInk >= 0) { it.ff = "dmd"; it.f = dmdInk; any = true; }

    // A wave round its selector's knob is a line, sent as the drawing has it.
    var wire = !PAINT && e.classList.contains("knob-dial-wave") && e.querySelector("path");
    if (wire) {
      var vb = wire.ownerSVGElement.viewBox.baseVal;
      it.pa = wire.getAttribute("d"); it.pb = [vb.width, vb.height, parseFloat(wire.getAttribute("stroke-width"))];
      it.f = rgb(cs.color); any = true;
    }

    // A canvas is a picture of its own: the item says where it is, and
    // R.canvases samples it at the size a front end asks for.
    if (e.tagName === "CANVAS") { it.cv = 1; any = true; }

    if (e.classList.contains("knob-ptr")) {
      var a = parseFloat(e.style.getPropertyValue("--a"));
      if (!isNaN(a)) { it.a = a; any = true; }
      // A mini knob's pointer is a dash near the rim (panel.css .miniknob
      // .knob-ptr::before): the knob's box, the dash's color, and where it runs
      // as fractions of the knob's radius.
      var mk = e.parentElement;
      if (mk && e.closest(".miniknob") && mk.offsetWidth > 0) {
        var pb4 = getComputedStyle(e, "::before"), mb = box(mk, fr, k), mr = mk.offsetWidth / 2;
        var plen = parseFloat(cs.height), bt = parseFloat(pb4.top), bh = parseFloat(pb4.height);
        it.x = round1(mb[0]); it.y = round1(mb[1]); it.w = round1(mb[2]); it.h = round1(mb[3]);
        if (rgb(pb4.backgroundColor) >= 0) it.b = rgb(pb4.backgroundColor);
        it.ri = Math.round((plen - bt - bh) / mr * 1000) / 1000;
        it.ro = Math.round((plen - bt) / mr * 1000) / 1000;
        delete it.rr; delete it.r;
      }
    }
    // A stepknob's pointer is a bar turned round the knob's middle: sent as
    // the knob's box and the turn, as a knob's pointer is.
    var pe = e.parentElement;
    if (pe && pe.classList.contains("stepknob")) {
      var mt = /^matrix\(([-\d.e]+), ([-\d.e]+)/.exec(cs.transform);
      // Turned by its --a alone where the styles leave it still (panelcanvas.css).
      var turn = PAINT ? parseFloat(cs.getPropertyValue("--a") || -135) : null;
      if (mt || turn !== null) {
        var pb = box(pe, fr, k);
        it.x = round1(pb[0]); it.y = round1(pb[1]); it.w = round1(pb[2]); it.h = round1(pb[3]);
        it.a = turn !== null ? round1(turn) : round1(Math.atan2(parseFloat(mt[2]), parseFloat(mt[1])) * 180 / Math.PI);
        delete it.rr; delete it.r;
        any = true;
      }
    }
    // A switch's thumb is a part of its track, which only its state tells.
    if (PAINT && e.tagName === "INPUT" && e.type === "checkbox" && e.classList.contains("sw")) { it.sw = e.checked && !unpowered() ? 2 : 1; any = true; }
    // A color input shows its color in a swatch the style does not reach.
    if (e.tagName === "INPUT" && e.type === "color" && /^#[0-9a-f]{6}$/i.test(e.value)) { it.b = unpowered() ? 0x0c1014 : parseInt(e.value.slice(1), 16); any = true; }
    var m = mark(e);
    if (m) { it.m = m; any = true; }
    // A dial's tick is a short bar turned round the dial's middle: sent as
    // its own size about its middle, and the turn (rackpic.Item.Turn). A
    // ring's LED is round, so only its size: the box of a turned disc is
    // its square's, up to 1.4 times as wide.
    if (e.classList.contains("vdial-tick") && e.parentElement) {
      var tm = /^matrix\(([-\d.e]+), ([-\d.e]+)/.exec(cs.transform);
      var dp = e.parentElement, dw = dp.offsetWidth;
      if (tm && dw > 0) {
        var sc = dp.getBoundingClientRect().width / dw / k;
        var tw = parseFloat(cs.width) * sc, th = parseFloat(cs.height) * sc;
        var cx = it.x + it.w / 2, cy = it.y + it.h / 2;
        it.x = round2(cx - tw / 2); it.y = round2(cy - th / 2); it.w = round2(tw); it.h = round2(th);
        if (cs.borderRadius.indexOf("50%") < 0) {
          it.tn = round1(Math.atan2(parseFloat(tm[2]), parseFloat(tm[1])) * 180 / Math.PI);
          it.rr = round1(parseFloat(cs.borderTopLeftRadius) * sc) || it.rr;
          delete it.r;
        }
      }
    }
    // A phosphor's mark lies from the knob outward: a bar about its middle too.
    if (e.classList.contains("ph-trace")) {
      var pm = /^matrix\(([-\d.e]+), ([-\d.e]+)/.exec(cs.transform);
      var pw = parseFloat(cs.height) * u, ph = parseFloat(cs.width) * u, px = it.x + it.w / 2, py = it.y + it.h / 2;
      if (pm) {
        it.x = round2(px - pw / 2); it.y = round2(py - ph / 2); it.w = round2(pw); it.h = round2(ph);
        it.tn = round1(Math.atan2(parseFloat(pm[2]), parseFloat(pm[1])) * 180 / Math.PI + 90);
        delete it.r; delete it.rr; delete it.g;
      }
    }
    // The tooltip the browser shows over the element.
    if (e.title && !PAINT) { it.ti = e.title.slice(0, 1200); any = true; }
    return any ? it : null;
  }

  // mark names the parts a rack without a page lights and presses itself,
  // which are not controls: the Matrix's pads, the rhythm tabs, the beat
  // lamps, Clear, the keys, the games' and the meters' displays, and the
  // readouts' ↻ and the meters' buttons (rackpic.Item.Mark).
  function mark(e) {
    // An LED of a ring a front end lights itself (rackhost, ring.go): its
    // place round the ring, and how the ring lights, from the dial.
    if (e.classList.contains("vdial-tick") && e.parentElement && e.parentElement.hasAttribute("data-ring") &&
        e.closest(".dmdcell,.ledsel,.ledring")) {
      var ticks = e.parentElement.querySelectorAll(":scope>.vdial-tick");
      return "ring " + Array.prototype.indexOf.call(ticks, e) + " " + e.parentElement.getAttribute("data-ring");
    }
    // A color knob's swatch and its Level dial, which follow its knobs.
    if (e.tagName === "INPUT" && e.type === "color" && e.id) return "swatch " + e.id;
    if (e.classList.contains("ck-level")) {
      var hue = e.parentElement && e.parentElement.querySelector("input[id$=\"-hue\"]");
      if (hue) return "cklevel " + hue.id.replace(/-hue$/, "");
    }
    var m = e.getAttribute("data-midi");
    if (m !== null) return "key " + m;
    if (e.classList.contains("mrodmd") && e.id) return "led " + e.id;
    if (e.hasAttribute("data-meter") && e.id) return "led " + e.id;
    if (e.hasAttribute("data-press") && e.id) return "btn " + e.id;
    if (e.hasAttribute("data-sets")) return "set " + e.getAttribute("data-sets");
    if (e.classList.contains("rst") && e.id && e.closest && e.closest(".mro")) return "btn " + e.id;
    if (e.closest && e.closest(".mro")) return "mro";
    // A display that shows a control outside the control's own box, and a
    // color's hex, by its swatch (controldesc_js.go, colorknob_js.go).
    if (e.dataset && e.dataset.shows) return "read " + e.dataset.shows;
    if (e.dataset && e.dataset.hex) return "hex " + e.dataset.hex;
    // A cell's resets, its step knob and its step's display, whose control
    // is the cell's (rackhost, step.go).
    if (e.classList.contains("steprst")) return "steprst";
    // An inner knob's own, which leaves the rest of its cell (cellUnderRow).
    if (e.classList.contains("rst-under")) return "rstunder " + e.getAttribute("data-resets");
    if (e.classList.contains("rst")) {
      // With the controls it resets, as the page noted them (resetsNote),
      // or its cell's.
      var rs = e.getAttribute("data-resets");
      var cell = !rs && e.closest && e.closest("[data-param]");
      if (cell) rs = cell.getAttribute("data-param");
      return rs ? "rst " + rs : "rst";
    }
    if (e.classList.contains("stepknob")) return "stepknob";
    if (e.classList.contains("u-step")) return "ustep";
    // A knob's fine cap, and one that turns nothing for this model.
    if (e.classList.contains("knob-fine")) return e.classList.contains("finenone") ? "finenone" : "fine";
    var c = e.getAttribute("data-tmc");
    if (c !== null) return "pad " + c + " " + e.getAttribute("data-tmr");
    var lp = e.getAttribute("data-loop");
    if (lp !== null) return "loop " + lp;
    var p = e.getAttribute("data-rp");

    if (p !== null) return "tab " + p;
    if (e.classList.contains("rhythm-beat")) return "beat";
    if (e.id === "tm-clear") return "clear";
    return "";
  }

  // rectNote is what a read keeps of where e is: its box, for a hand to hit, or
  // for a painter, whose hands are the page's, that of what shows.
  function rectNote(e, it, fr, k) { return PAINT && !it ? null : hit(e, fr, k); }

  // shiftsNote looks at where the next count of the parts are. One that moved
  // because another beside it grew has nothing of its own changed to tell of it.
  var shiftAt = 0;
  function shiftsNote(count, fr, k) {
    var far = function (p, q) { return Math.abs(p - q) > 0.15; };
    for (var n = Math.min(count, R.els.length); n > 0; n--) {
      shiftAt = (shiftAt + 1) % R.els.length;
      var was = R.rects[shiftAt], e = R.els[shiftAt], now = was && e.isConnected ? box(e, fr, k) : null;
      if (now && (far(now[0], was[0]) || far(now[1], was[1]) || far(now[2], was[2]) || far(now[3], was[3]))) R.dirty.add(e);
    }
  }
  // SHIFTS is how many are looked at in a read: all of them in some seconds,
  // and fewer while something changes, as a knob a hand turns.
  var SHIFTS = 600, SHIFTSBUSY = 60;

  function hit(e, fr, k) {
    var b = box(e, fr, k);
    return b[2] < 0.5 || b[3] < 0.5 ? null : b;
  }

  // wordsRead reads e again, and what words it stands among, which make room for
  // it: a reading grows to the left at the end of its line.
  function wordsRead(e) {
    R.dirty.add(e);
    var p = e.parentElement;
    if (PAINT && p && p !== R.frame && textOf(p)) R.dirty.add(p);
  }

  // goneNote has e and all in it read again, which finds them gone. No scan of
  // what a part has in it now meets what was taken out of it.
  function goneNote(e) {
    if (e.nodeType !== 1) return;
    if (R.at.has(e)) R.dirty.add(e);
    var d = e.getElementsByTagName("*");
    for (var i = 0; i < d.length; i++) if (R.at.has(d[i])) R.dirty.add(d[i]);
  }

  function watch(f) {
    if (R.obs) R.obs.disconnect();
    R.obs = new MutationObserver(function (list) { R.noted(list); });
    R.noted = function (list) {
      for (var i = 0; i < list.length; i++) {
        var m = list[i];
        // Where the frame is and how big it is drawn is no part of a painting.
        if (PAINT && m.target === f && m.attributeName === "style") continue;
        if (m.type === "childList") { R.rescan.add(m.target); Array.prototype.forEach.call(m.removedNodes, goneNote); if (PAINT && m.target !== f) wordsRead(m.target); }
        else if (m.type === "characterData") { if (m.target.parentElement) wordsRead(m.target.parentElement); }
        else if (m.attributeName === "aria-label") {
          // A display was rewritten: its words are the display's item.
          var w = m.target.closest && m.target.closest(".dmdwin");
          if (w) R.dirty.add(w);
        }
        else {
          // A class or a style can restyle everything under it: a small
          // subtree is read again element by element, a big one rescanned.
          var t = m.target;
          if (t.getElementsByTagName("*").length > 40) R.rescan.add(t);
          else { R.dirty.add(t); var d = t.getElementsByTagName("*"); for (var j = 0; j < d.length; j++) R.dirty.add(d[j]); }
        }
      }
    };
    R.obs.observe(f, { subtree: true, childList: true, characterData: true, attributes: true, attributeFilter: WATCHED });
  }

  // add indexes an element not seen before, or returns the index it has.
  function add(e) {
    var i = R.at.get(e);
    if (i !== undefined) return i;
    i = R.els.length;
    R.els.push(e);
    R.at.set(e, i);
    if (e.tagName === "INPUT" || e.tagName === "SELECT") { R.inputs.push(i); R.texts[i] = readingOf(e); }
    return i;
  }

  // R.places is where an element put in since the last full read is painted,
  // for one that is not after all the others: between its neighbors.
  function placeOf(i) { return R.places[i] === undefined ? i : R.places[i]; }
  function placeNote(e, i) {
    var p = e, n = e;
    do {
      if (p.previousElementSibling) { p = p.previousElementSibling; while (p.lastElementChild) p = p.lastElementChild; }
      else p = p.parentElement;
    } while (p && p !== R.frame && R.at.get(p) === undefined);
    do {
      while (n && n !== R.frame && !n.nextElementSibling) n = n.parentElement;
      n = n && n !== R.frame ? n.nextElementSibling : null;
    } while (n && R.at.get(n) === undefined);
    var after = p && p !== R.frame ? placeOf(R.at.get(p)) : 0;
    if (n && placeOf(R.at.get(n)) > after) R.places[i] = after + (placeOf(R.at.get(n)) - after) / 256;
  }
  function itemPlaced(e, i, fr, k) {
    var it = item(e, fr, k);
    if (it && R.places[i] !== undefined) it.z = R.places[i];
    return it;
  }

  R.picture = function () {
    var f = frameEl();
    if (!f) return JSON.stringify({ err: "the page has no rack panel" });
    var fr = f.getBoundingClientRect(), k = kscale(f);
    R.gen++;
    R.els = []; R.rects = []; R.places = []; R.inputs = []; R.texts = []; R.at = new WeakMap();
    R.dirty.clear(); R.rescan.clear(); R.full = false;
    R.frame = f; R.key = layoutKey(f); R.fades = new Map(); R.turns = new Map();
    var items = [];
    var all = f.getElementsByTagName("*");
    for (var i = 0; i < all.length; i++) {
      var e = all[i], n = add(e);
      items[n] = item(e, fr, k);
      R.rects[n] = rectNote(e, items[n], fr, k);
    }
    watch(f);
    return JSON.stringify({ gen: R.gen, w: round1(fr.width / k), h: round1(fr.height / k), items: items, ctls: PAINT ? undefined : ctls(fr, k) });
  };

  // within is picture's items with their middle in the box, and the readouts that go
  // with a model wherever they are (rackcatalog.InBank). changes does not see it.
  R.within = function (x, y, w, h) {
    var f = frameEl();
    if (!f) return JSON.stringify({ err: "the page has no rack panel" });
    var fr = f.getBoundingClientRect(), k = kscale(f), items = [], put = function (e) { var it = item(e, fr, k); if (it) items.push(it); };
    R.fades = new Map(); R.turns = new Map();
    (function walk(p) {
      for (var e = p.firstElementChild; e; e = e.nextElementSibling) {
        var b = box(e, fr, k), cx = b[0] + b[2] / 2, cy = b[1] + b[3] / 2;
        // Nothing in a part that is not laid out shows, as the banks not up.
        if (!b[2] && !b[3] && getComputedStyle(e).display === "none") continue;
        if (cx >= x && cx <= x + w && cy >= y && cy <= y + h || /^(mro$|led |btn )/.test(mark(e))) put(e);
        if (e.classList.contains("sect") && (b[1] > y + h || b[1] + b[3] < y)) Array.prototype.forEach.call(e.querySelectorAll(READOUTS), put);
        else walk(e);
      }
    })(f);
    return JSON.stringify({ gen: R.gen, w: round1(fr.width / k), h: round1(fr.height / k), items: items, ctls: ctls(fr, k) });
  };
  // READOUTS are the parts mark calls "mro", "led" or "btn".
  var READOUTS = ".mro,.mro *,.mrodmd[id],[data-meter][id],[data-press][id]";

  // ctls is where each control's part is: the addressed cell it sits in, or
  // the control itself where it has no address.
  function ctls(fr, k) {
    var out = {};
    // The buttons that set each control, by what they say it with, in order.
    var faces = { drives: Object.create(null), param: Object.create(null) };
    Array.prototype.forEach.call(document.querySelectorAll("[data-drives],[data-param]"), function (e) {
      for (var a in faces) { var to = e.dataset[a]; if (to !== undefined) (faces[a][to] = faces[a][to] || []).push(e); }
    });
    var l = window.rackctl && window.rackctl.list ? window.rackctl.list() : [];
    if (typeof l === "string") l = JSON.parse(l);
    l = Array.from(l || []);
    for (var i = 0; i < l.length; i++) {
      var id = l[i].id || l[i].ID, el = id && document.getElementById(id);
      // A control in a dormant cell is not on show: the page dims it and
      // takes no hand on it (panel.css .dormant).
      if (!el || el.closest(".dormant")) continue;
      var part = el.closest("[data-ctl-part]") || el.closest("[data-loc]") || el;
      var b = hit(part, fr, k);
      // A switch hidden in its module is where the button that sets it is,
      // and a selector behind a column of buttons is where the column is.
      // The first one on show: a switch two buttons set (LINE's S and the
      // section's ON in the bank) is where the one the panel shows is.
      if (!b) {
        for (var a in faces) {
          var on = faces[a][id] || [];
          for (var j = 0; j < on.length && !b; j++) b = hit(on[j], fr, k);
        }
      }
      if (b) out[id] = b.map(round1);
    }
    return out;
  }

  // changes is what is different since gen: the items of the elements that
  // changed, null for one that went, or the whole picture when the layout
  // moved under it.
  R.changes = function (gen) {
    var f = frameEl();
    if (!f) return JSON.stringify({ err: "the page has no rack panel" });
    var fr = f.getBoundingClientRect(), k = kscale(f);
    if (R.full || gen !== R.gen || f !== R.frame || R.key !== layoutKey(f)) {
      return JSON.stringify({ full: JSON.parse(R.picture()) });
    }
    R.noted(R.obs.takeRecords());
    if (PAINT) shiftsNote(R.settle ? R.els.length : R.dirty.size ? SHIFTSBUSY : SHIFTS, fr, k);
    var touched = new Set(R.dirty);
    R.rescan.forEach(function (t) {
      touched.add(t);
      var d = t.getElementsByTagName("*");
      for (var j = 0; j < d.length; j++) touched.add(d[j]);
    });
    R.dirty.clear(); R.rescan.clear(); R.fades = new Map(); R.turns = new Map();
    var items = {}, n = 0;
    // Gone: an element of the last picture taken out of the panel.
    touched.forEach(function (e) {
      var i = R.at.get(e);
      if (!f.contains(e)) {
        if (i !== undefined && R.rects[i]) { R.rects[i] = null; items[i] = null; n++; }
        return;
      }
      var it = itemPlaced(e, i, fr, k);
      // A painter needs no index for what shows nothing, and a display's dots
      // are new elements each time it is written.
      if (PAINT && i === undefined && !it && e.tagName !== "INPUT" && e.tagName !== "SELECT") return;
      if (i === undefined) {
        i = add(e);
        if (PAINT) { placeNote(e, i); if (it && R.places[i] !== undefined) it.z = R.places[i]; }
      }
      R.rects[i] = rectNote(e, it, fr, k);
      items[i] = it;
      if (R.texts[i] !== undefined) R.texts[i] = readingOf(e);
      n++;
    });
    // Typing into a field, or a program setting its value, is not a
    // mutation: the fields are read every time, and sent when they differ.
    for (var j = 0; j < R.inputs.length; j++) {
      var i = R.inputs[j], e = R.els[i];
      if (!e || i in items || !f.contains(e)) continue;
      var t = readingOf(e);
      if (t === R.texts[i]) continue;
      R.texts[i] = t; items[i] = itemPlaced(e, i, fr, k); n++;
      // What stands beside a switch may be styled by it (:checked).
      if (PAINT && e.type === "checkbox") Array.prototype.forEach.call(e.parentElement.children, function (c) { if (c !== e) R.dirty.add(c); });
    }
    return JSON.stringify({ gen: R.gen, items: n ? items : undefined });
  };

  // fresh is the picture read anew under the indexes it has, as a patch, with
  // nothing taken note of: what changes should have told by now. A part that
  // shows and has no index is counted in R.unindexed.
  R.fresh = function () {
    var f = R.frame, fr = f.getBoundingClientRect(), k = kscale(f), items = {}, seen = new Set();
    R.fades = new Map(); R.turns = new Map(); R.unindexed = [];
    Array.prototype.forEach.call(f.getElementsByTagName("*"), function (e) {
      var i = R.at.get(e), it = itemPlaced(e, i, fr, k);
      if (i !== undefined) { items[i] = it; seen.add(i); } else if (it) R.unindexed.push(e);
    });
    for (var i = 0; i < R.els.length; i++) if (!seen.has(i)) items[i] = null;
    return JSON.stringify({ gen: R.gen, items: items });
  };

  // ── canvases ──

  // sample draws src (or the part sx, sy, sw, sh of it) into w x h pixels and
  // returns them as RGB, base64, row by row from the top. The scene's GL
  // context keeps its drawing buffer (glctx), so a WebGL canvas reads back.
  var off = null;
  function sample(src, sx, sy, sw, sh, w, h) {
    w = Math.max(1, Math.min(2048, w | 0)); h = Math.max(1, Math.min(2048, h | 0));
    if (!off) off = document.createElement("canvas");
    if (off.width !== w) off.width = w;
    if (off.height !== h) off.height = h;
    // No willReadFrequently: that keeps the small canvas on the CPU, so the
    // whole scene came back from the GPU to be shrunk there. Shrunk on the
    // GPU, only the small result is read back.
    var g = off.getContext("2d");
    g.imageSmoothingEnabled = true;
    g.imageSmoothingQuality = "high";
    g.fillStyle = "#000";
    g.fillRect(0, 0, w, h);
    try { if (!unpowered()) g.drawImage(src, sx, sy, sw, sh, 0, 0, w, h); } catch (e) { return null; }
    var d = g.getImageData(0, 0, w, h).data, rgb = new Uint8Array(w * h * 3);
    for (var i = 0, j = 0; i < d.length; i += 4) { rgb[j++] = d[i]; rgb[j++] = d[i + 1]; rgb[j++] = d[i + 2]; }
    var s = "";
    for (var k = 0; k < rgb.length; k += 0x8000) s += String.fromCharCode.apply(null, rgb.subarray(k, k + 0x8000));
    return { w: w, h: h, px: btoa(s) };
  }

  // crop is the part of the scene a w x h window of pixels shape times as
  // tall as wide shows: the middle of the stage, the part of the window the
  // docked panel leaves uncovered and the model is fitted to (the page's
  // stage_js.go, globalThis.__chaosStage), cut to the window's shape. The
  // whole canvas when there is no stage.
  function crop(c, w, h, shape) {
    var st = globalThis.__chaosStage || [0, 0, 1, 1];
    var ax = st[0] * c.width, ay = st[1] * c.height;
    var aw = (st[2] - st[0]) * c.width, ah = (st[3] - st[1]) * c.height;
    if (!(aw > 1 && ah > 1)) { ax = 0; ay = 0; aw = c.width; ah = c.height; }
    var want = (w / (h * (shape || 1))), have = aw / ah;
    var sx = ax, sy = ay, sw = aw, sh = ah;
    if (have > want) { sw = ah * want; sx = ax + (aw - sw) / 2; }
    else { sh = aw / want; sy = ay + (ah - sh) / 2; }
    return [sx, sy, sw, sh];
  }

  // sceneBox is crop's box for the scene now, as four numbers, for a snap
  // taken on the GPU (the page's observe_js.go).
  R.sceneBox = function (w, h, shape) {
    var c = document.getElementById("gocanvas");
    if (!c || !c.width || !c.height) return "";
    return crop(c, w, h, shape).join(" ");
  };

  // The scene is read back off the page's thread. getImageData on a canvas
  // WebGL draws waits for the GPU to finish the frame — 10 to 17 ms of the
  // page's main thread a sample, four samples a second, for a front end
  // that is only watching. The context is WebGL 1, so there is no pixel
  // buffer to read into later; instead the browser shrinks a snapshot
  // (createImageBitmap, under a millisecond here), a worker reads that back,
  // and the scene answered is the last one the worker finished: a sample
  // behind, which at four a second nobody sees. A first sample, a new size,
  // or a browser without the means, is read here as before.
  var LATER = [
    "onmessage = function (e) {",
    "  var b = e.data.bmp, w = b.width, h = b.height;",
    "  var g = new OffscreenCanvas(w, h).getContext('2d', { willReadFrequently: true });",
    "  g.fillStyle = '#000'; g.fillRect(0, 0, w, h); g.drawImage(b, 0, 0); b.close();",
    "  var d = g.getImageData(0, 0, w, h).data, rgb = new Uint8Array(w * h * 3);",
    "  for (var i = 0, j = 0; i < d.length; i += 4) { rgb[j++] = d[i]; rgb[j++] = d[i + 1]; rgb[j++] = d[i + 2]; }",
    "  var s = '';",
    "  for (var k = 0; k < rgb.length; k += 0x8000) s += String.fromCharCode.apply(null, rgb.subarray(k, k + 0x8000));",
    "  postMessage({ key: e.data.key, json: JSON.stringify({ w: w, h: h, px: btoa(s) }) });",
    "};"
  ].join("\n");
  var later = R.later = { worker: null, off: false, busy: false, key: "", json: "" };
  function laterStart(c, k, w, h, key) {
    if (later.off || later.busy) return;
    try {
      if (!later.worker) {
        later.worker = new Worker(URL.createObjectURL(new Blob([LATER], { type: "text/javascript" })));
        later.worker.onmessage = function (e) { later.busy = false; later.key = e.data.key; later.json = e.data.json; };
        later.worker.onerror = function () { later.off = true; later.busy = false; };
      }
      later.busy = true;
      createImageBitmap(c, k[0], k[1], k[2], k[3], { resizeWidth: w, resizeHeight: h, resizeQuality: "high" }).then(function (b) {
        later.worker.postMessage({ bmp: b, key: key }, [b]);
      }, function () { later.off = true; later.busy = false; });
    } catch (e) {
      later.off = true; later.busy = false;
    }
  }

  // stamp adds to a picture's JSON how long ago the page last drew, in
  // seconds (age, from the render loop's __chaosFrameAt), and whether its tab
  // is shown (vis). A hidden tab or a background window gets no animation
  // frames, so its canvas holds an old frame (rackpic.Image.Stale).
  function stamp(json) {
    if (json.charAt(json.length - 1) !== "}") return json;
    var at = globalThis.__chaosFrameAt, extra = ',"vis":' + JSON.stringify(document.visibilityState || "");
    if (typeof at === "number") extra += ',"age":' + Math.max(0, (performance.now() - at) / 1000).toFixed(3);
    return json.slice(0, -1) + extra + "}";
  }
  R.stamp = stamp;

  // withNear is c with the canvas above the panel and the caption
  // (__chaosCaption, the page's caption_js.go) drawn over it: read alone, c
  // held half a model at FORE 0, none at 1, and no caption. view is the part
  // of c the picture keeps (crop's x, y, w, h), which the caption fits into.
  var nearCopy = null;
  function withNear(c, view) {
    var f = document.getElementById("gocanvas-front");
    var near = f && f.width && f.height && getComputedStyle(f).display !== "none" && f.style.visibility !== "hidden";
    var cap = captionNow();
    var lbl = globalThis.__chaosGridLabels;
    if (!near && !cap && !lbl) return c;
    if (!nearCopy) nearCopy = document.createElement("canvas");
    if (nearCopy.width !== c.width || nearCopy.height !== c.height) { nearCopy.width = c.width; nearCopy.height = c.height; }
    var g = nearCopy.getContext("2d");
    g.clearRect(0, 0, c.width, c.height);
    g.drawImage(c, 0, 0);
    if (near) g.drawImage(f, 0, 0, c.width, c.height);
    if (lbl) gridLabelsDraw(g, c.width, c.height, lbl);
    if (cap) captionDraw(g, c.width, c.height, cap, view);
    return nearCopy;
  }

  // gridLabelsDraw paints the Grid's cell labels (__chaosGridLabels, the
  // page's views_js.go) as the page shows them over the cells: each
  // [text, x, y, size, color], placed in fractions of the canvas.
  function gridLabelsDraw(g, cw, ch, lbl) {
    g.save();
    g.textBaseline = "top";
    lbl.forEach(function (l) {
      var fs = Math.max(9, l[3] * ch), x = l[1] * cw, y = l[2] * ch, pad = fs * 0.25;
      g.font = "600 " + fs + "px system-ui, sans-serif";
      g.fillStyle = "rgba(0,0,0,0.55)";
      g.fillRect(x, y, g.measureText(l[0]).width + 2 * pad, fs * 1.3);
      g.fillStyle = l[4];
      g.fillText(l[0], x + pad, y + fs * 0.15);
    });
    g.restore();
  }

  // captionNow is the caption showing and how opaque it is, or null.
  function captionNow() {
    var k = globalThis.__chaosCaption;
    if (!k || !k.text) return null;
    var a = 1;
    if (k.until > 0) {
      var past = performance.now() - k.until;
      if (past >= k.fade) return null;
      if (past > 0) a = 1 - past / k.fade;
    }
    return { text: k.text, pos: k.pos, size: k.size || 1, alpha: a };
  }

  // captionDraw paints the caption as the page's band shows it: plain
  // letters on a soft dark band, wrapped to the part of the stage the
  // picture keeps. Wrapped to the whole stage, a window wider than the
  // picture cut the ends of a long caption off.
  function captionDraw(g, cw, ch, k, view) {
    var st = globalThis.__chaosStage || [0, 0, 1, 1];
    var x0 = st[0] * cw, y0 = st[1] * ch, x1 = st[2] * cw, y1 = st[3] * ch;
    if (view) {
      x0 = Math.max(x0, view[0]); y0 = Math.max(y0, view[1]);
      x1 = Math.min(x1, view[0] + view[2]); y1 = Math.min(y1, view[1] + view[3]);
      if (x1 <= x0 || y1 <= y0) { x0 = view[0]; y0 = view[1]; x1 = view[0] + view[2]; y1 = view[1] + view[3]; }
    }
    var sx = x0, sy = y0, sw = x1 - x0, sh = y1 - y0;
    var fs = Math.max(8, sh * 0.055 * k.size), lh = fs * 1.25, pad = fs * 0.5;
    g.save();
    g.globalAlpha = k.alpha;
    g.font = "600 " + fs + "px system-ui, sans-serif";
    var lines = [], most = sw * 0.9 - 2 * pad;
    k.text.split("\n").forEach(function (para) {
      var line = "";
      para.split(" ").forEach(function (word) {
        var next = line ? line + " " + word : word;
        if (line && g.measureText(next).width > most) { lines.push(line); line = word; } else line = next;
      });
      lines.push(line);
    });
    var bw = 0;
    lines.forEach(function (l) { bw = Math.max(bw, g.measureText(l).width); });
    bw += 2 * pad;
    var bh = lines.length * lh + pad, cx = sx + sw / 2, top;
    if (k.pos === "top") top = sy + sh * 0.06;
    else if (k.pos === "middle") top = sy + (sh - bh) / 2;
    else top = sy + sh * 0.94 - bh;
    g.fillStyle = "rgba(0,0,0,0.55)";
    g.fillRect(cx - bw / 2, top, bw, bh);
    g.fillStyle = "#fff";
    g.textAlign = "center";
    g.textBaseline = "middle";
    lines.forEach(function (l, i) { g.fillText(l, cx, top + pad / 2 + lh * (i + 0.5)); });
    g.restore();
  }

  // scene is the model's canvas, the page's whole background, as w x h
  // pixels of the given shape (a pixel's height over its width): the middle
  // of it, cropped to that shape, as a window of another shape shows it.
  // fresh reads it now rather than answering the sample before (a screenshot).
  R.scene = function (w, h, shape, fresh) {
    var c = document.getElementById("gocanvas");
    if (!c || !c.width || !c.height) return JSON.stringify({ err: "the page has no scene" });
    w = Math.max(1, Math.min(2048, w | 0)); h = Math.max(1, Math.min(2048, h | 0));
    var k = crop(c, w, h, shape);
    c = withNear(c, k);
    var key = [w, h, shape, c.width, c.height].concat(k).join(" ");
    if (fresh || unpowered()) return stamp(JSON.stringify(sample(c, k[0], k[1], k[2], k[3], w, h) || { err: "the scene could not be read" }));
    var had = later.key === key ? later.json : "";
    laterStart(c, k, w, h, key);
    if (had) return stamp(had);
    return stamp(JSON.stringify(sample(c, k[0], k[1], k[2], k[3], w, h) || { err: "the scene could not be read" }));
  };

  // sceneAct does to the model what the pointer did at x, y of the scene as
  // scene(w, h, shape) last showed it: "down", "move" and "up" are a drag,
  // which turns the model, and "wheel" zooms it — the page's own handlers,
  // given the events a hand sends, at the same point of the canvas: pointer
  // events and then mouse events, as a mouse makes both and the models
  // listen for one or the other (the globe and the water, pointer events).
  R.sceneAct = function (w, h, shape, x, y, kind, delta) {
    var c = document.getElementById("gocanvas");
    if (!c || !c.width || !c.height) return JSON.stringify({ err: "the page has no scene" });
    var k = crop(c, w, h, shape), b = c.getBoundingClientRect();
    var o = { bubbles: true, cancelable: true, composed: true, view: window, button: 0,
      clientX: b.left + (k[0] + x / w * k[2]) * b.width / c.width,
      clientY: b.top + (k[1] + y / h * k[3]) * b.height / c.height };
    o.pointerId = 1; o.pointerType = "mouse"; o.isPrimary = true;
    var both = function (p, m) { c.dispatchEvent(new PointerEvent(p, o)); c.dispatchEvent(new MouseEvent(m, o)); };
    switch (kind) {
      case "wheel":
        o.deltaY = delta; o.deltaMode = 0;
        c.dispatchEvent(new WheelEvent("wheel", o));
        break;
      case "down":
        o.buttons = 1;
        both("pointerdown", "mousedown");
        break;
      case "move":
        o.buttons = 1;
        both("pointermove", "mousemove");
        break;
      case "up-shift": // a release with Shift held: a shift click on the Grid
        o.shiftKey = true;
        o.buttons = 0;
        both("pointerup", "mouseup");
        break;
      case "up":
        o.buttons = 0;
        both("pointerup", "mouseup");
        break;
    }
    return JSON.stringify({});
  };

  // canvases samples the canvases of the picture of generation gen that a
  // front end asks for, [[index, w, h], ...], each whole into w x h.
  R.canvases = function (gen, want) {
    if (gen !== R.gen) return JSON.stringify({ err: "the panel changed" });
    var out = {};
    for (var i = 0; i < want.length; i++) {
      var e = R.els[want[i][0]];
      if (!e || e.tagName !== "CANVAS" || !e.width || !e.height) continue;
      var img = sample(e, 0, 0, e.width, e.height, want[i][1], want[i][2]);
      if (img) out[want[i][0]] = img;
    }
    return JSON.stringify({ imgs: out });
  };

  // hit is the element a hand at x, y of the picture would press: of those
  // whose box holds the point, the innermost — the list is not in paint
  // order (the rack frame comes after the switches inside it), so the last
  // that holds the point was the frame, and a click on a switch went to it.
  // Of two that hold the point and neither the other, the later is on top.
  R.hit = function (x, y) {
    var c = [];
    for (var i = 0; i < R.els.length; i++) {
      var b = R.rects[i];
      if (b && x >= b[0] && x < b[0] + b[2] && y >= b[1] && y < b[1] + b[3] && R.frame.contains(R.els[i])) c.push(R.els[i]);
    }
    for (var j = c.length - 1; j >= 0; j--) {
      var inner = true;
      for (var m = 0; m < c.length; m++) if (m !== j && c[j] !== c[m] && c[j].contains(c[m])) { inner = false; break; }
      if (inner) return c[j];
    }
    return null;
  };

  // act does to the page what the pointer did to the picture, on the
  // deepest element under it: a click is the page's own click, a wheel its
  // own wheel. Nothing is simulated beyond the events a hand sends.
  R.act = function (gen, x, y, kind, delta) {
    // A drag and a release are the native rack's keys; the page's own
    // pointer handlers see a click whole.
    if (kind !== "click" && kind !== "wheel") return JSON.stringify({});
    if (gen !== R.gen) return JSON.stringify({ err: "the panel changed; try again" });
    var e = R.hit(x, y);
    if (!e) return JSON.stringify({});
    // A select is a list the browser opens only for a real hand. The page's
    // selectors step through theirs a detent at a time, so this does too: a
    // click to the next option, the wheel a step either way.
    var sel = e.tagName === "SELECT" ? e : (e.closest ? e.closest("select") : null);
    if (sel && sel.options.length > 0) {
      var n = sel.options.length, step = kind === "wheel" ? (delta > 0 ? -1 : 1) : 1;
      sel.selectedIndex = ((sel.selectedIndex < 0 ? -1 : sel.selectedIndex) + step + n) % n;
      sel.dispatchEvent(new Event("input", { bubbles: true }));
      sel.dispatchEvent(new Event("change", { bubbles: true }));
      return JSON.stringify({});
    }
    var fr = R.frame.getBoundingClientRect(), k = kscale();
    var o = { bubbles: true, cancelable: true, composed: true, view: window,
      clientX: fr.left + x * k, clientY: fr.top + y * k, button: 0 };
    if (kind === "wheel") {
      o.deltaY = delta; o.deltaMode = 0;
      e.dispatchEvent(new WheelEvent("wheel", o));
    } else {
      o.buttons = 1; o.pointerId = 1; o.pointerType = "mouse"; o.isPrimary = true;
      e.dispatchEvent(new PointerEvent("pointerdown", o));
      e.dispatchEvent(new MouseEvent("mousedown", o));
      o.buttons = 0;
      e.dispatchEvent(new PointerEvent("pointerup", o));
      e.dispatchEvent(new MouseEvent("mouseup", o));
      e.dispatchEvent(new MouseEvent("click", o));
    }
    return JSON.stringify({});
  };
})();

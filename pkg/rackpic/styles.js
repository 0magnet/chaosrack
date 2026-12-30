// What the panel's styles say that its picture does not.
//
// A function of the table of styles.txt, evaluated in a page that has collect.js.
// It looks at every part of the panel on show and gives, as JSON, each style that
// is on no list, with the parts that have it. See styles.go.
(function (table) {
  var R = window.__rackpic, items = JSON.parse(R.picture()).items, found = {};
  // names are the styles of a kind that hold everywhere, and places those that are
  // left out of some parts only.
  var pattern = function (p) { return new RegExp("^" + p.replace(/\*/g, ".*") + "$"); };
  var names = [], places = {};
  table.forEach(function (r) {
    if (r.where === "*") names.push(pattern(r.style));
    else (places[r.style] = places[r.style] || []).push(r.where);
  });
  var listed = {};
  function known(style) {
    if (!(style in listed)) listed[style] = names.some(function (p) { return p.test(style); });
    return listed[style];
  }
  var turnOf = function (t) { var m = /^matrix\(([^)]+)\)/.exec(t); return m ? m[1].split(",").map(Number) : null; };
  var hidden = function (c) { return /^rgba\(\d+, \d+, \d+, 0\)$/.test(c); };
  // recorded says whether what the page draws by a style is in the part's item.
  // A style with no entry here is looked up in the table alone.
  var recorded = {
    "transform": function (cs, it) {
      var m = turnOf(cs.transform);
      if (!m) return false;
      var turned = Math.abs(m[1]) > 1e-3 || Math.abs(m[2]) > 1e-3;
      if (turned && Math.abs(m[0] * m[2] + m[1] * m[3]) > 1e-3) return false; // it leans
      return !turned || !it || (it.t === undefined && it.b === undefined && it.o === undefined) || it.tt !== undefined || it.tn !== undefined || it.a !== undefined || it.r === 1;
    },
    "writing-mode": function (cs, it) { return !it || !it.t || it.v === 1; },
    "text-orientation": function (cs, it) { return !it || !it.t || it.v === 1 || !/^vertical/.test(cs.writingMode); },
    "opacity": function (cs, it) { return !it || it.op !== undefined || it.dn !== undefined; },
    "box-shadow": function (cs, it) { return !!it && (it.hi !== undefined || it.sg !== undefined || it.ir !== undefined); },
    "text-shadow": function (cs, it) { return !it || !it.t || it.tg !== undefined; },
    "background-color": function (cs, it) { return hidden(cs.backgroundColor) || !!it && (it.b !== undefined || it.vl !== undefined || it.a !== undefined || it.cv !== undefined); },
    "background-image": function (cs, it) { return !!it && (it.g || it.st || it.cg || it.k); },
    "mask-image": function (cs, it) { return !!it && (it.cg || it.k); },
    "letter-spacing": function (cs, it) { return !it || !it.t || it.ls !== undefined || it.ff === "dmd"; },
    "text-overflow": function (cs, it) { return !it || !it.t; },
    "font-style": function (cs, it) { return !it || !it.t; },
    "text-decoration-line": function (cs, it) { return !it || !it.t; },
    "outline-style": function (cs, it) { return !!it && it.ol !== undefined || parseFloat(cs.outlineWidth) === 0 || hidden(cs.outlineColor); }
  };
  ["left", "right"].forEach(function (side) {
    recorded["border-" + side + "-style"] = function (cs, it) {
      var name = side === "left" ? "Left" : "Right";
      if (parseFloat(cs["border" + name + "Width"]) === 0 || hidden(cs["border" + name + "Color"])) return true;
      return !!it && it.o !== undefined && cs["border" + name + "Color"] === cs.borderTopColor && cs["border" + name + "Style"] === "solid";
    };
  });
  recorded["border-top-style"] = recorded["border-bottom-style"] = function (cs, it) {
    return parseFloat(cs.borderTopWidth) === 0 && parseFloat(cs.borderBottomWidth) === 0 || !!it && (it.o !== undefined || it.ob !== undefined || it.b !== undefined) && !/dashed|dotted|double/.test(cs.borderTopStyle);
  };
  var says = { "border-left-style": "border-left", "border-right-style": "border-right", "border-top-style": "border-top", "border-bottom-style": "border-bottom" };
  function note(style, e, value) {
    var at = says[style] || style;
    if ((places[at] || []).some(function (s) { return e.matches(s); })) return;
    var name = e.tagName.toLowerCase() + Array.prototype.map.call(e.classList, function (c) { return "." + c; }).join("");
    var key = at + ": " + String(value).slice(0, 90) + " on " + name;
    (found[key] = found[key] || { n: 0, at: "" }).n++;
    if (!found[key].at) { var loc = e.closest("[data-loc]"); found[key].at = (loc ? loc.dataset.loc : "") + (e.id ? " #" + e.id : ""); }
  }
  // What a style is with nothing said, by kind of element.
  var plain = {}, room = document.createElement("div");
  room.style.cssText = "all:initial;position:absolute;visibility:hidden";
  document.body.appendChild(room);
  function plainOf(tag) {
    if (!plain[tag]) {
      var e = room.appendChild(document.createElement(tag)), cs = getComputedStyle(e), out = plain[tag] = {};
      e.style.all = "initial";
      for (var i = 0; i < cs.length; i++) out[cs[i]] = cs.getPropertyValue(cs[i]);
    }
    return plain[tag];
  }
  // Every element has the same styles, and few of them are to be looked at.
  var look = Array.prototype.filter.call(getComputedStyle(room), function (style) { return recorded[style] || !known(style); });
  R.els.forEach(function (e, i) {
    if (e.ownerSVGElement || e.closest("[data-page-only],.dmd") || !e.checkVisibility({ visibilityProperty: true, opacityProperty: true })) return;
    var b = e.getBoundingClientRect();
    if (b.width < 0.5 || b.height < 0.5) return;
    var cs = getComputedStyle(e), base = plainOf(e.tagName === "svg" ? "span" : e.tagName), up = e.parentElement && getComputedStyle(e.parentElement), it = items[i];
    for (var j = 0; j < look.length; j++) {
      var style = look[j], check = recorded[style], v = cs.getPropertyValue(style);
      if (v === base[style] || check && check(cs, it)) continue;
      note(style, e, v);
    }
    ["::before", "::after"].forEach(function (p) {
      var ps = getComputedStyle(e, p);
      if (ps.content === "none" || ps.content === "normal" || ps.display === "none" || parseFloat(ps.opacity) === 0) return;
      note(p, e, ps.content);
    });
  });
  room.remove();
  return JSON.stringify(Object.keys(found).sort().map(function (k) { return k + " (" + found[k].n + ", " + found[k].at.trim() + ")"; }));
})

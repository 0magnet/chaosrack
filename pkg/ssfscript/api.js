// The SSF script API (https://app.synesthesia.live/docs/ssf/script.html),
// run before a scene's script.js, in ES5 so any engine takes it. The host
// calls __ssfStep(dt, globals) once a frame with the scene's inputs as
// JSON and gets back, as JSON, the uniforms and the control changes the
// script asked for and what it printed.
var __ssf = (function (g) {
  var out, handlers = [], prevByKey = {}, started = false, keys = {};
  var vecKeys = ["x", "y", "z", "w"], rgbaKeys = ["r", "g", "b", "a"];

  function reset() { out = { u: {}, c: [], p: [] }; }
  reset();

  // fold makes a name insensitive to case, spaces, "_" and "-".
  function fold(n) { return String(n).toLowerCase().replace(/[\s_\-]/g, ""); }

  function numbers(a, b, c, d) {
    var v = [];
    if (a instanceof Array) {
      for (var i = 0; i < a.length && i < 4; i++) v.push(+a[i]);
    } else if (a !== null && typeof a === "object") {
      var ks = a.x !== undefined ? vecKeys : rgbaKeys;
      for (var j = 0; j < 4; j++) if (a[ks[j]] !== undefined) v.push(+a[ks[j]]);
    } else {
      v.push(+a);
      if (b !== undefined) v.push(+b);
      if (c !== undefined) v.push(+c);
      if (d !== undefined) v.push(+d);
    }
    return v;
  }

  g.setUniform = function (name, a, b, c, d) { out.u[name] = numbers(a, b, c, d); };

  function control(op, name, v, opt) {
    var dim = opt && opt.dimension !== undefined ? opt.dimension : -1;
    var bank = opt && opt.bank ? String(opt.bank) : "";
    name = String(name);
    if (name.indexOf("meta/") === 0) { bank = "meta"; name = name.slice(5); }
    out.c.push({ op: op, n: name, v: v === undefined ? [] : numbers(v), d: dim, b: bank });
  }
  g.setControl = function (n, v, o) { control("set", n, v, o); };
  g.setControlNormalized = function (n, v, o) { control("norm", n, v, o); };
  g.randomizeControl = function (n) { control("random", n); };
  g.defaultControl = function (n) { control("default", n); };
  g.randomizeGroup = function (n) { control("randomGroup", n); };
  g.defaultGroup = function (n) { control("defaultGroup", n); };

  function on(kind) {
    return function (target, cb) { handlers.push({ k: kind, t: fold(target), cb: String(cb) }); };
  }
  g.onChange = on("change");
  g.onOffToOn = on("up");
  g.onOnToOff = on("down");
  g.whileOn = on("on");
  g.whileOff = on("off");

  g.print = function () {
    var s = [];
    for (var i = 0; i < arguments.length; i++) s.push(String(arguments[i]));
    out.p.push(s.join(" "));
  };
  g.console = { log: g.print, info: g.print, warn: g.print, error: g.print };
  // The rack does not read its frame back to the script: black.
  g.textureFinalPass = function () { return [0, 0, 0]; };
  g.printGlobalKeys = function () {
    var ks = [];
    for (var k in g) if (k.indexOf("__") !== 0) ks.push(k);
    g.print(ks.sort().join(", "));
  };
  g.inputs = {};
  g.uniforms = {};

  function scalar(v) { return v !== null && typeof v === "object" ? (v.x !== undefined ? v.x : 0) : +v; }

  function call(name, args) {
    var f = g[name];
    if (typeof f !== "function") return;
    try {
      f.apply(g, args);
    } catch (e) {
      out.p.push("script.js " + name + ": " + e);
    }
  }

  return function (dt, json) {
    reset();
    var in_ = JSON.parse(json);
    for (var k in in_) {
      var v = in_[k];
      if (v instanceof Array) {
        var o = {};
        for (var i = 0; i < v.length; i++) { o[vecKeys[i]] = v[i]; o[rgbaKeys[i]] = v[i]; }
        v = o;
      }
      g[k] = v;
      g.inputs[k] = v;
      keys[fold(k)] = k;
    }
    if (!started) {
      started = true;
      call("setup", []);
    }
    for (var h = 0; h < handlers.length; h++) {
      var hd = handlers[h], name = keys[hd.t];
      if (name === undefined) continue;
      var now = scalar(g[name]), key = h, was = prevByKey[key];
      prevByKey[key] = now;
      if (was === undefined) was = now;
      var fire = (hd.k === "change" && now !== was) ||
        (hd.k === "up" && was <= 0.5 && now > 0.5) ||
        (hd.k === "down" && was > 0.5 && now <= 0.5) ||
        (hd.k === "on" && now > 0.5) ||
        (hd.k === "off" && now <= 0.5);
      if (fire) call(hd.cb, [now, was]);
    }
    call("update", [dt]);
    for (var u in g.uniforms) {
      if (out.u[u] === undefined) out.u[u] = numbers(g.uniforms[u]);
    }
    return JSON.stringify(out);
  };
})(this);
var __ssfStep = __ssf;

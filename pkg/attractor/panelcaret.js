// The caret and the selection of the panel's field that has the keyboard, for
// /hybrid/ (docs/hybrid.md): the field is there unseen, and the canvas under
// it shows what it holds.
(function () {
  var bar = document.createElement("div"), pen = document.createElement("canvas").getContext("2d");
  bar.className = "panel-caret";
  bar.hidden = true;
  document.body.appendChild(bar);
  var shown = "", since = 0;

  // place puts the bar at the caret, or over what is selected. Once a frame.
  return function (now) {
    var e = document.activeElement;
    var on = e && (e.tagName === "INPUT" || e.tagName === "TEXTAREA") && e.closest(".rack-frame");
    var from = null;
    // A number's field tells no caret.
    if (on) { try { from = e.selectionStart; } catch (err) { from = null; } }
    if (on && from === null && !/^(number|text|search|url|tel|password|email)$/.test(e.type)) on = false;
    if (!on || e.tagName === "TEXTAREA") { if (!bar.hidden) bar.hidden = true; return; }
    var r = e.getBoundingClientRect(), cs = getComputedStyle(e);
    var z = r.width / (e.offsetWidth || 1), text = e.value;
    if (from === null) from = text.length;
    var to = Math.max(from, e.selectionEnd || 0);
    var key = [r.left, r.top, r.width, from, to, text, e.scrollLeft].join(" ");
    if (key !== shown) {
      shown = key; since = now;
      pen.font = cs.fontStyle + " " + cs.fontWeight + " " + cs.fontSize + " " + cs.fontFamily;
      var spacing = parseFloat(cs.letterSpacing) || 0;
      var wide = function (s) { return pen.measureText(s).width + spacing * s.length; };
      var left = parseFloat(cs.borderLeftWidth) + parseFloat(cs.paddingLeft);
      var room = e.clientWidth - parseFloat(cs.paddingLeft) - parseFloat(cs.paddingRight) - wide(text);
      if (room > 0) left += cs.textAlign === "center" ? room / 2 : /right|end/.test(cs.textAlign) ? room : 0;
      left += wide(text.slice(0, from)) - e.scrollLeft;
      var w = to > from ? wide(text.slice(from, to)) : 0;
      var high = Math.min(parseFloat(cs.fontSize) * 1.25, e.clientHeight);
      left = Math.max(0, Math.min(left, e.offsetWidth));
      bar.style.left = r.left + left * z + "px";
      bar.style.top = r.top + (r.height - high * z) / 2 + "px";
      bar.style.width = (w ? Math.min(w, e.offsetWidth - left) * z : 1.5) + "px";
      bar.style.height = high * z + "px";
      bar.style.background = cs.color;
      bar.className = w ? "panel-caret panel-selection" : "panel-caret";
    }
    var hidden = to === from && Math.floor((now - since) / 530) % 2 === 1;
    if (bar.hidden !== hidden) bar.hidden = hidden;
  };
})()

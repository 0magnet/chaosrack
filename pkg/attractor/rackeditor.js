// The page's half of the rack editor (rackeditor_js.go): the menu of the right button on
// the rack and on the model, and the window with the whole rack in it, drawn small from the
// rack itself. rack is the Go half.
var doc = document, menu = null, host = null, root = null, state = null, was = null, sized = null;
var tiles = {}, drawing = [], unitW = 1, unitH = 1, drag = null, mark = null;
var HOLD_MS = 600, HOLD_SLOP = 8;
// In the window: its bars together, the names beside the bays, the room round them, how
// wide the rack opens, and how near its edge a bay that is carried scrolls it.
var BAR = 100, NAMES = 150, PAD = 10, RACK_LEAST = 130, RACK_MOST = 420, EDGE = 34;

function el(tag, cls, text) {
  var e = doc.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
}

function button(text, title, press, cls) {
  var b = el('button', cls || 're-btn', text);
  b.type = 'button'; b.title = title;
  b.addEventListener('click', function (e) { e.stopPropagation(); press(); });
  return b;
}

// The menu.

function menuClose() { if (menu) { menu.remove(); menu = null; } }

// entry is a line of the menu.
function entry(text, press) {
  var b = el('button', '', text);
  b.type = 'button';
  b.addEventListener('click', function () { menuClose(); press(); });
  menu.appendChild(b);
  return b;
}

function menuOpen(x, y, key) {
  menuClose();
  menu = el('div', 'rack-menu');
  var now = JSON.parse(rack.do('', '', '')), bay = now.bays.filter(function (b) { return b.key === key; })[0];
  entry('Edit the rack…', open).title = rack.title;
  if (bay && now.bays.filter(function (b) { return !b.away; }).length > 1) {
    entry('Put bay ' + bay.n + ' away', function () { act('away', key); });
  }
  if (!now.standard) entry('Standard rack', function () { act('standard'); });
  now.setups.forEach(function (s) {
    if (s !== now.name) entry('Setup: ' + s, function () { act('load', s); });
  });
  menuAt(x, y);
}

// layersOpen is the menu on the model: which layer the hand and the knobs have.
function layersOpen(x, y, layers) {
  menuClose();
  menu = el('div', 'rack-menu');
  if (layers.length < 2) layers = []; // nothing to choose
  else menu.appendChild(el('div', 'rack-menu-head', 'Mouse and knobs on layer'));
  layers.forEach(function (l) {
    var b = entry(l.text, function () { rack.layer(l.layer); });
    b.classList.toggle('on', l.on);
    b.disabled = !!l.dead;
  });
  if (layers.length) menu.appendChild(el('hr'));
  entry('Edit the rack…', open).title = rack.title;
  menuAt(x, y);
}

function menuAt(x, y) {
  doc.body.appendChild(menu);
  var r = menu.getBoundingClientRect();
  menu.style.left = Math.max(4, Math.min(x, innerWidth - r.width - 4)) + 'px';
  menu.style.top = Math.max(4, Math.min(y, innerHeight - r.height - 4)) + 'px';
}

doc.addEventListener('pointerdown', function (e) { if (menu && !menu.contains(e.target)) menuClose(); }, true);
doc.addEventListener('keydown', function (e) {
  if (menu && e.key === 'Escape') { menuClose(); e.preventDefault(); e.stopPropagation(); }
}, true);
addEventListener('blur', menuClose);

var TEXT = 'input:not([type=range]):not([type=checkbox]):not([type=radio]):not([type=button]),textarea,[contenteditable=true],a[href]';
// What a finger rests on to play or turn it, and no bare panel.
var PART = TEXT + ',input,select,button,label,canvas,video,.knob,.led,[role=button],[role=slider]';

var finger = false;
rack.frame.addEventListener('pointerdown', function (e) { finger = e.pointerType === 'touch'; }, true);
rack.frame.addEventListener('contextmenu', function (e) {
  if (e.defaultPrevented || e.shiftKey || e.target.closest(finger ? PART : TEXT)) return;
  e.preventDefault();
  menuOpen(e.clientX, e.clientY, rack.keyOf(e.target));
});
// Safari has no contextmenu for a finger.
var hold = 0, heldAt = null;
function holdEnd() { clearTimeout(hold); heldAt = null; }
rack.frame.addEventListener('pointerdown', function (e) {
  holdEnd();
  if (e.pointerType !== 'touch' || !e.isPrimary || e.target.closest(PART)) return;
  var t = e.target, x = e.clientX, y = e.clientY;
  heldAt = [x, y];
  hold = setTimeout(function () { if (!menu) menuOpen(x, y, rack.keyOf(t)); }, HOLD_MS);
});
rack.frame.addEventListener('pointermove', function (e) {
  if (heldAt && Math.hypot(e.clientX - heldAt[0], e.clientY - heldAt[1]) > HOLD_SLOP) holdEnd();
});
['pointerup', 'pointercancel'].forEach(function (t) { rack.frame.addEventListener(t, holdEnd); });

// On the model. A finger opens it only where there are two layers: it rests on many models
// to play them.
var touched = false, rest = 0, restAt = null;
function restEnd() { clearTimeout(rest); restAt = null; }
function layersAsked(x, y, touch) {
  var layers = JSON.parse(rack.layers());
  if (touch && !(layers[1] && !layers[1].dead)) return false;
  rack.letGo();
  layersOpen(x, y, layers);
  return true;
}
doc.addEventListener('pointerdown', function (e) {
  touched = e.pointerType === 'touch';
  restEnd();
  if (!touched || !e.isPrimary || !rack.onModel(e.target)) return;
  var x = e.clientX, y = e.clientY;
  restAt = [x, y];
  rest = setTimeout(function () { if (!menu) layersAsked(x, y, true); }, HOLD_MS);
}, true);
doc.addEventListener('pointerdown', function (e) { if (!e.isPrimary) restEnd(); }, true);
doc.addEventListener('pointermove', function (e) {
  if (restAt && Math.hypot(e.clientX - restAt[0], e.clientY - restAt[1]) > HOLD_SLOP) restEnd();
}, true);
['pointerup', 'pointercancel'].forEach(function (t) { doc.addEventListener(t, restEnd, true); });
doc.addEventListener('contextmenu', function (e) {
  // The terminal's layer marks all that is pressed on the model as handled: not asked here.
  if (e.shiftKey || !rack.onModel(e.target)) return;
  if (menu && touched || layersAsked(e.clientX, e.clientY, touched)) e.preventDefault();
});

// The window.

// bayPic is the bay called key as it looks now: a copy of it in copies of all it stands
// in, so that the rack's own styles find it, and with no ids on the page.
function bayPic(box, key) {
  var unit = rack.bay(key);
  if (!unit) return;
  var copy = unit.cloneNode(true);
  copy.classList.remove('bay-away');
  copy.style.width = unitW + 'px';
  copy.style.margin = '0';
  var from = unit.querySelectorAll('canvas,video,input,select'), to = copy.querySelectorAll('canvas,video,input,select');
  for (var i = 0; i < from.length; i++) {
    var a = from[i], b = to[i];
    if (a.tagName === 'INPUT') { b.checked = a.checked; if (a.type !== 'file') b.value = a.value; continue; }
    if (a.tagName === 'SELECT') { b.selectedIndex = a.selectedIndex; continue; }
    if (a.tagName === 'VIDEO') { b.removeAttribute('src'); continue; }
    if (!a.width || !a.height) continue;
    try { b.getContext('2d').drawImage(a, 0, 0); } catch (e) { /* a canvas that cannot be read stays dark */ }
  }
  var inner = copy;
  for (var p = unit.parentNode; p && p.nodeType === 1; p = p.parentNode) {
    var ctx = p.cloneNode(false);
    if (p === rack.frame) ctx.classList.add('with-bay');
    ctx.classList.remove('panelgl'); // the copy has its own knobs, and not the panel's picture of them
    ctx.style.cssText += ';display:contents!important';
    ctx.appendChild(inner);
    inner = ctx;
  }
  box.firstChild.appendChild(inner);
}

// picsDraw draws the bays one to a frame, so that the view is up at once.
function picsDraw() {
  if (!host) { drawing = []; return; }
  var t = drawing.shift();
  if (!t) return;
  bayPic(t.pic, t.key);
  earNumber(t);
  requestAnimationFrame(picsDraw);
}

function earNumber(t) {
  var ear = t.pic.querySelector('.runit-ear');
  if (!ear) return;
  if (t.n) ear.setAttribute('data-bay', t.n); else ear.removeAttribute('data-bay');
}

// tile is the bay b in the window: its picture, as wide as the others', and its name beside it.
function tile(b) {
  var t = tiles[b.key];
  var sig = b.modules.join('|');
  if (!t || t.sig !== sig) {
    t = tiles[b.key] = { key: b.key, sig: sig, el: el('div', 're-tile'), cap: el('div', 're-cap'), pic: el('div', 're-pic') };
    var scaled = el('div', 're-scaled');
    scaled.style.width = unitW + 'px';
    scaled.inert = true;
    t.pic.appendChild(scaled);
    if (drawing.push(t) === 1) requestAnimationFrame(picsDraw);
    t.el.tabIndex = 0;
    t.el.appendChild(t.pic);
    t.el.appendChild(t.cap);
    t.el.addEventListener('pointerdown', function (e) { grab(e, b.key); });
    t.el.addEventListener('keydown', function (e) { tileKey(e, b.key); });
  }
  t.cap.textContent = '';
  var line = el('div', 're-line');
  if (!b.away) line.appendChild(el('b', '', b.n));
  line.appendChild(el('span', 're-name', b.title));
  if (b.copy) line.appendChild(button('⧉', 'Another bay with these knobs, which stays on one layer', function () { act('back', b.copy); }, 're-do'));
  line.appendChild(b.away ?
    button('＋', 'Put this bay on the rack', function () { act('back', b.key); }, 're-do') :
    button('✕', 'Put this bay away. It goes on working', function () { act('away', b.key); }, 're-do'));
  t.cap.appendChild(line);
  t.cap.appendChild(el('div', 're-mods', b.modules.join(' · ')));
  t.el.title = b.away ? '' : 'Drag it to its place. A click shows it on the rack';
  t.el.classList.toggle('re-gone', !!b.away);
  t.el.setAttribute('aria-label', (b.away ? 'put away: ' : 'bay ' + b.n + ': ') + b.title + ', ' + b.modules.join(', '));
  t.n = b.n;
  earNumber(t);
  return t.el;
}

// act has the rack do what, and shows how it stands then.
function act(what, key, to) {
  var st = JSON.parse(rack.do(what, key || '', to || ''));
  if (host) show(st);
}

function show(st) {
  state = st;
  var at = root.activeElement, rackBox = root.querySelector('.re-rack'), shelf = root.querySelector('.re-shelf');
  rackBox.textContent = ''; shelf.textContent = '';
  st.bays.forEach(function (b) { (b.away ? shelf : rackBox).appendChild(tile(b)); });
  shelf.parentNode.style.display = st.bays.some(function (b) { return b.away; }) ? '' : 'none';
  setups();
  place();
  if (at && at.isConnected) at.focus({ preventScroll: true });
}

// setups are the named ones, and the standard rack before them.
function setups() {
  var row = root.querySelector('.re-setups');
  row.textContent = '';
  var std = button('STANDARD', 'Every bay, in the order the rack is made in', function () { act('standard'); });
  std.classList.toggle('on', state.standard);
  row.appendChild(std);
  state.setups.forEach(function (s) {
    var chip = el('span', 're-chip');
    var b = button(s, 'Stand the rack as “' + s + '”', function () { act('load', s); });
    b.classList.toggle('on', s === state.name && !state.standard);
    chip.appendChild(b);
    chip.appendChild(button('✕', 'Forget the setup “' + s + '”', function () { act('forget', s); }, 're-do'));
    row.appendChild(chip);
  });
}

// sizeFirst is the window's width at which all the bays of the rack are seen in it, if
// they can be read at that.
function sizeFirst() {
  var n = state.bays.filter(function (b) { return !b.away; }).length;
  var k = (innerHeight * 0.92 - BAR) / Math.max(1, n) / unitH;
  return Math.max(RACK_LEAST, Math.min(RACK_MOST, unitW * k)) + NAMES + 2 * PAD + 12;
}

// place gives the bays the width that the window has for them, one under another as on
// the rack.
function place() {
  var view = root.querySelector('.re-view'), s = Math.max(60, view.clientWidth - NAMES - 2 * PAD) / unitW;
  for (var key in tiles) {
    var t = tiles[key];
    t.pic.style.width = unitW * s + 'px';
    t.pic.style.height = unitH * s + 'px';
    t.pic.firstChild.style.transform = 'scale(' + s + ')';
  }
}

// keysInOrder are the bays of the rack, the top one first.
function keysInOrder() { return state.bays.filter(function (b) { return !b.away; }).map(function (b) { return b.key; }); }

function tileKey(e, key) {
  var keys = keysInOrder(), i = keys.indexOf(key), step = { ArrowUp: -1, ArrowDown: 1 }[e.key];
  if (e.target !== tiles[key].el) return;
  if (step && e.shiftKey && i >= 0) {
    if (i + step >= 0 && i + step < keys.length) act('put', key, step < 0 ? keys[i - 1] : keys[i + 2]);
  } else if (step) {
    var all = state.bays.filter(function (b) { return !b.away; }).concat(state.bays.filter(function (b) { return b.away; }));
    var next = all[all.findIndex(function (b) { return b.key === key; }) + step];
    if (next) tiles[next.key].el.focus();
    return e.preventDefault();
  } else if (e.key === 'Enter') goTo(key);
  else if (e.key === 'Delete' || e.key === 'Backspace') act('away', key);
  else if (e.key === 'Insert') act('back', key);
  else return;
  e.preventDefault();
  if (tiles[key]) tiles[key].el.focus();
}

// goTo has the page behind show the bay.
function goTo(key) {
  var unit = rack.bay(key);
  if (unit && !tiles[key].el.classList.contains('re-gone')) unit.scrollIntoView({ block: 'center', behavior: 'smooth' });
}

// grab takes a bay up: by any part of it with a mouse, and by its name with a finger,
// which scrolls by the rest.
function grab(e, key) {
  if (e.button || e.target.closest('button') || e.pointerType === 'touch' && !e.target.closest('.re-cap')) return;
  var t = tiles[key].el, view = root.querySelector('.re-view');
  drag = { key: key, x: e.clientX, y: e.clientY, el: t, id: e.pointerId, on: false, to: null, view: view, from: view.scrollTop, at: [e.clientX, e.clientY] };
  t.setPointerCapture(e.pointerId);
  t.addEventListener('pointermove', dragMove);
  t.addEventListener('pointerup', dragEnd);
  t.addEventListener('pointercancel', dragEnd);
}

function dragMove(e) {
  if (!drag || e.pointerId !== drag.id) return;
  drag.at = [e.clientX, e.clientY];
  if (!drag.on) {
    if (Math.hypot(e.clientX - drag.x, e.clientY - drag.y) < 5) return;
    drag.on = true;
    drag.el.classList.add('re-held');
    requestAnimationFrame(dragScroll);
  }
  dragShow();
}

function dragShow() {
  drag.el.style.transform = 'translate(' + (drag.at[0] - drag.x) + 'px,' + (drag.at[1] - drag.y + drag.view.scrollTop - drag.from) + 'px)';
  drag.to = dropAt(drag.at[0], drag.at[1]);
  markAt(drag.to);
}

// dragScroll brings up what is above or under, while a bay is held at the edge.
function dragScroll() {
  if (!drag || !drag.on) return;
  var r = drag.view.getBoundingClientRect(), y = drag.at[1], was = drag.view.scrollTop;
  var most = drag.view.scrollHeight - drag.view.clientHeight;
  var by = y < r.top + EDGE ? y - r.top - EDGE : y > r.bottom - EDGE ? y - r.bottom + EDGE : 0;
  drag.view.scrollTop = Math.max(0, Math.min(most, was + by / 4));
  if (drag.view.scrollTop !== was) dragShow();
  requestAnimationFrame(dragScroll);
}

// dropAt is where a bay let go at x, y goes: before which one, or away.
function dropAt(x, y) {
  var shelf = root.querySelector('.re-away'), r = shelf.getBoundingClientRect();
  if (r.height && y >= r.top) return { away: true };
  var keys = keysInOrder().filter(function (k) { return k !== drag.key; });
  if (!keys.length) return null;
  for (var i = 0; i < keys.length; i++) {
    var q = tiles[keys[i]].pic.getBoundingClientRect();
    if (y < q.top + q.height / 2) return { before: keys[i], box: q, y: q.top };
  }
  var last = tiles[keys[keys.length - 1]].pic.getBoundingClientRect();
  return { before: '', box: last, y: last.bottom };
}

function markAt(to) {
  root.querySelector('.re-away').classList.toggle('on', !!(to && to.away));
  if (!to || to.away) { mark.style.display = 'none'; return; }
  mark.style.cssText = 'left:' + (to.box.left - 4) + 'px;width:' + (to.box.width + 8) + 'px;top:' + (to.y - 2) + 'px';
}

function dragEnd(e) {
  if (!drag || e.pointerId !== drag.id) return;
  var d = drag, t = d.el;
  drag = null;
  t.removeEventListener('pointermove', dragMove);
  t.removeEventListener('pointerup', dragEnd);
  t.removeEventListener('pointercancel', dragEnd);
  t.classList.remove('re-held');
  t.style.transform = '';
  markAt(null);
  if (e.type === 'pointercancel') return;
  if (!d.on) { goTo(d.key); return; }
  if (!d.to) return;
  if (d.to.away) { act('away', d.key); return; }
  var gone = t.classList.contains('re-gone');
  act('put', d.key, d.to.before);
  if (gone) act('back', d.key);
}

// carry has the window follow a hand on its title.
function carry(win, bar) {
  var from = null;
  bar.addEventListener('pointerdown', function (e) {
    if (e.button || e.target.closest('button,input')) return;
    var r = win.getBoundingClientRect();
    from = [e.clientX - r.left, e.clientY - r.top];
    bar.setPointerCapture(e.pointerId);
  });
  bar.addEventListener('pointermove', function (e) {
    if (from) windowAt(win, e.clientX - from[0], e.clientY - from[1]);
  });
  ['pointerup', 'pointercancel'].forEach(function (t) { bar.addEventListener(t, function () { from = null; }); });
}

// windowAt puts the window at x, y, with its title on the page.
function windowAt(win, x, y) {
  win.style.left = Math.max(60 - win.offsetWidth, Math.min(x, innerWidth - 60)) + 'px';
  win.style.top = Math.max(0, Math.min(y, innerHeight - 40)) + 'px';
}

function fits() {
  var win = root.querySelector('.re-win'), r = win.getBoundingClientRect();
  windowAt(win, Math.min(r.left, innerWidth - r.width), Math.min(r.top, Math.max(0, innerHeight - r.height)));
  place();
}

function open() {
  if (host) { root.querySelector('.re-main').focus({ preventScroll: true }); return; }
  menuClose();
  was = doc.activeElement;
  state = JSON.parse(rack.open());
  var first = rack.bay((state.bays.filter(function (b) { return !b.away; })[0] || state.bays[0]).key);
  unitW = first.offsetWidth; unitH = first.offsetHeight;
  host = el('div'); host.id = 'rack-editor';
  root = host.attachShadow({ mode: 'open' });
  // The rack's own styles, so that the bays look as they do on it.
  [].forEach.call(doc.querySelectorAll('style,link[rel=stylesheet]'), function (s) { root.appendChild(s.cloneNode(true)); });
  root.appendChild(el('style', '', CSS));
  var win = el('div', 're-win'), head = el('div', 're-head'), bar = el('div', 're-bar'), view = el('div', 're-view'), low = el('div', 're-away');
  win.setAttribute('role', 'dialog');
  win.setAttribute('aria-label', 'The rack');
  head.appendChild(el('h1', '', 'RACK'));
  head.appendChild(button('UNDO', 'The rack as it was when this window was opened', function () { show(JSON.parse(rack.undo())); }));
  head.appendChild(button('DONE', 'Close this window (Escape)', close, 're-btn re-main'));
  var name = el('input', 're-in');
  name.type = 'text'; name.placeholder = 'name this setup'; name.maxLength = 32; name.autocomplete = 'off'; name.spellcheck = false;
  function save() { if (name.value.trim()) { act('save', name.value); name.value = ''; } }
  name.addEventListener('keydown', function (e) { if (e.key === 'Enter') save(); });
  bar.appendChild(el('div', 're-setups'));
  bar.appendChild(name);
  bar.appendChild(button('SAVE', 'Keep the rack as it stands under this name', save));
  low.appendChild(el('h2', '', 'NOT ON THE RACK'));
  low.appendChild(el('div', 're-shelf'));
  view.appendChild(el('div', 're-rack'));
  view.appendChild(low);
  win.appendChild(head); win.appendChild(bar); win.appendChild(view);
  root.appendChild(win);
  mark = el('div', 're-mark'); mark.style.display = 'none';
  root.appendChild(mark);
  // No key or press in it goes on to the terminal, the Keys or the rack.
  ['keydown', 'keyup', 'keypress'].forEach(function (t) {
    host.addEventListener(t, function (e) {
      if (t === 'keydown' && e.key === 'Escape') { e.preventDefault(); close(); }
      e.stopPropagation();
    });
  });
  ['pointerdown', 'mousedown', 'touchstart', 'wheel', 'dblclick', 'click'].forEach(function (t) {
    host.addEventListener(t, function (e) { menuClose(); e.stopPropagation(); }, { passive: true });
  });
  host.addEventListener('contextmenu', function (e) { if (!root.activeElement || root.activeElement.tagName !== 'INPUT') e.preventDefault(); });
  doc.body.appendChild(host);
  win.style.width = Math.min(innerWidth - 8, sizeFirst()) + 'px';
  show(state);
  windowAt(win, innerWidth - win.offsetWidth - Math.min(24, (innerWidth - win.offsetWidth) / 2), Math.max(0, (innerHeight - win.offsetHeight) / 2));
  carry(win, head);
  sized = new ResizeObserver(place);
  sized.observe(view);
  addEventListener('resize', fits);
  root.querySelector('.re-main').focus({ preventScroll: true });
}

function close() {
  if (!host) return;
  removeEventListener('resize', fits);
  sized.disconnect();
  host.remove();
  host = root = state = sized = null; tiles = {}; drag = null;
  if (was && was !== doc.body && was.isConnected) was.focus({ preventScroll: true });
}

var CSS = [
  ':host{position:fixed;inset:0;z-index:100008;pointer-events:none;}',
  '.re-win{position:fixed;left:0;top:0;display:flex;flex-direction:column;box-sizing:border-box;min-width:260px;min-height:180px;max-width:100vw;max-height:96vh;overflow:hidden;resize:both;pointer-events:auto;background:#12171c;border:1px solid #4a5864;border-radius:6px;box-shadow:0 14px 50px rgba(0,0,0,.75);color:#cfd6dd;font:12px/1.3 "Chakra Petch",sans-serif;user-select:none;-webkit-user-select:none;}',
  '.re-head{flex:none;display:flex;align-items:center;gap:8px;padding:6px 10px;background:#1a2127;cursor:move;touch-action:none;}',
  '.re-head h1{flex:1;margin:0;font:600 15px/1 "Chakra Petch",sans-serif;letter-spacing:.14em;color:#e8edf1;}',
  '.re-away h2{margin:0 0 8px;font:600 12px/1 "Chakra Petch",sans-serif;letter-spacing:.14em;color:#8fa0ae;}',
  '.re-bar{flex:none;display:flex;flex-wrap:wrap;align-items:center;gap:6px;padding:8px 10px;border-bottom:1px solid #2c353d;}',
  '.re-setups{display:flex;flex-wrap:wrap;gap:6px;}',
  '.re-win button{font:600 12px/1 "Chakra Petch",sans-serif;letter-spacing:.06em;color:#cfd6dd;background:#20272d;border:1px solid #3b4751;border-radius:3px;cursor:pointer;margin:0;}',
  '.re-win .re-btn{min-height:26px;padding:0 10px;}',
  '.re-win button:hover{background:#2b353d;color:#fff;}.re-win button:focus-visible,.re-tile:focus-visible{outline:2px solid #ffb400;outline-offset:1px;}',
  '.re-win .re-btn.on{border-color:#ffb400;color:#ffcf66;}.re-win .re-main{background:#31506b;border-color:#5b86ab;color:#fff;}',
  '.re-chip{display:inline-flex;}.re-chip .re-btn{border-radius:3px 0 0 3px;}.re-chip .re-do{min-width:24px;border-radius:0 3px 3px 0;border-left:0;}',
  '.re-win .re-in{flex:1;box-sizing:border-box;min-width:110px;height:26px;margin:0;padding:1px 8px;border:1px solid #3b4751;border-radius:3px;background:#0b0f12;color:#e8f1fa;font:13px "B612 Mono",monospace;outline:none;}',
  '.re-in:focus{border-color:#ffb400;}',
  '.re-view{flex:1;min-height:0;overflow:hidden auto;scrollbar-gutter:stable;padding:' + PAD + 'px;box-sizing:border-box;}',
  '.re-rack{display:flex;flex-direction:column;gap:1px;}.re-shelf{display:flex;flex-direction:column;gap:6px;}',
  '.re-away{margin:12px -' + PAD + 'px -' + PAD + 'px;padding:10px ' + PAD + 'px;border-top:1px dashed #3b4751;}.re-away.on{background:rgba(255,180,0,.14);}',
  '.re-tile{display:flex;align-items:center;gap:8px;cursor:grab;}.re-tile:hover .re-pic{box-shadow:0 0 0 1px #ffb400;z-index:1;}',
  '.re-tile.re-held{cursor:grabbing;position:relative;z-index:2;opacity:.85;filter:drop-shadow(0 8px 14px #000);pointer-events:none;}',
  '.re-cap{flex:1;min-width:0;touch-action:none;overflow:hidden;}',
  '.re-line{display:flex;align-items:center;gap:5px;white-space:nowrap;}',
  '.re-line b{color:#ffb400;font-size:13px;}.re-name{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;color:#e8edf1;letter-spacing:.06em;}',
  '.re-mods{overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:#8fa0ae;font-size:11px;}',
  '.re-win .re-do{flex:none;min-width:20px;height:18px;padding:0 4px;font-size:11px;}',
  '.re-pic{flex:none;position:relative;overflow:hidden;contain:strict;}.re-gone .re-pic{opacity:.5;}',
  '.re-scaled{position:absolute;left:0;top:0;transform-origin:0 0;pointer-events:none;}',
  '.re-mark{position:fixed;height:4px;border-radius:2px;background:#ffb400;box-shadow:0 0 10px #ffb400;pointer-events:none;z-index:3;}',
  '@media (pointer:coarse){.re-win .re-btn{min-height:36px;}.re-win .re-do{min-width:32px;height:28px;}}',
].join('\n');

return { open: open, close: close, menu: menuOpen };

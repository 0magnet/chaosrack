// The page's half of the rack editor (rackeditor_js.go): the menu of the right button,
// and the view of all the bays, drawn small from the rack itself. rack is the Go half:
// frame, open, undo, do, bay and keyOf.
var doc = document, menu = null, host = null, root = null, state = null, was = null;
var tiles = {}, drawing = [], unitW = 1, unitH = 1, drag = null, mark = null;
var HOLD_MS = 600, HOLD_SLOP = 8, TILE_GAP = 14, CAPTION = 24, SMALL = 0.14;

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

function menuOpen(x, y, key) {
  menuClose();
  menu = el('div', 'rack-menu');
  function entry(text, press) {
    var b = el('button', '', text);
    b.type = 'button';
    b.addEventListener('click', function () { menuClose(); press(); });
    menu.appendChild(b);
    return b;
  }
  var now = JSON.parse(rack.do('', '', '')), bay = now.bays.filter(function (b) { return b.key === key; })[0];
  entry('Edit the rack…', open).title = rack.title;
  if (bay && now.bays.filter(function (b) { return !b.away; }).length > 1) {
    entry('Put bay ' + bay.n + ' away', function () { rack.do('away', key, ''); });
  }
  if (!now.standard) entry('Standard rack', function () { rack.do('standard', '', ''); });
  now.setups.forEach(function (s) {
    if (s !== now.name) entry('Setup: ' + s, function () { rack.do('load', s, ''); });
  });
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

// The view.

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

// tile is the bay b in the view: its caption over its picture.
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
    t.el.appendChild(t.cap);
    t.el.appendChild(t.pic);
    t.el.addEventListener('pointerdown', function (e) { grab(e, b.key); });
    t.el.addEventListener('keydown', function (e) { tileKey(e, b.key); });
  }
  var grip = el('span', 're-grip', '⠿');
  grip.title = 'Drag the bay to its place';
  t.cap.textContent = '';
  t.cap.appendChild(grip);
  if (!b.away) t.cap.appendChild(el('b', '', b.n));
  t.cap.appendChild(el('span', 're-name', b.title));
  t.cap.appendChild(el('span', 're-mods', b.modules.join(' · ')));
  t.cap.appendChild(b.away ?
    button('＋', 'Put this bay back in the rack', function () { act('back', b.key); }, 're-do') :
    button('✕', 'Put this bay away. It goes on working', function () { act('away', b.key); }, 're-do'));
  t.el.classList.toggle('re-gone', !!b.away);
  t.el.setAttribute('aria-label', (b.away ? 'put away: ' : 'bay ' + b.n + ': ') + b.title + ', ' + b.modules.join(', '));
  t.n = b.n;
  earNumber(t);
  return t.el;
}

// act has the rack do what, and shows how it stands then.
function act(what, key, to) { show(JSON.parse(rack.do(what, key || '', to || ''))); }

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
  var std = button('STANDARD RACK', 'Every bay, in the order the rack is made in', function () { act('standard'); });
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

// place gives the tiles the size at which all of them are seen, in as many columns as
// that takes, and no smaller than can be read.
function place() {
  var rackBox = root.querySelector('.re-rack'), view = root.querySelector('.re-view');
  var n = rackBox.children.length, away = root.querySelector('.re-shelf').children.length;
  var w = view.clientWidth - 2 * TILE_GAP, h = view.clientHeight - 2 * TILE_GAP, best = { k: 0, cols: 1, rows: n };
  var small = away ? Math.min(0.16, (w - TILE_GAP) / 2 / unitW) : 0;
  if (away) h -= 48 + Math.ceil(away / Math.floor((w + TILE_GAP) / (unitW * small + TILE_GAP))) * (unitH * small + CAPTION + TILE_GAP);
  for (var cols = 1; cols <= Math.max(1, n); cols++) {
    var rows = Math.ceil(n / cols), wide = Math.min(1, ((w + TILE_GAP) / cols - TILE_GAP) / unitW);
    var k = Math.min(wide, ((h + TILE_GAP) / rows - TILE_GAP - CAPTION) / unitH);
    if (k > best.k + 1e-3) best = { k: k, cols: cols, rows: rows };
  }
  if (best.k < SMALL) { // not all of them fit: they scroll
    var fit = Math.max(1, Math.floor((w + TILE_GAP) / (unitW * SMALL + TILE_GAP)));
    best = { k: Math.min(SMALL, w / unitW), cols: fit, rows: Math.ceil(n / fit) };
  }
  rackBox.style.gridTemplateRows = 'repeat(' + best.rows + ',auto)';
  for (var key in tiles) {
    var t = tiles[key], s = t.el.classList.contains('re-gone') ? small : best.k;
    t.pic.style.width = unitW * s + 'px';
    t.pic.style.height = unitH * s + 'px';
    t.pic.firstChild.style.transform = 'scale(' + s + ')';
    t.el.style.width = unitW * s + 'px';
  }
}

// keysInOrder are the bays of the rack, the top one first.
function keysInOrder() { return state.bays.filter(function (b) { return !b.away; }).map(function (b) { return b.key; }); }

function tileKey(e, key) {
  var keys = keysInOrder(), i = keys.indexOf(key), step = { ArrowUp: -1, ArrowLeft: -1, ArrowDown: 1, ArrowRight: 1 }[e.key];
  if (e.target !== tiles[key].el) return;
  if (step && e.shiftKey && i >= 0) {
    if (i + step >= 0 && i + step < keys.length) act('put', key, step < 0 ? keys[i - 1] : keys[i + 2]);
  } else if (step) {
    var all = state.bays.filter(function (b) { return !b.away; }).concat(state.bays.filter(function (b) { return b.away; }));
    var next = all[all.findIndex(function (b) { return b.key === key; }) + step];
    if (next) tiles[next.key].el.focus();
    return e.preventDefault();
  } else if (e.key === 'Delete' || e.key === 'Backspace') act('away', key);
  else if (e.key === 'Insert') act('back', key);
  else return;
  e.preventDefault();
  if (tiles[key]) tiles[key].el.focus();
}

// grab takes a bay up: by any part of it with a mouse, and by its caption with a
// finger, which scrolls by the rest.
function grab(e, key) {
  if (e.button || e.target.closest('button') || e.pointerType === 'touch' && !e.target.closest('.re-cap')) return;
  var t = tiles[key].el;
  drag = { key: key, x: e.clientX, y: e.clientY, el: t, id: e.pointerId, on: false, to: null };
  t.setPointerCapture(e.pointerId);
  t.addEventListener('pointermove', dragMove);
  t.addEventListener('pointerup', dragEnd);
  t.addEventListener('pointercancel', dragEnd);
}

function dragMove(e) {
  if (!drag || e.pointerId !== drag.id) return;
  var dx = e.clientX - drag.x, dy = e.clientY - drag.y;
  if (!drag.on && Math.hypot(dx, dy) < 5) return;
  drag.on = true;
  drag.el.classList.add('re-held');
  drag.el.style.transform = 'translate(' + dx + 'px,' + dy + 'px)';
  drag.to = dropAt(e.clientX, e.clientY);
  markAt(drag.to);
}

// dropAt is where a bay let go at x, y goes: before which one, or away.
function dropAt(x, y) {
  var shelf = root.querySelector('.re-shelf').parentNode, r = shelf.getBoundingClientRect();
  if (r.height && y >= r.top) return { away: true };
  var near = null, least = Infinity, keys = keysInOrder();
  keys.forEach(function (k, i) {
    if (k === drag.key) return;
    var q = tiles[k].el.getBoundingClientRect();
    var d = Math.hypot(x - Math.max(q.left, Math.min(x, q.right)), y - Math.max(q.top, Math.min(y, q.bottom)));
    if (d < least) { least = d; near = { key: k, i: i, after: y > q.top + q.height / 2, box: q }; }
  });
  if (!near) return null;
  return { before: near.after ? keys[near.i + 1] || '' : near.key, box: near.box, after: near.after };
}

function markAt(to) {
  root.querySelector('.re-away').classList.toggle('on', !!(to && to.away));
  if (!to || to.away) { mark.style.display = 'none'; return; }
  mark.style.cssText = 'left:' + to.box.left + 'px;width:' + to.box.width + 'px;top:' +
    ((to.after ? to.box.bottom + TILE_GAP / 2 : to.box.top - TILE_GAP / 2) - 2) + 'px';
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
  if (!d.on || !d.to || e.type === 'pointercancel') return;
  if (d.to.away) { act('away', d.key); return; }
  var gone = t.classList.contains('re-gone');
  if (d.to.before !== d.key) act('put', d.key, d.to.before);
  if (gone) act('back', d.key);
}

function open() {
  if (host) return;
  menuClose();
  was = doc.activeElement;
  var st = JSON.parse(rack.open()), first = rack.bay((st.bays.filter(function (b) { return !b.away; })[0] || st.bays[0]).key);
  unitW = first.offsetWidth; unitH = first.offsetHeight;
  host = el('div'); host.id = 'rack-editor';
  root = host.attachShadow({ mode: 'open' });
  // The rack's own styles, so that the bays look as they do on it.
  [].forEach.call(doc.querySelectorAll('style,link[rel=stylesheet]'), function (s) { root.appendChild(s.cloneNode(true)); });
  root.appendChild(el('style', '', CSS));
  var all = el('div', 're-all'), bar = el('div', 're-bar'), view = el('div', 're-view'), low = el('div', 're-away');
  bar.appendChild(el('h1', '', 'RACK'));
  bar.appendChild(el('div', 're-setups'));
  var name = el('input', 're-in');
  name.type = 'text'; name.placeholder = 'name this setup'; name.maxLength = 32; name.autocomplete = 'off'; name.spellcheck = false;
  function save() { if (name.value.trim()) { act('save', name.value); name.value = ''; } }
  name.addEventListener('keydown', function (e) { if (e.key === 'Enter') save(); });
  bar.appendChild(name);
  bar.appendChild(button('SAVE', 'Keep the rack as it stands under this name', save));
  bar.appendChild(el('span', 're-room'));
  bar.appendChild(button('UNDO', 'The rack as it was when this view was opened', function () { show(JSON.parse(rack.undo())); }));
  bar.appendChild(button('DONE', 'Back to the rack (Escape)', close, 're-btn re-main'));
  low.appendChild(el('h2', '', 'PUT AWAY'));
  low.appendChild(el('div', 're-shelf'));
  view.appendChild(el('div', 're-rack'));
  view.appendChild(low);
  all.appendChild(bar); all.appendChild(view);
  mark = el('div', 're-mark'); mark.style.display = 'none';
  all.appendChild(mark);
  root.appendChild(all);
  // No key or press goes on to the terminal, the Keys or the rack under it.
  ['keydown', 'keyup', 'keypress'].forEach(function (t) {
    host.addEventListener(t, function (e) {
      if (t === 'keydown' && e.key === 'Escape') { e.preventDefault(); close(); }
      e.stopPropagation();
    });
  });
  ['pointerdown', 'mousedown', 'touchstart', 'wheel', 'dblclick', 'click'].forEach(function (t) {
    host.addEventListener(t, function (e) { e.stopPropagation(); }, { passive: true });
  });
  host.addEventListener('contextmenu', function (e) { if (!root.activeElement || root.activeElement.tagName !== 'INPUT') e.preventDefault(); });
  doc.body.appendChild(host);
  show(st);
  addEventListener('resize', place);
  root.querySelector('.re-main').focus({ preventScroll: true });
}

function close() {
  if (!host) return;
  removeEventListener('resize', place);
  host.remove();
  host = root = state = null; tiles = {}; drag = null;
  if (was && was !== doc.body && was.isConnected) was.focus({ preventScroll: true });
}

var CSS = [
  ':host{position:fixed;inset:0;z-index:100010;}',
  '.re-all{position:absolute;inset:0;display:flex;flex-direction:column;background:radial-gradient(ellipse at 50% 30%,#1b222a,#0a0d10 75%);color:#cfd6dd;font:12px/1.3 "Chakra Petch",sans-serif;user-select:none;-webkit-user-select:none;}',
  '.re-bar{flex:none;display:flex;flex-wrap:wrap;align-items:center;gap:8px;padding:8px 14px;background:#121619;border-bottom:1px solid #2c353d;}',
  '.re-bar h1,.re-away h2{margin:0 6px 0 0;font:600 15px/1 "Chakra Petch",sans-serif;letter-spacing:.14em;color:#e8edf1;}',
  '.re-away h2{font-size:12px;color:#8fa0ae;margin:0 0 8px;}',
  '.re-setups{display:flex;flex-wrap:wrap;gap:8px;}.re-room{flex:1;}',
  '.re-all button{font:600 12px/1 "Chakra Petch",sans-serif;letter-spacing:.06em;color:#cfd6dd;background:#20272d;border:1px solid #3b4751;border-radius:3px;cursor:pointer;margin:0;}',
  '.re-all .re-btn{min-height:28px;padding:0 11px;}',
  '.re-all button:hover{background:#2b353d;color:#fff;}.re-all button:focus-visible,.re-tile:focus-visible{outline:2px solid #ffb400;outline-offset:2px;}',
  '.re-all .re-btn.on{border-color:#ffb400;color:#ffcf66;}.re-all .re-main{background:#31506b;border-color:#5b86ab;color:#fff;}',
  '.re-chip{display:inline-flex;}.re-chip .re-btn{border-radius:3px 0 0 3px;}.re-chip .re-do{min-width:24px;border-radius:0 3px 3px 0;border-left:0;}',
  '.re-all .re-in{box-sizing:border-box;width:170px;height:28px;margin:0;padding:1px 8px;border:1px solid #3b4751;border-radius:3px;background:#0b0f12;color:#e8f1fa;font:13px "B612 Mono",monospace;outline:none;}',
  '.re-in:focus{border-color:#ffb400;}',
  '.re-view{flex:1;min-height:0;overflow:auto;padding:14px;box-sizing:border-box;}',
  '.re-rack{display:grid;grid-auto-flow:column;gap:14px;justify-content:center;}',
  '.re-shelf{display:flex;flex-wrap:wrap;gap:14px;}',
  '.re-away{margin-top:14px;padding-top:12px;border-top:1px dashed #3b4751;}.re-away.on{background:rgba(255,180,0,.1);}',
  '.re-tile{cursor:grab;border-radius:3px;}.re-tile.re-held{cursor:grabbing;position:relative;z-index:2;opacity:.85;filter:drop-shadow(0 10px 18px #000);pointer-events:none;}',
  '.re-cap{display:flex;align-items:center;gap:7px;height:22px;margin-bottom:2px;touch-action:none;white-space:nowrap;}',
  '.re-cap b{color:#ffb400;font-size:14px;}.re-grip{color:#65737f;}.re-name{color:#e8edf1;letter-spacing:.06em;}',
  '.re-mods{flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis;color:#8fa0ae;font-size:11px;}',
  '.re-all .re-do{flex:none;min-width:22px;height:20px;padding:0 5px;font-size:11px;}',
  '.re-pic{position:relative;overflow:hidden;contain:strict;border-radius:2px;box-shadow:0 2px 8px rgba(0,0,0,.6);}.re-gone .re-pic{opacity:.45;}',
  '.re-scaled{position:absolute;left:0;top:0;transform-origin:0 0;pointer-events:none;}',
  '.re-mark{position:fixed;height:4px;border-radius:2px;background:#ffb400;box-shadow:0 0 10px #ffb400;pointer-events:none;z-index:3;}',
  '@media (pointer:coarse){.re-all .re-btn{min-height:38px;}.re-all .re-do{min-width:32px;}}',
].join('\n');

return { open: open, close: close, menu: menuOpen };

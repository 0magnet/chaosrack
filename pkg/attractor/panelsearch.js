// The page's half of the search for the panel's controls (panelsearch_js.go):
// the field over the panel's bar with its list, the mark over the control that
// was picked, and the fields of the Info window and of the manual page. rack is
// the Go half: read, find, pick, and phone, which shows a phone the module.
var doc = document, box = null, field = null, list = null, glass = null, was = null, rows = [], at = 0;
var LIST_MOST = 8;

function el(tag, cls, text) {
  var e = doc.createElement(tag);
  if (cls) e.className = cls;
  if (text) e.textContent = text;
  return e;
}

// keysKept has input's keys go no further: the terminal, the Keys and the games
// hear none of them.
function keysKept(input) {
  ['keydown', 'keyup', 'keypress'].forEach(function (t) {
    input.addEventListener(t, function (e) { e.stopPropagation(); });
  });
}

function input(title) {
  var f = el('input', 'cr-find-in');
  f.type = 'text'; f.placeholder = 'find a control'; f.title = title;
  f.autocomplete = 'off'; f.spellcheck = false;
  f.setAttribute('autocapitalize', 'off');
  f.setAttribute('enterkeyhint', 'go');
  keysKept(f);
  return f;
}

// row is one thing found: its address, label and module, and under them the
// first words of the manual, or with whole all it says.
function row(r, whole) {
  var e = el('div', 'cr-find-row');
  var a = el('div', 'cr-find-a');
  a.appendChild(el('b', '', r.a || (r.k === 1 ? 'MODEL' : '–')));
  a.appendChild(el('span', 'cr-find-l', r.l || r.id));
  a.appendChild(el('i', '', r.o ? 'on ' + r.o : r.m));
  e.appendChild(a);
  if (r.t || r.h) e.appendChild(el('div', whole ? 'cr-find-t' : 'cr-find-h', whole && r.t || r.h));
  return e;
}

function chosen(n) {
  at = Math.max(0, Math.min(rows.length - 1, n));
  [].forEach.call(list.querySelectorAll('.cr-find-row'), function (e, i) {
    e.classList.toggle('on', i === at);
    if (i === at) e.scrollIntoView({ block: 'nearest' });
  });
}

// show lists rs, under what there is to say.
function show(rs, say) {
  rows = rs;
  list.textContent = '';
  if (say) list.appendChild(el('div', 'cr-find-say', say));
  rs.forEach(function (r, i) {
    var e = row(r);
    e.addEventListener('click', function () { pick(i); });
    e.addEventListener('mousemove', function () { if (at !== i) chosen(i); });
    list.appendChild(e);
  });
  list.style.display = say || rs.length ? '' : 'none';
  chosen(0);
  place();
}

function typed() {
  var q = field.value.trim();
  if (!q) { show([]); return; }
  var rs = JSON.parse(rack.find(q, LIST_MOST, false));
  show(rs, rs.length ? '' : 'nothing on the panel has these words');
}

// place puts the field left of the glass, over the bar, and the list by it on the
// side with more room, clear of an on-screen keyboard.
function place() {
  if (!box) return;
  var g = glass.getBoundingClientRect(), bar = (glass.closest('.rack-bar') || glass).getBoundingClientRect();
  if (!g.width) { close(false); return; }
  var vv = window.visualViewport, top = vv ? vv.offsetTop : 0, bottom = top + (vv ? vv.height : innerHeight);
  var fh = Math.max(bar.height, field.offsetHeight), edge = bar.width > g.width ? Math.max(0, bar.left) : 0;
  var w = Math.min(320, g.left - edge - 6);
  var x = g.left - w - 3, y = g.top + g.height / 2 - fh / 2;
  if (w < 120) { // no room left of the glass: beside the bar
    w = Math.min(320, innerWidth - 8);
    x = Math.max(4, Math.min(bar.left, innerWidth - w - 4));
    y = bar.top - fh - 3;
    if (y < top) y = bar.bottom + 3;
  }
  field.style.cssText = 'left:' + x + 'px;top:' + y + 'px;width:' + w + 'px';
  var under = bottom - (y + fh), over = y - top, down = under >= 220 || under >= over;
  var lw = Math.min(460, innerWidth - 8), lx = Math.max(4, Math.min(x, innerWidth - lw - 4));
  list.style.left = lx + 'px'; list.style.width = lw + 'px';
  list.style.maxHeight = Math.max(80, (down ? under : over) - 8) + 'px';
  list.style.top = down ? (y + fh + 2) + 'px' : '';
  list.style.bottom = down ? '' : (innerHeight - y + 2) + 'px';
}

function open(k) {
  if (box) { close(true); return; }
  glass = k;
  was = doc.activeElement;
  box = el('div', 'cr-find');
  field = input('Words of a label, a module or the manual, or an address as 9.4.3');
  list = el('div', 'cr-find-list');
  list.style.display = 'none';
  // A press on the list leaves the caret in the field.
  list.addEventListener('mousedown', function (e) { e.preventDefault(); });
  ['pointerdown', 'mousedown', 'touchstart', 'wheel', 'dblclick'].forEach(function (t) {
    box.addEventListener(t, function (e) { e.stopPropagation(); }, { passive: true });
  });
  field.addEventListener('keydown', function (e) {
    if (e.isComposing) return;
    switch (e.key) {
      case 'Escape': close(true); break;
      case 'ArrowDown': chosen(at + 1); break;
      case 'ArrowUp': chosen(at - 1); break;
      case 'Enter': if (rows.length) pick(at); break;
      default: return;
    }
    e.preventDefault();
  });
  field.addEventListener('input', typed);
  box.appendChild(field);
  box.appendChild(list);
  doc.body.appendChild(box);
  k.classList.add('on');
  place();
  field.focus({ preventScroll: true });
  // Read after the field is up, so that a slow machine shows it at once.
  setTimeout(function () { rack.read(); if (box && field.value) typed(); }, 0);
}

// close takes the field away. With back the keys go where they were.
function close(back) {
  if (!box) return;
  box.remove();
  glass.classList.remove('on');
  box = null; rows = [];
  if (back) keysTo(was);
}

// keysTo gives the keys to what had them, or to the terminal.
function keysTo(to) {
  if (!to || to === doc.body || !to.isConnected) {
    // A finger's terminal is not given the keys: its keyboard would come up.
    to = matchMedia('(pointer:coarse)').matches ? null : doc.querySelector('#instrument textarea.xterm-helper-textarea');
  }
  if (to && to.focus) to.focus({ preventScroll: true });
}

doc.addEventListener('pointerdown', function (e) {
  if (box && !field.value.trim() && !box.contains(e.target) && !glass.contains(e.target)) close(false);
}, true);
// A terminal keeps the keys it has when its panel is pressed, so the field gives
// them up only to what was pressed.
addEventListener('resize', place);
if (window.visualViewport) visualViewport.addEventListener('resize', place);

// pick goes to row i: to the control, or on to the model it is on.
function pick(i) {
  var a = JSON.parse(rack.pick(rows[i].i));
  if (a.say) { show(a.rows || [], a.say); return; }
  close(true);
  if (a.loc || a.id) go(a);
}

function shown(e) { return !!(e && !e.closest('.bay-away') && e.getClientRects().length && e.getBoundingClientRect().width); }

// part is where a control stands: its cell by its address, or the control itself
// where the cell is a whole matrix of them.
function part(a) {
  var c = a.id && doc.getElementById(a.id), cell = null;
  if (a.loc) cell = [].filter.call(doc.querySelectorAll('[data-loc="' + a.loc + '"],.sect[data-mloc="' + a.loc + '"]'), shown)[0];
  if (!cell && c) cell = c.closest('[data-loc]');
  if (!shown(cell)) return null;
  var m = cell.closest('.sect'), own = c && (shown(c) ? c : c.closest('label'));
  if (m && m !== cell && own && cell.contains(own) && shown(own) && cell.offsetHeight > m.offsetHeight / 2) return own;
  return cell;
}

// go brings the control on the panel into view and marks it.
function go(a) {
  var show = doc.getElementById('panel-toggle'), tries = 20;
  if (!show || !away() && !rack.covered()) { arrive(a); return; }
  show.click();
  (function wait() { // the terminal lays its window out again
    if (away() && tries--) { setTimeout(wait, 100); return; }
    setTimeout(function () { arrive(a); }, 100);
  })();
}

// away reports whether the panel is hidden.
function away() {
  return doc.body.classList.contains('rack-window-hidden') || !shown(doc.querySelector('.rack-frame'));
}

function arrive(a) {
  // A phone shows one module, so there the control may be hidden until it is asked for.
  var any = (a.id && doc.getElementById(a.id)) || (a.loc && doc.querySelector('[data-loc="' + a.loc + '"],.sect[data-mloc="' + a.loc + '"]'));
  // A control may be a hidden input, so its cell says where it is.
  var phone = any && rack.phone(any.closest('[data-loc]') || any), e = part(a);
  if (!e) return;
  if (!phone) scroll(e);
  infoAside(e);
  mark(e);
}

// infoAside switches the Info window off where it lies over e, as on a phone.
function infoAside(e) {
  var w = doc.getElementById('info-window'), on = doc.getElementById('show-info');
  if (!shown(w) || !on || !on.checked) return;
  var a = w.getBoundingClientRect(), b = e.getBoundingClientRect();
  if (a.left < b.right && b.left < a.right && a.top < b.bottom && b.top < a.bottom) on.click();
}

// scroll puts e in the middle of what it scrolls in, and moves nothing else.
function scroll(e) {
  for (var p = e.parentElement; p && p !== doc.body; p = p.parentElement) {
    var o = getComputedStyle(p);
    var v = /auto|scroll/.test(o.overflowY) && p.scrollHeight > p.clientHeight + 1;
    var h = /auto|scroll/.test(o.overflowX) && p.scrollWidth > p.clientWidth + 1;
    if (!v && !h) continue;
    var r = e.getBoundingClientRect(), q = p.getBoundingClientRect();
    if (v) p.scrollTop += r.top + r.height / 2 - q.top - p.clientHeight / 2;
    if (h && (r.left < q.left || r.right > q.left + p.clientWidth)) p.scrollLeft += r.left + r.width / 2 - q.left - p.clientWidth / 2;
  }
}

// mark frames e for two seconds, over the panel, wherever it is drawn meanwhile.
var MARK_FOR = 2000;
function mark(e) {
  [].forEach.call(doc.querySelectorAll('.cr-find-mark'), function (m) { m.remove(); });
  var m = el('div', 'cr-find-mark'), began = performance.now();
  doc.body.appendChild(m);
  (function follow() {
    var r = e.getBoundingClientRect(), t = performance.now() - began;
    if (t > MARK_FOR || !m.isConnected) { m.remove(); return; }
    m.style.cssText = 'left:' + (r.left - 4) + 'px;top:' + (r.top - 4) + 'px;width:' + (r.width + 8) + 'px;height:' + (r.height + 8) + 'px;opacity:' + Math.min(1, (MARK_FOR - t) / 300);
    requestAnimationFrame(follow);
  })();
}

// finder is a field at the top of host that lists into found while words are in it,
// and has host say so by the class finding. each gives a row its press.
function finder(host, found, most, whole, each) {
  var f = input('Words of the manual, or an address as 9.4.3');
  f.placeholder = 'find in the manual';
  var before = null;
  f.addEventListener('focus', function (e) { before = e.relatedTarget; if (!f.value) rack.read(); });
  function list() {
    var q = f.value.trim();
    host.classList.toggle('finding', !!q);
    found.textContent = '';
    if (!q) return;
    var n = 0;
    JSON.parse(rack.find(q, most, true)).forEach(function (r) {
      var e = row(r, whole);
      if (each(e, r)) { found.appendChild(e); n++; }
    });
    if (!n) found.appendChild(el('div', 'cr-find-say', 'nothing in the manual has these words'));
  }
  f.addEventListener('input', list);
  f.addEventListener('keydown', function (e) {
    if (e.isComposing) return;
    if (e.key === 'Enter') { var one = found.querySelector('.cr-find-row'); if (one) one.click(); }
    if (e.key === 'Escape') { if (f.value) { f.value = ''; list(); } else f.keysBack(); }
  });
  f.keysBack = function () { f.blur(); keysTo(before); };
  return f;
}

return {
  toggle: open,
  title: rack.title,
  glass: '<svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="6.5" cy="6.5" r="4.5"/><path d="M10 10l4.5 4.5"/></svg>',

  // places are the addresses of the controls asked for, [id, a switch], as JSON
  // both ways: one call, where one for each control takes a second on a slow machine.
  places: function (asked) {
    return JSON.stringify(JSON.parse(asked).map(function (p) {
      var e = doc.getElementById(p[0]);
      if (!e) return '';
      if (p[1] && e.closest('[hidden]')) { // the button that drives it (switchFace)
        var bs = [].slice.call(doc.querySelectorAll('[data-drives~="' + p[0] + '"]'));
        e = bs.filter(function (b) { return b.offsetParent; })[0] || bs[0] || e;
      }
      var c = e.closest('[data-loc]');
      return c ? c.getAttribute('data-loc') : '';
    }));
  },

  // info gives the Info window's body its field, once.
  info: function (body) {
    if (body.querySelector('.info-find')) return;
    var top = el('div', 'info-find'), found = el('div', 'info-found');
    var f = finder(body, found, 60, true, function (e, r) {
      e.addEventListener('click', function () {
        var a = JSON.parse(rack.pick(r.i));
        var old = e.querySelector('.cr-find-say');
        if (old) old.remove();
        if (a.say) { e.appendChild(el('div', 'cr-find-say', a.say)); return; }
        f.keysBack();
        if (a.loc || a.id) go(a);
      });
      return true;
    });
    top.appendChild(f);
    body.insertBefore(found, body.firstChild);
    body.insertBefore(top, found);
  },

  // manual gives the manual page's chapters a field: what is found has a place on
  // the page to go to.
  manual: function (nav) {
    var found = el('div', 'nav-found');
    var f = finder(nav, found, 40, false, function (e, r) {
      var to = doc.getElementById(r.k === 1 ? 'model-' + r.id : r.o ? 'model-' + r.ok : r.a ? 'c-' + r.a.replace(/\./g, '-') : '');
      if (to) e.addEventListener('click', function () { to.scrollIntoView(); });
      return !!to;
    });
    nav.querySelector('.brand').after(f, found);
  }
};

//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"sync"
	"syscall/js"

	"github.com/0magnet/websh/progressive"
	"github.com/0magnet/websh/web"
	xterm "github.com/0magnet/xterm-go"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The progressive panel's page half (racktui/overlay.go): `rack`, typed in
// the page's own terminal, lays the page's own parts over its cells as that
// terminal's placements (OSC 7337 place) — the model's canvas behind
// everything, and the real panel in a window floating over it, at the size
// the page draws them. The cells say only where: how many a part covers
// depends on how big a cell is, and the parts stay the page's size however
// the terminal is zoomed. So the panel in a terminal is the page's interface,
// at an ordinary cell size.
//
// The parts are the parts, not copies: the canvas and the frame are moved
// into the placements, and back when they go. The frame goes inside a
// wrapper standing in for #controls-panel (.cp-ctx, the class the stylesheet
// reads as the panel, and the panel's own classes), under a title bar like
// the page's window's, which moves the window by moving its cells. The
// canvas's placement passes the mouse on to the page (Page), so the model
// turns by the page's own hand, at the page's own coordinates; the panel's
// keeps it.
//
// In JavaScript, as the manual's live modules are: moving and measuring DOM
// is what Go/wasm does worst.

const (
	overlaySceneWidget = "chaosrack-scene"
	overlayPanelWidget = "chaosrack-panel"
	overlaySceneID     = "rack-scene"
	overlayPanelID     = "rack-panel"
)

func init() {
	web.RegisterWidget(overlaySceneWidget, func(el js.Value) func() {
		u := rackOverlay().Call("scene", el)
		phos.updateCRTOverlay() // it lies next to the canvas, wherever that goes
		return func() {
			u.Invoke()
			phos.updateCRTOverlay()
		}
	})
	web.RegisterWidget(overlayPanelWidget, func(el js.Value) func() {
		u := rackOverlay().Call("panel", el)
		return func() { u.Invoke() }
	})
}

// rackOverlay is the page's half of the overlay, made the first time.
func rackOverlay() js.Value {
	f := js.Global().Get("__rackOverlay")
	if !f.Truthy() {
		f = js.Global().Get("Function").New(rackOverlayJS).Invoke()
		js.Global().Set("__rackOverlay", f)
		// The frame fits itself to its parent (fitFrameToWidth), which changes
		// whenever the overlay moves it: into a terminal's window and home.
		js.Global().Set("__rackRefit", js.FuncOf(func(js.Value, []js.Value) any {
			if f := dom.Doc.Call("querySelector", ".rack-frame"); f.Truthy() {
				fitFrameToWidth(f)
			}
			return nil
		}))
		js.Global().Set("__rackWindowAct", js.FuncOf(func(_ js.Value, a []js.Value) any {
			if windowHand == nil || len(a) != 4 {
				return nil
			}
			act := racktui.WindowAct{Kind: a[0].String(), X: a[1].Int(), Y: a[2].Int(), Edge: a[3].String()}
			// Where the window is put is the page's own preference, as the
			// page's DOCK buttons save it: the next load opens it there.
			switch act.Kind {
			case "dock":
				lsSet("wasmstuff-dock", act.Edge)
			case "move":
				lsSet("wasmstuff-dock", "float")
			case "resize":
				// The size the window was dragged to, in pixels, kept where the
				// page keeps its own window's: the drawer's depth docked, the
				// floating window's size floating. WindowCells and DockCells
				// read them back when the panel lays the window out again.
				switch act.Edge {
				case "top", "bottom":
					layout.dockSizeH = float64(act.Y)
					lsSet("wasmstuff-dockH", strconv.Itoa(act.Y))
				case "left", "right":
					layout.dockSizeW = float64(act.X)
					lsSet("wasmstuff-dockW", strconv.Itoa(act.X))
				default:
					layout.floatW, layout.floatH = float64(act.X), float64(act.Y)
					layout.saveFloatGeom()
				}
			}
			windowHand(act)
			return nil
		}))
	}
	return f
}

// windowHand is where the window's title bar sends what is done to it: the
// panel running now, or nil.
var windowHand func(racktui.WindowAct)

// termRack is the rack as the panel in one terminal sees it: the page's own
// rack, laid over that terminal's cells at the page's size.
type termRack struct {
	inPageRack
	term *xterm.Terminal
	// taken is a panel started while another held the page's parts.
	taken bool
}

// PartsTaken reports whether another panel had the page's parts when this
// one started (racktui.Sharer).
func (r termRack) PartsTaken() bool { return r.taken }

var _ racktui.TextTaker = termRack{}

// TextTakingSet is told when the panel takes typed text: in the
// instrument's terminal, the Keys leave its letters alone while it does.
func (r termRack) TextTakingSet(taking bool) {
	if instrumentPane != nil && instrumentPane.Session() != nil && r.term == instrumentPane.Session().Term {
		instrumentTextTaking = taking
	}
}

// partsHeld counts the panels holding the page's parts: its one canvas and
// its one panel can be laid over one terminal at a time.
var (
	partsMu   sync.Mutex
	partsHeld int
)

// holdParts takes the page's parts for a panel, or reports that another has
// them. A panel drawing in cells (--plain) takes nothing.
func holdParts() (release func(), ok bool) {
	if racktui.Plain() {
		return func() {}, true
	}
	partsMu.Lock()
	defer partsMu.Unlock()
	if partsHeld > 0 {
		return func() {}, false
	}
	partsHeld++
	return func() {
		partsMu.Lock()
		partsHeld--
		partsMu.Unlock()
	}, true
}

var _ racktui.Native = termRack{}

// WindowCells is the page's own window over the controls — its size as the
// person last left it floating — in this terminal's cells.
func (r termRack) WindowCells() (w, h int) {
	if r.term == nil {
		return 0, 0
	}
	cw, ch := r.term.CellSize()
	if cw <= 0 || ch <= 0 {
		return 0, 0
	}
	return int(math.Round(layout.floatW / cw)), int(math.Round(layout.floatH / ch))
}

// Dock is where the page docks its controls: the edge its DOCK buttons last
// chose, the bottom when none has been.
func (termRack) Dock() string {
	if s, ok := lsGet("wasmstuff-dock"); ok {
		return s
	}
	return "bottom"
}

// DockCells is the page's drawer against edge, as its resize bar last left
// it, in this terminal's cells: across the top or the bottom it is a row
// taller, for the title row.
func (r termRack) DockCells(edge string) int {
	if r.term == nil {
		return 0
	}
	cw, ch := r.term.CellSize()
	if cw <= 0 || ch <= 0 {
		return 0
	}
	if edge == "top" || edge == "bottom" {
		return int(math.Round(layout.dockSizeH/ch)) + 1
	}
	return int(math.Round(layout.dockSizeW / cw))
}

// OnWindow sends what is done to the window's title bar to f.
func (termRack) OnWindow(f func(racktui.WindowAct)) {
	rackOverlay()
	windowHand = f
	panelStartHide(f)
}

// Overlay lays the scene and the panel over l, or takes them away.
func (inPageRack) Overlay(l *racktui.Layout) string {
	// The program's window hidden is the panel hidden, which fades the ▤
	// button out (panel.css).
	hidden := l != nil && (l.Window.W <= 0 || l.Window.H <= 0)
	dom.Body.Get("classList").Call("toggle", "rack-window-hidden", hidden)
	if hidden {
		panelStartHidden()
	}
	if l == nil {
		rackOverlay().Call("view", "null")
		return progressive.Remove(overlayPanelID) + progressive.Remove(overlaySceneID)
	}
	b, err := json.Marshal(l)
	if err == nil {
		rackOverlay().Call("view", string(b))
	}
	var s strings.Builder
	place := func(id string, r racktui.Rect, widget string, page bool) {
		if r.W <= 0 || r.H <= 0 {
			s.WriteString(progressive.Remove(id))
			return
		}
		s.WriteString(progressive.Place(id, progressive.Placement{Row: r.Y, Col: r.X, W: r.W, H: r.H, Widget: widget, Input: true, Page: page}))
	}
	place(overlaySceneID, l.SceneShown, overlaySceneWidget, true)
	place(overlayPanelID, l.Window, overlayPanelWidget, false)
	return s.String()
}

const rackOverlayJS = `
var doc = document, L = null, P = null, S = null, away = false;
// held reports whether el is laid over the instrument's terminal, whose
// screen "away" is about.
function held(el) { return !!(el && el.closest && el.closest('#instrument')); }
var panel = doc.getElementById('controls-panel');
// ctxClass is the panel's classes, docked where the terminal's window is:
// the stylesheet lays the modules out by the dk- edge.
function ctxClass() {
  var dk = 'dk-' + ((L && L.Dock) || 'float');
  return 'cp-ctx ' + (panel ? panel.className : '').replace(/\bdk-\w+/g, '') + ' ' + dk;
}
if (panel) new MutationObserver(function () {
  if (P) P.wrap.className = ctxClass();
}).observe(panel, { attributes: true, attributeFilter: ['class'] });

function act(kind, x, y, edge) { if (window.__rackWindowAct) window.__rackWindowAct(kind, x | 0, y | 0, edge || ''); }

// refit has the frame fit its new parent, as it fits the page's window.
function refit() { if (window.__rackRefit) window.__rackRefit(); }

// cell is one cell of the placement el in pixels, from the layout's cells.
function cell(el, r) {
  return [r && r.W ? el.clientWidth / r.W : 0, r && r.H ? el.clientHeight / r.H : 0];
}

// fit makes the title bar one cell tall, as the terminal's title row is.
function fit() {
  if (!P || !L || !L.Window || !L.Window.H) return;
  var h = cell(P.el, L.Window)[1];
  if (h > 0) P.bar.style.height = h + 'px';
}

// home puts an element back where it was taken from.
function home(it) {
  if (it.node.parentNode === it.parent) return;
  var next = it.next && it.next.parentNode === it.parent ? it.next : null;
  it.parent.insertBefore(it.node, next);
  refit();
}
function take(it) {
  return { node: it, parent: it.parentNode, next: it.nextSibling };
}

// docked shows where the window is docked: the panel's classes for that edge,
// and its DOCK button lit, as the page's are.
function docked() {
  if (!P) return;
  var cls = ctxClass();
  if (P.wrap.className !== cls) { P.wrap.className = cls; refit(); }
  var at = (L && L.Dock) || 'float';
  P.docks.forEach(function (d) { d.k.style.background = d.edge === at ? 'rgba(255,255,255,.28)' : ''; });
  // Floating, every edge and corner sizes the window; docked, only the edge
  // facing the model does, as a drawer's.
  var inner = { bottom: 'n', top: 's', left: 'e', right: 'w' }[at];
  P.grips.forEach(function (g) { g.el.style.display = !inner || g.dir === inner ? '' : 'none'; });
  P.bar.style.cursor = at === 'top' || at === 'bottom' ? 'ns-resize' : inner ? 'default' : 'move';
}

// press is a title bar button's act, once its click is over: hiding the
// window takes it off the page at once, and the click would still go on to the
// terminal's own listener on it, by then released.
function press(kind, edge) { setTimeout(function () { act(kind, 0, 0, edge); }, 0); }

// gripAt is where each of the window's edges and corners is grabbed, by
// compass direction: each sizes the window from its side. They reach a
// little past the window, so an edge is easy to find.
var gripAt = {
  n: 'left:8px;right:8px;top:-3px;height:7px;cursor:ns-resize',
  s: 'left:8px;right:8px;bottom:-3px;height:7px;cursor:ns-resize',
  e: 'top:8px;bottom:8px;right:-3px;width:7px;cursor:ew-resize',
  w: 'top:8px;bottom:8px;left:-3px;width:7px;cursor:ew-resize',
  ne: 'top:-3px;right:-3px;width:11px;height:11px;cursor:nesw-resize',
  nw: 'top:-3px;left:-3px;width:11px;height:11px;cursor:nwse-resize',
  se: 'bottom:-3px;right:-3px;width:14px;height:14px;cursor:nwse-resize;' +
    'background:linear-gradient(135deg,transparent 55%,rgba(255,255,255,.5) 55%)',
  sw: 'bottom:-3px;left:-3px;width:11px;height:11px;cursor:nesw-resize'
};

// follow has move and up hear the rest of the drag that press e began: the
// mouse's, or the one finger's.
function follow(e, move, up) {
  var finger = e.pointerType === 'touch', last = e;
  function own(m) { return !finger || m.pointerId === e.pointerId; }
  function moved(m) { if (own(m)) { last = m; move(m); } }
  function done(m) {
    if (!own(m)) return;
    doc.removeEventListener(finger ? 'pointermove' : 'mousemove', moved);
    doc.removeEventListener(finger ? 'pointerup' : 'mouseup', done);
    doc.removeEventListener('pointercancel', done);
    up(m.type === 'pointercancel' ? last : m);
  }
  doc.addEventListener(finger ? 'pointermove' : 'mousemove', moved);
  doc.addEventListener(finger ? 'pointerup' : 'mouseup', done);
  if (finger) doc.addEventListener('pointercancel', done);
}

// How far outside the window, and inside it, a finger has its edge, and how
// far from a title bar button it still presses it, in pixels. The edges and
// the buttons are drawn for a mouse, 7 and 20 px across.
var FINGER_OUT = 22, FINGER_IN = 7, FINGER_BUTTON = 14, FINGER_TAP = 8;

// fingerOn is what a finger at x, y has of the window: an edge or a corner
// (dir), the title bar (dir ''), and the button nearest it, or null.
function fingerOn(x, y) {
  var r = P.el.getBoundingClientRect(), b = P.bar.getBoundingClientRect();
  if (!r.width || x < r.left - FINGER_OUT || x > r.right + FINGER_OUT || y < r.top - FINGER_OUT || y > r.bottom + FINGER_OUT) return null;
  var at = (L && L.Dock) || 'float', dir = '';
  var n = y < r.top, s = y > r.bottom - FINGER_IN, w = x < r.left + FINGER_IN, e = x > r.right - FINGER_IN;
  // On an edge the corner reaches as far along it as it does outside.
  if (n || s) { w = w || x < r.left + FINGER_OUT; e = e || x > r.right - FINGER_OUT; }
  if (w || e) { s = s || y > r.bottom - FINGER_OUT; }
  dir = (n ? 'n' : s ? 's' : '') + (w ? 'w' : e ? 'e' : '');
  if (at !== 'float') {
    var inner = { bottom: 'n', top: 's', left: 'e', right: 'w' }[at];
    dir = dir.indexOf(inner) >= 0 ? inner : '';
  }
  var button = null, near = FINGER_BUTTON;
  P.buttons.forEach(function (k) {
    var q = k.getBoundingClientRect();
    var off = Math.hypot(Math.max(q.left - x, 0, x - q.right), Math.max(q.top - y, 0, y - q.bottom));
    if (off < near) { near = off; button = k; }
  });
  var bar = y >= b.top && y <= b.bottom && x >= b.left && x <= b.right;
  if (bar && at === 'float' && y - b.top > 0) dir = '';
  if (!dir && !bar && !button) return null;
  return { dir: dir, button: button };
}

// finger has fingers move, size and dock the window. Its press is taken on
// its way down, before the model or a control under it hears of it.
var fingerHeld = false, barTapped = 0;
doc.addEventListener('pointerdown', function (e) {
  fingerHeld = false;
  if (e.pointerType !== 'touch' || !e.isTrusted || !P || !P.el.isConnected) return;
  // Only over the instrument, as the page's own windows lie above it, and
  // not on the rack, whose controls reach the window's edges. Bare rack just
  // under a title button is still that button's.
  var under = e.target;
  if (!under.closest || !(P.el.contains(under) || under.closest('[data-websh-page],.xterm'))) return;
  var on = fingerOn(e.clientX, e.clientY), rack = under.closest('.rack-frame');
  if (!on || rack && (!on.button || under.closest('.knob,.stepknob,button,input,select,label,canvas,.knob-dial-lab,[data-midi],[data-drum],[data-tmc]'))) return;
  e.stopPropagation();
  fingerHeld = true;
  var started = false, at = (L && L.Dock) || 'float';
  follow(e, function (m) {
    if (started || Math.hypot(m.clientX - e.clientX, m.clientY - e.clientY) < FINGER_TAP) return;
    started = true;
    if (on.dir) size(P.el, e, on.dir);
    else drag(P.el, e);
  }, function () {
    if (started) return;
    if (on.button) { on.button.click(); return; }
    var now = performance.now();
    if (now - barTapped < 400) { barTapped = 0; act('full', 0, 0); } else barTapped = now;
  });
}, true);
doc.addEventListener('touchstart', function (e) {
  if (!fingerHeld) return;
  fingerHeld = false;
  e.preventDefault(); e.stopPropagation();
}, { capture: true, passive: false });

// drag moves the window el by its title bar from the press e: the placement
// follows the pointer, and where it is let go the terminal puts the window,
// on whole cells. Docked it stays put: across the top or the bottom the bar
// is the drawer's handle, pulled in and out; at a side it is only a bar
// (the ⧉ button floats it).
function drag(el, e) {
  if (e.button !== 0) return;
  var at = (L && L.Dock) || 'float';
  if (at === 'bottom') return size(el, e, 'n');
  if (at === 'top') return size(el, e, 's');
  if (at !== 'float') return;
  e.preventDefault();
  var x0 = e.clientX, y0 = e.clientY, l0 = el.offsetLeft, t0 = el.offsetTop;
  var moved = false;
  follow(e, function (m) {
    if (m.buttons === 0) return; // no button held: not this drag
    if (Math.abs(m.clientX - x0) + Math.abs(m.clientY - y0) > 3) moved = true;
    if (!moved) return;
    el.style.left = (l0 + m.clientX - x0) + 'px';
    el.style.top = (t0 + m.clientY - y0) + 'px';
  }, function () {
    // A click on the title is no move: docked, it would float it.
    if (!moved) return;
    var c = cell(el, L && L.Window);
    if (c[0] > 0 && c[1] > 0) act('move', Math.round(el.offsetLeft / c[0]), Math.round(el.offsetTop / c[1]));
  });
}

// size drags the dir sides (some of n, s, e, w) of the window el from the
// press e, kept inside the terminal. Let go, the window goes back to its
// cells and the size is sent: the page keeps it as its own window's, as its
// resize bar does (the next load opens it so), and the terminal lays the
// window out again on whole cells, so a drag too small to change a cell
// snaps back. Sizing from the top or the left moves the window too.
function size(el, e, dir) {
  if (e.button !== 0) return;
  e.preventDefault(); e.stopPropagation();
  var at = (L && L.Dock) || 'float', c = cell(el, L && L.Window);
  var host = el.offsetParent || el.parentNode, W = host.clientWidth, H = host.clientHeight;
  var x0 = e.clientX, y0 = e.clientY;
  var l0 = el.offsetLeft, t0 = el.offsetTop, w0 = el.offsetWidth, h0 = el.offsetHeight;
  var st = el.style, was = [st.left, st.top, st.width, st.height];
  var n = dir.indexOf('n') >= 0, s = dir.indexOf('s') >= 0;
  var w = dir.indexOf('w') >= 0, ea = dir.indexOf('e') >= 0;
  function box(m) {
    var dx = m.clientX - x0, dy = m.clientY - y0, ww = w0, hh = h0;
    if (ea) ww = Math.min(w0 + dx, W - l0);
    if (w) ww = Math.min(w0 - dx, l0 + w0);
    if (s) hh = Math.min(h0 + dy, H - t0);
    if (n) hh = Math.min(h0 - dy, t0 + h0);
    ww = Math.max(160, ww); hh = Math.max(80, hh);
    return [w ? l0 + w0 - ww : l0, n ? t0 + h0 - hh : t0, ww, hh];
  }
  function move(m) {
    if (m.buttons === 0) return; // no button held: not this drag
    var b = box(m);
    st.left = b[0] + 'px'; st.top = b[1] + 'px'; st.width = b[2] + 'px'; st.height = b[3] + 'px';
  }
  function up(m) {
    var b = box(m);
    st.left = was[0]; st.top = was[1]; st.width = was[2]; st.height = was[3];
    if (b[2] === w0 && b[3] === h0) return;
    // Docked across the top or the bottom the page's drawer is the body
    // alone; the title row is the terminal's.
    var h = at === 'top' || at === 'bottom' ? b[3] - P.bar.offsetHeight : b[3];
    act('resize', b[2], h, at);
    if (at === 'float' && (n || w) && c[0] > 0 && c[1] > 0) {
      act('move', Math.round(b[0] / c[0]), Math.round(b[1] / c[1]));
    }
  }
  follow(e, move, up);
}

return {
  // view is the layout the terminal's panel drew last, as JSON, or null.
  view: function (j) { L = JSON.parse(j); fit(); docked(); },

  // hold gives the parts back to the page while the instrument's screen is
  // not in front, and takes them again when it is. Only parts laid over the
  // instrument's terminal: a panel run in another of the page's terminals
  // keeps its parts whichever screen is in front — "away" was the
  // instrument's, and that panel's window came up empty while it was.
  hold: function (hidden) {
    away = hidden;
    var p = P && held(P.el), s = S && held(S.el);
    if (hidden) {
      if (p) home(P.frame);
      if (s) home(S.canvas);
      return;
    }
    if (p && P.frame.node.parentNode !== P.wrap) { P.wrap.appendChild(P.frame.node); refit(); }
    if (s && S.canvas.node.parentNode !== S.el) S.el.appendChild(S.canvas.node);
  },

  // panel moves the rack's frame into el, under a title bar, and returns
  // what moves it back.
  panel: function (el) {
    var frame = doc.querySelector('.rack-frame');
    if (!frame || P) return function () {};
    el.classList.add('rack-window');
    el.style.zIndex = '1';
    el.style.display = 'flex';
    el.style.flexDirection = 'column';
    el.style.background = panel ? getComputedStyle(panel).backgroundColor : '#000';
    el.style.boxShadow = '0 4px 18px rgba(0,0,0,.55)';

    var bar = doc.createElement('div'), buttons = [];
    bar.className = 'rack-bar';
    bar.style.cssText = 'flex:none;display:flex;align-items:center;gap:6px;padding:0 6px 0 10px;' +
      'background:#0066ff;color:#fff;font:13px/1 system-ui,sans-serif;cursor:move;user-select:none;white-space:nowrap;overflow:hidden';
    var title = doc.createElement('span');
    title.textContent = window.__crPanelTitle || 'chaosrack';
    // The title gives way in a narrow window, not the buttons after it.
    title.style.cssText = 'flex:1;min-width:0;overflow:hidden;text-overflow:ellipsis';
    bar.appendChild(title);
    // The page's DOCK buttons, which are the shell's and stay with it: here
    // they dock the terminal's window, against the terminal's edges.
    var docks = [];
    // The search for the panel's controls (panelsearch.js), left of DOCK.
    if (window.__rackSearch) {
      var find = doc.createElement('span');
      find.className = 'rack-find';
      find.innerHTML = window.__rackSearch.glass;
      find.title = window.__rackSearch.title;
      find.addEventListener('mousedown', function (e) { e.stopPropagation(); e.preventDefault(); });
      find.addEventListener('click', function () { window.__rackSearch.toggle(find); });
      bar.appendChild(find);
      buttons.push(find);
    }
    var lbl = doc.createElement('span');
    lbl.textContent = 'DOCK';
    lbl.style.cssText = 'font-size:10px;letter-spacing:1px;opacity:.75;margin-right:2px';
    bar.appendChild(lbl);
    [['↑', 'top'], ['↓', 'bottom'], ['←', 'left'], ['→', 'right'], ['⧉', 'float']].forEach(function (b) {
      var k = doc.createElement('span');
      k.textContent = b[0];
      k.title = b[1] === 'float' ? 'float: a window over the model' : 'dock to the ' + b[1];
      k.style.cssText = 'cursor:pointer;padding:0 4px;border-radius:3px;font-size:13px';
      k.addEventListener('mousedown', function (e) { e.stopPropagation(); });
      k.addEventListener('click', function () { press('dock', b[1]); });
      bar.appendChild(k);
      buttons.push(k);
      docks.push({ k: k, edge: b[1] });
    });
    [['–', 'hide', 'hide (the page\'s ▤ button brings it back)'], ['□', 'full', 'the whole terminal, or back']].forEach(function (b) {
      var k = doc.createElement('span');
      k.textContent = b[0]; k.title = b[2];
      k.style.cssText = 'cursor:pointer;padding:0 5px;font-size:15px';
      k.addEventListener('mousedown', function (e) { e.stopPropagation(); });
      k.addEventListener('click', function () { press(b[1]); });
      bar.appendChild(k);
      buttons.push(k);
    });
    var body = doc.createElement('div');
    // A finger scrolls it, and two size the rack in it (panelpinch_js.go),
    // which the browser's own zoom of the page would take.
    body.style.cssText = 'flex:1;min-height:0;overflow:auto;position:relative;touch-action:pan-x pan-y;overscroll-behavior:contain';
    var wrap = doc.createElement('div');
    wrap.className = ctxClass();
    // As wide as the window, as #controls-panel is in the page's window: the
    // frame fits itself to its parent's width (fitFrameToWidth), so it is
    // scaled here as it is there, and fills the terminal when the window does.
    wrap.style.cssText = 'margin:0;padding:0;background:transparent;width:100%;box-sizing:border-box';
    body.appendChild(wrap);
    el.appendChild(bar);
    el.appendChild(body);

    bar.addEventListener('mousedown', function (e) { drag(el, e); });
    bar.addEventListener('dblclick', function () { act('full', 0, 0); });

    // The edges and corners size the window (size); docked() shows the
    // ones that do where it is. They reach past the window, which must not
    // clip them; the body scrolls the panel inside it.
    el.style.overflow = 'visible';
    var grips = Object.keys(gripAt).map(function (dir) {
      var g = doc.createElement('div');
      g.title = 'drag to size the window';
      g.style.cssText = 'position:absolute;z-index:3;' + gripAt[dir];
      g.addEventListener('mousedown', function (e) { size(el, e, dir); });
      el.appendChild(g);
      return { el: g, dir: dir };
    });

    var p = P = { el: el, bar: bar, wrap: wrap, docks: docks, buttons: buttons, grips: grips, frame: take(frame) };
    wrap.appendChild(frame);
    if (away && held(el)) home(p.frame); else refit();
    fit();
    docked();
    // A window docked or floated is a new width, which the frame fits.
    var ro = new ResizeObserver(function () { fit(); refit(); });
    ro.observe(el);
    return function () {
      ro.disconnect();
      home(p.frame);
      if (P === p) P = null;
    };
  },

  // scene moves the model's canvas into el, behind the window: the model
  // the page draws, where the page draws it, turned by the page's own hand.
  scene: function (el) {
    var c = doc.getElementById('gocanvas');
    if (!c || S) return function () {};
    el.style.zIndex = '0';
    // The canvas is clear where nothing is drawn; the cells under it are not
    // the page's ground.
    el.style.background = '#000';
    var pos = c.style.position, left = c.style.left, top = c.style.top;
    c.style.position = 'absolute'; c.style.left = '0'; c.style.top = '0';
    var s = S = { el: el, canvas: take(c) };
    if (!(away && held(el))) el.appendChild(c);
    return function () {
      home(s.canvas);
      c.style.position = pos; c.style.left = left; c.style.top = top;
      if (S === s) S = null;
    };
  }
};
`

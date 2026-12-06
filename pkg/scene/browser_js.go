//go:build js && wasm

package scene

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/scenekit"
)

// BrowserModule is a scene loaded in the browser's own WebAssembly, for the
// page: the exports Module calls through wazero, compiled as the browser
// compiles any module. A scene stuck in a loop cannot be stopped here as
// Module stops one; it holds the page as any script would.
type BrowserModule struct {
	host   js.Value
	source string
}

// browserHelper is browserSource, evaluated the first time it is needed.
var browserHelper js.Value

// browserSource gives a scene the little of WASI a Go or TinyGo reactor
// asks for, and calls it. Each call answers with the bytes it read, null for
// an answer of 0, or a string saying why it failed, so a trap in the scene
// never reaches Go as an exception.
const browserSource = `(function(){
  var ENOSYS = 52, EBADF = 8;
  function wasi(mem, name) {
    var dv = function(){ return new DataView(mem().buffer); };
    var u8 = function(){ return new Uint8Array(mem().buffer); };
    var lines = {1: "", 2: ""};
    var dec = new TextDecoder();
    function print(fd, bytes) {
      var s = lines[fd] + dec.decode(bytes), i;
      while ((i = s.indexOf("\n")) >= 0) {
        (fd === 2 ? console.warn : console.log)("scene " + name + ": " + s.slice(0, i));
        s = s.slice(i + 1);
      }
      lines[fd] = s;
    }
    function zero2(a, b) { var d = dv(); d.setUint32(a, 0, true); d.setUint32(b, 0, true); return 0; }
    return {
      args_get: function(){ return 0; },
      args_sizes_get: zero2,
      environ_get: function(){ return 0; },
      environ_sizes_get: zero2,
      clock_res_get: function(id, out){ dv().setBigUint64(out, 1000n, true); return 0; },
      clock_time_get: function(id, prec, out){
        var ns = id === 0 ? BigInt(Date.now()) * 1000000n : BigInt(Math.round(performance.now() * 1e6));
        dv().setBigUint64(out, ns, true); return 0;
      },
      fd_write: function(fd, iovs, n, nw){
        var d = dv(), m = u8(), total = 0;
        for (var i = 0; i < n; i++) {
          var p = d.getUint32(iovs + i*8, true), l = d.getUint32(iovs + i*8 + 4, true);
          if (fd === 1 || fd === 2) print(fd, m.slice(p, p + l));
          total += l;
        }
        d.setUint32(nw, total, true); return 0;
      },
      fd_fdstat_get: function(fd, p){
        if (fd > 2) return EBADF;
        var d = dv(); d.setUint8(p, 2); d.setUint16(p + 2, 0, true);
        d.setBigUint64(p + 8, 0n, true); d.setBigUint64(p + 16, 0n, true); return 0;
      },
      fd_prestat_get: function(){ return EBADF; },
      fd_prestat_dir_name: function(){ return EBADF; },
      fd_close: function(){ return 0; },
      random_get: function(p, l){
        var m = u8();
        for (var o = 0; o < l; o += 65536) crypto.getRandomValues(m.subarray(p + o, p + Math.min(l, o + 65536)));
        return 0;
      },
      sched_yield: function(){ return 0; },
      // A scene has nothing to wait for: every subscription is answered at once.
      poll_oneoff: function(subs, evs, n, ne){
        var d = dv();
        for (var i = 0; i < n; i++) {
          var s = subs + i*48, e = evs + i*32;
          d.setBigUint64(e, d.getBigUint64(s, true), true);
          d.setUint16(e + 8, 0, true); d.setUint8(e + 10, d.getUint8(s + 8));
        }
        d.setUint32(ne, n, true); return 0;
      },
      proc_exit: function(code){ throw new Error("the scene exited with " + code); }
    };
  }
  function failed(e) { return String((e && e.message) || e); }
  return {
    load: async function(bytes, name) {
      var mod = await WebAssembly.compile(bytes), inst;
      var shim = wasi(function(){ return inst.exports.memory; }, name);
      var imports = {};
      WebAssembly.Module.imports(mod).forEach(function(im){
        if (im.kind !== "function") return;
        var f = im.module === "wasi_snapshot_preview1" && shim[im.name];
        (imports[im.module] = imports[im.module] || {})[im.name] = f || function(){ return ENOSYS; };
      });
      inst = await WebAssembly.instantiate(mod, imports);
      var ex = inst.exports;
      if (ex._initialize) ex._initialize();
      function read(r) {
        r = BigInt.asUintN(64, BigInt(r));
        if (r === 0n) return null;
        var p = Number(r & 0xffffffffn), n = Number(r >> 32n);
        return new Uint8Array(ex.memory.buffer).slice(p, p + n);
      }
      return {
        has: function(fn){ return typeof ex[fn] === "function"; },
        call: function(fn, input){
          try {
            var p = ex.alloc(input.length) >>> 0;
            new Uint8Array(ex.memory.buffer).set(input, p);
            return read(ex[fn](p, input.length));
          } catch (e) { return failed(e); }
        },
        audio: function(at, n){
          try { return read(ex.scene_audio(BigInt(at), n)); } catch (e) { return failed(e); }
        }
      };
    }
  };
})()`

func browser() js.Value {
	if !browserHelper.Truthy() {
		browserHelper = js.Global().Call("eval", browserSource)
	}
	return browserHelper
}

// LoadInBrowser compiles and starts the scene in wasm, named source in
// errors. It waits on the browser's compiler, so it must run on a goroutine
// of its own and never in an event's callback.
func LoadInBrowser(source string, wasm []byte) (*BrowserModule, error) {
	u8 := js.Global().Get("Uint8Array").New(len(wasm))
	js.CopyBytesToJS(u8, wasm)
	host, err := Await(browser().Call("load", u8, source))
	if err != nil {
		return nil, fmt.Errorf("scene %s: %w", source, err)
	}
	m := &BrowserModule{host: host, source: source}
	for _, fn := range []string{"alloc", "scene_frame"} {
		if !host.Call("has", fn).Bool() {
			return nil, fmt.Errorf("scene %s exports no %s: is it built with pkg/scenekit, as -buildmode=c-shared?", source, fn)
		}
	}
	return m, nil
}

// Await is what promise p settles to, waiting on the goroutine that asks.
func Await(p js.Value) (js.Value, error) {
	type settled struct {
		v   js.Value
		err error
	}
	ch := make(chan settled, 1)
	then := js.FuncOf(func(_ js.Value, a []js.Value) any {
		v := js.Undefined()
		if len(a) > 0 {
			v = a[0]
		}
		ch <- settled{v: v}
		return nil
	})
	catch := js.FuncOf(func(_ js.Value, a []js.Value) any {
		msg := "failed"
		if len(a) > 0 {
			msg = a[0].Call("toString").String()
		}
		ch <- settled{err: errors.New(msg)}
		return nil
	})
	defer then.Release()
	defer catch.Release()
	p.Call("then", then, catch)
	s := <-ch
	return s.v, s.err
}

// Source names the scene in errors.
func (m *BrowserModule) Source() string { return m.source }

// Init is the scene's plan for setup.
func (m *BrowserModule) Init(_ context.Context, setup scenekit.Setup) (scenekit.Plan, error) {
	var p scenekit.Plan
	if !m.host.Call("has", "scene_init").Bool() {
		return p, nil
	}
	if err := m.call("scene_init", setup, &p); err != nil {
		return p, err
	}
	if p.ABI > scenekit.ABI {
		return p, fmt.Errorf("scene %s is built for scene ABI %d, and this page knows up to %d", m.source, p.ABI, scenekit.ABI)
	}
	return p, nil
}

// Frame is the scene's answer for one frame.
func (m *BrowserModule) Frame(_ context.Context, in scenekit.In) (scenekit.Out, error) {
	var out scenekit.Out
	err := m.call("scene_frame", in, &out)
	return out, err
}

// Audio is n samples of the scene's own sound from sample at.
func (m *BrowserModule) Audio(_ context.Context, at int64, n int) (l, r []float32, err error) {
	l, r = make([]float32, n), make([]float32, n)
	if n == 0 || !m.host.Call("has", "scene_audio").Bool() {
		return l, r, nil
	}
	b, err := m.answer("scene_audio", m.host.Call("audio", float64(at), n))
	if err != nil || b == nil {
		return l, r, err
	}
	if len(b) != n*8 {
		return nil, nil, fmt.Errorf("scene %s: scene_audio gave %d bytes for %d samples", m.source, len(b), n)
	}
	for i := range n {
		l[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*8:]))
		r[i] = math.Float32frombits(binary.LittleEndian.Uint32(b[i*8+4:]))
	}
	return l, r, nil
}

// Asset is the file the scene carries by name.
func (m *BrowserModule) Asset(_ context.Context, name string) ([]byte, error) {
	if !m.host.Call("has", "scene_asset").Bool() {
		return nil, fmt.Errorf("scene %s carries no assets", m.source)
	}
	b, err := m.answer("scene_asset", m.host.Call("call", "scene_asset", bytesJS([]byte(name))))
	if err != nil {
		return nil, err
	}
	if b == nil {
		return nil, fmt.Errorf("scene %s carries no asset %q", m.source, name)
	}
	return b, nil
}

// call gives fn in as JSON and reads its JSON answer into out.
func (m *BrowserModule) call(fn string, in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	ans, err := m.answer(fn, m.host.Call("call", fn, bytesJS(b)))
	if err != nil {
		return err
	}
	if ans == nil {
		return fmt.Errorf("scene %s: %s could not read what it was given", m.source, fn)
	}
	if err := json.Unmarshal(ans, out); err != nil {
		return fmt.Errorf("scene %s: %s answered %w", m.source, fn, err)
	}
	return nil
}

// answer is what the helper's call gave back: bytes, nil for none, or the
// failure it reported.
func (m *BrowserModule) answer(fn string, v js.Value) ([]byte, error) {
	switch v.Type() {
	case js.TypeString:
		return nil, fmt.Errorf("scene %s: %s: %s", m.source, fn, v.String())
	case js.TypeNull, js.TypeUndefined:
		return nil, nil
	}
	b := make([]byte, v.Get("length").Int())
	js.CopyBytesToGo(b, v)
	return b, nil
}

func bytesJS(b []byte) js.Value {
	u8 := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(u8, b)
	return u8
}

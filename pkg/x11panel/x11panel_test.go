//go:build unix && !android && !ios

package x11panel

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/xproto"
	"github.com/jezek/xgb/xtest"

	"github.com/0magnet/chaosrack/pkg/framestats"
	"github.com/0magnet/chaosrack/pkg/panelatlas"
)

func TestRunWithoutADisplaySaysSo(t *testing.T) {
	t.Setenv("DISPLAY", "")
	err := Run(nil, Options{})
	if err == nil || !strings.Contains(err.Error(), "$DISPLAY is not set") {
		t.Fatalf("got %v, want an error naming $DISPLAY", err)
	}
}

func TestRowsMergeJoinsOnlyTheSameRows(t *testing.T) {
	got := rowsMerge([]image.Rectangle{
		image.Rect(0, 0, 10, 5), image.Rect(20, 0, 30, 5), image.Rect(0, 5, 10, 10), image.Rect(40, 0, 50, 5),
	})
	want := []image.Rectangle{image.Rect(0, 0, 50, 5), image.Rect(0, 5, 10, 10)}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestConvertLaysOutPixelsAsTheServerSays(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	copy(img.Pix[img.PixOffset(1, 1):], []byte{0xff, 0x80, 0x10, 0xff, 0x01, 0x02, 0x03, 0xff})
	r := image.Rect(1, 1, 3, 2)

	bgrx := pixelFormat{bitsEach: 32, pad: 32, shift: [3]int{16, 8, 0}, width: [3]int{8, 8, 8}, plainBGRX: true}
	out := make([]byte, bgrx.stride(r.Dx()))
	bgrx.convert(out, len(out), img, r, r.Min)
	if want := []byte{0x10, 0x80, 0xff, 0, 0x03, 0x02, 0x01, 0}; !bytes.Equal(out, want) {
		t.Errorf("BGRX: % x, want % x", out, want)
	}

	rgb565 := pixelFormat{bitsEach: 16, pad: 32, msbFirst: true, shift: [3]int{11, 5, 0}, width: [3]int{5, 6, 5}}
	out = make([]byte, rgb565.stride(r.Dx()))
	rgb565.convert(out, len(out), img, r, r.Min)
	// 0xff,0x80,0x10 is 11111 100000 00010, most significant byte first.
	if want := []byte{0xfc, 0x02, 0x00, 0x00}; !bytes.Equal(out, want) {
		t.Errorf("RGB565: % x, want % x", out, want)
	}
}

// xvfb starts an Xvfb of its own for the test and returns its display, or
// skips the test where there is no Xvfb. As progterm's x11term tests do.
func xvfb(t *testing.T) string {
	t.Helper()
	xgb.Logger.SetOutput(io.Discard)
	bin, err := exec.LookPath("Xvfb")
	if err != nil {
		t.Skip("no Xvfb")
	}
	for n := 160; n < 220; n++ {
		if _, err := os.Stat(fmt.Sprintf("/tmp/.X%d-lock", n)); err == nil {
			continue
		}
		if _, err := os.Stat(fmt.Sprintf("/tmp/.X11-unix/X%d", n)); err == nil {
			continue
		}
		disp := fmt.Sprintf(":%d", n)
		cmd := exec.Command(bin, disp, "-screen", "0", "1600x900x24", "-nolisten", "tcp", "-noreset") //nolint:gosec // our own display
		if err := cmd.Start(); err != nil {
			t.Skipf("Xvfb: %v", err)
		}
		t.Cleanup(func() {
			cmd.Process.Signal(syscall.SIGTERM) //nolint:errcheck,gosec // ours; it removes its lock and socket
			cmd.Wait()                          //nolint:errcheck,gosec // ended
		})
		for range 100 {
			if c, err := xgb.NewConnDisplay(disp); err == nil {
				c.Close()
				return disp
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatalf("Xvfb %s did not come up", disp)
	}
	t.Skip("no free display")
	return ""
}

func catalogPanel(t *testing.T) *panelatlas.Panel {
	t.Helper()
	controls, err := panelatlas.ControlsFromCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return panelatlas.PanelNew(controls)
}

// The window must show what the canvas holds, whichever way frames go.
func TestTheWindowShowsTheCanvas(t *testing.T) {
	disp := xvfb(t)
	for _, shared := range []bool{true, false} {
		t.Run(fmt.Sprint("shared memory ", shared), func(t *testing.T) {
			w, err := open(catalogPanel(t), disp)
			if err != nil {
				t.Fatal(err)
			}
			defer w.conn.Close()
			w.sharedUnavailable = !shared
			defer w.sharedClose()
			for i := range 5 {
				if err := w.frame(float64(i) / 3); err != nil {
					t.Fatal(err)
				}
			}
			if (w.shared != nil) != shared {
				t.Fatalf("drawing through %s, want shared memory %v", w.frontend(), shared)
			}
			img := w.canvas.Image
			b := img.Bounds()
			got, err := xproto.GetImage(w.conn, xproto.ImageFormatZPixmap, xproto.Drawable(w.win),
				0, 0, uint16(b.Dx()), uint16(b.Dy()), 0xffffffff).Reply() //nolint:gosec // a window size
			if err != nil {
				t.Fatal(err)
			}
			want := make([]byte, w.format.stride(b.Dx())*b.Dy())
			w.format.convert(want, w.format.stride(b.Dx()), img, b, image.Point{})
			if !bytes.Equal(got.Data, want) {
				t.Fatal("the window differs from the canvas")
			}
		})
	}
}

func TestABenchmarkReportsItsFrames(t *testing.T) {
	disp := xvfb(t)
	var out bytes.Buffer
	if err := Run(catalogPanel(t), Options{Display: disp, BenchSeconds: 0.5, BenchOutput: &out}); err != nil {
		t.Fatal(err)
	}
	var rep framestats.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("%q: %v", out.String(), err)
	}
	if rep.Frontend != "x11-shm" || rep.Frames < 10 || rep.FPS <= 0 {
		t.Errorf("report %+v", rep)
	}
}

// runInBackground runs the panel on disp and returns when its window is
// mapped, with the channel Run's result comes on and the window's id.
func runInBackground(t *testing.T, disp string) (<-chan error, *xgb.Conn, xproto.Window) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- Run(catalogPanel(t), Options{Display: disp}) }()
	c, err := xgb.NewConnDisplay(disp)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	root := xproto.Setup(c).DefaultScreen(c).Root
	for range 200 {
		tree, err := xproto.QueryTree(c, root).Reply()
		if err != nil {
			t.Fatal(err)
		}
		for _, child := range tree.Children {
			if a, err := xproto.GetWindowAttributes(c, child).Reply(); err == nil && a.MapState == xproto.MapStateViewable {
				return done, c, child
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("no window was mapped")
	return nil, nil, 0
}

func waitForRun(t *testing.T, done <-chan error) {
	t.Helper()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("still running")
	}
}

func TestWMDeleteWindowEndsTheRun(t *testing.T) {
	disp := xvfb(t)
	done, c, win := runInBackground(t, disp)
	protocols, err := atomIntern(c, "WM_PROTOCOLS")
	if err != nil {
		t.Fatal(err)
	}
	wmDelete, err := atomIntern(c, "WM_DELETE_WINDOW")
	if err != nil {
		t.Fatal(err)
	}
	ev := xproto.ClientMessageEvent{Format: 32, Window: win, Type: protocols,
		Data: xproto.ClientMessageDataUnionData32New([]uint32{uint32(wmDelete), 0, 0, 0, 0})}
	if err := xproto.SendEventChecked(c, false, win, 0, string(ev.Bytes())).Check(); err != nil {
		t.Fatal(err)
	}
	waitForRun(t, done)
}

func TestQEndsTheRun(t *testing.T) {
	disp := xvfb(t)
	done, c, win := runInBackground(t, disp)
	if err := xtest.Init(c); err != nil {
		t.Skipf("no XTEST: %v", err)
	}
	xproto.SetInputFocus(c, xproto.InputFocusPointerRoot, win, xproto.TimeCurrentTime)
	setup := xproto.Setup(c)
	km, err := xproto.GetKeyboardMapping(c, setup.MinKeycode, byte(int(setup.MaxKeycode)-int(setup.MinKeycode)+1)).Reply() //nolint:gosec // keycodes are 8 to 255
	if err != nil {
		t.Fatal(err)
	}
	var q byte
	for i, s := range km.Keysyms {
		if s == keysymLowerQ {
			q = byte(int(setup.MinKeycode) + i/int(km.KeysymsPerKeycode)) //nolint:gosec // a keycode
			break
		}
	}
	if q == 0 {
		t.Skip("no key types q")
	}
	xtest.FakeInput(c, xproto.KeyPress, q, xproto.TimeCurrentTime, win, 0, 0, 0)
	xtest.FakeInput(c, xproto.KeyRelease, q, xproto.TimeCurrentTime, win, 0, 0, 0)
	waitForRun(t, done)
}

package uitool

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/0magnet/cdp"
)

// rackShotLink is what the rack plays for its picture: a colored model for the
// monitors, and two generators for the scopes.
const rackShotLink = "halvorsen&ar=0&rot=30,40,0&lw=2&gs=1&gc=4&tr=40000&g1w=0&g2w=0&g1f=45&g2f=52&mx=rl.cl:0,rr.cr:0,rl.g1,rr.g2"

// rackShotSetJS puts a test pattern on the Video bay and its colors on the
// Video scopes.
const rackShotSetJS = `(function(){
  function pick(id,name){var s=document.getElementById(id);if(!s)return;
    for(var i=0;i<s.options.length;i++)if(s.options[i].textContent.trim().toLowerCase().indexOf(name)===0){
      s.selectedIndex=i;s.dispatchEvent(new Event('input',{bubbles:true}));s.dispatchEvent(new Event('change',{bubbles:true}));return}}
  pick('video-band','test');pick('vsc-wf-show','parade');pick('vsc-vs-tint','picture');
  document.querySelectorAll('body > canvas,#gocanvas').forEach(function(e){e.style.opacity=0}); // the monitors still have the model
  var p=document.getElementById('video-power');if(p&&!p.checked)p.click();
  document.getElementById('radio-module').scrollIntoView({block:'center'}); // it looks for stations once seen
})()`

// rackShotBayJS scrolls bay i of the rack into view and says where it is, on the
// screen and in the rack, or nothing past the last.
const rackShotBayJS = `new Promise(function(ok){
  var f=document.querySelector('.rack-frame'),bays=f.querySelectorAll(':scope > .runit:not(.bay-away)'),b=bays[%d];
  if(!b){ok('');return}
  b.scrollIntoView({block:'center'});
  setTimeout(function(){var r=b.getBoundingClientRect(),q=f.getBoundingClientRect(),l=bays[bays.length-1].getBoundingClientRect(),x0=1e9,x1=0;
    f.querySelectorAll('.sect').forEach(function(m){var s=m.getBoundingClientRect();if(s.width){x0=Math.min(x0,s.left);x1=Math.max(x1,s.right)}});
    ok(JSON.stringify({X:x0-8,Y:r.top,W:x1-x0+16,H:r.height,Top:r.top-q.top,Whole:l.bottom-q.top}))},700)})`

// captureRack takes the whole rack, every bay under the one before it, and each
// bay by itself, all as wide as the rack.
func captureRack(c *cdp.Client) error {
	size := map[string]any{"width": 1920, "height": 1600, "deviceScaleFactor": 1, "mobile": false}
	if _, err := c.Call("Emulation.setDeviceMetricsOverride", size); err != nil {
		return err
	}
	defer c.Call("Emulation.clearDeviceMetricsOverride", map[string]any{}) //nolint:errcheck // the picture is taken
	gotoModel(c, rackShotLink)
	waitForPanel(c)
	c.Click(5, 5) // sound starts with a hand on the page
	c.Eval(rackShotSetJS)
	for range 20 { // the scopes fill, and the Radio finds its stations
		time.Sleep(time.Second)
		if n, ok := c.Eval(`document.querySelectorAll("#radio-list option").length`).(float64); ok && n > 1 {
			break
		}
	}
	time.Sleep(4 * time.Second)
	dir := filepath.Join(*shotDirOut, "ui")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	var out *image.RGBA
	bays := 0
	for i := 0; ; i++ {
		raw, ok := c.Eval(fmt.Sprintf(rackShotBayJS, i)).(string)
		if !ok {
			return errors.New("no answer from the page")
		}
		if raw == "" {
			break
		}
		var bay struct{ X, Y, W, H, Top, Whole float64 }
		if err := json.Unmarshal([]byte(raw), &bay); err != nil {
			return err
		}
		shot, err := pageShot(c)
		if err != nil {
			return err
		}
		px := func(v float64) int { return int(math.Round(v)) }
		if out == nil {
			out = image.NewRGBA(image.Rect(0, 0, px(bay.W), px(bay.Whole)))
			draw.Draw(out, out.Rect, image.NewUniform(color.Black), image.Point{}, draw.Src)
		}
		to := image.Rect(0, px(bay.Top), px(bay.W), px(bay.Top)+px(bay.H))
		draw.Draw(out, to, shot, image.Pt(px(bay.X), px(bay.Y)), draw.Src)
		saveJPEG(filepath.Join(dir, bayPictureName(i+1)), cropTo(out, to), 85)
		bays++
	}
	if out == nil {
		return errors.New("the page has no rack")
	}
	saveJPEG(filepath.Join(dir, "rack.jpg"), out, 85)
	fmt.Println("  ui/rack.jpg", out.Rect.Dx(), "x", out.Rect.Dy(), "and", bays, "bays")
	return nil
}

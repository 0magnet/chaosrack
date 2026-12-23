// Subcommand firstminute: who is shown the first minute (pkg/firstminute) and
// who is not, in a browser with nothing kept, and what a press does there.
//
// One browser profile is taken through a stranger's visits: the first, a
// link and a kiosk opened in between, the press that starts the sound, the
// suggestions put away, the knobs brought in, and the visit after that. The
// sound is measured on its way to the speakers, which are muted, and the
// browser wants a real press before it plays any.
//
// Usage:
//
//	chaosrack uitool firstminute --serve ./chaosrack

package uitool

import (
	"context"
	"fmt"
	"time"

	"github.com/0magnet/cdp"
	"github.com/0magnet/chaosrack/pkg/firstminute"
)

func firstMinutePrepare() {
	*headless = true
	browserLook.query = ""
	browserLook.autoplay = "user-gesture-required"
	serveFlags = nil // a server that sends its own sound is no stranger's
}

// firstMinuteTapJS measures what reaches the speakers of any context opened
// after it: __loud() is the loudest sample just now, or -1 with none open.
const firstMinuteTapJS = `(function(){
  var was=AudioNode.prototype.connect,an=null;
  AudioNode.prototype.connect=function(to){
    if(to instanceof AudioDestinationNode&&to.context instanceof AudioContext){
      if(!an||an.context!==to.context){an=to.context.createAnalyser();an.fftSize=8192;}
      was.call(this,an);
    }
    return was.apply(this,arguments);
  };
  window.__loud=function(){
    if(!an)return -1;
    if(an.context.state!=='running')return -2;
    var b=new Float32Array(an.fftSize),m=0;an.getFloatTimeDomainData(b);
    for(var i=0;i<b.length;i++)m=Math.max(m,Math.abs(b[i]));
    return m;
  };
})()`

// firstMinuteCheck is one run of the check.
type firstMinuteCheck struct {
	c      *cdp.Client
	failed int
}

func (f *firstMinuteCheck) expect(ok bool, what string) {
	word := "ok  "
	if !ok {
		word = "FAIL"
		f.failed++
	}
	fmt.Println(word, what)
}

func (f *firstMinuteCheck) yes(js string) bool {
	b, _ := f.c.Eval(js).(bool) //nolint:errcheck // anything else is a no
	return b
}

// within waits for js to be true.
func (f *firstMinuteCheck) within(d time.Duration, js string) bool {
	for deadline := time.Now().Add(d); ; time.Sleep(200 * time.Millisecond) {
		if f.yes(js) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
	}
}

// open goes to path and waits for the rack. By way of a blank page, since a
// new hash on the same page is not a visit.
func (f *firstMinuteCheck) open(path string) {
	for _, url := range []string{"about:blank", "http://" + *target + path} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		err := f.c.Navigate(ctx, url)
		cancel()
		if err != nil {
			fmt.Println("open", url, err)
		}
		if url == "about:blank" {
			f.within(10*time.Second, `location.href==='about:blank'`)
		}
	}
	if !f.within(90*time.Second, `!!window.__crBootDone||!!document.querySelector('.rack-frame .sect')`) {
		f.expect(false, path+" never built the rack")
	}
	f.within(20*time.Second, `!!document.querySelector('.rack-frame .sect')`)
	time.Sleep(time.Second)
	f.c.Eval(firstMinuteTapJS)
}

// press is a real one, which a browser lets sound start on.
func (f *firstMinuteCheck) press(sel string) {
	p := f.c.EvalJSON(fmt.Sprintf(`(function(){var r=document.querySelector(%q).getBoundingClientRect();return JSON.stringify({x:r.left+r.width/2,y:r.top+r.height/2})})()`, sel))
	x, okX := p["x"].(float64)
	y, okY := p["y"].(float64)
	if !okX || !okY || x == 0 {
		f.expect(false, sel+" is not there to press")
		return
	}
	f.c.Click(x, y)
	time.Sleep(300 * time.Millisecond)
}

const (
	firstMinuteOnJS   = `document.body.classList.contains('first-minute')&&getComputedStyle(document.getElementById('instrument')).visibility==='hidden'&&getComputedStyle(document.getElementById('gocanvas')).visibility==='visible'`
	firstMinuteNoneJS = `!document.getElementById('first-minute')&&!document.body.classList.contains('first-minute')`
	firstMinuteSeenJS = `(function(s){var e=document.querySelector(s);return !!e&&e.getClientRects().length>0&&getComputedStyle(e).visibility==='visible'})`
)

func runFirstMinute() {
	c, err := dial()
	if err != nil {
		fmt.Println(err)
		exit(1)
	}
	f := &firstMinuteCheck{c: c}
	keptJS := func(v string) string {
		return fmt.Sprintf("localStorage.getItem(%q)===%q", firstminute.StoreKey, v)
	}

	f.expect(f.within(20*time.Second, firstMinuteOnJS), "a stranger sees the figure and not the knobs")
	f.expect(f.yes(firstMinuteSeenJS+`('#fm-start')`), "and one thing to press")
	f.expect(f.yes(`location.hash===''`), "and the address stays plain")
	f.expect(f.within(10*time.Second, `document.activeElement.id==='fm-start'`), "and the keyboard starts there")

	for _, path := range []string{"/#globe", "/?panel=none", "/?panel=hidden", "/?panel=shown", "/?arenacheck"} {
		f.open(path)
		f.expect(f.yes(firstMinuteNoneJS), "not at "+path)
		f.expect(f.yes(`__loud()===-1`), "and nothing sounds at "+path)
	}

	f.open("/")
	f.expect(f.yes(firstMinuteOnJS), "the next visit is still the first minute")
	f.expect(f.yes(`__loud()===-1`), "nothing sounds before a press")
	f.press("#fm-start")
	f.expect(f.within(20*time.Second, `__loud()>0.005`), "one press starts the sound")
	f.expect(f.yes(`document.getElementById('mode-select').value==='soundtube'`), "and the figure it draws")
	f.expect(f.within(30*time.Second, `getComputedStyle(document.getElementById('fm-tries')).pointerEvents!=='none'&&`+firstMinuteSeenJS+`('#fm-tries')`), "then the suggestions come up")
	for _, s := range firstminute.Suggestions {
		f.press("[data-try=" + s.Key + "]")
		f.expect(f.within(20*time.Second, fmt.Sprintf(`document.getElementById('mode-select').value===%q&&__loud()>0.005`, firstminute.LinkModel(s.Link))), s.Title+" shows and sounds")
	}
	f.press("#fm-sound")
	f.expect(f.within(10*time.Second, `__loud()<0.002`), "stop is silence")
	f.press("#fm-more")
	f.expect(!f.yes(firstMinuteSeenJS+`('#fm-tries')`), "the suggestions can be put away")

	f.open("/")
	f.press("#fm-start")
	f.expect(f.within(20*time.Second, `__loud()>0.005`), "the next visit plays")
	time.Sleep(14 * time.Second)
	f.expect(!f.yes(firstMinuteSeenJS+`('#fm-tries')`) && f.yes(keptJS(firstminute.KeptDismissed)), "and remembers they were put away")
	f.press("#fm-more")
	f.expect(f.yes(firstMinuteSeenJS+`('#fm-tries')`), "and brings them back when asked")
	f.press("#fm-knobs")
	f.expect(f.within(10*time.Second, `!document.body.classList.contains('first-minute')&&`+firstMinuteSeenJS+`('#instrument')`), "the knobs come in")
	f.expect(f.within(10*time.Second, `__loud()<0.002`), "and the sound stops")

	f.open("/")
	f.expect(f.yes(firstMinuteNoneJS), "the visit after that has the rack from the start")
	f.open("/?first=1")
	f.expect(f.yes(firstMinuteOnJS), "?first=1 shows it again")
	f.c.Eval(fmt.Sprintf(`localStorage.removeItem(%q)`, firstminute.StoreKey))
	f.open("/")
	f.expect(f.yes(firstMinuteNoneJS), "a visitor from before there was one never sees it")
	if f.failed > 0 {
		fmt.Println(f.failed, "failed")
		exit(1)
	}
}

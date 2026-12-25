package uitool

import (
	"context"
	"fmt"
	"time"

	"github.com/0magnet/cdp"
)

// pageTapJS measures what reaches the speakers of any context opened
// after it: __loud() is the loudest sample just now, or -1 with none open.
const pageTapJS = `(function(){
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

// pageCheck is a run of checks on the page in a browser.
type pageCheck struct {
	c      *cdp.Client
	failed int
}

func (p *pageCheck) expect(ok bool, what string) {
	word := "ok  "
	if !ok {
		word = "FAIL"
		p.failed++
	}
	fmt.Println(word, what)
}

func (p *pageCheck) yes(js string) bool {
	b, _ := p.c.Eval(js).(bool) //nolint:errcheck // anything else is a no
	return b
}

// within waits for js to be true.
func (p *pageCheck) within(d time.Duration, js string) bool {
	for deadline := time.Now().Add(d); ; time.Sleep(200 * time.Millisecond) {
		if p.yes(js) {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
	}
}

// open goes to path and waits for the rack. By way of a blank page, since a
// new hash on the same page is not a visit.
func (p *pageCheck) open(path string) {
	for _, url := range []string{"about:blank", "http://" + *target + path} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		err := p.c.Navigate(ctx, url)
		cancel()
		if err != nil {
			fmt.Println("open", url, err)
		}
		if url == "about:blank" {
			p.within(10*time.Second, `location.href==='about:blank'`)
		}
	}
	if !p.within(90*time.Second, `!!window.__crBootDone||!!document.querySelector('.rack-frame .sect')`) {
		p.expect(false, path+" never built the rack")
	}
	p.within(20*time.Second, `!!document.querySelector('.rack-frame .sect')`)
	time.Sleep(time.Second)
	p.c.Eval(pageTapJS)
}

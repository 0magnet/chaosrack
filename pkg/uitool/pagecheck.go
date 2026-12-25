package uitool

import (
	"fmt"
	"time"

	"github.com/0magnet/cdp"
)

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

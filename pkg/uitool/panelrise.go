// Subcommand panelrise: that a panel a scene brings up is right the moment it
// is up. While the panel is down, a model change leaves rebuilding it for
// later (pkg/attractor/scenerack_js.go). A small scene goes through a few
// models and raises it, and what it then shows and answers is held against
// the same panel rebuilt at once.
//
// Usage, in the repository, with Go to build the scene:
//
//	chaosrack uitool panelrise --serve ./chaosrack

package uitool

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func panelRisePrepare() {
	*headless = true
	dir, err := os.MkdirTemp("", "uitool-scene-")
	if err != nil {
		fmt.Println(err)
		exit(1)
	}
	atExit = append(atExit, func() { _ = os.RemoveAll(dir) }) //nolint:errcheck // a temp dir
	scene := filepath.Join(dir, "panelrise.wasm")
	build := exec.Command("go", "build", "-buildmode=c-shared", "-o", scene, "./pkg/uitool/testdata/panelrise") //nolint:gosec // fixed arguments and a temp file
	build.Env = append(os.Environ(), "GOOS=wasip1", "GOARCH=wasm", "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Printf("panelrise: %v\n%s", err, out)
		exit(1)
	}
	serveFlags = []string{"--scene", scene}
	browserLook.query = "?scene=/scene.wasm&panel=rise"
}

// panelRiseStateJS is __panel(): the address, what rackctl lists and answers,
// and every part of the panel with its classes, by name.
const panelRiseStateJS = `window.__panel=function(){
  var s={address:location.hash,list:rackctl.list()};
  JSON.parse(s.list).forEach(function(c){s['value of '+c.id]=String(rackctl.get(c.id))});
  document.querySelectorAll('.rack-frame .sect').forEach(function(m,i){
    var h=m.querySelector('.sect-hdr'),name=(h?h.textContent:'')+' '+i;
    s['parts of '+name]=Array.from(m.querySelectorAll('*')).map(function(e){return e.tagName+'#'+e.id+'.'+(e.getAttribute('class')||'')}).join('\n');
    s['options of '+name]=Array.from(m.querySelectorAll('option')).map(function(o){return o.value+'='+o.textContent}).join('\n');
    s['marks of '+name]=Array.from(m.querySelectorAll('[data-doc]')).map(function(e){return e.getAttribute('data-doc')}).join('\n');
  });
  return s;
};
window.__panelUnlike=function(a,b){
  return Object.keys(Object.assign({},a,b)).filter(function(k){return a[k]!==b[k]}).map(function(k){
    var x=String(a[k]).split('\n'),y=String(b[k]).split('\n'),i=0;
    while(i<x.length&&x[i]===y[i])i++;
    return k+': '+String(x[i]).slice(0,120)+' | '+String(y[i]).slice(0,120);
  }).join('\n');
};true`

func runPanelRise() {
	c, err := dial()
	if err != nil {
		fmt.Println(err)
		exit(1)
	}
	f := &firstMinuteCheck{c: c}
	const model = `document.getElementById('mode-select').value`
	f.c.Eval(panelRiseStateJS)
	f.expect(f.within(60*time.Second, model+`==='clifford'`), "the scene plays")
	f.c.Eval(`window.__kept=document.querySelector('#params').firstChild;true`)
	f.expect(f.within(20*time.Second, model+`==='hopf'`), "and changes models")
	f.expect(f.yes(`!!__kept&&__kept.isConnected&&document.body.classList.contains('rack-below')`), "without rebuilding the panel nobody sees")
	f.expect(f.within(30*time.Second, `!document.body.classList.contains('rack-below')`), "the panel comes up")
	f.expect(f.yes(model+`==='lorenz'&&!__kept.isConnected`), "rebuilt for the model on show")
	time.Sleep(3 * time.Second) // the Lyapunov exponent is measured a while after
	// The backdrop's selector turned to where it stands rebuilds the panel at
	// once, and does nothing else.
	f.c.Eval(`window.__risen=__panel();document.getElementById('bg-visual').dispatchEvent(new Event('change'));true`)
	time.Sleep(3 * time.Second)
	unlike, _ := f.c.Eval(`__panelUnlike(__risen,__panel())`).(string) //nolint:errcheck // checked below
	n, _ := f.c.Eval(`Object.keys(__risen).length`).(float64)          //nolint:errcheck // checked below
	f.expect(n > 400 && unlike == "", fmt.Sprintf("and the same as one rebuilt at once, in %d things", int(n)))
	if unlike != "" {
		fmt.Println(unlike)
	}
	if f.failed > 0 {
		fmt.Println(f.failed, "failed")
		exit(1)
	}
}

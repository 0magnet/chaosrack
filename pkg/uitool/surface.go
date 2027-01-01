// The part of layout that holds the control surface to its rules: every big
// knob on the bays' columns and rows, every standard cell with all of its
// parts, and a panel on which nothing moves and no print changes, whatever model
// is chosen or selector turned. The exceptions are listed, and one that is no
// longer needed fails too, so the lists only shrink.

package uitool

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/cdp"
)

// surfaceKnobsOff are the places whose big knob is off its column or row.
var surfaceKnobsOff = strings.Fields(`
	4.8.3
	15.3.3 15.4.3 15.5.3 15.6.3 15.7.3 15.8.3 15.9.3 15.10.3 15.11.3 15.12.3
	16.12.1 16.12.2 16.12.3
	17.5.1 17.5.3
	17.12.1 17.12.2 17.12.3`)

// surfaceCellsShort are the standard cells that lack a part, and which.
var surfaceCellsShort = map[string]string{
	"1.3.3": "buttons", // dt's, for a model that has a step
}

// surfaceMoves are the parts that move, come or go, or whose print changes, with
// a model or a selector: the place and the kind of part.
var surfaceMoves = []string{
	"1.1.3 field", "1.1.3 readout", "1.2.3 field", "1.2.3 readout", // the equations, and LYAP and HZ over them
	"1.3.3 button",                                                   // dt's: come and go with the step
	"1.7.1 button", "1.8.1 button", "1.12.1 button", "1.12.3 button", // letters
	"1.11.1 button",                                      // the water's DRIVE, which stands elsewhere on Video and Rutt-Etra
	"2.7.2 button",                                       // SKIN's letters
	"2.9.1 print",                                        // START, with SRC on its last position
	"17.6.1 readout", "17.6.2 readout", "17.6.3 readout", // the Mod matrix's rows
	"17.6.3 button", // its pages
}

// A run may try a part of the models and selectors, and write what moved for one
// that judges the parts together: the lists need them all to be judged.
var (
	layoutPart   = fs.String("layout-part", "1/1", "layout: which part of the models and selectors to try, K/N")
	layoutFound  = fs.String("layout-found", "", "layout: write what moved to this file and leave the exceptions no longer needed to --layout-judge")
	layoutJudged = fs.String("layout-judge", "", "layout: open no page, and hold the --layout-found files that match this pattern to the lists")
)

// surfaceKnobOff is how far, in pixels, a knob may be off its column or row.
const surfaceKnobOff = 2.5

// surfaceJS is __surface(): the panel's parts, each with its place. A bay is
// twelve slots of 142.24 with a seam of 2, and its rows are 160 from 24 down.
const surfaceJS = `(()=>{
const bays=()=>[...document.querySelectorAll('.runit-open')].map(open=>{
  const bay=open.parentNode.firstElementChild.getAttribute('data-bay'),box=open.getBoundingClientRect();
  return {open,bay,box,k:box.width/(12*142.24-2)};
}).filter(b=>b.bay&&b.box.width);
const at=(b,e)=>{const r=e.getBoundingClientRect(),x=(r.left-b.box.left)/b.k,y=(r.top-b.box.top)/b.k,w=r.width/b.k,h=r.height/b.k;
  const col=Math.min(12,Math.max(1,1+Math.floor((x+w/2+1)/142.24))),row=Math.min(3,Math.max(1,1+Math.floor((y+h/2-24)/160)));
  return {at:b.bay+'.'+col+'.'+row,x,y,w,h,dx:x+w/2-((col-.5)*142.24-1),dy:y+h/2-(24+(row-.5)*160)}};
const shown=e=>e.checkVisibility({visibilityProperty:true});
const PARTS={
  'name display':'.dmdv','readout':'.punit-top .dmdval, .punit-top .u-val','encoder':'.knob.knobb','center trim':'.knob.knobb .knob-fine',
  'fine trim readout':'.u-step','fine trim knob':'.stepknob','fine trim reset':'.steprst','reset':'.rst:not(.steprst)','buttons':'.trio .trio-btn:nth-child(3)'};
window.__surface=()=>{
  const knobs=[],cells=[];
  bays().forEach(b=>{
    b.open.querySelectorAll('.knob:not(.knob-fine):not(.knob-inner)').forEach(e=>{
      if(!shown(e))return;const p=at(b,e);if(p.w>=45)knobs.push(p)});
    b.open.querySelectorAll('.dmdcell').forEach(c=>{
      if(!shown(c))return;
      const lacks=Object.keys(PARTS).filter(n=>![...c.querySelectorAll(PARTS[n])].some(shown));
      cells.push({at:at(b,c).at,lacks:lacks.join(', ')})});
  });
  return JSON.stringify({knobs,cells});
};
const KIND=e=>e.matches('.knob')?'knob':e.matches('.sw')?'switch':e.matches('button')?'button':e.closest('.dmdv')?'name display':
  e.matches('.numin,.led,.dmd')?'readout':e.matches('canvas,.monbezel')?'screen':e.matches('.plabel,.u-lbl,.swsec-hdr,.sect-hdr')?'print':'field';
const parts=()=>{const out=new Map();
  bays().forEach(b=>b.open.querySelectorAll('.knob:not(.knob-fine),input:not([type=range]):not([type=hidden]),button:not(.rst),textarea,.led,.dmd:not(.dmdmirror),canvas:not(.value-dial),.monbezel,.plabel,.u-lbl,.swsec-hdr,.sect-hdr').forEach(e=>{
    if(!shown(e)||e.matches('.dmdmirror'))return;const p=at(b,e);if(p.w<4||p.h<4)return;
    const kind=KIND(e),key=p.at+' '+kind;p.text=kind==='print'||kind==='button'?(e.textContent||'').trim():'';
    if(!out.has(key))out.set(key,[]);out.get(key).push(p)}));
  return out};
// A knob by its middle: how wide it is, is the KNOB selector's to say.
const near=(p,q,kind)=>kind==='knob'?Math.abs(p.dx-q.dx)<=2&&Math.abs(p.dy-q.dy)<=2:['x','y','w','h'].every(k=>Math.abs(p[k]-q[k])<=2);
const unlike=(a,b)=>{const out={};
  new Set([...a.keys(),...b.keys()]).forEach(key=>{const was=a.get(key)||[],is=b.get(key)||[],how=new Set(),kind=key.slice(key.indexOf(' ')+1);
    was.forEach(p=>{const q=is.filter(q=>near(p,q,kind));if(!q.length)how.add('goes');else if(!q.some(q=>q.text===p.text))how.add('print changes')});
    is.forEach(q=>{if(!was.some(p=>near(p,q,kind)))how.add('comes')});
    if(how.size)out[key]=[...how]});
  return out};
const sleep=ms=>new Promise(r=>setTimeout(r,ms));
const settled=async()=>{let was=parts();for(let i=0;i<12;i++){await sleep(120);const is=parts();if(!Object.keys(unlike(was,is)).length)return is;was=is}return was};
const set=(id,v)=>{const s=document.getElementById(id);if(!s)return;s.value=v;s.dispatchEvent(new Event('change',{bubbles:true}))};
window.__surfaceSweep=(turns,home)=>{
  const s=window.__swept={done:false,at:'',n:0,found:{}};
  (async()=>{
    if(home){set(home[0],home[1]);await sleep(1500)}
    const base=await settled(),was=document.getElementById('mode-select').value;
    for(const [id,v,back] of turns){s.at=id+'='+v;set(id,v);await sleep(home?250:40);
      const model=document.getElementById('mode-select');
      if(!home&&model.value!==was){model.value=was;model.dispatchEvent(new Event('change'));await sleep(1500);s.n++;continue}
      const d=unlike(base,await settled());
      for(const k in d){const f=s.found[k]=s.found[k]||{how:[],by:[]};d[k].forEach(h=>f.how.includes(h)||f.how.push(h));f.by.push(s.at)}
      if(back!==undefined){set(id,back);await sleep(40)}
      s.n++}
    s.done=true})().catch(e=>{s.error=String(e);s.done=true});
  return true};
window.__surfaceModels=()=>[...document.getElementById('mode-select').options].map(o=>['mode-select',o.value]).filter(t=>!/desk|hostterm/.test(t[1]));
// Those on the panel for the model there is. Not the lists that choose a model or
// ask for a device, a file or the network, nor the second to fourth of a kind.
window.__surfaceSelectors=()=>[...document.querySelectorAll('.runit-open select')].filter(s=>s.id&&s.options.length>1&&shown(s.parentElement)&&!/^(mode-select|bay-.*|fam-.*|cat-.*|radio-.*|video-.*|cam.*|.*file.*|.*dev.*|scope[2-4]-.*|gen-[yzv]-.*)$/.test(s.id)).flatMap(s=>{
  const others=[...s.options].filter(o=>!o.disabled&&o.value!==s.value).map(o=>o.value);
  return [...new Set([others[0],others[others.length-1]])].filter(v=>v!==undefined).map(v=>[s.id,v,s.value])});
return true})()`

// surfacePrepare gives layout a browser of its own, with --serve or --headless.
// Its window is small, as what the model costs to draw is not looked at.
func surfacePrepare() {
	if *serveBin == "" && !*headless {
		return
	}
	*headless = true
	browserLook.window = "1200,700"
	browserLook.scale = "1" // at half of it a border is two pixels, and all is off by them
	browserLook.angle = *parityAngle
	browserLook.query = "?panelgl=off"
}

// surfaceFails is what the control surface breaks of its rules. The panel is only
// turned in a browser of layout's own.
func surfaceFails(c *cdp.Client) []string {
	if ok, _ := c.Eval(surfaceJS).(bool); !ok { //nolint:errcheck // checked
		return []string{"the page has no control surface to measure"}
	}
	page := &pageCheck{c: c}
	page.within(60*time.Second, `document.querySelectorAll('.runit-open .sect').length>40&&!!document.querySelector('.runit-open [data-loc]')`)
	time.Sleep(3 * time.Second)
	seen := c.EvalJSON(`__surface()`)
	fails := surfaceKnobFails(rowsOf(seen["knobs"]))
	cells := rowsOf(seen["cells"])
	if !*headless {
		return append(fails, surfaceCellFails(cells)...)
	}
	part, parts, ok := partOf(*layoutPart)
	if !ok {
		return append(fails, fmt.Sprintf("--layout-part %q is not K/N", *layoutPart))
	}
	share := fmt.Sprintf(`.filter((_,i)=>i%%%d===%d)`, parts, part-1)
	found := map[string][]string{}
	surfaceSweep(c, found, fmt.Sprintf(`__surfaceSweep(__surfaceModels()%s,['mode-select','lorenz'])`, share), "models")
	c.Eval(`(()=>{const s=document.getElementById('mode-select');s.value='lorenz';s.dispatchEvent(new Event('change'));return true})()`)
	time.Sleep(2 * time.Second)
	fails = append(fails, surfaceCellFails(append(cells, rowsOf(c.EvalJSON(`__surface()`)["cells"])...))...)
	surfaceSweep(c, found, fmt.Sprintf(`__surfaceSweep(__surfaceSelectors()%s)`, share), "selectors")
	if *layoutFound == "" {
		return append(fails, append(surfaceMoveFails(found), surfaceMovesUnneeded(found)...)...)
	}
	if err := surfaceFoundWrite(*layoutFound, found); err != nil {
		fails = append(fails, err.Error())
	}
	return append(fails, surfaceMoveFails(found)...)
}

// surfaceSweep runs the sweep that js starts, and adds what it finds to found.
func surfaceSweep(c *cdp.Client, found map[string][]string, js, of string) {
	c.Eval(js)
	began := time.Now()
	var swept map[string]any
	for time.Since(began) < 15*time.Minute {
		time.Sleep(time.Second)
		if swept = c.EvalJSON(`JSON.stringify(__swept)`); swept["done"] == true {
			break
		}
	}
	if swept["done"] != true || swept["error"] != nil {
		found["the sweep of "+of] = append(found["the sweep of "+of], fmt.Sprintf("stopped at %v: %v", swept["at"], swept["error"]))
	}
	fmt.Printf("%s: %v settings in %s\n", of, swept["n"], time.Since(began).Round(time.Second))
	parts, _ := swept["found"].(map[string]any) //nolint:errcheck // none found
	for at, v := range parts {
		f, _ := v.(map[string]any) //nolint:errcheck // the probe's own
		by := stringsOf(f["by"])
		how := stringsOf(f["how"])
		slices.Sort(how)
		found[at] = append(found[at], fmt.Sprintf("%s, for %d %s, such as %s", strings.Join(how, " and "), len(by), of, strings.Join(by[:min(3, len(by))], " ")))
	}
}

func surfaceKnobFails(knobs []map[string]any) []string {
	var fails, off []string
	for _, k := range knobs {
		at, _ := k["at"].(string)  //nolint:errcheck // the probe's own
		dx, _ := k["dx"].(float64) //nolint:errcheck // the probe's own
		dy, _ := k["dy"].(float64) //nolint:errcheck // the probe's own
		if max(dx, -dx, dy, -dy) <= surfaceKnobOff {
			continue
		}
		off = append(off, at)
		if !slices.Contains(surfaceKnobsOff, at) {
			fails = append(fails, fmt.Sprintf("the knob at %s is %.1fpx across and %.1fpx down from its column and row", at, dx, dy))
		}
	}
	fmt.Printf("big knobs: %d, %d off their column or row\n", len(knobs), len(off))
	return append(fails, surfaceUnneeded("knob off its column or row", surfaceKnobsOff, off)...)
}

func surfaceCellFails(cells []map[string]any) []string {
	var fails, short, listed []string
	for _, c := range cells {
		at, _ := c["at"].(string)       //nolint:errcheck // the probe's own
		lacks, _ := c["lacks"].(string) //nolint:errcheck // the probe's own
		if lacks == "" {
			continue
		}
		short = append(short, at)
		if surfaceCellsShort[at] != lacks {
			fails = append(fails, fmt.Sprintf("the standard cell at %s lacks: %s", at, lacks))
		}
	}
	if *headless { // what a cell lacks for one model it may have for another
		listed = slices.Collect(maps.Keys(surfaceCellsShort))
	}
	fmt.Printf("standard cells: %d, %d short of a part\n", len(cells), len(short))
	return append(fails, surfaceUnneeded("cell short of a part", listed, short)...)
}

func surfaceMoveFails(found map[string][]string) []string {
	var fails []string
	for at, how := range found {
		line := fmt.Sprintf("%s: %s", at, strings.Join(how, "; "))
		if slices.Contains(surfaceMoves, at) {
			fmt.Println("known:", line)
		} else {
			fails = append(fails, line)
		}
	}
	slices.Sort(fails)
	return fails
}

// surfaceMovesUnneeded are the exceptions that nothing found needs.
func surfaceMovesUnneeded(found map[string][]string) []string {
	return surfaceUnneeded("part that moves", surfaceMoves, slices.Collect(maps.Keys(found)))
}

func surfaceFoundWrite(path string, found map[string][]string) error {
	b, err := json.Marshal(found)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// surfaceJudge is what the parts whose files match pattern break together.
func surfaceJudge(pattern string) []string {
	files, err := filepath.Glob(pattern)
	if err != nil || len(files) == 0 {
		return []string{fmt.Sprintf("no part's file matches %q", pattern)}
	}
	all := map[string][]string{}
	for _, file := range files {
		b, err := os.ReadFile(file) //nolint:gosec // the pattern's own
		if err != nil {
			return []string{err.Error()}
		}
		var found map[string][]string
		if err := json.Unmarshal(b, &found); err != nil {
			return []string{file + ": " + err.Error()}
		}
		for at, how := range found {
			all[at] = append(all[at], how...)
		}
	}
	fmt.Printf("layout: %d parts judged together\n", len(files))
	return append(surfaceMoveFails(all), surfaceMovesUnneeded(all)...)
}

// partOf reads K/N, the Kth of N parts.
func partOf(s string) (part, parts int, ok bool) {
	k, n, cut := strings.Cut(s, "/")
	part, err := strconv.Atoi(k)
	parts, err2 := strconv.Atoi(n)
	return part, parts, cut && err == nil && err2 == nil && part >= 1 && part <= parts
}

// surfaceUnneeded is a line for each place that listed excepts and that is not
// among those found.
func surfaceUnneeded(what string, listed, found []string) []string {
	var out []string
	for _, at := range listed {
		if !slices.Contains(found, at) {
			out = append(out, fmt.Sprintf("%s is listed as a %s and is not one now: take it off the list (pkg/uitool/surface.go)", at, what))
		}
	}
	slices.Sort(out)
	return out
}

func rowsOf(v any) []map[string]any {
	list, _ := v.([]any) //nolint:errcheck // nothing measured is nothing to judge
	var out []map[string]any
	for _, e := range list {
		if m, ok := e.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func stringsOf(v any) []string {
	list, _ := v.([]any) //nolint:errcheck // none
	var out []string
	for _, e := range list {
		out = append(out, fmt.Sprint(e))
	}
	return out
}

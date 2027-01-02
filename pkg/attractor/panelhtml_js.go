//go:build js && wasm && !canvasonly

package attractor

import (
	_ "embed" // for the //go:embed directives below
)

// ── Controls panel HTML ──────────────────────────────────────────────────────

//go:embed panel.css
var panelCSS string

// controlsBody is the panel markup; the stylesheet lives in panel.css
// (embedded above) and is prepended as a <style> block at inject time.
const controlsBody = `
<div class="modules">
<div class="sect console"><div class="sect-hdr" data-doc="console">Console</div>
<div class="row toprow swrow swsecs">
  <div class="swsec consec"><div class="swsec-hdr" data-doc="console.equation">Model</div>
  <!-- The single source of truth for which model is running. It has no face
       of its own any more: the two concentric knobs that used to drive it
       sat on the Console, so the one control the whole rack is about was
       nowhere near the controls it governed, and the rack had two model
       selectors to keep in step with each other. The category rows are the
       face now; this is the wire they all drive. -->
  <select id="mode-select" style="display:none"></select>
  <span id="extra-nav"></span>
  <div class="console-btns">
  <span class="grp btn-row"><button class="pushbtn" id="reset-all-btn" data-doc="reset-all-btn"></button><span class="btn-lbl">Reset All</span></span>
  </div>
  </div>
  <div class="swsec"><div class="swsec-hdr" data-doc="console.audio">Audio</div>
    <label class="grp" style="cursor:pointer;" data-doc="midi-sw-cell"><input type="checkbox" class="sw" id="midi-sw"> MIDI</label>
    <select id="gen-solo" data-doc="gen-solo" style="display:none"><option value="" selected>none</option><option value="x">1</option><option value="y">2</option><option value="z">3</option><option value="v">4</option></select>
  </div>
  <div class="swsec"><div class="swsec-hdr" data-doc="console.video">Video</div>
    <label class="grp" style="cursor:pointer;" data-doc="cam-sw-cell"><input type="checkbox" class="sw" id="cam-sw"> Cam</label>
  </div>
  <div class="swsec"><div class="swsec-hdr" data-doc="console.rack">Rack</div>
    <label class="grp" style="cursor:pointer;" data-doc="power-sw-cell"><input type="checkbox" class="sw" id="power-sw" checked> Power</label>
    <label class="grp" style="cursor:pointer;" data-doc="handles-on-cell"><input type="checkbox" class="sw" id="handles-on"> Rack bay</label>
    <label class="grp" style="cursor:pointer;" data-doc="show-info-cell"><input type="checkbox" class="sw" id="show-info"> Info</label>
    <label class="grp" style="cursor:pointer;" data-doc="fullscreen-sw-cell"><input type="checkbox" class="sw" id="fullscreen-sw"> Fullscreen</label>
    <label class="grp" style="cursor:pointer;" data-doc="desk-contain-cell"><input type="checkbox" class="sw" id="desk-contain"> Desk</label>
  </div>
  <div class="swsec" id="motion-sec"><div class="swsec-hdr" data-doc="console.motion">Motion</div>
    <label class="grp" style="cursor:pointer;" data-doc="auto-rotate-cell"><input type="checkbox" class="sw" id="auto-rotate" checked> Auto-rot</label>
    <label class="grp" style="cursor:pointer;" data-doc="pause-sw-cell"><input type="checkbox" class="sw" id="pause-sw"> Pause</label>
    <label class="grp" style="cursor:pointer;" data-doc="jam-sw-cell"><input type="checkbox" class="sw" id="jam-sw"> Jam</label>
  </div>
  <!-- The other wasm build, on a page that has one (pagechrome_js.go). Last, so the Gio panel, which leaves it out, has no gap. No id on the switch: nothing outside the page may flip it, as it reloads. -->
  <div class="swsec" id="wasm-switch-sec" style="display:none;" data-page-only><div class="swsec-hdr" data-doc="console.build">Build</div>
    <label class="grp" style="cursor:pointer;" data-doc="wasm-switch-cell"><input type="checkbox" class="sw" data-page-only> TinyGo</label>
  </div>
</div>
</div>
<div id="params-module" hidden><div id="params" class="row"></div></div>
<div class="sect" id="layers-module"><div class="sect-hdr" data-doc="layers">Layers · Colors</div>
<!-- P-units (rackbank_js.go), made by buildPUnitModule, and the four color
     knobs, which are a part of their own (hue and level). The switches the
     P-units' buttons set are kept below, hidden. -->
<div class="punit-grid catgrid" id="layers-bank">
  <div class="punit" id="bg-cell" data-param="bg-visual" data-doc="bg-cell" style="grid-row:1;grid-column:1"><span class="punit-top"><span class="plabel">behind</span></span><select id="bg-visual" data-doc="bg-visual" style="display:none"><option value="" data-doc="bg-visual=off">off</option><option value="spectrogram" data-doc="bg-visual=spectrogram">spectrogram</option><option value="xy" data-doc="bg-visual=xy">xy scope</option><option value="terminal" data-doc="bg-visual=terminal">terminal</option><option value="termanim" data-doc="bg-visual=termanim">animation</option><option value="desk" data-doc="bg-visual=desk">desk</option><option value="shader" data-doc="bg-visual=shader">shader</option><option value="camera" data-doc="bg-visual=camera">video</option><option value="ruttetra" data-doc="bg-visual=ruttetra">rutt-etra</option><option value="water" data-doc="bg-visual=water">water (lens)</option></select><button class="rst" id="rst-bg-visual" data-doc="rst-bg-visual">↺</button></div>
  <div class="punit" id="skin-cell" data-param="skin-visual" data-doc="skin-cell" style="grid-row:2;grid-column:1"><span class="punit-top"><span class="plabel">skin</span></span><select id="skin-visual" data-doc="skin-visual" style="display:none"><option value="" data-doc="skin-visual=off">off</option><option value="spectrogram" data-doc="skin-visual=spectrogram">spectrogram</option><option value="terminal" data-doc="skin-visual=terminal">terminal</option><option value="termanim" data-doc="skin-visual=termanim">animation</option><option value="desk" data-doc="skin-visual=desk">desk</option><option value="shader" data-doc="skin-visual=shader">shader</option><option value="camera" data-doc="skin-visual=camera">video</option></select><button class="rst" id="rst-skin-visual" data-doc="rst-skin-visual">↺</button></div>
  <span class="pcell axcol vmcell pal-cell" id="grp-cbg" style="grid-row:3;grid-column:1" data-doc="grp-cbg"><span class="punit-top"><span class="plabel">bg</span><span class="cswatch"><input type="color" id="color-bg" value="#000000" data-doc="color-bg"><button class="rst" id="rst-color-bg" data-doc="rst-color-bg">↺</button></span></span><span class="ckholder" id="ck-color-bg"></span></span>
  <span class="pcell axcol vmcell pal-cell" id="grp-cstart" style="grid-row:1;grid-column:2" data-doc="grp-cstart"><span class="punit-top"><span class="plabel" id="lbl-cstart">start</span><span class="cswatch"><input type="color" id="color-base" value="#ff0000" data-doc="color-base"><button class="rst" id="rst-color-base" data-doc="rst-color-base">↺</button></span></span><span class="ckholder" id="ck-color-base"></span></span>
  <span class="pcell axcol vmcell pal-cell" id="grp-cmid" style="grid-row:2;grid-column:2" data-doc="grp-cmid"><span class="punit-top"><span class="plabel">mid</span><span class="cswatch"><input type="color" id="color-mid" value="#00ff00" data-doc="color-mid"><button class="rst" id="rst-color-mid" data-doc="rst-color-mid">↺</button></span></span><span class="ckholder" id="ck-color-mid"></span></span>
  <span class="pcell axcol vmcell pal-cell" id="grp-cend" style="grid-row:3;grid-column:2" data-doc="grp-cend"><span class="punit-top"><span class="plabel">end</span><span class="cswatch"><input type="color" id="color-top" value="#0000ff" data-doc="color-top"><button class="rst" id="rst-color-top" data-doc="rst-color-top">↺</button></span></span><span class="ckholder" id="ck-color-top"></span></span>
  <div class="punit" id="src-cell" data-param="gradient-source" data-doc="src-cell" style="grid-row:1;grid-column:3"><span class="punit-top"><span class="plabel">src</span></span><select id="gradient-source" data-doc="gradient-source" style="display:none">
    <option value="5" data-doc="gradient-source=5">off</option>
    <option value="0" data-doc="gradient-source=0">X</option>
    <option value="1" data-doc="gradient-source=1">Y</option>
    <option value="2" selected data-doc="gradient-source=2">Z</option>
    <option value="3" data-doc="gradient-source=3">trail</option><option value="4" data-doc="gradient-source=4">audio</option><option value="6" data-doc="gradient-source=6">level</option><option value="11" data-doc="gradient-source=11">dB</option><option value="7" data-doc="gradient-source=7">corr</option><option value="8" data-doc="gradient-source=8">side</option><option value="9" data-doc="gradient-source=9">bal</option><option value="13" data-doc="gradient-source=13">pos</option><option value="10" data-doc="gradient-source=10">flux</option><option value="12" data-doc="gradient-source=12">pitch</option><option value="15" data-doc="gradient-source=15">note</option><option value="14" data-doc="gradient-source=14">video</option><option value="17" data-doc="gradient-source=17">wrap</option>
  </select><button class="rst" id="rst-gradient-source" data-doc="rst-gradient-source">↺</button></div>
  <div class="punit" id="map-cell" data-param="gradient-colors" data-doc="map-cell" style="grid-row:2;grid-column:3"><span class="punit-top"><span class="plabel">map</span></span><select id="gradient-colors" data-doc="gradient-colors" style="display:none">
    <!-- By kind, as ColorMapKinds has them. -->
    <optgroup label="your colors"><option value="2" selected data-doc="gradient-colors=2">2-color</option>
    <option value="3" data-doc="gradient-colors=3">3-color</option></optgroup>
    <optgroup label="hue circle"><option value="4" data-doc="gradient-colors=4">hue sweep</option></optgroup>
    <optgroup label="ramps"><option value="5" data-doc="gradient-colors=5">heat</option><option value="6" data-doc="gradient-colors=6">blue</option><option value="7" data-doc="gradient-colors=7">gray</option></optgroup>
    <optgroup label="even steps"><option value="8" data-doc="gradient-colors=8">turbo</option><option value="9" data-doc="gradient-colors=9">viridis</option><option value="10" data-doc="gradient-colors=10">magma</option></optgroup>
    <optgroup label="signed"><option value="11" data-doc="gradient-colors=11">diverge</option></optgroup>
  </select><button class="rst" id="rst-gradient-colors" data-doc="rst-gradient-colors">↺</button></div>
  <div class="punit" id="grp-rainbow" data-param="rainbow-freq" data-stops data-doc="grp-rainbow" style="grid-row:3;grid-column:3"><span class="punit-top"><span class="u-lbl">period</span><input type="text" inputmode="decimal" id="slider-value-rfreq" class="numin u-val" data-doc="slider-value-rfreq" value="1.00"></span><input type="range" id="rainbow-freq" min="0.05" max="20" value="1" step="0.05" data-doc="rainbow-freq"><button class="rst" id="rst-rfreq" data-doc="rst-rfreq">↺</button></div>
  <div class="punit" id="grp-pshift" data-param="palette-shift" data-stops data-doc="grp-pshift" style="grid-row:1;grid-column:4"><span class="punit-top"><span class="u-lbl">shift</span><input type="text" inputmode="decimal" id="slider-value-pshift" class="numin u-val" data-doc="slider-value-pshift" value="0.00"></span><input type="range" id="palette-shift" min="-1" max="1" value="0" step="0.01" data-doc="palette-shift"><button class="rst" id="rst-pshift" data-doc="rst-pshift">↺</button></div><div class="punit" id="grp-pdrift" data-param="palette-drift" data-stops data-doc="grp-pdrift" style="grid-row:2;grid-column:4"><span class="punit-top"><span class="u-lbl">drift</span><input type="text" inputmode="decimal" id="slider-value-pdrift" class="numin u-val" data-doc="slider-value-pdrift" value="+0.00"></span><input type="range" id="palette-drift" min="-4" max="4" value="0" step="0.05" data-doc="palette-drift"><button class="rst" id="rst-pdrift" data-doc="rst-pdrift">↺</button></div><div class="punit layer-swapped" id="grp-foam" data-param="water-foam" data-doc="grp-foam" style="grid-row:2;grid-column:4"><span class="punit-top"><span class="u-lbl">foam</span><input type="text" inputmode="decimal" id="slider-value-foam" class="numin u-val" data-doc="slider-value-foam" value="0"></span><input type="range" id="water-foam" min="0" max="100" value="0" step="1" data-doc="water-foam"><button class="rst" id="rst-foam" data-doc="rst-foam">↺</button></div>
  <div class="punit" id="persist-cell" data-param="persist-fade" data-stops data-doc="persist-cell" style="grid-row:3;grid-column:4"><span class="punit-top"><span class="u-lbl">persist</span><input type="text" inputmode="decimal" id="slider-value-fade" class="numin u-val" data-doc="slider-value-fade" value="10"></span><input type="range" id="persist-fade" min="1" max="60" value="10" step="1" data-doc="persist-fade"><button class="rst" id="rst-fade" data-doc="rst-fade">↺</button></div>
</div>
<span hidden><input type="checkbox" class="sw" id="spect-fill" data-doc="spect-fill-cell"><input type="checkbox" class="sw" id="gradient-reverse" data-doc="gradient-reverse-cell"><input type="checkbox" class="sw" id="color-key-sw" data-doc="color-key-sw-cell"><input type="checkbox" class="sw" id="water-touch" data-doc="water-touch-cell" checked><input type="checkbox" class="sw" id="color-lock-sw" data-doc="color-lock-sw-cell"><input type="checkbox" class="sw" id="back-negative-sw" data-doc="back-negative-sw-cell"><input type="checkbox" class="sw" id="edit-back" data-doc="edit-back-cell"><select id="color-lock" data-doc="color-lock" style="display:none">
    <option value="0" selected data-doc="color-lock=0">auto</option>
    <option value="1" data-doc="color-lock=1">held</option>
    </select></span>
</div>
<div id="model-parts" style="display:none">
<div class="punit" id="speed-cell" data-param="speed-slider" data-stops data-doc="speed-cell"><span class="punit-top"><span class="u-lbl">speed</span><input type="text" inputmode="decimal" id="slider-value-speed" class="numin u-val" data-doc="slider-value-speed" value="1.00"></span><input type="range" id="speed-slider" min="-2" max="2" value="0" step="0.1" data-doc="speed-slider"><button class="rst" id="rst-speed" data-doc="rst-speed">↺</button></div>
<div class="punit" id="measure-mode-cell" data-param="measure-mode" data-doc="measure-mode-stack-cell"><span class="punit-top"><span class="plabel">meas</span></span><select id="measure-mode" style="display:none"><option value="0" selected data-doc="measure-mode=0">off</option><option value="1" data-doc="measure-mode=1">dist</option><option value="2" data-doc="measure-mode=2">angle</option></select><span class="knobhold" id="measure-mode-stack"></span><button class="rst" id="rst-measure-mode" data-doc="rst-measure-mode">↺</button></div>
<span class="mro" data-for="*" data-doc="mro-*"><span class="mro-lbl">lyap</span><span class="mrodmd" data-chars="8" id="lyap-led" data-doc="lyap-led">--.--</span><span class="mrodmd" data-chars="8" id="lyap-verdict" data-doc="lyap-verdict"></span><button class="rst" id="lyap-remeasure" data-doc="lyap-remeasure">↻</button></span>
<span class="mro" data-for="hold" data-doc="mro-hold"><span class="mro-lbl">hold</span><span class="mrodmd" data-chars="8" id="hold-led" data-doc="hold-led">free</span><span class="mrodmd" data-chars="8" id="hold-nudge" data-doc="hold-nudge"></span></span>
<span class="mro" data-for="scopetext" data-doc="mro-scopetext"><span class="mro-lbl">text</span><input type="text" id="stext-in" class="stext-in" maxlength="24" data-no-drag data-doc="stext-in"></span>
<span class="mro" data-for="pong" data-doc="mro-pong"><span class="mro-lbl">score</span><span class="mrodmd" data-chars="4" id="pong-score-l" data-doc="pong-score-l">0</span><span class="mro-sep">:</span><span class="mrodmd" data-chars="4" id="pong-score-r" data-doc="pong-score-r">0</span></span>
<span class="mro" data-for="sprottmorph" data-doc="mro-sprottmorph"><span class="mro-lbl">wired</span><span class="mrodmd" data-chars="8" id="smorph-led" data-doc="smorph-led">D</span></span>
<span class="mro" data-for="bounceball" data-doc="mro-bounceball"><span class="mro-lbl">kicks</span><span class="mrodmd" data-chars="4" id="bounce-kicks" data-doc="bounce-kicks">0</span></span>
<span class="mro" data-for="stlfile" data-doc="mro-stlfile"><span class="mro-lbl">file</span><span class="mrodmd" data-chars="8" id="stlfile-led" data-doc="stlfile-led">none</span></span>
<div class="punit" id="desk-style-cell" data-bank-of="desk" data-doc="desk-style-cell"><span class="punit-top"><span class="plabel">style</span></span><select id="desk-style" data-doc="desk-style" style="display:none"></select><button class="rst" id="rst-desk-style" data-doc="rst-desk-style">↺</button></div>
<div class="punit" id="termanim-cell" data-bank-of="termanim" data-doc="termanim-cell"><span class="punit-top"><span class="plabel">prog</span></span><select id="termanim-pick" data-doc="termanim-pick" style="display:none"></select><button class="rst" id="rst-termanim-pick" data-doc="rst-termanim-pick">↺</button></div>
<div class="punit" id="bif-sweep-cell" data-bank-of="bifurcation" data-doc="bif-sweep-cell"><span class="punit-top"><span class="plabel">sweep</span></span><select id="bif-sweep" data-doc="bif-sweep" style="display:none"></select><button class="rst" id="rst-bif-sweep" data-doc="rst-bif-sweep">↺</button></div>
<div class="punit" id="bif-drive-cell" data-bank-of="bifurcation" data-doc="bif-drive-cell"><span class="punit-top"><span class="plabel">drive</span></span><select id="bif-drive" data-doc="bif-drive" style="display:none"><option value="0" selected>sweep</option><option value="1">audio</option></select><button class="rst" id="rst-bif-drive" data-doc="rst-bif-drive">↺</button></div>
<div class="punit" id="stlfile-builtin-cell" data-bank-of="stlfile" data-doc="stlfile-builtin-cell"><span class="punit-top"><span class="plabel">solid</span></span><select id="stlfile-builtin" data-doc="stlfile-builtin" style="display:none"><option value="" data-doc="stlfile-builtin=off">file</option></select></div>
<div class="punit" id="custom-int-cell" data-doc="custom-int-cell"><span class="punit-top"><span class="plabel">intg</span></span><select id="custom-int-select" data-doc="custom-int-select" style="display:none"><option value="0">euler</option><option value="1" selected>rk4</option></select><button class="rst" id="rst-custom-int-select" data-doc="rst-custom-int-select">↺</button></div>
<div class="punit" id="custom-kind-cell" data-doc="custom-kind-cell"><span class="punit-top"><span class="plabel">kind</span></span><select id="custom-kind-select" data-doc="custom-kind-select" style="display:none"><option value="0" selected data-doc="custom-kind-select=0">flow</option><option value="1" data-doc="custom-kind-select=1">iter</option><option value="2" data-doc="custom-kind-select=2">surf</option><option value="3" data-doc="custom-kind-select=3">shape</option></select><button class="rst" id="rst-custom-kind-select" data-doc="rst-custom-kind-select">↺</button></div>
<!-- The Lattice's cells: SRC, what it draws, and how it draws it. In the Lattice's bank, and moved after the running model's own cells while the lattice draws it (latticebank_js.go). lat-on is the switch SRC and the MODEL knob set. -->
<div class="punit" id="lattice-src-cell" data-bank-of="lattice" data-doc="lattice-src-cell"><span class="punit-top"><span class="plabel">src</span></span><select id="lattice-src" data-doc="lattice-src" style="display:none"></select><button class="rst" id="rst-lattice-src" data-doc="rst-lattice-src">↺</button></div>
<div class="punit" id="lattice-n-cell" data-bank-of="lattice" data-param="lattice-n" data-stops data-doc="lattice-n-cell"><span class="punit-top"><span class="u-lbl">rows</span><input type="text" inputmode="decimal" id="slider-value-latrows" class="numin u-val" data-doc="slider-value-latrows" value="12"></span><input type="range" id="lattice-n" min="6" max="24" value="12" step="1" data-doc="lattice-n"><button class="rst" id="rst-lattice-n" data-doc="rst-lattice-n">↺</button></div>
<div class="punit" id="lattice-style-cell" data-bank-of="lattice" data-param="lattice-style" data-doc="lattice-style-cell"><span class="punit-top"><span class="plabel">style</span></span><select id="lattice-style" data-doc="lattice-style" style="display:none"><option value="0" selected data-doc="lattice-style=0">lines</option><option value="1" data-doc="lattice-style=1">ascii</option><option value="2" data-doc="lattice-style=2">shade</option><option value="3" data-doc="lattice-style=3">solid</option></select><button class="rst" id="rst-lattice-style" data-doc="rst-lattice-style">↺</button></div>
<div class="punit" id="lattice-look-cell" data-bank-of="lattice" data-param="lattice-look" data-doc="lattice-look-cell"><span class="punit-top"><span class="plabel">look</span></span><select id="lattice-look" data-doc="lattice-look" style="display:none"><option value="0" selected data-doc="lattice-look=0">glass</option><option value="1" data-doc="lattice-look=1">light</option></select><button class="rst" id="rst-lattice-look" data-doc="rst-lattice-look">↺</button></div>
<div class="punit" id="lattice-opac-cell" data-bank-of="lattice" data-param="lattice-opac" data-stops data-doc="lattice-opac-cell"><span class="punit-top"><span class="u-lbl">opac</span><input type="text" inputmode="decimal" id="slider-value-latopac" class="numin u-val" data-doc="slider-value-latopac" value="10"></span><input type="range" id="lattice-opac" min="0" max="100" value="10" step="1" data-doc="lattice-opac"><button class="rst" id="rst-lattice-opac" data-doc="rst-lattice-opac">↺</button></div>
<div class="punit" id="lattice-stacks-cell" data-bank-of="lattice" data-param="lattice-stacks" data-doc="lattice-stacks-cell"><span class="punit-top"><span class="plabel">stacks</span></span><select id="lattice-stacks" data-doc="lattice-stacks" style="display:none"><option value="0" selected data-doc="lattice-stacks=0">xyz</option><option value="1" data-doc="lattice-stacks=1">auto</option><option value="2" data-doc="lattice-stacks=2">xz</option><option value="3" data-doc="lattice-stacks=3">z</option></select><button class="rst" id="rst-lattice-stacks" data-doc="rst-lattice-stacks">↺</button></div>
<div class="punit" id="lattice-turn-cell" data-bank-of="lattice" data-param="lattice-turn" data-doc="lattice-turn-cell"><span class="punit-top"><span class="plabel">turn</span></span><select id="lattice-turn" data-doc="lattice-turn" style="display:none"><option value="0" selected data-doc="lattice-turn=0">both</option><option value="1" data-doc="lattice-turn=1">lattice</option><option value="2" data-doc="lattice-turn=2">solid</option></select><button class="rst" id="rst-lattice-turn" data-doc="rst-lattice-turn">↺</button></div>
<span hidden><input type="checkbox" class="sw" id="lat-on" data-doc="lat-on"></span>
<input type="checkbox" class="sw" id="desk-pass" data-doc="desk-pass">
<input type="checkbox" class="sw" id="lissajou-keys" data-doc="lissajou-keys">
<button class="pushbtn" id="pong-restart" data-doc="pong-restart"></button>
<button class="pushbtn" id="bounce-drop" data-doc="bounce-drop"></button>
<button class="pushbtn" id="stlfile-load" data-doc="stlfile-load"></button>
</div>
<div class="sect" id="record-module"><div class="sect-hdr" data-doc="record">Record</div>
<div class="recgrid">
  <div class="rec-screen-unit" data-no-drag>
    <span class="monbezel" data-doc="rec-preview-cell"><canvas id="rec-preview" width="244" height="230"></canvas><span id="rec-tally" class="rec-tally"></span></span>
  <label class="grp" style="cursor:pointer;" data-doc="rec-mon-on-cell"><input type="checkbox" class="sw" id="rec-mon-on" checked> Monitor</label>
  </div>
  <div class="rec-controls">
    <div class="rec-unit" data-doc="rec-format">
      <span class="u-lbl">format</span>
      <span class="rec-swrow" data-doc="rec-gif-sw"><span class="rec-legend">webm</span><input type="checkbox" class="sw" id="rec-gif-sw"><span class="rec-legend">gif</span></span>
    </div>
    <div class="rec-unit" data-doc="rec-area">
      <span class="u-lbl">area</span>
      <span class="rec-swrow" data-doc="rec-region-sw"><span class="rec-legend">full</span><input type="checkbox" class="sw" id="rec-region-sw"><span class="rec-legend">region</span></span>
    </div>
    <div class="rec-unit">
      <span class="u-lbl">transport</span>
      <span class="grp rec-btns">
        <button class="recbtn recbtn-rec" id="rec-btn" data-doc="rec-btn"></button>
        <button class="recbtn recbtn-stop" id="rec-stop-btn" data-doc="rec-stop-btn"></button>
        <button class="recbtn recbtn-still" id="screenshot-btn" data-doc="screenshot-btn"></button>
        <button class="recbtn recbtn-wav" id="rec-wav-btn" data-doc="rec-wav-btn"></button>
      </span>
    </div>
    <div class="rec-unit" data-doc="rec-meter-fill-cell">
      <span class="u-lbl">media</span>
      <span class="rec-meter"><span class="rec-meter-fill" id="rec-meter-fill"></span></span>
      <span class="rec-counter" id="rec-status">--:--:--</span>
    </div>
    <div class="rec-unit rec-log" data-doc="rec-log-cell">
      <span class="u-lbl">last take</span>
      <span class="rec-logline" id="rec-log">no takes yet</span>
    </div>
  </div>
</div>
<input type="checkbox" id="rec-sw" class="rec-hidden-state">
</div>
<div class="sect" id="monitor-module"><div class="sect-hdr" data-doc="view-monitor">Monitor</div>
<!-- The picture beside the knobs that turn and move it (viewmonitor_js.go):
     the screen of bay 1's monitor, two rows high, and under it INPUT
     (inputselect_js.go). AMOUNT and the buttons of mutate_js.go are off the panel for
     now: links and scripts have them still. -->
<div class="recgrid">
  <div class="rec-screen-unit" data-no-drag>
    <span class="monbezel" data-doc="view-preview-cell"><canvas id="view-preview" width="232" height="250"></canvas></span>
  <label class="grp" style="cursor:pointer;" data-doc="view-mon-on-cell"><input type="checkbox" class="sw" id="view-mon-on" checked> Monitor</label>
  </div>
</div>
<div class="punit-grid catgrid" id="input-bank"></div>
<div class="punit-grid catgrid" id="mutate-bank" hidden>
  <div class="punit" id="mutate-amount-cell" data-param="mutate-amount" data-stops data-doc="mutate-amount" style="grid-row:1;grid-column:1"><span class="punit-top"><span class="u-lbl">amount</span><input type="text" inputmode="decimal" id="mutate-amount-led" class="numin u-val" data-doc="mutate-amount" value="10"></span><input type="range" id="mutate-amount" min="1" max="50" value="10" step="1" data-doc="mutate-amount"><button class="rst" id="rst-mutate-amount" data-doc="rst-mutate-amount">↺</button></div>
  <div class="mutate-btns" id="mutate-btns" style="grid-row:1;grid-column:2"></div>
</div>
<input type="checkbox" class="sw" id="mutate-sheet" hidden data-doc="mutate-sheet">
</div>
<div class="sect"><div class="sect-hdr" data-doc="view">View</div>
<div class="row vmrow vmaxrow">
  <span class="pcell axcol axrot" data-no-drag data-doc="knob-x-cell">
    <span class="plabel">X</span>
    <span class="grp"><span class="knob" id="knob-x" data-doc="knob-x"><i class="knob-ptr" id="knobptr-x"></i></span><span class="led" id="led-x" data-doc="led-x">000°</span></span>
    <span class="grp axsub"><span class="axlbl">rate</span><input type="range" id="rotation-controls-x" min="-1" max="1" value="0" step="0.1" data-doc="rotation-controls-x"><input type="number" id="slider-value-x" class="numin" data-doc="slider-value-x" min="-1" max="1" step="0.1" value="0"><button class="rst" id="rst-rx" data-doc="rst-rx">↺</button></span>
    <span class="axnorm"><button class="trio-btn" id="normalize-x-btn" data-doc="normalize-x-btn"><i class="trio-lamp">+</i></button><button class="trio-btn" id="normalize-x-back-btn" data-doc="normalize-x-back-btn"><i class="trio-lamp">−</i></button></span>
  </span>
  <span class="pcell axcol axrot" data-no-drag data-doc="knob-y-cell">
    <span class="plabel">Y</span>
    <span class="grp"><span class="knob" id="knob-y" data-doc="knob-y"><i class="knob-ptr" id="knobptr-y"></i></span><span class="led" id="led-y" data-doc="led-y">000°</span></span>
    <span class="grp axsub"><span class="axlbl">rate</span><input type="range" id="rotation-controls-y" min="-1" max="1" value="0" step="0.1" data-doc="rotation-controls-y"><input type="number" id="slider-value-y" class="numin" data-doc="slider-value-y" min="-1" max="1" step="0.1" value="0"><button class="rst" id="rst-ry" data-doc="rst-ry">↺</button></span>
    <span class="axnorm"><button class="trio-btn" id="normalize-y-btn" data-doc="normalize-y-btn"><i class="trio-lamp">+</i></button><button class="trio-btn" id="normalize-y-back-btn" data-doc="normalize-y-back-btn"><i class="trio-lamp">−</i></button></span>
  </span>
  <span class="pcell axcol axrot" data-no-drag data-doc="knob-z-cell">
    <span class="plabel">Z</span>
    <span class="grp"><span class="knob" id="knob-z" data-doc="knob-z"><i class="knob-ptr" id="knobptr-z"></i></span><span class="led" id="led-z" data-doc="led-z">000°</span></span>
    <span class="grp axsub"><span class="axlbl">rate</span><input type="range" id="rotation-controls-z" min="-1" max="1" value="0" step="0.1" data-doc="rotation-controls-z"><input type="number" id="slider-value-z" class="numin" data-doc="slider-value-z" min="-1" max="1" step="0.1" value="0"><button class="rst" id="rst-rz" data-doc="rst-rz">↺</button></span>
    <span class="axnorm"><button class="trio-btn" id="normalize-btn" data-doc="normalize-btn"><i class="trio-lamp">+</i></button><button class="trio-btn" id="normalize-z-back-btn" data-doc="normalize-z-back-btn"><i class="trio-lamp">−</i></button></span>
  </span>
  <span class="pcell axcol vmcell" data-no-drag data-doc="slider-value-panx-cell"><span class="punit-top"><span class="plabel">X</span><input type="number" id="slider-value-panx" class="numin" data-doc="slider-value-panx" min="-180" max="180" step="5" value="0"></span><input type="range" id="pan-x" min="-8" max="8" value="0" step="0.2222222222222222" data-doc="pan-x"><button class="rst" id="rst-panx" data-doc="rst-panx">↺</button></span>
  <span class="pcell axcol vmcell" data-no-drag data-doc="slider-value-pany-cell"><span class="punit-top"><span class="plabel">Y</span><input type="number" id="slider-value-pany" class="numin" data-doc="slider-value-pany" min="-180" max="180" step="5" value="0"></span><input type="range" id="pan-y" min="-8" max="8" value="0" step="0.2222222222222222" data-doc="pan-y"><button class="rst" id="rst-pany" data-doc="rst-pany">↺</button></span>
  <span class="pcell axcol vmcell" data-no-drag data-doc="slider-value-zoom-cell"><span class="punit-top"><span class="plabel">Zoom</span><input type="number" id="slider-value-zoom" class="numin" data-doc="slider-value-zoom" min="-180" max="180" step="0.5" value="0"></span><input type="range" id="camera-zoom" min="-95" max="95" value="0" step="0.25" data-doc="camera-zoom"><input type="number" id="slider-value-fore" class="numin" data-doc="slider-value-fore" min="-1" max="1" step="0.05" value="-1"><input type="range" id="model-fore" min="-1" max="1" value="-1" step="0.05" data-doc="model-fore"><button class="rst" id="rst-zoom" data-doc="rst-zoom">↺</button></span>
</div>
</div>
<div class="sect" id="grid-module"><div class="sect-hdr" data-doc="grid">Grid</div>
<!-- Six P-units (rackbank_js.go), the part every position of a model bank is:
     built from this by buildGridBank. Each selector's knob is mounted in its
     .knobhold, which the dial's own rebuild refills. -->
<div class="punit-grid catgrid" id="grid-bank">
  <div class="punit" id="view-n-cell" data-param="view-n" data-doc="view-n-stack-cell" style="grid-row:1;grid-column:1"><span class="punit-top"><span class="plabel">grid</span></span><select id="view-n" style="display:none">
      <option value="0" selected data-doc="view-n=0">1</option>
      <option value="1" data-doc="view-n=1">2</option>
      <option value="5" data-doc="view-n=5">3</option>
      <option value="2" data-doc="view-n=2">4</option>
      <option value="6" data-doc="view-n=6">6</option>
      <option value="7" data-doc="view-n=7">8</option>
      <option value="3" data-doc="view-n=3">9</option>
      <option value="8" data-doc="view-n=8">12</option>
      <option value="4" data-doc="view-n=4">16</option>
    </select><span class="knobhold" id="view-n-stack"></span><button class="rst" id="rst-view-n" data-doc="rst-view-n">↺</button><input type="checkbox" id="grid-ovl" hidden data-doc="grid-ovl"></div>
  <div class="punit" id="sweep-p-cell" data-param="sweep-p" data-doc="sweep-p-stack-cell" style="grid-row:2;grid-column:1"><span class="punit-top"><span class="plabel">sweep</span></span><select id="sweep-p" style="display:none">
      <!-- Filled by buildSweepDial: the targets are the CURRENT model's own parameters, so this list changes with the mode. -->
      <option value="0" selected data-doc="sweep-p=0">—</option>
    </select><span class="knobhold" id="sweep-p-stack"></span><button class="rst" id="rst-sweep-p" data-doc="rst-sweep-p">↺</button></div>
  <div class="punit" id="sweep2-p-cell" data-param="sweep2-p" data-doc="sweep2-p-stack-cell" style="grid-row:3;grid-column:1"><span class="punit-top"><span class="plabel">down</span></span><select id="sweep2-p" style="display:none">
      <!-- Filled by buildSweepDial from the same per-mode target lists as sweep-p. -->
      <option value="0" selected data-doc="sweep2-p=0">—</option>
    </select><span class="knobhold" id="sweep2-p-stack"></span><button class="rst" id="rst-sweep2-p" data-doc="rst-sweep2-p">↺</button></div>
  <div class="punit" id="sweep-lo-cell" data-param="sweep-lo" data-stops data-doc="sweep-lo-cell" style="grid-row:1;grid-column:2"><span class="punit-top"><span class="u-lbl">from</span><input type="text" inputmode="decimal" id="slider-value-swlo" class="numin u-val" data-doc="slider-value-swlo" value="0.00"></span><input type="range" id="sweep-lo" min="0" max="1" value="0" step="0.01" data-doc="sweep-lo"><button class="rst" id="rst-swlo" data-doc="rst-swlo">↺</button></div>
  <div class="punit" id="sweep-hi-cell" data-param="sweep-hi" data-stops data-doc="sweep-hi-cell" style="grid-row:2;grid-column:2"><span class="punit-top"><span class="u-lbl">to</span><input type="text" inputmode="decimal" id="slider-value-swhi" class="numin u-val" data-doc="slider-value-swhi" value="1.00"></span><input type="range" id="sweep-hi" min="0" max="1" value="1" step="0.01" data-doc="sweep-hi"><button class="rst" id="rst-swhi" data-doc="rst-swhi">↺</button></div>
  <div class="punit" id="grid-focus-cell" data-param="grid-focus" data-doc="grid-focus-cell" style="grid-row:3;grid-column:2"><span class="punit-top"><span class="plabel">focus</span></span><select id="grid-focus" style="display:none">
      <!-- Filled by buildFocusDial: all, then one position per cell of the CURRENT grid. -->
      <option value="0" selected data-doc="grid-focus=0">all</option>
    </select><span class="knobhold" id="grid-focus-stack"></span><button class="rst" id="rst-grid-focus" data-doc="rst-grid-focus">↺</button></div>
</div>
<!-- The switches and the drift the Grid's buttons set, hidden: each is
     still one control to the permalink and Reset All (gridbank_js.go). -->
<span hidden><input type="checkbox" class="sw" id="grid-lbl" checked data-doc="grid-lbl"><input type="checkbox" class="sw" id="grid-lbl-rec" data-doc="grid-lbl-rec"><input type="checkbox" class="sw" id="grid-log" data-doc="grid-log"><input type="checkbox" class="sw" id="grid-back" data-doc="grid-back"><input type="checkbox" class="sw" id="cell-clear" data-doc="cell-clear"><input type="range" id="sweep-drift" min="-0.5" max="0.5" value="0" step="0.01" data-doc="sweep-drift"><input type="range" id="grid-page" min="0" max="63" value="0" step="1" data-doc="grid-page"></span>
</div>
<div class="sect" id="display-module"><div class="sect-hdr" data-doc="display">Display</div>
<!-- P-units (rackbank_js.go), made by buildPUnitModule. The switches their
     buttons set are kept below, hidden: each is still one control to the
     permalink and Reset All, and its buttons light from it. -->
<div class="punit-grid catgrid" id="display-bank">
  <div class="punit" id="line-cell" data-param="line-width" data-stops data-doc="line-cell" style="grid-row:1;grid-column:1"><span class="punit-top"><span class="u-lbl">line</span><input type="text" inputmode="decimal" id="slider-value-line" class="numin u-val" data-doc="slider-value-line" value="1"></span><input type="range" id="line-width" min="1" max="10" value="1" step="1" data-doc="line-width"><button class="rst" id="rst-line" data-doc="rst-line">↺</button></div>
  <div class="punit" id="points-cell" data-param="dash-duty" data-stops data-doc="points-cell" style="grid-row:2;grid-column:1"><span class="punit-top"><span class="u-lbl">points</span><input type="text" inputmode="decimal" id="slider-value-dash" class="numin u-val" data-doc="slider-value-dash" value="0"></span><input type="range" id="dash-duty" min="0" max="4000" value="0" step="10" data-doc="dash-duty"><button class="rst" id="rst-dash" data-doc="rst-dash">↺</button></div>
  <div class="punit" id="trail-controls" data-param="trail-slider" data-stops data-doc="trail-controls" style="grid-row:3;grid-column:1"><span class="punit-top"><span class="u-lbl">trail</span><input type="text" inputmode="decimal" id="slider-value-trail" class="numin u-val" data-doc="slider-value-trail" value="20000"></span><input type="range" id="trail-slider" min="1000" max="500000" value="20000" step="1000" data-doc="trail-slider"><button class="rst" id="rst-trail" data-doc="rst-trail">↺</button></div>
</div>
<span hidden><input type="checkbox" class="sw" id="use-points" data-doc="use-points"><input type="checkbox" class="sw" id="swarm-sw" data-doc="swarm-sw"><input type="checkbox" class="sw" id="density-sw" data-doc="density-sw"><input type="checkbox" class="sw" id="persist-trail" data-doc="persist-trail-cell"><input type="checkbox" class="sw" id="ring-sw" data-doc="ring-sw-cell"><input type="checkbox" class="sw" id="persist-model" data-doc="persist-model"><input type="checkbox" class="sw" id="persist-sweep" data-doc="persist-sweep"><input type="checkbox" class="sw" id="persist-export" data-doc="persist-export"><input type="checkbox" class="sw" id="sect-sw" data-doc="sect-sw-cell"><input type="checkbox" class="sw" id="scope-grat" checked data-doc="scope-grat-cell"><input type="checkbox" class="sw" id="beam-rest" data-doc="beam-rest-cell"><input type="checkbox" class="sw" id="mo-beam" data-doc="mo-beam"><input type="checkbox" class="sw" id="mo-cam" data-doc="mo-cam"><input type="checkbox" class="sw" id="phys-sw" data-doc="phys-sw-wrap"></span>
</div>
<div class="sect"><div class="sect-hdr" data-doc="style">Style</div>
<div class="row vmrow">
  <span class="pcell axcol rstcell" data-doc="knobstyle-stack-cell"><span class="grp vmbay"><span class="grp knoblbl"><span class="plabel">Knob</span><span id="knobstyle-stack"></span></span></span><button class="rst" id="rst-knob-style" data-doc="rst-knob-style">↺</button><select id="knob-style" data-doc="knob-style" style="display:none"><option value="std" selected data-doc="knob-style=std">std</option><option value="flat" data-doc="knob-style=flat">flat</option><option value="vint" data-doc="knob-style=vint">vint</option><option value="chrome" data-doc="knob-style=chrome">chrome</option><option value="gold" data-doc="knob-style=gold">gold</option><option value="carbon" data-doc="knob-style=carbon">carbon</option></select></span>
  <span class="pcell axcol rstcell" id="ledcolor-cell" data-doc="ledcolor-cell"><span class="grp vmbay"><span class="grp knoblbl"><span class="plabel">LED</span><span id="ledcolor-stack"></span></span></span><button class="rst" id="rst-led-color" data-doc="rst-led-color">↺</button><select id="led-color" data-doc="led-color" style="display:none"></select></span>
  <span class="pcell axcol rstcell" id="phosphor-cell" data-doc="phosphor-cell"><span class="grp vmbay"><span class="grp knoblbl"><span class="plabel">Phosphor</span><span id="phosphor-stack"></span></span></span><button class="rst" id="rst-phosphor" data-doc="rst-phosphor">↺</button><select id="phosphor" data-doc="phosphor" style="display:none"></select></span>
</div>
</div>
<!-- The scope is two modules at the head of the GENERATORS bay. The first is
     the tube, in the top row of its two slots with the SOURCE buttons at its
     right, and under it the four knobs that set how the beam looks and where
     it sits: SCALE ILLUM round INTENSITY on one shaft, FOCUS, and the two
     POSITIONs, in markup order column by column. The second is the ranges
     and the trigger, one column of three. -->
<div class="sect" id="scope-module"><div class="sect-hdr" data-doc="scope">Scope 1</div>
<div class="row vmrow scoperow">
  <span class="scope-tube" data-doc="scope-screen-cell"><canvas id="scope-screen" width="563" height="384"></canvas><span class="scope-glass"></span></span>
  <span class="scope-side"><span class="scope-mini" data-cap="H" data-doc="rst-scope-hpos-cell"><button class="rst" id="rst-scope-hpos" data-doc="rst-scope-hpos">↺</button><input type="range" id="scope-hpos" min="-5" max="5" step="0.05" value="0" style="display:none"><span id="scope-hpos-stack"></span></span><span class="scope-chan-slot" id="scope-chan-slot"></span><span class="scope-mini" data-cap="V" data-doc="rst-scope-vpos-cell"><button class="rst" id="rst-scope-vpos" data-doc="rst-scope-vpos">↺</button><input type="range" id="scope-vpos" min="-4" max="4" step="0.05" value="0" style="display:none"><span id="scope-vpos-stack"></span></span></span>
  <span class="pcell axcol vmcell gen-cell sc-beam" data-doc="scope-intens-led-cell"><span class="punit-top"><span class="plabel">inten</span><input type="number" class="numin" id="scope-intens-led" data-doc="scope-intens-led" min="0" max="1" step="0.01" value="0.6"></span><input type="range" id="scope-illum" min="-0.2" max="1" step="0.01" value="0.5" data-doc="scope-illum" style="display:none"><input type="range" id="scope-intens" min="0" max="1" step="0.01" value="0.6" data-doc="scope-intens" style="display:none"><input type="range" id="scope-focus" min="0" max="1" step="0.01" value="0.5" data-doc="scope-focus" style="display:none"><span class="grp vmbay"><span id="scope-intens-stack"></span></span><button class="rst" id="rst-scope-intens" data-doc="rst-scope-intens">↺</button></span>
  <span class="pcell axcol vmcell gen-cell scopetrio sc-trig" id="scope-trig-cell" data-doc="scope-trig-cell"><span class="punit-top"><span class="plabel">trig</span><input type="number" class="numin" id="scope-trig-led" data-doc="scope-trig-led" min="-1" max="1" step="0.01" value="0"></span><input type="range" id="scope-trig" min="-1" max="1" step="0.01" value="0" style="display:none"><span class="grp vmbay"><span id="scope-trig-stack"></span></span><button class="rst" id="rst-scope-trig" data-doc="rst-scope-trig">↺</button></span>
  <span class="pcell axcol vmcell gen-cell sc-volts" data-doc="scope-volts-read-cell"><span class="punit-top"><span class="plabel">volts</span><span id="scope-volts-read"></span></span><select id="scope-volts" data-doc="scope-volts" style="display:none"></select><select id="scope-in1" data-doc="scope-in1" style="display:none"></select><span class="grp vmbay"><span id="scope-volts-stack"></span></span><button class="rst" id="rst-scope-volts" data-doc="rst-scope-volts">↺</button></span>
  <span class="pcell axcol vmcell gen-cell sc-time" data-doc="scope-time-read-cell"><span class="punit-top"><span class="plabel">time</span><span id="scope-time-read"></span></span><select id="scope-time" data-doc="scope-time" style="display:none"></select><select id="scope-in2" data-doc="scope-in2" style="display:none"></select><span class="grp vmbay"><span id="scope-time-stack"></span></span><button class="rst" id="rst-scope-time" data-doc="rst-scope-time">↺</button></span>
</div></div>
<div class="sect gen-osc" id="gen-v-module"><div class="sect-hdr" data-doc="gen-v">Gen 4</div>
<div class="row vmrow">
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">freq</span><input type="number" class="numin" id="gen-v-led" data-doc="gen-v-led" min="0.107" max="28160" step="1" value="247"></span><input type="range" id="gen-v-freq" min="-96" max="120" step="1" value="38" style="display:none"><span class="grp vmbay"><span id="gen-v-fstack"></span></span><button class="rst" id="rst-gen-v-freq" data-doc="rst-gen-v-freq">↺</button></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">lvl</span><input type="number" class="numin" id="gen-v-lvl-led" data-doc="gen-v-lvl-led" min="0" max="100" step="1" value="0"></span><input type="range" id="gen-v-lvl" min="0" max="100" step="1" value="0" style="display:none"><input type="range" id="gen-v-atk" min="1" max="2000" step="1" value="10" data-doc="gen-v-atk" style="display:none"><input type="range" id="gen-v-dcy" min="1" max="5000" step="1" value="300" data-doc="gen-v-dcy" style="display:none"><select id="gen-v-env" data-doc="gen-v-env" style="display:none"><option value="off" selected>off</option><option value="rpt">rpt</option></select><span class="grp vmbay"><span id="gen-v-lstack"></span></span><button class="rst" id="rst-gen-v-lvl" data-doc="rst-gen-v-lvl">↺</button></span>
  <span class="pcell axcol vmcell gen-cell gen-out-cell"><span class="punit-top"><span class="plabel">wave</span></span><select id="gen-v-out" data-doc="gen-v-out" style="display:none"></select><span class="grp vmbay"><span id="gen-v-ostack"></span></span><select id="gen-v-wave" data-endless data-doc="gen-v-wave" style="display:none"></select></span>
</div></div>
<div class="sect gen-osc" id="gen-x-module"><div class="sect-hdr" data-doc="gen-x">Gen 1</div>
<div class="row vmrow">
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">freq</span><input type="number" class="numin" id="gen-x-led" data-doc="gen-x-led" min="0.107" max="28160" step="1" value="200"></span><input type="range" id="gen-x-freq" min="-96" max="120" step="1" value="34" style="display:none"><span class="grp vmbay"><span id="gen-x-fstack"></span></span><button class="rst" id="rst-gen-x-freq" data-doc="rst-gen-x-freq">↺</button></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">lvl</span><input type="number" class="numin" id="gen-x-lvl-led" data-doc="gen-x-lvl-led" min="0" max="100" step="1" value="80"></span><input type="range" id="gen-x-lvl" min="0" max="100" step="1" value="80" style="display:none"><input type="range" id="gen-x-atk" min="1" max="2000" step="1" value="10" data-doc="gen-x-atk" style="display:none"><input type="range" id="gen-x-dcy" min="1" max="5000" step="1" value="300" data-doc="gen-x-dcy" style="display:none"><select id="gen-x-env" data-doc="gen-x-env" style="display:none"><option value="off" selected>off</option><option value="rpt">rpt</option></select><span class="grp vmbay"><span id="gen-x-lstack"></span></span><button class="rst" id="rst-gen-x-lvl" data-doc="rst-gen-x-lvl">↺</button></span>
  <span class="pcell axcol vmcell gen-cell gen-out-cell"><span class="punit-top"><span class="plabel">wave</span></span><select id="gen-x-out" data-doc="gen-x-out" style="display:none"></select><span class="grp vmbay"><span id="gen-x-ostack"></span></span><select id="gen-x-wave" data-endless data-doc="gen-x-wave" style="display:none"></select></span>
</div></div>
<div class="sect gen-osc" id="gen-y-module"><div class="sect-hdr" data-doc="gen-y">Gen 2</div>
<div class="row vmrow">
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">freq</span><input type="number" class="numin" id="gen-y-led" data-doc="gen-y-led" min="0.107" max="28160" step="1" value="300"></span><input type="range" id="gen-y-freq" min="-96" max="120" step="1" value="41" style="display:none"><span class="grp vmbay"><span id="gen-y-fstack"></span></span><button class="rst" id="rst-gen-y-freq" data-doc="rst-gen-y-freq">↺</button></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">lvl</span><input type="number" class="numin" id="gen-y-lvl-led" data-doc="gen-y-lvl-led" min="0" max="100" step="1" value="80"></span><input type="range" id="gen-y-lvl" min="0" max="100" step="1" value="80" style="display:none"><input type="range" id="gen-y-atk" min="1" max="2000" step="1" value="10" data-doc="gen-y-atk" style="display:none"><input type="range" id="gen-y-dcy" min="1" max="5000" step="1" value="300" data-doc="gen-y-dcy" style="display:none"><select id="gen-y-env" data-doc="gen-y-env" style="display:none"><option value="off" selected>off</option><option value="rpt">rpt</option></select><span class="grp vmbay"><span id="gen-y-lstack"></span></span><button class="rst" id="rst-gen-y-lvl" data-doc="rst-gen-y-lvl">↺</button></span>
  <span class="pcell axcol vmcell gen-cell gen-out-cell"><span class="punit-top"><span class="plabel">wave</span></span><select id="gen-y-out" data-doc="gen-y-out" style="display:none"></select><span class="grp vmbay"><span id="gen-y-ostack"></span></span><select id="gen-y-wave" data-endless data-doc="gen-y-wave" style="display:none"></select></span>
</div></div>
<div class="sect gen-osc" id="gen-z-module"><div class="sect-hdr" data-doc="gen-z">Gen 3</div>
<div class="row vmrow">
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">freq</span><input type="number" class="numin" id="gen-z-led" data-doc="gen-z-led" min="0.107" max="28160" step="1" value="150"></span><input type="range" id="gen-z-freq" min="-96" max="120" step="1" value="29" style="display:none"><span class="grp vmbay"><span id="gen-z-fstack"></span></span><button class="rst" id="rst-gen-z-freq" data-doc="rst-gen-z-freq">↺</button></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">lvl</span><input type="number" class="numin" id="gen-z-lvl-led" data-doc="gen-z-lvl-led" min="0" max="100" step="1" value="80"></span><input type="range" id="gen-z-lvl" min="0" max="100" step="1" value="80" style="display:none"><input type="range" id="gen-z-atk" min="1" max="2000" step="1" value="10" data-doc="gen-z-atk" style="display:none"><input type="range" id="gen-z-dcy" min="1" max="5000" step="1" value="300" data-doc="gen-z-dcy" style="display:none"><select id="gen-z-env" data-doc="gen-z-env" style="display:none"><option value="off" selected>off</option><option value="rpt">rpt</option></select><span class="grp vmbay"><span id="gen-z-lstack"></span></span><button class="rst" id="rst-gen-z-lvl" data-doc="rst-gen-z-lvl">↺</button></span>
  <span class="pcell axcol vmcell gen-cell gen-out-cell"><span class="punit-top"><span class="plabel">wave</span></span><select id="gen-z-out" data-doc="gen-z-out" style="display:none"></select><span class="grp vmbay"><span id="gen-z-ostack"></span></span><select id="gen-z-wave" data-endless data-doc="gen-z-wave" style="display:none"></select></span>
</div></div>
<div class="sect gen-osc" id="video-module"><div class="sect-hdr" data-doc="video">Video</div>
<div class="row vmrow radio-row">
  <span class="pcell axcol vmcell gen-cell video-setcell" data-doc="video-screen"><span class="monbezel video-face" id="video-face"><canvas id="video-screen" width="704" height="396" data-doc="video-screen"></canvas></span><span class="receiver-strip">
    <span class="receiver-lines"><span id="video-now" class="radio-name" data-chars="18" data-doc="video-now"></span><span id="video-now-more" class="radio-name" data-chars="18" data-doc="video-now"></span><span id="video-status" class="radio-name" data-chars="36" data-doc="video-status"></span><span id="video-note" class="radio-name" data-chars="36" data-doc="video-note"></span></span>
    <span class="receiver-lines"><span id="radio-now" class="radio-name" data-chars="18" data-doc="radio-now"></span><span id="radio-now-more" class="radio-name" data-chars="18" data-doc="radio-now"></span><span id="radio-status" class="radio-name" data-chars="36" data-doc="radio-status"></span><span id="radio-status-more" class="radio-name" data-chars="36" data-doc="radio-status"></span></span>
  </span></span>
  <span class="punit radio-knob" data-doc="video-band" data-param="video-band"><span class="punit-top"><span class="plabel">source</span></span><select id="video-band" data-doc="video-band" style="display:none"><option value="TV" label="TV, public stations">TV</option><option value="FILE" label="FILE, videos and pictures of your own" selected>FILE</option><option value="SCREEN" label="SCREEN, a screen, a window or a tab">SCREEN</option><option value="CAM" label="CAM, the camera">CAM</option><option value="HOST" label="HOST, the folder of --videos">HOST</option><option value="TEST" label="TEST, test patterns">TEST</option><option value="MODEL" label="MODEL, a model of the rack">MODEL</option></select><button class="rst" id="rst-video-band" data-doc="rst-video-band">&#8634;</button><span class="knobhold" id="video-band-hold"></span></span>
  <span class="punit radio-knob" data-doc="video-country" data-param="video-country"><span class="punit-top"><span class="plabel">country</span></span><select id="video-country" data-endless data-doc="video-country" style="display:none"><option value="US" label="United States" selected>US</option></select><button class="rst" id="rst-video-country" data-doc="rst-video-country">&#8634;</button><span class="knobhold" id="video-country-hold"></span></span>
  <span class="punit radio-knob" data-doc="video-kind" data-param="video-kind"><span class="punit-top"><span class="plabel">kind</span></span><select id="video-kind" data-endless data-doc="video-kind" style="display:none"><option value="" label="every kind">all</option></select><button class="rst" id="rst-video-kind" data-doc="rst-video-kind">&#8634;</button><span class="knobhold" id="video-kind-hold"></span></span>
  <span class="pcell axcol vmcell gen-cell" data-doc="video-load"><span class="punit-top"><span class="plabel">load</span></span><span class="radio-seek"><span class="grp btn-row demo-btn"><button class="pushbtn" id="video-load-files" data-press data-doc="video-load-files"></button><span class="btn-lbl">Files</span></span><span class="grp btn-row demo-btn"><button class="pushbtn" id="video-load-folder" data-press data-doc="video-load-folder"></button><span class="btn-lbl">Folder</span></span></span><span class="radio-lamps"><span class="radio-lamp" id="video-tuned" data-doc="video-tuned"></span><span class="radio-lamplbl">tuned</span><span class="led disp-half" id="video-count" data-doc="video-count">  0</span></span><input type="file" id="video-files-pick" accept="video/*,image/avif,image/gif,image/jpeg,image/png,image/webp" multiple hidden aria-hidden="true"><input type="file" id="video-folder-pick" webkitdirectory hidden aria-hidden="true"></span>
  <span class="punit radio-knob" data-doc="video-tune" data-param="video-list"><span class="punit-top"><span class="plabel">tune</span></span><select id="video-list" data-endless data-doc="video-list" style="display:none"></select><button class="rst" id="rst-video-list" data-doc="rst-video-list">&#8634;</button><span class="knobhold" id="video-tune-hold"></span></span>
  <span class="punit radio-knob" data-pot data-doc="video-pos" data-param="video-pos"><span class="punit-top"><span class="plabel">pos</span></span><input type="range" id="video-pos" min="0" max="100" step="1" value="0" data-doc="video-pos" style="display:none"><button class="rst" id="rst-video-pos" data-doc="rst-video-pos">&#8634;</button><span class="knobhold" id="video-pos-hold"></span></span>
  <span class="pcell axcol vmcell gen-cell" data-doc="video-find"><span class="punit-top"><span class="plabel">find</span></span><input type="text" id="video-find" class="stext-in preset-in" maxlength="4000" placeholder="name or URL" data-no-drag data-doc="video-find"><span class="grp btn-row demo-btn"><button class="pushbtn" id="video-search" data-doc="video-search"></button><span class="btn-lbl">Search</span></span></span>
  <span class="pcell axcol vmcell gen-cell" data-doc="video-seek"><span class="punit-top"><span class="plabel">seek</span></span><span class="radio-seek"><span class="grp btn-row demo-btn"><button class="pushbtn" id="video-prev" data-press data-doc="video-prev"></button><span class="btn-lbl">Prev</span></span><span class="grp btn-row demo-btn"><button class="pushbtn" id="video-next" data-press data-doc="video-next"></button><span class="btn-lbl">Next</span></span></span><span class="grp btn-row demo-btn"><button class="pushbtn" id="video-share" data-press data-doc="video-share"></button><span class="btn-lbl">Share</span></span></span>
  <span class="pcell axcol vmcell gen-cell" data-doc="video-power"><label class="grp" style="cursor:pointer;" data-ctl-part><input type="checkbox" class="sw" id="video-power"> Power</label><label class="grp" style="cursor:pointer;" data-ctl-part data-doc="video-loop"><input type="checkbox" class="sw" id="video-loop"> Loop</label><label class="grp" style="cursor:pointer;" data-ctl-part data-doc="video-sound"><input type="checkbox" class="sw" id="video-sound" checked> Sound</label><label class="grp" style="cursor:pointer;" data-ctl-part data-doc="video-all"><input type="checkbox" class="sw" id="video-all"> All</label><label class="grp" style="cursor:pointer;" data-ctl-part data-doc="video-monitor"><input type="checkbox" class="sw" id="video-monitor" checked> Monitor</label></span>
</div></div>
<div class="sect gen-osc" id="radio-module"><div class="sect-hdr" data-doc="radio">Radio</div>
<div class="row vmrow radio-row">
  <span class="pcell axcol vmcell gen-cell radio-dialcell" data-doc="radio-dial"><span class="radio-scale" id="radio-scale" data-no-drag data-doc="radio-scale"><span class="radio-marks" id="radio-marks"></span><span class="radio-travel"><span class="radio-needle" id="radio-needle"></span></span></span></span>
  <span class="punit radio-knob" data-doc="radio-band" data-param="radio-band"><span class="punit-top"><span class="plabel">band</span></span><select id="radio-band" data-doc="radio-band" style="display:none"><option value="FM" label="FM, stations by frequency" selected>FM</option><option value="AM" label="AM, stations by frequency">AM</option><option value="NET" label="NET, internet-only stations">NET</option><option value="FILE" label="FILE, songs of your own">FILE</option></select><button class="rst" id="rst-radio-band" data-doc="rst-radio-band">&#8634;</button><span class="knobhold" id="radio-band-hold"></span></span>
  <span class="punit radio-knob" data-doc="radio-country" data-param="radio-country"><span class="punit-top"><span class="plabel">country</span></span><select id="radio-country" data-endless data-doc="radio-country" style="display:none"><option value="US|The United States Of America" label="The United States Of America" selected>US</option></select><button class="rst" id="rst-radio-country" data-doc="rst-radio-country">&#8634;</button><span class="knobhold" id="radio-country-hold"></span></span>
  <span class="punit radio-knob" data-doc="radio-state" data-param="radio-state"><span class="punit-top"><span class="plabel">area</span></span><select id="radio-state" data-endless data-doc="radio-state" style="display:none"><option value="" label="any state">all</option></select><button class="rst" id="rst-radio-state" data-doc="rst-radio-state">&#8634;</button><span class="knobhold" id="radio-state-hold"></span></span>
  <span class="pcell axcol vmcell gen-cell" data-doc="radio-load"><span class="punit-top"><span class="plabel">load</span></span><span class="radio-seek"><span class="grp btn-row demo-btn"><button class="pushbtn" id="radio-load-songs" data-press data-doc="radio-load-songs"></button><span class="btn-lbl">Songs</span></span><span class="grp btn-row demo-btn"><button class="pushbtn" id="radio-load-folder" data-press data-doc="radio-load-folder"></button><span class="btn-lbl">Folder</span></span></span><span class="radio-lamps"><span class="radio-lamp" id="radio-tuned" data-doc="radio-tuned"></span><span class="radio-lamplbl">tuned</span><span class="led disp-half" id="radio-count" data-doc="radio-count">---</span></span><input type="file" id="radio-songs-pick" accept="audio/*" multiple hidden aria-hidden="true"><input type="file" id="radio-folder-pick" webkitdirectory hidden aria-hidden="true"></span>
  <span class="punit radio-knob" data-doc="radio-tune" data-param="radio-list"><span class="punit-top"><span class="plabel">tune</span></span><select id="radio-list" data-endless data-doc="radio-list" style="display:none"></select><button class="rst" id="rst-radio-list" data-doc="rst-radio-list">&#8634;</button><span class="knobhold" id="radio-tune-hold"></span></span>
  <span class="punit radio-knob" data-pot data-doc="radio-pos" data-param="radio-pos"><span class="punit-top"><span class="plabel">pos</span></span><input type="range" id="radio-pos" min="0" max="100" step="1" value="0" data-doc="radio-pos" style="display:none"><button class="rst" id="rst-radio-pos" data-doc="rst-radio-pos">&#8634;</button><span class="knobhold" id="radio-pos-hold"></span></span>
  <span class="pcell axcol vmcell gen-cell" data-doc="radio-find"><span class="punit-top"><span class="plabel">find</span></span><input type="text" id="radio-find" class="stext-in preset-in" maxlength="4000" placeholder="name or URL" data-no-drag data-doc="radio-find"><span class="grp btn-row demo-btn"><button class="pushbtn" id="radio-search" data-doc="radio-search"></button><span class="btn-lbl">Search</span></span></span>
  <span class="pcell axcol vmcell gen-cell" data-doc="radio-seek"><span class="punit-top"><span class="plabel">seek</span></span><span class="radio-seek"><span class="grp btn-row demo-btn"><button class="pushbtn" id="radio-prev" data-press data-doc="radio-prev"></button><span class="btn-lbl">Prev</span></span><span class="grp btn-row demo-btn"><button class="pushbtn" id="radio-next" data-press data-doc="radio-next"></button><span class="btn-lbl">Next</span></span></span><span class="rhythm-tabs radio-presets" id="radio-presets" data-no-drag data-doc="radio-presets"></span></span>
  <span class="pcell axcol vmcell gen-cell" data-doc="radio-power"><label class="grp" style="cursor:pointer;" data-ctl-part><input type="checkbox" class="sw" id="radio-power"> Power</label><label class="grp" style="cursor:pointer;" data-ctl-part data-doc="radio-loop"><input type="checkbox" class="sw" id="radio-loop"> Loop</label><label class="grp" style="cursor:pointer;" data-ctl-part data-doc="radio-shuffle"><input type="checkbox" class="sw" id="radio-shuffle"> Shuffle</label></span>
</div></div>
<div class="sect gen-osc" id="preset-module"><div class="sect-hdr" data-doc="preset">Presets</div>
<div class="row vmrow">
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">name</span></span><input type="text" id="preset-name" class="stext-in preset-in" maxlength="24" data-no-drag data-doc="preset-name"><span class="grp btn-row demo-btn"><button class="pushbtn" id="preset-save" data-doc="preset-save"></button><span class="btn-lbl">Save</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">saved</span></span><span class="grp vmbay"><select id="preset-list" class="stl-builtin preset-list" data-no-drag data-doc="preset-list"><option value="">— none saved —</option></select></span><span class="grp btn-row demo-btn"><button class="pushbtn" id="preset-recall" data-doc="preset-recall"></button><span class="btn-lbl">Recall</span></span><span class="grp btn-row demo-btn"><button class="pushbtn" id="preset-del" data-doc="preset-del"></button><span class="btn-lbl">Delete</span></span></span>
</div></div>
<div class="sect gen-osc" id="counter-module"><div class="sect-hdr" data-doc="counter">Counter</div>
<div class="row vmrow meterrow">
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">freq</span><span class="led" id="counter-led" data-doc="counter-led">-----.-</span></span><span class="grp vmbay"><span class="counter-gate" id="counter-gate" data-doc="counter-gate"></span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">gate</span></span><span class="grp vmbay"><span id="counter-gstack"></span></span><button class="rst" id="rst-counter-gate" data-doc="rst-counter-gate">↺</button><select id="counter-gatesel" data-doc="counter-gatesel" style="display:none"><option value="0.1" data-doc="counter-gatesel=0.1">0.1</option><option value="0.5" data-doc="counter-gatesel=0.5">0.5</option><option value="1" selected data-doc="counter-gatesel=1">1</option><option value="2" data-doc="counter-gatesel=2">2</option></select></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">trig</span><input type="number" class="numin" id="counter-trig-led" data-doc="counter-trig-led" min="0" max="30" step="1" value="4"></span><input type="range" id="counter-trig" min="0" max="30" step="1" value="4" style="display:none"><span class="grp vmbay"><span id="counter-tstack"></span></span><button class="rst" id="rst-counter-trig" data-doc="rst-counter-trig">↺</button></span>
</div></div>
<div class="sect gen-osc" id="thd-module"><div class="sect-hdr" data-doc="thd">Distortion</div>
<div class="row vmrow meterrow">
  <span class="pcell axcol vmcell gen-cell readcol"><span class="grp vmbay"><span class="ledlbl">thd</span><span class="led" id="thd-led" data-doc="thd-led">  --.---</span><span class="ledlbl">fund</span><span class="led" id="thd-fund-led" data-doc="thd-fund-led">-----.-</span></span>
    <span class="grp vmbay"><span class="ledlbl">thd+n</span><span class="led" id="thdn-led" data-doc="thdn-led">  --.---</span><span class="ledlbl">lvl</span><span class="led" id="thd-level-led" data-doc="thd-level-led">  --.-</span></span>
    <span class="grp vmbay"><span class="ledlbl">sinad</span><span class="led" id="thd-sinad-led" data-doc="thd-sinad-led">  --.-</span><span class="ledlbl">enob</span><span class="led" id="thd-enob-led" data-doc="thd-enob-led">--.--</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">src</span></span><span class="grp vmbay"><span id="thd-chanstack"></span></span><button class="rst" id="rst-thd-chan" data-doc="rst-thd-chan">↺</button><select id="thd-chan" data-doc="thd-chan" style="display:none"></select></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">harm</span><input type="number" class="numin" id="thd-harm-led" data-doc="thd-harm-led" min="2" max="20" step="1" value="10"></span><input type="range" id="thd-harm" min="2" max="20" step="1" value="10" style="display:none"><span class="grp vmbay"><span id="thd-hstack"></span></span><button class="rst" id="rst-thd-harm" data-doc="rst-thd-harm">↺</button></span>
</div></div>
<div class="sect gen-osc" id="lufs-module"><div class="sect-hdr" data-doc="lufs">Loudness</div>
<div class="row vmrow meterrow timingcol">
  <span class="pcell axcol vmcell gen-cell"><span class="grp vmbay"><span class="ledlbl">M</span><span class="led" id="lufs-m-led" data-doc="lufs-m-led">  --.-</span><span class="ledlbl">S</span><span class="led" id="lufs-s-led" data-doc="lufs-s-led">  --.-</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="grp vmbay"><span class="ledlbl">I</span><span class="led" id="lufs-i-led" data-doc="lufs-i-led">  --.-</span><span class="ledlbl">LRA</span><span class="led" id="lufs-lra-led" data-doc="lufs-lra-led">  --.-</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="grp vmbay"><span class="ledlbl">TP</span><span class="led" id="lufs-tp-led" data-doc="lufs-tp-led">  --.-</span><button class="rst" id="lufs-reset" data-doc="lufs-reset">↺</button></span></span>
  <span class="pcell axcol vmcell gen-cell"><input type="range" id="lufs-target" min="-40" max="0" step="1" value="-23" style="display:none"><span class="grp vmbay"><span class="ledlbl">tgt</span><input type="number" class="numin" id="lufs-target-led" data-doc="lufs-target-led" min="-40" max="0" step="1" value="-23"><span class="ledlbl">&#916;</span><span class="led" id="lufs-delta-led" data-doc="lufs-delta-led">  --.-</span></span><button class="rst" id="rst-lufs-target" data-doc="rst-lufs-target">↺</button></span>
</div></div>
<div class="sect gen-osc" id="wf-module"><div class="sect-hdr" data-doc="wf">Wow &amp; Flutter</div>
<div class="row vmrow meterrow">
  <span class="pcell axcol vmcell gen-cell readcol"><span class="grp vmbay"><span class="ledlbl">speed</span><span class="led" id="wf-speed-led" data-doc="wf-speed-led">  --.---</span><span class="ledlbl">carr</span><span class="led" id="wf-carrier-led" data-doc="wf-carrier-led">-----.-</span></span>
    <span class="grp vmbay"><span class="ledlbl">wow</span><span class="led" id="wf-wow-led" data-doc="wf-wow-led">  --.---</span><span class="ledlbl">flut</span><span class="led" id="wf-flutter-led" data-doc="wf-flutter-led">  --.---</span></span>
    <span class="grp vmbay"><span class="ledlbl">w&amp;f</span><span class="led" id="wf-weighted-led" data-doc="wf-weighted-led">  --.---</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">nom</span><input type="number" class="numin" id="wf-nom-led" data-doc="wf-nom-led" min="0" max="20000" step="10" value="3150"></span><input type="range" id="wf-nom" min="0" max="20000" step="10" value="3150" style="display:none"><span class="grp vmbay"><span id="wf-nstack"></span></span><button class="rst" id="rst-wf-nom" data-doc="rst-wf-nom">↺</button></span>
</div></div>
<div class="sect gen-osc" id="timing-module"><div class="sect-hdr" data-doc="timing">Timing</div>
<div class="row vmrow meterrow timingcol">
  <span class="pcell axcol vmcell gen-cell"><span class="grp vmbay"><span class="ledlbl">fps</span><span class="led" id="tm-fps-led" data-doc="tm-fps-led">  --.-</span><span class="ledlbl">frame</span><span class="led" id="tm-frame-led" data-doc="tm-frame-led">  --.-</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="grp vmbay"><span class="ledlbl">min</span><span class="led" id="tm-min-led" data-doc="tm-min-led">  --.-</span><span class="ledlbl">max</span><span class="led" id="tm-max-led" data-doc="tm-max-led">  --.-</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="grp vmbay"><span class="ledlbl">late</span><span class="led" id="tm-late-led" data-doc="tm-late-led">  --.-</span><span class="ledlbl">rest</span><span class="led" id="tm-rest-led" data-doc="tm-rest-led">  --.-</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="grp vmbay"><span class="ledlbl">model</span><span class="led" id="tm-model-led" data-doc="tm-model-led">  --.-</span><span class="ledlbl">meters</span><span class="led" id="tm-meters-led" data-doc="tm-meters-led">  --.-</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="grp vmbay"><span class="ledlbl">scope</span><span class="led" id="tm-scope-led" data-doc="tm-scope-led">  --.-</span></span><label class="grp" style="cursor:pointer;" data-doc="tbc-sw-cell"><input type="checkbox" class="sw" id="tbc-sw" checked> TBC</label></span>
</div></div>
<div class="sect gen-osc" id="feat-module"><div class="sect-hdr" data-doc="feat">Features</div>
<div class="row vmrow meterrow">
  <span class="pcell axcol vmcell gen-cell featcell"><span class="ladders">
    <span class="ladder" data-doc="feat-amp"><span class="lad-bar" id="feat-bar-0"></span><span class="lad-lbl">amp</span></span>
    <span class="ladder" data-doc="feat-bass"><span class="lad-bar" id="feat-bar-1"></span><span class="lad-lbl">bass</span></span>
    <span class="ladder" data-doc="feat-mid"><span class="lad-bar" id="feat-bar-2"></span><span class="lad-lbl">mid</span></span>
    <span class="ladder" data-doc="feat-treble"><span class="lad-bar" id="feat-bar-3"></span><span class="lad-lbl">treb</span></span>
    <span class="ladder" data-doc="feat-centroid"><span class="lad-bar" id="feat-bar-4"></span><span class="lad-lbl">cntr</span></span>
    <span class="ladder" data-doc="feat-beat"><span class="lad-bar" id="feat-bar-5"></span><span class="lad-lbl">beat</span></span>
  </span></span>
</div></div>
<div class="sect gen-osc keys-sect" id="keys-module"><div class="sect-hdr" data-doc="keys">Keys</div>
<div class="row keysflex">
<div class="vmrow" id="keys-knobs"></div>
<div class="keys-bed" id="keys-bed" data-no-drag data-doc="keys-bed"></div>
</div></div>
<div class="sect gen-osc keys-sect" id="tm-module"><div class="sect-hdr" data-doc="tm">Matrix</div>
<div class="row keysflex">
<div class="vmrow">
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">tempo</span><input type="number" class="numin" id="tm-tempo-led" data-doc="tm-tempo-led" min="40" max="300" step="1" value="120"></span><input type="range" id="tm-tempo" min="40" max="300" step="1" value="120" style="display:none"><span class="grp vmbay"><span id="tm-tstack"></span></span><button class="rst" id="rst-tm-tempo" data-doc="rst-tm-tempo">↺</button></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">steps</span></span><span class="grp vmbay"><span id="tm-sstack"></span></span><button class="rst" id="rst-tm-steps" data-doc="rst-tm-steps">↺</button><select id="tm-steps" data-doc="tm-steps" style="display:none"><option value="12" data-doc="tm-steps=12">12</option><option value="16" selected data-doc="tm-steps=16">16</option><option value="24" data-doc="tm-steps=24">24</option><option value="32" data-doc="tm-steps=32">32</option><option value="48" data-doc="tm-steps=48">48</option><option value="64" data-doc="tm-steps=64">64</option></select><select id="tm-root" data-doc="tm-root" style="display:none"><option value="1" data-doc="tm-root=1">C1</option><option value="2" data-doc="tm-root=2">C2</option><option value="3" selected data-doc="tm-root=3">C3</option><option value="4" data-doc="tm-root=4">C4</option></select></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">lvl</span><input type="number" class="numin" id="tm-lvl-led" data-doc="tm-lvl-led" min="0" max="100" step="1" value="80"></span><input type="range" id="tm-lvl" min="0" max="100" step="1" value="80" style="display:none"><span class="grp vmbay"><span id="tm-lstack"></span></span><button class="rst" id="rst-tm-lvl" data-doc="rst-tm-lvl">↺</button></span>
  <span class="pcell axcol vmcell gen-cell gen-out-cell"><span class="punit-top"><span class="plabel">wave</span></span><span class="grp vmbay"><span id="tm-ostack"></span></span><button class="rst" id="rst-tm-wave" data-doc="rst-tm-wave">↺</button><select id="tm-wave" data-doc="tm-wave" style="display:none"><option value="0" selected data-doc="tm-wave=0">sine</option><option value="1" data-doc="tm-wave=1">tri</option><option value="2" data-doc="tm-wave=2">sqr</option><option value="3" data-doc="tm-wave=3">saw</option><option value="4" data-doc="tm-wave=4">noise</option><option value="synth" data-doc="tm-wave=synth">syn</option></select></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">decay</span><input type="number" class="numin" id="tm-decay-led" data-doc="tm-decay" min="0.1" max="8" step="0.05" value="1"></span><input type="range" id="tm-decay" data-doc="tm-decay" min="0.1" max="8" step="0.05" value="1" style="display:none"><span class="grp vmbay"><span id="tm-decay-stack"></span></span><button class="rst" id="rst-tm-decay" data-doc="rst-tm-decay">↺</button></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">accnt</span><input type="number" class="numin" id="tm-accent-led" data-doc="tm-accent" min="0" max="1" step="0.01" value="0"></span><input type="range" id="tm-accent" data-doc="tm-accent" min="0" max="1" step="0.01" value="0" style="display:none"><span class="grp vmbay"><span id="tm-accent-stack"></span></span><button class="rst" id="rst-tm-accent" data-doc="rst-tm-accent">↺</button></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">swing</span><input type="number" class="numin" id="tm-swing-led" data-doc="tm-swing" min="50" max="75" step="0.5" value="50"></span><input type="range" id="tm-swing" data-doc="tm-swing" min="50" max="75" step="0.5" value="50" style="display:none"><span class="grp vmbay"><span id="tm-swing-stack"></span></span><button class="rst" id="rst-tm-swing" data-doc="rst-tm-swing">↺</button></span>
  <span class="pcell axcol vmcell gen-cell"><label class="grp" style="cursor:pointer;" data-doc="tm-run-cell"><input type="checkbox" class="sw" id="tm-run" checked> Run</label><span class="rhythm-beats" id="rhythm-beats" data-doc="rhythm-beats"></span><span class="grp btn-row demo-btn"><button class="pushbtn" id="tm-clear" data-doc="tm-clear"></button><span class="btn-lbl">Clear</span></span></span>
  <span class="pcell axcol vmcell gen-cell"><span class="punit-top"><span class="plabel">drums</span><input type="number" class="numin" id="rhythm-lvl-led" data-doc="rhythm-lvl-led" min="0" max="100" step="1" value="80"></span><input type="range" id="rhythm-lvl" min="0" max="100" step="1" value="80" style="display:none"><span class="grp vmbay"><span id="rhythm-lstack"></span></span><button class="rst" id="rst-rhythm-lvl" data-doc="rst-rhythm-lvl">↺</button></span>
</div>
<div class="tm-body">
<div class="tm-grid" id="tm-grid" data-no-drag data-doc="tm-grid"></div>
<div class="tm-drums" id="tm-drums" data-no-drag data-doc="tm-drums"></div>
<div class="rhythm-tabs" id="rhythm-tabs" data-no-drag data-doc="rhythm-tabs"></div>
<select id="rhythm-preset" style="display:none"></select>
</div>
</div></div>
</div>
<div id="runtime" style="color:#555;font-size:11px;padding-left:40px;"></div>
`

// ── main ─────────────────────────────────────────────────────────────────────

// ledColorDefs is the ORDERED single source for the LED-readout color options.
// It drives the LED-color knob's detents (in sweep order — amber sits between
// red and green), the hidden <select>, the CSS-var color map, and the dial
// dots. Add a color here and it appears everywhere.
var ledColorDefs = func() (out []struct{ name, col, glow, bg, bd, desc string }) {
	for _, c := range LEDColors { // ledcolors.go, which a native rack colors from too
		out = append(out, struct{ name, col, glow, bg, bd, desc string }{c.Name, c.Col, c.Glow, c.BG, c.BD, doc("led-color=" + c.Name)})
	}
	return out
}()

// shellFurniture is what lives in the shell alongside the panel: the resize bar
// that straddles the panel's inner edge, and the dock/float cluster that clips
// onto the end of it.
//
// Outside the panel, because the panel scrolls and anything inside it is
// clipped by that. Inside the shell, because the shell is a positioning box
// that moves with the panel — so CSS can place these against whichever edge
// the dock is on, and no code has to recompute where they went.
//
// The dock cluster used to be declared inside the panel's Console module and
// rendered position:fixed out of it, which is why the module width quantizer
// still has to skip out-of-flow children.
const shellFurniture = `
<div id="dock-resize" data-doc="dock-resize"></div>
<span class="grp" id="dock-controls" data-doc="dock-controls"><button class="ctrl-btn dockb rack-find" id="dock-search" data-doc="dock-search"></button><span class="dock-lbl">DOCK</span><button class="ctrl-btn dockb" id="dock-top" data-doc="dock-top">↑</button><button class="ctrl-btn dockb" id="dock-bottom" data-doc="dock-bottom">↓</button><button class="ctrl-btn dockb" id="dock-left" data-doc="dock-left">←</button><button class="ctrl-btn dockb" id="dock-right" data-doc="dock-right">→</button><button class="ctrl-btn dockb" id="dock-float" data-doc="dock-float">⧉</button><button class="ctrl-btn dockb" id="dock-footer" data-doc="dock-footer">▣</button></span>
`

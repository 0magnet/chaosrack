# Building, testing and the layout of the code

[← README](../README.md)

## Build

```
go build .                           # the host binary; it carries the wasm in assets/, or fetches it
GOOS=js GOARCH=wasm go build .       # the page alone
make check                           # lint, vet, test, the generated pages, the guards
make help                            # every target
```

### The wasm and the host binary

The page's wasm builds are not in the repository. CI builds them on every push
and publishes them as assets of the
[`wasm` release](https://github.com/0magnet/chaosrack/releases/tag/wasm), a
bundle a commit. A host binary built without them (from a bare checkout, or
with `go install github.com/0magnet/chaosrack@main`) fetches the bundle for its
own commit the first time it serves, keeps it in the user cache directory, and
says so. Where CI has published none for that commit it takes the newest and
says that too.

To serve your own changes, build the wasm first, then the binary, which
carries whatever build is in `assets/`:

```
make wasm          # assets/gowasm/chaosrack.wasm (standard Go)
go install .       # or: go build .
chaosrack serve --audio
```

`make tinywasm` (needs TinyGo; slow), `make metersworker` (the analyzers' Web
Worker), `make canvas-wasm` (`/canvas/`), `make hybrid-wasm` (`/hybrid/`) and
`make wasms` (all of them) build the
others. The builds are ignored
by git. One left in `assets/` is what a binary built there serves, so a test
fails when it is older than the source; delete it to go back to the published
one.

`make pages` writes the deployed `index.html` pages, and `make onefile` the
single-file build ([SERVERLESS.md](../SERVERLESS.md)).

### Layout

The repository root is one program: `main.go` on a host, `main_js.go` in the
page. `commands/` assembles the `chaosrack` command; `assets/` holds the
embedded wasm and templates; `pkg/` holds about a hundred packages, chiefly
`attractor` (the app and panel), `server`, `dynamics` (the models' math),
`meters`, `audiosrc`, `scope`, `rackspec`, `racklayout`, `racksurface`,
`rackhost` (the native rack), `controlsurface` and `rackcanvas` (the rack
in a native window), `panelatlas` (the panel's parts drawn natively),
`preset`, `equation` and `stlmodels`.
`manual/` is the help text the tooltips and Info window show. `gio/` is
the Gio window, built only with the `gio` tag because it needs cgo.
[signal-flow.md](signal-flow.md) maps the audio wiring for whoever
changes it.

### The documentation

README.md is the short front page and is written by hand. `make readme-check`
fails when a page of `docs/models` or `docs/modules` no longer matches the
program: they are written by `chaosrack uitool readme`, from the models'
descriptions and the panel's tooltips. A test in `pkg/uitool` follows every
link and picture in every page of the repository. The manual under `manual/`
is what the tooltips and the Info window show.

`docs/compare.html` and `docs/compare/evidence.md` are written by
`chaosrack uitool compare` from the text files in `docs/compare`, and
`make compare-check` fails when they are out of date. To change an answer, edit
the block of its program in `docs/compare/programs.txt` and the source line
below it, then run the command. The top of the file explains its form.

The website shows every document of `docs/` and `manual/` as a page, with
[an index](https://chaosrack.magnetosphere.net/docs/). `chaosrack uitool documents`
makes them at each deploy, and none is committed. A new document needs nothing
but its markdown. `make documents` writes them beside it, to look at. The look
they share with the comparison page is `docs/look.css`.

The table of the GitHub topic strange-attractors works the same way. Its projects
are in `docs/compare/topic.txt`, its columns in `topic-columns.txt`, and what
others have that chaosrack does not in `topic-others.txt`. The sources go to
`docs/compare/topic-evidence.md`.

## Testing & tooling

The UI is tested in a real browser over the Chrome DevTools Protocol
([0magnet/cdp](https://github.com/0magnet/cdp)), by `chaosrack uitool`:

| subcommand | |
|---|---|
| `monkey` | seeded random-input fuzzer; invariants: no JS errors, no NaN readouts, panel recoverable, main thread alive |
| `golden` | fixed states: render sanity, permalink round-trip, golden images |
| `sweep` | every model and switch in order, with the monkey's invariants (`make sweep`) |
| `lint` | panel faults (overflow, overlap, centering, tooltips) by address (`make lint-panel`) |
| `layout` · `html` · `css` | geometry invariants, and with `--serve` that nothing on the panel moves · DOM validity · unused and conflicting CSS |
| `modules` · `portraits` · `shots` · `gifs` | capture the module reference, model images, hero/contact sheets, animations |
| `readme` · `site` | write the pages of `docs/models` and `docs/modules` · the website's model pages (`--check` and `--site-check` to verify) |
| `catalog` | capture the native rack's panel |
| `parity` | the page's panel against the native rack's, control by control |
| `demo` | recorded chaos-monkey performances |
| `spec` | WAV → spectrogram PNG through the app's pipeline |

They attach to a Chromium/Brave tab on `--remote-debugging-port` 9222, or run
their own headless browser with `--headless --serve <binary>`.

`make test-wasm` runs the js/wasm tests under Node with a fake DOM. Native tests
cover the pure logic and the chaos guard. `make lint` runs golangci-lint twice,
natively and under `GOOS=js GOARCH=wasm`. CI runs tests, both lint passes, a
wasm compile gate and a TinyGo build.

`make docs` redraws the dependency graph and counts the lines of code at the end of
the [README](../README.md#dependency-graph).

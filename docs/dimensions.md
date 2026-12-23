# Sizes, and the rack as solid models

[← README](../README.md)

## Physical dimensions

The panel is drawn to scale: **1 mm = 4 CSS px** at interface scale 1. The
numbers are in [`pkg/rackspec`](../pkg/rackspec/rackspec.go), and the stylesheet
is tested against them.

| frame (EIA-310, IEC 60297-3) | |
|---|---|
| panel width | 19 in = 482.6 mm |
| usable row | 84 HP = 426.72 mm |
| HP / U | 5.08 mm / 44.45 mm |
| 3U panel | 128.5 mm |
| module | 7 HP: 35.06 × 128.5 mm panel (0.5 mm seam), on a 100 × 160 mm Eurocard; 12 per row |

| part | size |
|---|---|
| parameter knob | 19 mm |
| selector ring / concentric outer | 14–15 mm |
| concentric inner knob | 9 mm |
| fine-trim disc | 8 mm |
| bank button | 6 × 6 mm tactile switch |
| seven-segment digit | 5.08 mm (0.2 in) |
| toggle bushing | 6.35 mm (1/4 in) |
| LED | 3 / 5 mm |
| matrix pin | 4.76 mm (3/16 in) head on a 7.62 mm (0.3 in) grid, the Mod matrix's columns 6.35 mm (1/4 in) apart |

## Solid models (STL)

```
chaosrack stlgen           # writes docs/stl/*.stl
chaosrack stlgen --list    # what it would write
```

Modules in one to three slot widths with case and Eurocard, a blank panel,
the 19-inch cage, dimensioned variants with their measurements as solid
geometry, the Platonic solids, sphere, torus and nested cube, and every flow
swept as a tube (parallel-transport frames). The same list is selectable in
the app's STL File model. Output is gitignored.


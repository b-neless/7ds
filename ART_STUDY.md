# EVERWOVEN — Art Study: Diamond/Pearl presentation vs. EVERWOVEN

This report records what was actually inspected, what was measured, what
changed because of it, and what is still different. Measurements were made
with `cmd/artstudy` (pixel grids, bounding boxes, foot anchors, palettes,
row widths, periodicity, frame differences) on crops of the reference
captures and on EVERWOVEN's own frames. Reference images live in
`references/` (git-ignored); they are never committed and never compiled
into the game. Comparison images that contain reference pixels are
generated locally into `references/study/`.

## 1. References actually inspected

| File (local) | What it is | Usable for |
|---|---|---|
| `30f659fa` → `route209_native.png` | Route 209 capture, 962×719, a whole DS top screen at ≈3.76×, resampled back to 256×192 | screen framing, tile scale, character/tree/bridge/water scale, colours |
| `5ff1a77d` | forest route capture, 700×394, ≈2.73× of DS pixels (cropped) | front-facing NPC, back-facing player, tall grass, trees, path, ledge |
| `9641fe5d` | town with stairs/ledges, 1068×600 | ledges, stairs, hedges, paving (visual only) |
| `b4ce27cd`, `e1d04b19` | city captures | paving, lamps, building fronts (visual only) |
| `329c74cc` | house interior with message window | interior camera, floor and wall treatment, message window |
| `1b22d0d6` | a Lucas overworld sprite sheet, 736×530 | **not usable for pixel measurement**: it is a downscaled, recompressed copy (sprites are ~18 px instead of native size, edges smeared). Used for silhouette impressions only |
| `5873c5b2` | flat 2D town image | **excluded**: not a genuine Diamond/Pearl capture (per your correction) |
| Brilliant Diamond images from earlier messages | — | **excluded** per your correction |

Not accessible from this environment (no direct network access to these
hosts): the Bulbapedia/Bulbagarden archive files (`Lucas_DP_OD.png`,
`Dawn_DP_OD.png`, `Lucaswalkdown.png`, `Dawnwalkdown.png`), the Spriters
Resource sheet pages, the PocketGamer screenshots and the YouTube longplay
(only its title, chapter list and description could be read). Nothing in
this report claims to have inspected them. The walk timings quoted in your
specification (≈0.7 s per loop for Lucas, ≈0.6 s for Dawn) are your figures,
not my measurements.

**Limitation that matters:** every reference I have is a resampled
screenshot, so single-pixel detail is approximate (±1 px on edges; colours
smeared, hence hundreds of "unique colours" per sprite). Ratios between
large things (character height vs. tile, tile depth vs. width) are reliable;
exact pixel placement inside a face is not. Native PNG rips of the
overworld sprites would allow exact pixel study. If you drop them into
`references/diamond-pearl/`, the tools will measure them as they are.

## 2. Characters

### 2.1 Measurements

All values in native pixels. Reference values come from resampled
captures, so treat them as ±1 px.

| Measure | DS NPC, front (forest) | DS NPC, back (Route 209) | EVERWOVEN before | EVERWOVEN master (now) |
|---|---|---|---|---|
| Canvas | (crop) | (crop) | 32×32 | 32×32 |
| Visible height, crown to sole | ≈24–25 (26 incl. edge blur) | ≈24 (28 incl. ground shadow) | 28 | 27 |
| Visible width | ≈17 (19 incl. blur) | ≈16–17 | 16 | 16 |
| Head height (crown to chin) | ≈15–16 | ≈15 | 14 + 1 neck row | 16 |
| Head share of height | ≈0.60 | ≈0.60 | 0.50 | 0.59 |
| Body below the chin | ≈9–10 | ≈9 | 13 | 11 |
| Eyes | ≈2 wide × 3 tall, very dark, low in the head | — | 1 × 2 | 2 × 3 with a glint, rows 9–11 of 16 |
| Legs and feet | ≈3 rows | ≈3 rows | 5 rows | 3 rows |
| Darkest colour (outline) | near-black brown #090300 | near-black #030200 | #161016 | #161016, tinted per neighbour |
| Foot anchor | centre of the lowest row | — | (15, 30) | (15, 30) |

How it was measured: `artstudy measure` with background flood removal on
crops from the native-scale captures. For EVERWOVEN, Rowan's frames came
from `ARTDUMP=1 go test ./game -run TestArtDumpRowan`.

### 2.2 What the references show

- **The head carries the character.** About 60% of the height is head.
  The body is a short block under it: shoulders and arms about as wide as
  the head, then a waist, then 2–3 rows of legs and small dark feet.
- **The face sits low.** The hair mass takes the upper half. The eyes sit
  just under the fringe, in the lower half of the head. They are the
  darkest, largest marks on the face. There is barely a nose or mouth.
- **The hair is one mass.** It has a smooth outer curve and shading in big
  clusters: light upper-left, darker right and lower edge. The back view
  shows a round crown with a single light patch, not strands.
- **Outlines are dark but not uniform.** Near-black on the outer
  silhouette, with local dark colours inside.
- **The ground shadow** is a soft ellipse about 14 px wide under the feet.

### 2.3 Changes made because of this

- The body was shortened from 13 rows below the chin to 11. Legs went
  from 5 rows to 3.
- The head was rebuilt at 16 × 16. The chin now stands on frame row 19.
- Eyes went from 1 × 2 to 2 × 3 with a glint, placed under the fringe.
- The back of the head lost its diagonal "scratch" strands. It is now a
  round crown with one highlight and shade to the lower right.
- The spiky crown was softened into tufts.
- In profile, the dark outlined ear block became a skin-toned ear.
- The short, long, bun and bald cuts now share the master face, so the
  village keeps one construction.
- Poses that are still code-drawn (working, sitting and so on) use the
  same layout, with shoulders on row 20.

Side-by-side images (reference | previous | master, 8×, nearest
neighbour) are generated locally as `references/study/*` and the
`artstudy side` outputs. They are not committed because they contain
reference pixels.

### 2.3b Second pass (critique of the first master)

Problems found by looking at all 20 frames at 7×:

- **Boxy heads.** The front head was 16 px wide over 7 straight rows. The
  references are egg-shaped: narrower at the crown, widest about 60% of
  the way down, tapering for 3–4 rows to a small chin (route NPC widths
  run 6, 8, 12, 13, 13, 15, 16, 15, 17, 18, 18, 16, 15, 13…).
  - Fixed: crown rows narrowed to 14, full width only on rows 6–10,
    then 14, 12, 10, 8 down to a 4 px chin outline.
  - The back and side views and the short, long, bun and bald cuts
    follow the same profile.
- **Stray single pixels.** Isolated dark pixels in the back hair read as
  noise; removed.
- **Stiff walk.** The steps only lifted one boot. Now on a step:
  - the whole figure rises a pixel;
  - the forward foot reaches a row lower;
  - the hands swing in opposition to the feet.
  Step frames are 13 rows; the stand frame is 12.

Measured after the pass: stand 16 × 27, step 16 × 28; foot anchor
unchanged at row 30.

### 2.4 Animation

- **Reference:** no native walk frames were available, so I could not
  measure which DS pixels move.
- **EVERWOVEN, measured with `artstudy diff`:** between stand and step
  frames only rows 25–30 change (24–32 pixels: hands, hem, legs, feet).
  The head and torso are stable, so frames share most of their pixels.
- **Timing:** walking and running now advance one frame per half map
  square travelled, a footfall every square. Feet no longer slide at
  different speeds. At the current walking speed (72 units/s, 2.25
  squares/s) one 4-frame loop takes ≈0.9 s. That is slower than the
  0.6–0.7 s you quoted because EVERWOVEN walks slower than the handheld.

## 3. Camera and screen

| Measure | DS (Route 209 / forest captures) | EVERWOVEN (measured from the engine) |
|---|---|---|
| Screen | 256 × 192 | 320 × 180 (doubled to 640 × 360). Dev mode `-ds` also renders 256 × 192 |
| Ground tile width | ≈15–16 px (tall grass repeats every 15 px in the forest capture; bridge planks pair up per 16 px) | 16.0 px at screen centre; 15.1 five squares north, 17.0 five squares south |
| Ground tile depth | ≈13 px (tall grass repeats every 13 px down the screen) | 14.0 px |
| Depth ÷ width | ≈0.85 | 0.88 |
| Character height in squares | ≈1.6 (forest), ≈1.4 (Route 209, scale less certain) | 1.69 |
| Visible ground | ≈16 × 14–15 squares | 20 × 12.8 squares (widescreen), ≈16 × 13.7 in the DS-size mode |

Conclusions:
- The existing camera (pitch 1.05 rad, distance 1400, focal 700) already
  matches the measured tile proportions within about a pixel. Nothing
  measured justified changing it, so it was left alone.
- The difference that was visible on screen was character scale and art,
  not projection.
- One storey of wall (44 texels) projects to 49 px, about 3.5 squares of
  screen height.

## 4. Terrain and vegetation

- **Tall grass**
  - Reference: one rosette of broad leaves per square, about 15 × 13 px,
    repeating with the tile grid. Very saturated yellow-green: dark
    ≈#229611, mid ≈#36b11b, light ≈#5adb42. Thin lighter lines between
    rows, and the leaves cover the lower half of a character.
  - Before: upright blades forming continuous rows ("hedges").
  - Now: a hand-drawn rosette (`tallgrass_0/1` in `assets/trees.pxl`) in
    the measured greens. It is 13 rows high, covering feet and shins,
    with two sway frames and a darker ground under each patch.
- **Water**
  - Reference: ≈#3472d5 royal blue with light ripple marks and dark edges.
  - Before: ≈#58a8e4 sky blue. The palette is now the measured blue.
- **Riverbanks**
  - Reference: grass meets the water directly along clean edges.
  - Before: ragged single sand tiles along the river. They are now grass
    (real beaches stay).
- **Grass**
  - Reference: two tones of light green, very smooth, with sparse small
    tufts and no noise.
  - EVERWOVEN uses an authored 16 × 16 tile with three small tufts on a
    calm mint base.
- **Trees**
  - Reference: rounded clump trees about two squares wide, in olive greens
    (≈#66853f mid), packed in rows two squares apart.
  - EVERWOVEN's authored trees are 32 px wide and built from leaf clumps
    in a matching olive ramp.

## 5. Remaining differences (honest list)

1. **Character art quality.** The proportions and face placement are now
   measured. My hand-placed pixels are still simpler than Game Freak's:
   - shading clusters are coarser;
   - hands are single blocks;
   - clothing has few folds.
   A pixel artist working in the art kit would improve this the most.
2. **Hats, beards, race features** are still code-drawn layers.
3. **Non-walking poses** use code-drawn bodies.
4. **Children and giant-kin** are code-drawn.
5. **River course** meanders in single-tile steps. DS rivers run in
   straight runs with right-angle turns.
6. **Ledges, stairs, rocks and hedges** have not been measured against
   the town captures yet.
7. **Interiors** still use the outdoor camera. The interior capture
   suggests a steeper, flatter presentation; not measured yet.
8. **Buildings** have not been measured against city captures (door
   height vs. character, roof depth).

## 6. How to reproduce

```
go build -o artstudy ./cmd/artstudy
artstudy measure -in references/diamond-pearl/route209_native.png -crop 72,58,24,32 -name dp_npc_back -out references/study
ARTDUMP=1 go test ./game -run TestArtDumpRowan   # writes out/study/rowan_*.png
artstudy measure -in out/study/rowan_down_idle.png -name rowan_down -out references/study
artstudy side -out compare.png -zoom 8 ref.png before.png after.png
artstudy diff -a out/study/rowan_down_walk0.png -b out/study/rowan_down_walk1.png
go run ./cmd/everwoven -script vistas -ds -out shots    # also writes *_ds.png at 256x192
```

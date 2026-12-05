# EVERWOVEN — Art Specification and Asset Pipeline

This document describes every piece of art the game can load from files, its
exact size, layout, palette rules and anchor point, and how to get new art
into the running game. It matches the code in `game/pxlart.go`,
`game/models.go` and `game/artkit.go`; if the two ever disagree, the code is
right and this file is out of date.

Visual target: original Nintendo DS Pokémon Diamond/Pearl (2006–07): low-poly
3D terrain and buildings with pixel textures, a raised perspective camera,
2D pixel sprites for characters and trees. All content must be original
(medieval fantasy). No Pokémon characters, sprites, maps, logos or textures.

---

## 1. Quick start

1. Get the art kit:
   - with the game: run `Everwoven.exe --artkit art_kit` (a message box says where it went);
   - or from source: `go run ./cmd/everwoven -artkit art_kit`.
2. Edit any PNG in `art_kit/` in a pixel editor (Aseprite, LibreSprite,
   Piskel, GIMP, Photoshop with nearest-neighbour). Keep the size, keep the
   transparency, use the key palettes where the file is recoloured (section 4).
3. Make a folder called `art` **next to `Everwoven.exe`** and copy in only the
   files you changed. For a sheet, copy the PNG **and** its `.json`. For a
   single prop, copy `prop_x.png` and, if present, `prop_x.json`.
4. Start the game. Your art replaces the built-in art of the same slot
   everywhere it appears: overworld, interiors, menus, dialogue, all seasons
   and every character who uses it. Nothing in gameplay changes.
5. To make it permanent in the official build, put the same files in
   `assets/art/` in the repository and push: CI rebuilds `Everwoven.exe`
   with the art compiled in.

Art is read once when the game starts; restart after changing files.

Search order (later wins): built-in `.pxl` sprites → `assets/art/` compiled
into the exe → `art/` beside the exe → `art/` in the working folder → the
folder in the `EVERWOVEN_ART` environment variable. A blank (fully
transparent) sprite or cell is ignored, so blank template cells keep the
built-in art.

---

## 2. Coordinates, scale and the camera

| Thing | Value |
|---|---|
| Map square (tile) | 16 × 16 art pixels on the ground; 32 world units |
| 3D view | 320 × 180 internal, doubled to 640 × 360, then scaled to the window |
| Sprite scale | 1 art pixel = 1 view pixel (2 × 2 screen pixels at 640 × 360) |
| Camera | Perspective, 1.05 rad (~60°) below the horizon, 1400 units back, focal 700 (≈25.7° × 14.7° field of view) |
| Wall textures | 1 texel = 2 world units across, one texel per screen row up a wall (walls map ~1:1 on screen) |
| Light | Fixed sun from the upper left; faces: top 1.0, south 0.86, east 0.74, west 0.64 |
| Night and indoors | The game tints the finished frame; paint everything in neutral daylight |

Sprites never scale. Characters and props are drawn at their pixel size at
the depth of their anchor point; they stand upright and do not rotate.

---

## 3. File formats

### 3.1 PNG

- 8-bit RGBA PNG. Alpha below 128 is transparent; 128 or above is opaque.
  No semi-transparency survives (sprites are hard-edged, like the DS).
- No colour profile tricks: colours are matched by exact RGB.
- Single sprite: the file name is the slot name, e.g. `prop_crate.png`.
  Its anchor defaults to the bottom-centre pixel (`w/2`, `h-1`).
- Sheet: any PNG plus a manifest `NAME.json`:

```json
{
 "image": "characters_bodies.png",
 "sprites": [
  {"name": "body_tunic_down_0", "x": 0, "y": 0, "w": 18, "h": 14},
  {"name": "tree_round_0", "x": 0, "y": 0, "w": 32, "h": 42, "ax": 16, "ay": 41}
 ]
}
```

  `x, y, w, h` is the sprite's rectangle on the sheet; `ax, ay` (optional) is
  the anchor inside that rectangle. A single sprite can also have a
  manifest (the kit writes one for every prop so its anchor is kept).

### 3.2 `.pxl` (built-in source format)

The art I drew by hand lives in `assets/*.pxl`: a sprite is `@name` followed
by rows of class letters (section 4), `.` transparent. `tools/pxl.py` checks
them and renders previews. You never need `.pxl`; PNGs override them.

### 3.3 Models (OBJ)

`model_<slot>.obj` with texture `model_<slot>.png` replaces the sprite of an
object with that slot (section 6.6) by a low-poly 3D model.

- Wavefront OBJ, text. Only `v`, `vt` and `f` are read; `vn`, `usemtl`,
  `mtllib`, groups and smoothing are ignored.
- Units: map squares. 1.0 = one tile = 32 world units.
- Origin: the object's anchor point on the ground (usually the middle of its
  front edge). +X east (screen right), +Y up, +Z south (toward the camera).
- Faces: triangles or convex polygons (fanned). Both sides are drawn.
- Texture: one PNG, `vt` in OBJ convention (0,0 = bottom-left). Nearest
  sampling, perspective-correct. Keep texel density near the world's:
  16 texels per tile.
- Shading is computed per face from the fixed sun; no normals needed.
- Budget: up to ~300 triangles per prop, ~2,000 for a landmark.
- Example: `examples/model_crate.obj` + `model_crate.png` in the kit.

Buildings, terrain, water, cliffs and the fountain are built in code from
each building's plan (size, doors, windows, roof type). Their appearance is
controlled by the textures in section 6.4; there is no whole-building model
import yet.

---

## 4. Palettes and recolouring

Many sprites are **recoloured** at runtime: every villager wears the same
body drawing in their own skin, hair and clothes colours; trees and grass
change with the seasons; walls and roofs take each building's colours. This
works like DS palette swaps.

In a recoloured family, paint the recolourable parts **with that family's
key colours exactly** (see `palettes/key_palettes.png`, the `.gpl` palette
files for GIMP/Aseprite/Krita, or `palettes/palettes.json`). Each key colour
is a class; the game swaps it for the real colour. **Any other opaque
colour is drawn exactly as painted** and never changes — use that for fixed
details (a gold brooch, a red apple, eye whites). Don't accidentally use a key
colour for a fixed detail.

Which family a slot belongs to is decided by its name prefix:

| Prefix | Family | Classes |
|---|---|---|
| `head_`, `body_`, `hat_`, `beard_` | character | see 4.1 |
| `tree_`, `bush_` | foliage | `1`–`4` leaves dark→light (seasonal), `t T` bark, `a A` birch bark, `n` bark marks, `k` outline |
| `tile_grass` | grass | `1`–`4` dark→light (seasonal, by region) |
| `tile_path` | path | `1`–`4` |
| `tile_paving` | paving | `1`–`4` |
| `tile_wood` | wood floor | `1`–`4` |
| `tile_stone` | stone floor | `1`–`4` |
| `wall_` | wall | `1` mortar/seam, `2` shade, `3` base, `4` light — becomes each building's wall colour (brick mortar `1` is always cream) |
| `window` | window | `t T` lintel, `F` frame edge, `f` frame, `c` curtain, `G g d` glass light→dark, `w` glint, `b B` sill (glass is lit at night automatically) |
| `shutter` | shutter | `1`–`4` dark→light, becomes the building's shutter colour |
| `door` | door | `F f` frame, `1`–`4` planks, `i I` iron, `m M` handle, `s S` step |
| `roof_` | roof | `1` deep shadow, `2` course line, `3` base, `4` top edge, `5` lit side, `6` shaded side — becomes the roof colour |
| `pet_` | animal | `1`–`4` coat dark→light, `c C` cream/white and its shade, `b` paws and ear backs — all swapped per coat; `e` eye, `n` nose, `p` pink, `t` tongue (a hen's comb), `y` beak and legs, `h` horn (goats), `r R` collar, `m` collar tag, `k` outline. A stray wears no collar: `r R m` draw as coat shades until it is tamed |
| `prop_`, `icon_`, `portrait_`, `model_` | none | drawn exactly as painted |

### 4.1 Character classes

| Key | Meaning | Becomes |
|---|---|---|
| `k` | outline | darkened toward whatever it borders (hair gets a deep brown edge, skin a warm one) |
| `s S q r` | skin, skin shade, cheek light, mouth and blush | the character's skin |
| `h H j J` | hair, shade, light, deep shade | hair colour |
| `e` | eyes | eye colour, darkened; the upper `e` of a 2-tall eye closes when blinking |
| `w g` | eye white, glint | white |
| `c C x X` | main clothing, shade, light, deep | clothing colour 1 (plate armour: steel) |
| `a A` | trim, collar, apron | clothing colour 2 |
| `t T m` | belt leather, shade, buckle | fixed brown and gold |
| `p P` | trousers | trouser colour |
| `b B` | boots | boot colour |

---

## 5. Animation and direction conventions

- Facings are always ordered **down, up, left, right**.
- **Right** may be left blank: the game mirrors **left**. Fill it only if the
  character is asymmetric and you want a true right-facing drawing (then
  draw all three right body frames and the right head).
- Body frames per facing: `0` standing, `1` step (one foot forward), `2` the
  other step.
- Walking and running play `1, 0, 2, 0`, advancing one frame per half map
  square travelled (a footfall every square), so feet keep pace with the
  ground at any speed.
  Standing idles on `0`, lowers the head 1 px every other beat (breathing)
  and blinks. Talking uses `0`.
- Trees sway: the game leans the top third of the crown 1 px on a second
  frame.
- Multi-frame props: `prop_x_0`, `prop_x_1`, … play in a loop; lamps use
  `_0` by day and `_1` at night.

Poses that are not walking or standing (working, sitting, eating, fighting,
fishing, sleeping, carrying) still use code-drawn bodies wearing your heads.
Children and giant-kin (Giant, Wyrmblood…) are still fully code-drawn. Hats and
beards are hand-drawn slots (6.1b); race features (ears, horns, wings,
tails) are still code-drawn layers over your heads.

---

## 6. Slots

### 6.1 Characters — `sheets/characters_heads.png`, `characters_bodies.png`

Frame: 32 × 32, soles on row 30, anchor (16, 31). Every head and body is
centred on column 16; a head's lowest painted row (the chin outline)
stands on row 19 and a body's lowest row (the soles) on row 30, whatever the
sprite's size. The head is drawn over the body. See
`guides/character_frame_guide.png` and ART_STUDY.md for the measurements
behind these numbers.

| Slot | Size | Notes |
|---|---|---|
| `head_<style>_<facing>` | cell 18 × 19; the master heads inside are 16 × 16 (16 × 19 with a bun) | styles: `short` (also Swept), `messy` (also Mohawk), `long` (also Braid, Pony, Bob, Curly), `bun`, `bald` (also under hoods, helmets, chef's hats, headscarves). Crown on row 0, eyes 2 × 3 on rows 9–11 with a glint, chin outline on row 15 |
| `body_<outfit>_<facing>_<frame>` | cell 18 × 14; the master bodies inside are 18 × 12 | outfits: `tunic` (Tunic, Shirt & vest, Leather jerkin, Long coat, and recoloured as Plate armour), `apron` (Apron, Smock), `dress` (Dress, Robe). Counting from the body's top row: collar 0 (under the chin), shoulders 1, belt 5, hem 6–8, legs 9, boots 10–11 |

Sheet layout: heads — rows short, messy, long, bun, bald; columns down, up,
left, right; cells 18 × 19 on a 20 × 21 grid, art bottom-aligned and
centred. Bodies — rows tunic, apron, dress; 12 columns: down 0-1-2, up
0-1-2, left 0-1-2, right 0-1-2; cells 18 × 14 on a 20 × 16 grid, art
bottom-aligned. Placement uses only the lowest painted row and the centre,
so you can draw a taller head or a longer coat inside the same cells.

Proportions: about 27 px tall from crown to sole, the head 16 of those, a
short body of 11 rows, 2 × 3 eyes. Dark outlines tinted toward the colour
they border; light from the upper left.

### 6.1b Hats and beards — `sheets/characters_hats.png`, `characters_beards.png`

| Slot | Size | Placement |
|---|---|---|
| `hat_<kind>_<facing>` | 20 × 18 | top-left at (6, chin−17): hat column 2 is the head's column 0 and hat row 2 its crown; kinds `cap`, `hood`, `straw`, `chef`, `helm`, `scarf`, `circlet`, `feather`, `bandana`. Hoods, helmets, chef's hats and headscarves are worn over the bald head. Right = left mirrored unless drawn. Classes (hat family): `1`–`4` the hat's colour dark→light, `a A` band (the outfit's second colour; red on straw hats), `u U` steel, `w W` white cloth, `m M` gold, `r` gem, `f F` feather, `k` outline |
| `beard_<kind>_<facing>` | 16 × 8 | top-left at (8, chin−4): row 0 is the head's lowest eye row; kinds `stubble`, `full`, `moustache`, `goatee`, `long`; facings down, left (right = mirrored); character classes (`h H j` hair colour, `S` skin shade, `k`) |

### 6.2 Trees and shrubs — `sheets/foliage.png`

| Slot | Cell | Anchor | Used for |
|---|---|---|---|
| `tree_round_0`, `tree_round_1` | 32 × 42 | bottom of the trunk, centre column (in the manifest) | oaks, apple trees (apples added on top), maples (autumn colours all year) |
| `tree_pine_0`, `tree_pine_1` | 32 × 42 | ″ | pines |
| `tree_birch_0`, `tree_birch_1` | 32 × 42 | ″ | birches |
| `bush_0` | 18 × 15 | (9, 14) | hedges and berry bushes (berries drawn on top) |

Trees are two map squares wide. Each variant is also used mirrored. Empty
rows above a crown are trimmed automatically.

### 6.2b Animals — `sheets/animals.png`

| Slot | Cell | Placement |
|---|---|---|
| `pet_<dog\|cat\|fox\|hen\|goat>_left_<0-3>` | 24 × 16 (goat 24 × 18) | bottom row = paws on the ground, centred on the animal; 0 stand, 1 and 2 walk (cycle 0,1,0,2), 3 sitting (idle, or told to stay; hens: pecking; goats: grazing, head down) |
| `pet_<kind>_down_<0-2>`, `pet_<kind>_up_<0-2>` | 24 × 16 | 0 stand, 1 and 2 walk (one paw lifted); sitting uses 0 |
| `pet_<kind>_right_<n>` | 24 × 16 | optional: right-facing frames are the left ones mirrored unless you add these to the manifest |

The built-in art is in `assets/animals.pxl`: the dog is 22 × 15 standing,
the cat 19 × 13 and the fox 24 × 15, beside 32 × 32 people — about half a
villager's height. Coats are palette swaps (dogs: tan, black-and-tan, grey;
cats: ginger, grey, black; the fox: red), so paint coat pixels with the key
colours.

### 6.2c Wildlife — `sheets/wildlife.png`

| Slot | Cell | Placement |
|---|---|---|
| `wild_<rabbit\|deer\|boar>_left_<0-3>` | 26 × 24 | bottom row = feet on the ground; 0 stand, 1 and 2 run (cycle 0,1,0,2); deer 3 grazing |
| `wild_<kind>_down_<0-2>`, `wild_<kind>_up_<0-2>` | 26 × 24 | 0 stand, 1 and 2 run |
| `wild_duck_left_<0-1>`, `wild_duck_down_0`, `wild_duck_up_0` | 14 × 10 | bottom row = the waterline; 0 swimming, 1 dabbling tail-up. Extra classes: `g` head green, `y` beak, `w` white collar |

Same classes as the animal family (`1`–`4` coat, `c C` cream, `b` hooves,
`e` eye, `n` nose or snout, `p` pink, `k` outline); `c` is a boar's tusk
ivory. The built-in art is in `assets/wildlife.pxl`: the rabbit is 13 × 10,
the deer 24 × 18 (25 wide grazing) and the boar 18 × 11, each with its own
coat. Cells up to 26 × 24 are read.

### 6.3 Ground — `sheets/ground.png`

16 × 16, seamless on all four sides.

| Slot | Used for |
|---|---|
| `tile_grass_0`, `tile_grass_1` | grass; the two alternate in a scattered pattern |
| `tile_path` | dirt roads and paths |
| `tile_paving` | the plaza and lanes |
| `tile_wood` | plank floors |
| `tile_stone` | flagstone floors |

Edges between surfaces (rounded corners, outlines, shorelines, cliff
faces) are drawn by the autotiler from these palettes; flower beds and
tall-grass ground are painted over grass.

### 6.4 Buildings — `sheets/building.png`

| Slot | Size | Placement |
|---|---|---|
| `wall_plaster` | 16 × 16 (any size that tiles) | tiled across the facade from its top-left; timber framing is drawn over plaster |
| `wall_stone` | 20 × 12 | ″ |
| `wall_planks` | 16 × 10 | ″ |
| `wall_brick` | 16 × 6 | ″ |
| `window` | 16 × 20 | glass is 12 × 14 at (2, 3); lintel rows 0–1, sill rows 18–19 |
| `shutter` | 4 × 14 | beside each ground-floor window; the right one is mirrored |
| `door` | 20 × 36 | door leaf from (3, 4); the doorway (open-door darkness) is 14 × 33 from (3, 1); step rows 32–35 |
| `roof_shingle`, `roof_thatch`, `roof_slate` | 40 × 36, 32 × 24, 32 × 30 (any size that tiles) | tiled down each roof slope, rows running along the ridge |

A one-storey facade is 44 texels tall (82 for two storeys) and 16 texels
per map square wide; the footing is the bottom 4 rows.

### 6.5 Portraits — `portraits/portrait_<npc_name>.png`

80 × 80, drawn as painted. Optional `portrait_<npc_name>_talk.png` is shown
while they speak (mouth open). Used in dialogue, the talk window, the
journal, family pages and SIN. The name is the villager's name in lower
case with spaces as underscores: `portrait_marta_hollis.png`. The kit
exports the current portrait of every villager. The player's portrait is
built from the character creator and isn't replaceable by file.

### 6.6 Props and furniture — `props/prop_<slot>.png`

Native size (16 px per map square), drawn as painted, anchor = the point
that touches the ground (kept in each prop's `.json`; without one, the
bottom-centre pixel). The slot is looked up by the object's **name**
first, then its **kind**: `prop_fish_stall` replaces only the fish stall,
`prop_market_stall` would replace every stall. Replacing a kind replaces
all its variants (all beds share one blanket colour, for example), so give
named objects their own files where variety matters. Plants replaced this
way (flowers, tall grass) don't change colour with the seasons.

Kinds: altar, anvil, banner, barrel, bars, bed, bench, bookshelf, boulder,
campfire, candle, cart, chair, chest, counter, crate, crop, desk, dig site,
fence, flowers, fountain, furnace, glint, grave, hay, hearth, herb bed, keg,
kneading table, lamp, mine entrance, ore vein, oven, pantry, pew, planter,
quench barrel, rack, rubble, rug, ruin, sack, shelf, signpost, stairs, stool,
stove, table, tall grass, training dummy, wardrobe, woodpile, workbench, and
named stalls (`prop_produce_stall`, `prop_fish_stall`, `prop_herb_stall`,
`prop_woodware_stall`). Flat things (rugs) are laid on the floor.

### 6.7 Item icons — `icons/icon_<item_name>.png`

16 × 16, drawn as painted, transparent background. Used in the hotbar,
inventory, shops and containers. `icon_bread_loaf.png`,
`icon_river_trout.png`, … (88 items; the kit exports all of them).

---

## 7. Style rules (Diamond/Pearl, original content)

- Clean dark outlines on characters, trees and props; light from the upper
  left; 3–4 tones per material; no gradients, no anti-aliasing against
  transparency, no noise.
- Characters: chibi, about 28 px tall, head roughly half the height.
- Grass is a calm light green with sparse small tufts; paths are pale
  sandy beige; plaza paving is regular stone setts; trees are packed
  olive-green clumps with a short trunk, two squares wide.
- Interiors: striped plank floors, light walls, simple furniture.
- Medieval fantasy subjects only. Don't trace or copy any Nintendo or Game
  Freak asset, logo, character or map.

---

## 8. Tools

- `Everwoven.exe --artkit DIR` / `go run ./cmd/everwoven -artkit DIR`:
  export the kit from whatever art is currently loaded (including your
  `art` folder), so you can re-export after changes.
- `go run ./cmd/everwoven -script tour -out shots` (from source): render
  the screenshot tour with your art. `-script vistas` and `-script ui` give
  more views. Set `EVERWOVEN_ART=/path/to/art` to point at your folder.
- `python3 tools/pxl.py check|sheet|compose|import`: work with the built-in
  `.pxl` sources (only needed if you edit those).
- `go test ./game -run TestArtOverrides` checks that sheets, single
  sprites, key colours, anchors, portraits, icons and models load.

## 9. What is not file-driven yet

Water, cliffs and ledges, bridges, the timber framing pattern, the HUD,
menus, fonts and dialogue windows, particles and weather, the
world and realm maps, children and giant-kin, race
features, and non-walking poses are still drawn by code. They will get
slots in the same way; until then they keep their current look.

# EVERWOVEN art bible

This replaces the earlier handheld (DS-era) and Fields of Mistria targets. Stardew Valley is the visual reference: its *principles*, applied to original EVERWOVEN artwork. Nothing from Stardew Valley is copied: no sprites, tiles, portraits, palettes taken pixel-for-pixel, music or UI art. Everything is painted by EVERWOVEN's own code or drawn in its own `.pxl` sheets.

Every rule below is either **measured** from the reference screenshots supplied with the specification (vanilla PC screenshots, 1920×1080 and 2732×2048), or is a **choice** of ours. Nothing here claims to know how Stardew Valley is built inside.

## 1. What the references show (measured)

| What | Measurement | How |
|---|---|---|
| Art pixel size | 4×4 screen pixels at 1920×1080 | Run lengths of equal colour in four clean 1080p shots cluster at 4, 8, 12, 16 |
| Logical view | 480×270 art pixels | 1920/4 × 1080/4 |
| Ground tile | 16×16 art pixels; about 30×17 tiles in view | Fence posts and stone-wall courses repeat every 64 screen pixels |
| Character | 16 wide, 28–32 tall (two tiles); the head about 13 tall | Crops scaled down by 4 |
| Trees | Canopy 3–4 tiles wide, 5–6 tiles tall with the trunk | Crops |
| Outlines | Dark and coloured, never black: deep plum (#2e1a41) on foliage and blossom, dark brown (#3a2422) on wood | Darkest colours on each material |
| Grass (spring) | #379332 shade, #49b51b base, #74da28 light, with dense 1–3 px blade clusters | Colour counts over open grass |
| Wood (fence) | #3a2422 outline, #562f22 shade, #614933, #796139 base, #9c863c light | Colour counts over a rail fence |
| Pine | #074130, #0d603c, #169e50, #1de558 | Colour counts over a pine |
| Stone wall | #2f140d, #563931, #7c6454, #9e836c, #bfa28a | Colour counts over a dry-stone wall |
| Water | #4378b3 / #4980c4 / #588bc4, textured, with a warm dark bank | Colour counts over a pond |

## 2. What makes it attractive (our reading)

1. **Saturated, warm colour with hue-shifted ramps.** Every material has 4–6 shades. Shadows lean blue or purple; lights lean yellow. Nothing is shaded by darkening alone.
2. **Coloured outlines** of the material's own darkest shade. Silhouettes read at a glance, and colours never look muddy.
3. **Texture everywhere, but in clusters.** Grass, wood grain, stone and foliage are built from small deliberate pixel clusters, never per-pixel noise.
4. **One projection.** Top-down with a steep tilt. The ground is seen from above; anything standing up shows its front face and, if it's tall enough, its top. Every object, building and character uses the same angle.
5. **Big, layered trees and bold roofs** frame every scene. They're much larger than a character.
6. **Characters are compact but not chibi.** A head about two fifths of the body, small hands and feet, 2×2 eyes with a highlight, and one clear colour per garment.
7. **Warm light.** Day is golden. Evening shifts orange then blue. Night is deep blue, with warm pools of light around flame.
8. **Soft contact shadows** under everything that stands on the ground: a darker oval or band, never a hard black blob.

## 3. EVERWOVEN's rules (choices)

### Grid and scale
- **Tile:** 16×16 art pixels (`AS = 16`). The simulation keeps 32 units a tile (`TS = 32`), so one art pixel is two world units (`RS = 2`).
- **View:** the world is drawn at art-pixel scale. At zoom 1 the 640×360 frame shows 40×22 tiles. The default zoom shows about 30×17, matching the reference's framing.
- **Characters:** a grown human is 16 wide and about 30 tall (two tiles). Every age and every people has its own template (see §5).
- **Sharpness:** pixel art is never resampled within a frame. Positions keep sub-pixel precision in the simulation; the camera is snapped to whole art pixels at the final zoom so nothing shimmers.

### Projection and depth
- Top-down, tilted. The ground is drawn as seen from above.
- Standing things (people, animals, furniture, walls, trees, buildings) are drawn as their front face, with their top showing above it for anything low enough to see over (tables, beds, chests, counters).
- **Sort by the ground line.** Anything is drawn after everything whose foot is further up the screen. A character behind a wardrobe is hidden by it; in front of it, they hide it.
- **Layers, in order:** ground, ground overlays (paths, transitions, puddles), water, floor objects (rugs), furniture and characters (sorted together by foot), building walls, canopies and roofs, flying creatures, particles, then foreground pieces (a bed's blanket, a footboard).
- **Roofs** fade away when you go inside, showing the rooms. The rooms use the same art as everything else.

### Light and shadow
- Light comes from the upper left. Faces lit from the left and above; right and lower faces in shade.
- Contact shadow: a soft oval one shade darker than the ground, under every standing thing.
- Tree and building shadows fall down and to the right, and lengthen with the evening.
- Night: the scene shifts toward deep blue (never grey). Flame (candles, lanterns, hearths, torches) casts warm pools. There is no electric light.

### Colour
- Every material has a ramp of 4–6 colours with hue shifts. Ramps live in `assets/palettes.json` and the painters' palette tables.
- Outlines are the darkest colour of their own material.
- Seasons swap ramps: spring fresh yellow-greens, summer deep greens, autumn oranges, reds and golds, winter snow, bare trees and frozen water. The climate decides; a jungle doesn't get the north's winter.

### Animation
- Walk: 4 frames per direction at about 8 frames a second at walking pace, faster when running, matched to the speed actually moved. Animations don't restart while the movement goes on.
- Idle: a breath every few seconds and a blink.
- Sleeping: lying in the bed, head on the pillow, eyes closed, blanket over the body, a slow rise and fall of the blanket.
- Birds: their own catalogue (standing, hopping, pecking, looking about, wings opening, take-off, flapping, gliding, turning, landing, perching, swimming, resting, sleeping), each species with its own timing.

### Interface
- Ordinary menus: warm wood frames, parchment or cream panels, dark brown outlines, muted gold for highlights, small corner details. Readable, not ornate.
- SIN keeps its own dark purple look.

## 4. Status of every asset

Every major asset is marked in `ASSET_REGISTER.md` as one of: **missing**, **placeholder**, **draft**, **visually complete**, **animation complete**, **interaction complete**, **integrated** or **tested**. Nothing is called complete because it appears on screen.

## 5. Characters by age

Separate templates, never a scaled-down adult:

| Stage | Size (w×h art px) | Notes |
|---|---|---|
| Newborn | swaddled, 10×7 when held | Wrapped, face showing, carried in arms |
| Infant | 10×12 | Sits, lies, crawls |
| Toddler | 12×18 | Big head, short legs, toddling walk |
| Young child | 14×22 | |
| Older child | 15×25 | |
| Adolescent | 16×28 | |
| Adult | 16×30 | |
| Elder | 16×29 | A slight stoop, grey or white hair, lined face |

Each people has its own build, ears, colouring and features, kept as the race definitions say. Rare peoples stay rare.

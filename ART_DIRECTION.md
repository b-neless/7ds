# Art direction

## Look

Nostalgic handheld-era three-quarter top-down towns, populated by chunky, expressive little people, lit with modern techniques: real-time lights, sun-angle shadows, weather and particles.

## Resolution and scale

- Internal resolution **640×360**, scaled by whole integers: 2× = 720p, 3× = 1080p, 4× = 1440p, 6× = 4K. Letterboxed otherwise; nearest-neighbour only.
- Tiles **32×32**. An average character is about 36 px tall in a 32×48 frame. Stoneborn use 44×64 frames. Children are smaller.
- Camera zoom 1× or 2×. The 2× zoom is for close-ups.

## Procedural painters (`game/art_*.go`)

Nothing is hand-drawn in an external editor. Every image is painted by code, from deterministic seeds.

### Characters (`art_char.go`)
- A parametric painter builds each frame from a `Look`:
  - race, build and height;
  - skin, hair style and colour, eye colour, beard;
  - outfit type and colours, headwear, marking, cloak.
- **Front view:** 2×2-pixel eyes with an iris colour, brows for anger or worry, mouths for neutral, smile, open and frown, blush and freckles, race features.
- **Side view:** profile with nose and ear. **Back view:** hair and cloak.
- **Race features:** pointed ears and gossamer wings (Sylph), horns and glowing eyes (Duskborn), halo glint and pale wings (Lumen), larger frame (Stoneborn).
- **Animation:** about 28 animations × 4 directions × held item, each frame posed by arm and leg offsets.
  - Movement and rest: idle with breathing and blinking, walk, run.
  - Seated: sit, sit-eat, sit-drink, sit-read, sit-talk.
  - Daily life: sleep, eat, drink, read, pray, talk, wave, dance, play lute, fish, carry, sweep, farm, work (hammer, axe, dough).
  - Combat: attack, heavy, block, cast, hurt, dodge roll, knocked out.
- **Held items** are drawn into the hand at any angle, so sword swings sweep: sword, spear, hammer, axe, pickaxe, staff, torch, rod, broom, book, mug, bread, bowl, fish, lute, bucket, watering can, basket.
- Everything gets a unified dark outline. Parts are shaded light from the top-left.
- **Portraits** are 3× head crops with moods and a talking mouth.

### Buildings (`art_building.go`)
- Facades: plaster with timber framing (diagonal braces), stone block, planks or brick. Foundation strip and side shading.
- Windows with frames, panes and reflections, optional shutters and flower boxes. They glow warm at night when someone is home.
- Arched doors that open (darken) when someone passes. Lanterns, hanging trade signs with icons (mug, anvil, bread, book, coin, shield).
- Hip roofs in shingle, slate or thatch, with ridge cap, eave shadow and chimneys that smoke at mealtimes. The chapel has a bell tower.
- Interior back walls: wood panelling, plaster with wainscot, or stone, with windows.

### Terrain (`art_ground.go`)
Baked per pixel. Natural materials (grass, dirt, sand, water, burnt ground, ice) meet along noise-perturbed borders, with shadow and foam lines.

| Material | Detail |
|---|---|
| Grass | Tufts and the occasional flower |
| Dirt | Pebbles |
| Cobbles | Individual stones in mortar |
| Floors | Wood planks with staggered seams, stone flags |
| Cliffs and cave walls | Strata, grass lip, shadow at the base |
| Bridge | Planks |
| Farmland | Furrows |

### Props and furniture (`art_props.go`)
- **Trees:** oak, pine, birch, autumn birch and apple trees as shaded blob clusters, with a sway frame.
- **Outdoor props:** bushes, rocks, ore veins, flowers, tall grass, fences, lamp posts, a well, striped market stalls, crates, barrels, sacks, hay, benches, signs, notice board, dummies, cart, waving banners, crops in four growth stages, campfire, graves, cave mouth.
- **Furniture:** single and double beds with separate blanket overlays, tables, chairs in four facings, stools, counters, kegs, hearth, stove, oven, furnace, anvil, bookshelves, desk, altar, pews, shelves, wardrobe, chest, rugs, plants, candles, weapon rack, cell bars, stairs, bell.

## Palette

Warm DS-like greens (`#3f8a3a` to `#8fd468`), honey dirt (`#caa06a`), cobble greys, river blues (`#3576be` and `#4a9ad8`), timber browns and cream plaster. Night ambient is cool blue (`0.2, 0.24, 0.42`). Dusk is amber (`1, 0.7, 0.52`). Interiors are warm candle orange.

## UI

Parchment panels with gold trim and ink text in an original 5×7 variable-width pixel font. Dark translucent HUD panels. Speech bubbles with tails. A radial interaction wheel around the person you're talking to.

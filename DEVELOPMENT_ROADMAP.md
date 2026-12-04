# Everwoven: assessment, architecture and roadmap

This plan answers the Everwoven specification (*The Living Realms*, the SIN administration briefs, the master development requirements and the Diamond/Pearl visual direction lock) and the request to inspect the project and report before any major implementation. Nothing in the game has been rewritten yet. The only changes so far are the new name, the one-click download and this plan.

**Decision needed before work starts:** approve the rendering approach in §3 and the first visual prototype in §8. Every later milestone builds on them.

---

## 0. The guiding principle: the world lives beyond the player

Everwoven's defining feature is that **every playthrough creates a different history**. The world must feel as though it would keep living, changing and telling stories even if the player never existed. Every milestone is judged against this before its feature list.

### What this means in practice

- **The simulation runs without the player.**
  - Distant regions keep going at a cheaper level of detail; they are not paused.
  - Kingdoms, families, businesses, guilds, adventuring parties and wars advance whether or not you are nearby, asleep or idle.
  - The player is one person in the person registry, not a special case the world is built around.
- **NPCs have their own reasons to exist.**
  - Each important NPC has ambitions, responsibilities and a personal arc that can succeed or fail on its own.
  - A random villager can become richer, more famous or more powerful than you.
  - Quest-givers are people who happen to need something, not quest dispensers.
- **No single correct playstyle.**
  - There is no required main storyline and no requirement to become powerful.
  - An ordinary farmer's life must be as supported as a hero's.
  - The current prologue stays optional, and later authored stories will be optional too.
- **Discovery isn't signposted.**
  - Quest markers appear only for tasks you have explicitly accepted, and can be turned off.
  - Rare events, people you may never meet again, unmarked places and unexplained secrets are found by curiosity.
  - Rare discoveries are drawn from world state and probability, so they are not predictable between playthroughs.
- **Depth before breadth.** A system ships only when it interacts with the rest of the simulation. A long checklist of shallow features is not progress.

### How it is tested

The "**absent player**" test joins the CI suite from milestone 3:
- simulate a world for months, and later years, with no player in it;
- check that things happened without the player: businesses opened and closed, people married, were born and died, rulers changed, parties completed expeditions;
- check that two seeds produce clearly different histories.

The test grows with each milestone. It is the measurable form of "the world lives beyond the player".

---

## 1. Assessment of the existing project

### What it is

| Area | Finding |
|---|---|
| Engine | Custom engine written in Go 1.24, about 22,500 lines, standard library only. No cgo; Windows APIs are called directly. |
| Delivery | One standalone `Everwoven.exe` (about 4 MB). CI builds it and runs a self-test on a clean Windows machine on every push, then publishes it as the download. |
| Rendering | CPU software renderer into a 640×360 framebuffer, scaled up by whole numbers with GDI. Order: baked ground → animated water → shadows → depth-sorted sprites → roof fade → lighting → weather. About 4.7 ms per frame on a slow cloud CPU (the budget is 16.7 ms). |
| Camera | Fixed top-down three-quarter view, orthographic (no perspective). Smooth follow with look-ahead, 1× and 2× zoom. |
| World construction | A tile grid of 32 px tiles. Ground is painted pixel by pixel with noise-wobbled borders rather than tilesets. Each map lives in memory: the overworld (112×84 tiles), the tavern's upper floor and one mine. Doors and stairs are portals. Everything sits on a single height level; the plateau cliffs are only painted on. |
| Characters | A procedural paper-doll painter builds every sprite from a `Look` (race, body, skin, hair, beard, outfit, hats, markings) and a `Pose`. 4 directions, about 28 animations including sit, sleep, eat, work, cast and attack. Held tools and weapons are visible. There are no separate armour, footwear or cloak layers. The style is blocky, square-headed and Escapists-like at 32×48 px. |
| Lighting | Day/night ambient light, coloured point lights (lamps, hearths, windows, spells), sun-angle tree shadows and blob shadows, all multiplied in through a quarter-resolution light buffer. |
| UI | A stack of panels drawn with an original 5×7 pixel font: title, character creation, dialogue, interaction wheel, inventory, shop, journal, map, settings, rebinding. There is a 5-slot hotbar, but not a Terraria-style one. |
| Audio | Synthesised in code: sound effects, ambient loops and 6 sequenced music tracks, played through waveOut. |
| Assets | None external. Every pixel and sound is generated by the game's code at startup. |
| Saves | JSON with atomic write and `.bak` recovery, version 1. The world is regenerated from its seed and then the saved state is applied on top. |
| Tests | 15 automated acceptance tests (villager days, reservations, rain shelter, shops, memory across save/load, witnessed theft, wolf panic, night shift, blocked navigation, magic, combat, prologue, arrest) plus a frame-time benchmark. All pass. |

### What genuinely works and is worth keeping

- **The living-village simulation.** Needs, utility AI, step plans, smart objects with reservable seats and beds, A* pathfinding between maps, schedules, gossip, memories, relationships, witnesses and alarms. It is the hardest part of the specification and it is already tested.
- **Crime, economy, combat, magic and quests**, at village scale.
- **The single-exe delivery, the Windows self-test and headless testing.** Every visual can be screenshotted and every system tested in CI without a screen.
- **The platform layer:** window, fullscreen, DPI, controller, audio, icon, crash log.

### What does not meet the new specification

| Gap | Size |
|---|---|
| **Visual style.** The current look is flat, desaturated and blocky, with noisy cobbles and square-headed characters at a 32 px grain. It is not the Diamond/Pearl look: 16 px tiles, chibi characters, big colourful roofs, crisp tile edges, ledges and cliffs, and a bright, clean palette. | Largest gap. The presentation layer gets rebuilt. |
| **Elevation.** There are no real height levels, so no ledges, multi-level towns, bridges over paths or cliff stairs like your snow-town reference. | Needs a new world data model. |
| **Scale.** Whole maps are held in memory and every villager is a full actor. A continent with thousands of persistent people needs chunks that load and unload and a person registry separate from on-screen actors. | Core foundation. |
| **Time.** The clock counts minutes and days only. There are no months, seasons, years or ageing. | Foundation for the life simulation. |
| **Content is hard-coded in Go.** The spec wants items, races, spells, jobs, creatures and so on defined as data and moddable. | Foundation. |
| **Life simulation** (families, children, ageing, death, inheritance) | Not started. |
| **SIN administration** | Not started. Needs a much richer UI toolkit (search, text fields, sliders, tabs, scrolling lists) and undo/snapshots. |
| **Typed natural-language dialogue** | Not started. Dialogue is menu-based today. |
| **Carrying and gripping** | Not started. Knock-outs exist for sparring, so there is a base to build on. |

**Verdict:** keep the engine and the simulation core. Rebuild the art and the renderer. Add the world-scale foundations before widening the content.

---

## 2. Engine decision: stay on the Go engine

I recommend **not** migrating to Godot, Unity or another engine.

- **For staying:**
  - The one-click exe already works and is tested on clean Windows machines.
  - About 22,000 lines of working simulation would otherwise have to be ported and re-tested.
  - Headless screenshots and tests in CI are what keep me honest about what works.
  - This build environment cannot install other engines, so I couldn't build or test a migrated project anyway.
- **Costs of staying:**
  - There is no visual editor; every map, sprite and tool is authored in code.
  - Rendering runs on the CPU. That is fine at Nintendo DS resolutions: a 320×180 world is a quarter of the pixels the current renderer already draws within budget.
- **Revisit if** profiling at continent scale shows the CPU renderer can't hold 60 FPS. The fallback would be an OpenGL output path through `opengl32.dll`, still with no installs needed.

---

## 3. Rendering architecture (recommendation)

### What the Diamond/Pearl look actually is

On the Nintendo DS:
- Each screen is 256×192, and roughly 16×12 tiles on a 16 px grid are visible.
- The overworld is a low-detail 3D map seen through a fixed, tilted camera with mild perspective: buildings lean slightly and the top of the screen recedes.
- Characters are flat 2D sprites standing in that 3D world, in about 32×32 frames. Bodies are about one tile wide and 1.5–2 tiles tall, with big heads.
- Roofs are large and colourful. Outlines are dark but rarely black, materials have 3–4 shades, and ledges and cliffs carve the ground into levels.

Your four reference images are 2D tile art in this style.

### Options considered

| | A. Restyle the current flat 2D | **B. 2.5D tile-height world + fixed DS camera (recommended)** | C. True 3D world, 2D sprites |
|---|---|---|---|
| How | Same renderer with new art | World stored as tiles **with height levels**. Drawn with a fixed oblique projection (each level lifts things 16 px and exposes a cliff face). An optional "DS lens" pass adds the DS camera's subtle perspective. | Software 3D rasteriser with textured blocks for terrain and buildings, and 2D sprites as billboards |
| Diamond/Pearl feel | Weak: no elevation | Strong: ledges, cliffs, bridges, multi-level towns, crisp pixel art like your references | Strongest perspective, but pixel textures shimmer and blur under perspective |
| Art production | Easy | Moderate: tiles, autotiles, sprites | Hard: meshes plus textures, and procedural art is harder to make beautiful |
| Performance on CPU | Easy | Easy | Feasible at DS resolution, but heavier |
| Risk | Fails the visual lock | Low | High |

**B**, because it satisfies the visual lock (fixed elevated three-quarter camera, orthographic or controlled perspective, tile-built world) and matches your references. The world data (tiles + heights + structures) is the same one C would need. If the prototype doesn't feel right, C can be tried on the same data without redoing the world.

### Specification of B

- **Two resolutions:**
  - The world is drawn at **320×180** on a **16 px tile grid** (20×11 tiles visible, close to the DS's 16×12). It scales by whole numbers to 720p (4×), 1080p (6×), 1440p (8×) and 4K (12×), so it is always pixel-perfect.
  - The UI is drawn at **640×360**, twice the world's density, so text, inventories and the SIN admin tables stay readable.
- **Tile-height world.** Each cell has a ground type, a height level and optional structures. The renderer:
  - generates cliff faces automatically where heights drop;
  - draws stairs and ramps;
  - lets bridges and walkways pass above paths;
  - sorts everything by base position and height, so characters correctly pass behind and in front of things.
- **Autotiling.** Terrain transitions (grass↔path, shores, cliff edges, snow, sand) use hand-authored 16 px tiles with blob/Wang autotile rules, replacing today's noise-painted ground. The result is DS-crisp edges with variation tiles so patterns don't repeat obviously.
- **DS lens (optional).** A cheap per-row pass makes the top of the frame recede slightly, imitating the DS camera's tilt. It applies to the world only, never the UI. The prototype will show it on and off so you can judge it.
- **Camera.**
  - Fixed pitch, smooth follow and a small look-ahead.
  - DS-style fade/iris transitions through doors, caves and dungeons.
  - Interiors are their own rooms, built to the same scale.
- **Simulation untouched.** Game logic keeps its current coordinates (32 units per tile) and the renderer simply draws them at half scale. The NPC simulation and all 15 tests carry over unchanged.

---

## 4. Visual standard (the rules every asset follows)

| Element | Standard |
|---|---|
| Tile | 16×16 px. Each material has 1 base tile and 2–4 variations; transitions are autotiled. |
| Characters | 32×32 px frames. Body about 14–16 px wide and 24–28 px tall; head about 40% of height (chibi). Built in layers: body, head/face, hair, facial hair, clothing, armour, footwear, cloak, accessories, held items, race features (ears, horns, wings, tails), conditions (scars, bandages, missing limbs). Equipment visibly changes the sprite. Giants use larger frames; fairies use smaller frames with animated wings. |
| Animation | 4 directions. Walk 4 frames at 8 fps; run 6 frames at 12 fps; idle with blinks every 3–6 s. Work, sit, sleep, eat, read, cast, attack, carry, grip, crawl and swim each get their own frames. Effects run at 12–15 fps. |
| Buildings | Doors 1 tile wide. Small houses 4–6 tiles wide; the roof is at least half of the building's on-screen height. Each culture has its own wall/roof material set (timber, stone, adobe, snow-timber, …). |
| Palette | Per-biome palettes with 3–4 shades per material ramp. Outlines are dark tints of the fill, never pure black. Light comes from the upper left. Saturation is bright by day and tinted by time of day and weather. |
| Shadows | Soft ellipses under characters and props; directional shadows for trees and buildings that follow the sun. |
| Water | Animated surface in 3–4 frames, shore foam, reflections of lights at night. |
| Vegetation | Round clustered canopies with dark outlines; animated tall grass and flowers swaying in the wind. |
| UI | Compact rounded DS-style panels with a 2 px border, clear icons, a gold coin icon next to the gold amount, and a Terraria-style numbered hotbar. |

---

## 5. Carrying and gripping (new, Roblox-RPG style)

- **Carry objects.** Pick up crates, barrels, sacks, logs, buckets and stones.
  - Weight against strength sets your walking speed.
  - You can't attack or cast while carrying.
  - You can set things down, throw them (crates break; a thrown stone hurts), or load them into carts and containers.
- **Downed state.** In non-lethal fights a character at 0 HP is downed rather than dead: they can crawl, and recover over time or with help. The lethality rules depend on difficulty and the settlement's laws.
- **Grip.** Stand over a downed character and hold Grip. It takes about 1.5 s and is interrupted if you are hit. Then choose:
  - **Carry** over the shoulder;
  - **Restrain** (needs rope);
  - **Help up**;
  - **Finish**: a grave crime if anyone witnesses it, and can be disabled in settings.
- **Escaping.** A carried or restrained character can struggle out through a short escape minigame. Their friends may come to rescue them.
- **Reactions.** Guards and witnesses treat carrying an unconscious person as suspicious, using the existing witness system.
- **Uses:**
  - hand criminals in to the cells for their bounty;
  - carry an injured friend to the healer;
  - pull someone out of a fire;
  - kidnapping, which is a crime;
  - NPCs use all of this too: guards carry the people they arrest to the cells.

---

## 6. SIN administration: how it will be built

- **Activation.**
  - Open the hidden console (backquote key, or a held controller combo) and type `SIN`.
  - An activation sequence plays, ending in "WORLD AUTHORITY RECOGNISED".
  - Unlocked per save, with an option to require the code again each session.
- **One command system for everything.** Every power is a validated command in one registry, and the console and the graphical menus call the same commands. That gives autocomplete, help text, history and favourites for free.
- **Undo, redo and rewind.** Every change is journalled with before/after values. Larger changes take a world snapshot first, which is also what powers undo, rewind, backups and alternate realities.
- **No fake buttons.** A SIN category appears only once the system behind it exists. For example, the family-tree editor arrives with the life simulation, and the kingdom editor arrives with kingdoms. FEATURE_CHECKLIST.md tracks which categories are live.
- **Built early on purpose.** The core of SIN is scheduled as milestone 5, earlier than the brief suggests:
  - player editing, NPC inspection and editing, spawning, items, god-mode toggles, teleport, time and weather, simulation speed, freeze, possession;
  - it is also the best tool for testing every later system (spawn a family, fast-forward ten years, inspect memories).

---

## Progress (updated with each push)

| # | Milestone | State |
|---|---|---|
| 0 | Name and delivery | ✅ Done |
| 1–2 | Visual prototype and foundation | ✅ Done for Thistledown, its interiors and the mine (DS-style terrain, cliffs, chibi layered sprites, buildings, seasons). The Brookhollow test map was skipped: Thistledown was restyled directly |
| 3 | World-scale foundations | 🟡 Calendar, save v2 with person records, simulation tiers. Not done: chunk streaming, data-driven content and mods folder, autosave |
| 4 | Body and interactions | ✅ Carrying and gripping, restraints, prisoners, needs with difficulty, equipment slots, injuries by body part, swimming |
| 5 | SIN core | ✅ Done |
| 6 | Continent v1 | 🟡 Generated continent, kingdoms, settlements, biomes, history and chronicle, realm map, horses. Not done: walking to other regions, carts, map markers and notes |
| 7 | Life simulation | ✅ Families, inherited traits, ageing, birth, death, inheritance, player romance, marriage and children, the player's own death with succession to a grown child or a new life in the same world. A family tab in the journal, four beginnings (traveller, orphan, noble, soldier) plus a newcomer after death. Not done: school |
| 8 | Knowledge and dialogue | ✅ Typed conversation grounded in knowledge, knowledge with sources, rumours that distort, culprits who lie, travelling news, regional fame |
| 9 | Races, magic and combat 2.0 | 🟡 11 races, magic profiles, injuries, relics, more weapons. Not done: disciplines as data, academies, transformations, boss phases |
| 10 | Economy, jobs, crafting, housing | 🟡 Crafting with quality and skills, prices that react to the realm, buying a house and furnishing it. Not done: banks, businesses with employees, constructing buildings |
| 11 | Law, prisons, politics | 🟡 Kingdoms, rulers, wars, guilds and adventuring parties simulated at realm scale. Prison life and escapes. Not done: investigations and evidence, joining guilds or parties |
| 12 | Emergent stories | 🟡 Generated library, seasonal chronicles, illness, emergent requests. Not done: a general event engine and generated quest chains |
| 13 | SIN advanced | ✅ History and fate editors, rewind, alternate realities, legend creator, custom items |
| 14 | Release quality | ⏳ Not started |

## 7. Milestones

Every milestone ends with a tested build at the same download link, plus screenshots. Sizes are relative: S = small, M = medium, L = large, XL = several large steps.

| # | Milestone | Contents | Needs | Size | Accepted when |
|---|---|---|---|---|---|
| 0 | **Name and delivery** ✅ | Everwoven name, one-click download, this plan | — | S | Download link serves the tested exe |
| 1 | **Visual prototype** | The test area in §8 | 0 | M | You approve the look from screenshots and the exe |
| 2 | **Visual foundation** | Thistledown, its interiors and the mine rebuilt in the new style. Layered character sprites with visible equipment. Lighting, shadows and weather adapted. Terraria-style hotbar, HUD with gold coin, DS-style UI kit (the widgets SIN will need). | 1 | L | "Beautiful and pleasant to walk around"; all simulation tests still pass |
| 3 | **World-scale foundations** | Person registry with 4 simulation levels (full, regional, distant, historical). Chunked world that streams in and out with saved changes. Calendar with months, seasons and years. Content defined as data (built in, plus a mods folder). Save format v2 with migration from v1, autosave and snapshots. | 2 | XL | NPCs persist across regions and reloads; an arrested NPC stays jailed while you are away; the absent-player test runs a month with no player |
| 4 | **Body and interactions** | Carrying and gripping (§5), downed and restrained states, escape minigame, survival needs (hunger, thirst, fatigue, hygiene, with difficulty settings), equipment slots, context prompts ("E to sit / carry / talk"), injuries v1 | 2, 3 | L | Carry a downed outlaw to the cells and collect the bounty |
| 5 | **SIN core** | Activation, dashboard, console with autocomplete and history, undo/redo, player editor, NPC manager, spawning, items, god-mode toggles, teleport, time/weather/season, simulation speed, freeze, possession | 3, 4 | L | Every listed command changes real state and survives save/load; closing SIN returns NPCs to their own autonomy |
| 6 | **Continent v1** | Generation in stages (continent → climate → biomes → rivers → settlements → roads → ruins). 6 starting biomes (temperate, forest, snow, desert, coast, caves), each with its own palette. Generated settlements with cultures and architecture. World map with fog of war, markers and notes. Walking, running, horse and cart travel. Generated history (ruins know who built them) and a world chronicle. | 3 | XL | Travel between towns that feel different; discoveries persist |
| 7 | **Life simulation** | Families and inherited traits, ageing, childhood and school, adult-only romance and marriage, birth, death, inheritance, continuing as a descendant, family-tree UI, start modes (new life, adventurer, orphan, noble…) | 3, 6 | XL | A family survives save/close/reopen; a child grows up; an heir inherits; with no player, people marry, are born and die over years |
| 8 | **Knowledge and dialogue** | Each NPC knows facts with a source (saw it, heard it, read it). Rumours spread and distort; NPCs lie and keep secrets. Fame is tracked by region. Typed questions are answered offline from what the NPC actually knows. | 3 | L | An NPC only knows about your crime if a chain of witnesses reached them |
| 9 | **Races, magic and combat 2.0** | 11 races; a magic profile for everyone (potential, capacity, control, affinity); spells defined as data, starting with ~12 disciplines and growing; training and academies; transformations; injuries by body location; weapon classes; the seven original relics; bosses with phases | 3, 4 | XL | Characters' magic visibly differs; training measurably improves it |
| 10 | **Economy, jobs, crafting, housing** | Supply and demand by region, banks, businesses with employees, crafting with quality, cooking and fishing minigames, buying/renting/building homes with working furniture | 3, 6 | XL | Buy, furnish and live in a home; prices differ between towns; businesses rise and fail without the player |
| 11 | **Law, prisons, politics** | Investigations and evidence, prison life and escapes, kingdoms and rulers, wars, guilds, independent adventuring parties | 6, 8 | XL | Prisoners persist; a party completes an expedition without you; a war starts and ends with no player involved |
| 12 | **Emergent stories** | Event engine, quests generated from real circumstances, books with readable text, libraries, festivals, rare encounters | 6–11 | L | Stories happen that no one scripted; two seeds produce clearly different world chronicles |
| 13 | **SIN advanced** | History editor, fate editor, timeline viewer, rewind, alternate realities, legend creator, custom content creator | 5, 6, 7, 12 | L | Rewind restores the world; an alternate reality saves separately |
| 14 | **Release quality** | Audio and controllers tested on real hardware, accessibility, profiling at scale, optional code signing, macOS and Linux builds | all | L | — |

### Dependencies

```mermaid
graph LR
  M1[1 Visual prototype] --> M2[2 Visual foundation]
  M2 --> M3[3 World-scale foundations]
  M2 --> M4[4 Body and interactions]
  M3 --> M4
  M3 --> M5[5 SIN core]
  M4 --> M5
  M3 --> M6[6 Continent]
  M3 --> M8[8 Knowledge and dialogue]
  M6 --> M7[7 Life simulation]
  M3 --> M9[9 Races, magic, combat]
  M4 --> M9
  M6 --> M10[10 Economy and housing]
  M6 --> M11[11 Law and politics]
  M8 --> M11
  M10 --> M12[12 Emergent stories]
  M11 --> M12
  M5 --> M13[13 SIN advanced]
  M7 --> M13
  M12 --> M13
```

---

## 8. The first visual prototype

A small test area, **Brookhollow**, about 48×36 tiles, built entirely with the new renderer and art and reachable from a "Visual prototype" entry on the title screen. The current game stays playable alongside it until milestone 2 replaces it.

- **Terrain:**
  - a lower meadow and a raised upper terrace with a cliff, a stone stairway and a ramp;
  - a stream crossing under a wooden bridge;
  - a pond with an animated shoreline;
  - a dirt road with autotiled edges;
  - tall grass and flower beds that sway in the wind;
  - fences, a signpost and street lamps.
- **Buildings:** a cottage, an inn and a shop, each with a big DS-style roof and a different wall and roof material, plus the inn's furnished interior with a fade transition through the door.
- **Trees and props:** clustered round-canopy trees, a pine stand, bushes, rocks, barrels and crates.
- **Characters:**
  - the player with the new layered chibi sprite: walk, run, idle blink, carry pose, and a sword and helmet to show equipment on the sprite;
  - three villagers walking real routes using the existing navigation.
- **Atmosphere:** the day/night tint, the light buffer for lamps and windows at night, and a rain toggle.
- **UI sample:** the Terraria-style hotbar and a compact HUD with a gold coin icon.
- **Comparisons:** a key toggles the DS lens on and off, and another switches between the old and new renderers for side-by-side screenshots.

**How it's checked:**
- screenshots at day, dusk, night and in rain, compared against your four reference images;
- the visual checklist from the spec: proportions, tile edges, depth sorting, lighting, readability;
- the frame-time benchmark.

You'll get the screenshots and the exe to judge for yourself. Production continues only once you're happy with it.

---

## 9. Technical risks

| Risk | Impact | Mitigation |
|---|---|---|
| The specification is many games' worth of features | Endless half-built systems | Milestone gates; a playable build at every step; FEATURE_CHECKLIST marks partial work honestly |
| Art drawn in code can look like programmer art | Fails the visual goal | Hand-placed pixel maps and strict palettes for key tiles and sprites; side-by-side reviews against references; your sign-off at milestone 1 |
| Thousands of persistent NPCs | Slowdown, huge saves | Simulation levels of detail, a person registry, chunked saves that store only changes, archiving of unimportant events, scale tests in CI |
| CPU-only rendering | Frame drops in dense scenes | DS resolution is cheap; profile every milestone; OpenGL fallback (§2) |
| Long-running worlds | Saves grow or become corrupt | Versioned saves with migrations, atomic writes, backups, snapshots, save/load tests after simulated years |
| Natural-language dialogue offline | Answers that feel limited | Answers built only from the NPC's real knowledge; dialogue options always available; an optional language-model hook later, never required |
| Unsigned exe | SmartScreen and browser warnings | Documented; a code-signing certificate costs money and is your decision |
| Untested hardware paths | Silent audio or a dead controller on real PCs | Self-test logs; you try them on your PC at milestone 1 |
| macOS and Linux | No platform layer yet (Windows only) | Planned for milestone 14 |
| Originality | Infringement risk | Style references only; every asset, name and line of lore is original; ASSET_REGISTER records it all |

---

## 10. Next tasks (after approval)

1. Tile-height world model and oblique renderer at 320×180, with a separate 640×360 UI layer.
2. Autotile system and the Brookhollow tileset (grass, path, cliffs, water, bridge).
3. Layered chibi character sprites (body, head, hair, clothes, helmet, sword, carry pose).
4. DS-style buildings and the inn interior.
5. Hotbar and HUD sample; DS lens; old/new toggle.
6. Screenshots, benchmark and a prototype build at the download link.

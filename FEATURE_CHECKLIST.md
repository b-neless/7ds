# Feature checklist

Status key: **Done** = implemented and exercised by tests or screenshots · **Partial** = works but smaller than the brief · **Not started** · **Changed** = deliberately different from the brief (reason given).

## Delivery and platform
| Feature | Status | Notes |
|---|---|---|
| Single standalone Windows `.exe`, no installer/runtime/zip | Done | Pure Go, no cgo; all art/audio generated at startup (~4 MB) |
| Offline single-player | Done | No network code at all |
| Native window, integer pixel scaling, letterboxing | Done | Win32 + GDI `StretchDIBits` |
| Windowed / borderless fullscreen, F11 / Alt+Enter | Done | |
| VSync (DWM) and frame cap 30/60/120/144/unlimited | Done | |
| Keyboard + mouse, full rebinding | Done | Bindings saved in `settings.json` |
| XInput controller | Partial | Mapped and loaded on CI; **not tested with a physical controller** |
| Audio (waveOut) | Partial | Fails gracefully with no device (CI); **not yet heard on real hardware** |
| Application icon | Done | Painted by the game's icon painter; embedded as a Windows resource (`tools/mkrsrc` → `.syso`) and set on the window |
| GitHub Actions build + Windows self-test + release on tag | Done | |
| Code signing | Not started | Unsigned: SmartScreen will warn |
| Godot engine | Changed | Godot could not be installed in the build environment; a custom Go engine gives the same single-exe result and headless testability |

## World and presentation
| Feature | Status | Notes |
|---|---|---|
| Elevated 3/4 top-down camera, smooth follow, look-ahead, zoom, shake | Done | 1×/2× zoom |
| 3/4 buildings with walls, roofs, unique styles per building | Done | 13 buildings, all different |
| Roof fade when entering; walk behind buildings/trees; see-through canopies | Done | |
| Interiors seamless with exteriors | Done | Same map; roof cutaway |
| Multiple floors | Partial | Tavern upper floor (stairs portal) |
| Underground level | Partial | One procedurally carved mine level |
| Elevation (plateau, cliffs, stairs) | Partial | One plateau; visual cliffs, no multi-height rendering |
| Rivers, bridges, sand banks, animated water | Done | |
| Organic terrain borders, cobbles, planks, farmland | Done | Baked per pixel with noise |
| Day/night, dynamic lighting, lamps, windows glow, fires | Done | |
| Weather: clear, cloudy, rain, storm with lightning, fog | Done | |
| Sun-angle tree shadows, blob shadows | Done | |
| Particles: smoke, embers, leaves, fireflies, birds, splashes, sparks | Done | |
| Seasons, snow | Not started | |
| Environmental destruction | Partial | Trees felled, rocks mined, grass burnt, water frozen; no building destruction |
| Biomes | Partial | ~7 (meadow, forest, pine forest, river, farmland, plateau, mine) of the 25 targeted |
| Additional regions/kingdoms | Not started | The east road is a dead end for now |

## Characters
| Feature | Status | Notes |
|---|---|---|
| Procedural character sprites (face, eyes, hair, beard, outfit, hats, race features) | Done | 4 directions, ~28 animations |
| Distinct silhouettes per character | Done | Builds, heights, Stoneborn are visibly larger |
| 8-direction sprites | Changed | 8-direction movement with 4-direction sprites (DS-style) |
| Animated portraits for dialogue | Done | Talking mouth + moods |
| Character creation: name, race, body, height, skin, hair, eyes, beard, outfit, colours, headwear, marking, cloak, background, magic | Done | |
| 5 playable races with distinct mechanics | Partial | Sylph glide over water, Stoneborn size/strength/mining, Duskborn night regen, Lumen light/heal, Human growth; no flight/transformations |

## Living NPC simulation (see NPC_SIMULATION.md)
| Feature | Status |
|---|---|
| Identity, home, bed, workplace, family/friends/rivals, personality, likes/dislikes, wealth, inventory | Done |
| Needs (hunger, energy, social, fun, comfort) and emotions | Done |
| Schedules by occupation, rest days, night shifts | Done |
| Utility-based activity choice + step plans + reconsideration | Done |
| Smart objects with reservable spots (beds, chairs, counters, anvils, ovens…) | Done |
| Visible work loops for 13 occupations with real production | Done |
| Tavern table service, shop counters with waiting customers | Done |
| NPC–NPC conversations, greetings, gossip spreading knowledge | Done |
| Memories with severity and decay; opinions | Done |
| Perception with line of sight; information travels by witnesses and voice | Done |
| Reactions: rain shelter, wolves, fire, crime, magic, bells, festivals | Done |
| Simulation tiers (near/regional/other maps) | Done |
| Blocked-path recovery | Done |
| NPC-initiated approaches to the player | Partial | Greetings and quest markers; they don't walk up to you yet |
| Romance | Not started |

## Player systems
| Feature | Status | Notes |
|---|---|---|
| Contextual interaction wheel (~16 options) | Done | Talk, day, rumours, trade, give, compliment, apologise, threaten, spar, lessons, directions, rent, quests… |
| Real-time melee: combos, heavy, dodge, block/parry, hitstop, knockback | Done | |
| 8 weapon types | Partial | Sword, greatsword, dagger, axe, pickaxe, hammer, spear, staff, fists |
| Innate magic: 6 affinities × 2 spells with environment effects and mastery | Done | |
| Valor (Arcana+Vigor+Resolve), base/equipped/temporary, Insight readings with suppression | Done | |
| Diminishing returns vs weak enemies | Done | |
| Warden ranks | Partial | Rank 1 via the prologue; higher ranks defined but no exams yet |
| Crime: theft, trespass, assault, vandalism; 5 notoriety levels; fines, jail, resisting, knights | Done | |
| Sparring duels | Done | |
| Inventory with categories, hotbar, equipment comparison | Done | Item count is ~39, not 1000 |
| Shops with dynamic prices, relationship discounts, refusal | Done | |
| Mining, logging, fishing, harvesting | Done | |
| Crafting stations / recipes | Not started | NPCs produce goods; the player can't craft yet |
| Building / settlements | Not started | |
| Companions / party | Not started | |
| Mounts, swimming, climbing, gliding | Partial | Sylph water-glide only |

## Content and story
| Feature | Status | Notes |
|---|---|---|
| Prologue questline (7 stages + boss) | Done | |
| Emergent personal requests (7 kinds) with expiry and broken-promise memory | Done | |
| Chapters I–XII | Not started | |
| Bosses | Partial | 1 (Hollow Alpha) |
| Enemy types | Partial | Grey wolf, Hollow wolf, Hollow Alpha, Kingsbridge knight |
| Journal (quests, people, codex, chronicle), world map with fog of war, minimap | Done | |
| Achievements | Not started | |
| Multiplayer | Not started | Not advertised |

## Saving and settings
| Feature | Status |
|---|---|
| 3 slots, versioned JSON, atomic write, `.bak` recovery | Done |
| Persists NPC positions, needs, memories, relationships, knowledge, inventories, stocks, terrain changes, quests, crime | Done |
| Off-screen time | Changed: time does not pass while the game is closed (bounded, deterministic, explained in-game docs) |
| Settings: display, scale, VSync, frame cap, 4 volume sliders, shake, reduce flashing, name tags, text speed, day length, fire spread, FPS counter | Done |
| Colour-blind indicators, subtitles options, NPC density | Not started |

## Everwoven specification coverage

How the current build measures against the full Everwoven specification (*The Living Realms*, SIN, master requirements and the Diamond/Pearl visual lock). "M#" is the milestone in [DEVELOPMENT_ROADMAP.md](DEVELOPMENT_ROADMAP.md) that delivers or extends it.

| Area | Status | Where it lands |
|---|---|---|
| One-click Windows exe from GitHub (no installer, zip or runtime) | Done | Release link in README; built and self-tested by CI |
| Diamond/Pearl presentation (16 px tiles, chibi sprites, elevation, DS camera) | Not started (current look is the old 32 px style) | M1 prototype, M2 rollout |
| Layered sprites with visible armour, cloaks and injuries | Partial (held items and hats only) | M2, M4 |
| Terraria-style hotbar, HUD with gold coin | Partial (5-slot hotbar, gold shown) | M2 |
| Carrying objects, downed state, gripping and carrying characters, restraints | Not started | M4 |
| Survival needs: hunger, thirst, fatigue, hygiene, temperature | Partial (player stamina/health; NPCs have hunger/energy) | M4 |
| Persistent NPC identity, memory, relationships, schedules | Done at village scale | M3 extends to a continent |
| Simulation levels of detail (4 levels) | Partial (3 tiers inside one village) | M3 |
| Chunked world streaming, very large world | Not started | M3, M6 |
| Calendar: months, seasons, years | Not started | M3 |
| Data-driven content and mod folder | Not started | M3 |
| Continent, kingdoms, 25 biomes, generated settlements | Not started (one village, ~7 local biomes) | M6, then M11 |
| World history generation and chronicle | Partial (event log and chronicle of play only) | M6, M12 |
| World map with fog of war, markers, notes | Partial (fog of war; no markers or notes) | M6 |
| Travel: horses, carts, boats, swimming, climbing, flight | Partial (Sylph water-glide only) | M6, M9 |
| Families, genetics, childhood, ageing, death, inheritance, descendants | Not started | M7 |
| Romance and marriage (adults only) | Not started | M7 |
| NPC knowledge with sources, rumour distortion, lies and secrets | Partial (witness and gossip spreading; no lies or distortion) | M8 |
| Typed natural-language conversation (offline) | Not started | M8 |
| Regional fame and rankings | Not started | M8 |
| 11 races with lifespans and racial powers | Partial (5 races) | M9 |
| Magic profiles and 40 disciplines, training, schools, transformations | Partial (6 affinities × 2 spells) | M9 |
| Injuries by body location, missing limbs, prosthetics | Not started | M4, M9 |
| Seven original relics | Not started | M9 |
| Banks, regional prices, businesses, hundreds of jobs | Partial (13 working occupations, shop prices) | M10 |
| Crafting with quality, cooking/fishing minigames | Not started | M10 |
| Housing, building and functional furniture | Partial (NPCs use furniture; player can't build) | M10 |
| Crime, witnesses, wanted levels | Done at village scale | M11 adds evidence and investigations |
| Prisons with prison life and escapes | Partial (a cell and sentences) | M11 |
| Kingdoms, politics, wars, guilds, adventuring parties | Not started | M11 |
| Event engine, generated quests, books, libraries | Partial (7 emergent request types) | M12 |
| SIN: activation, console, editors, god mode, spawning | Not started | M5 |
| SIN: history and fate editors, rewind, alternate realities | Not started | M13 |
| Accessibility (text size, colour-blind, subtitles) | Partial (shake, flashing, rebinding, volumes) | M14 |
| macOS and Linux builds | Not started | M14 |

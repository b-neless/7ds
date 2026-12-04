# Technical architecture

## Why a custom Go engine instead of Godot

The brief preferred Godot 4 "or another proven native game engine". Godot and its export templates could not be installed in the build environment (no network for installs). Go was available and gives the delivery the brief asks for:

- **One self-contained Windows `.exe`.** `GOOS=windows go build` cross-compiles without cgo or a C toolchain. The Win32 API is called directly through Go's `syscall` package.
- **No assets on disk.** All pixel art, tiles, buildings, icons, sounds and music are generated at startup from code, so nothing needs embedding or extracting.
- **Headless testability.** The same game code runs without a window on Linux, so the simulation is covered by automated tests and screenshots.

The trade-off is a smaller feature set than a full engine (no editor, no GPU shaders). Rendering is a software rasteriser at 640×360, which is natural for pixel art and keeps frame cost around 5 ms.

## Packages

```
engine/   Image (ARGB framebuffer + drawing), font, input actions, RNG/noise, audio mixer, synth + sequencer, PNG
game/     everything game-specific (see below)
cmd/legends/
  main_windows.go   Win32 window, GDI blit, input, XInput, waveOut, fullscreen, icon, crash log, --selftest
  main_other.go     headless runner: scripted scenarios → PNG screenshots
```

### `game/` files
| Area | Files |
|---|---|
| World model | `world.go` (tiles, maps, buildings, smart objects, spots, portals, world clock), `worldgen.go` (village layout, furnishing, wilderness, mine) |
| Art | `art_char.go`, `art_props.go`, `art_building.go`, `art_ground.go`, `art_util.go`, `items.go` (icons) |
| Actors and movement | `actor.go`, `path.go` |
| NPC AI | `npc.go`, `npc_roster.go`, `npc_brain.go`, `npc_plans.go`, `npc_work.go`, `npc_leisure.go`, `npc_social.go` |
| Systems | `crime.go`, `economy.go`, `combat.go`, `magic.go`, `quest.go`, `fx.go` (weather, particles, fire, stimuli) |
| Player and UI | `player.go`, `talk.go`, `ui.go`, `hud.go`, `render.go`, `sound.go` |
| Persistence | `save.go`, `settings.go` |
| Shell | `game.go` (state machine, update and draw), `script.go` (headless scenarios) |

## Frame loop

- The platform pumps Win32 messages, maps raw keys, mouse and XInput to abstract actions through the rebindable settings, then runs fixed 60 Hz `Game.Update()` ticks (accumulator, at most 5 per frame).
- `Game.Draw(framebuffer)` runs once per frame, and the framebuffer is blitted with `StretchDIBits` at the largest integer scale with letterboxing.
- Pacing uses `DwmFlush` for VSync, or a sleep-based frame cap.

`Game.Update` → UI → player input/combat → `World.Step(dt)`.

`World.Step` does the following each tick:
- clock and daily rollover;
- weather;
- passive player stats;
- NPCs (by tier) and monsters;
- projectiles, fires and particles;
- crime;
- world rhythm: respawns, festival, door locks, caravan, wolves, ambient particles;
- object animations, floaters and toasts.

**Hitstop** freezes `World.Step` for a few frames on impact.

**Time skips** (sleep, jail, recovery) run `World.Step` up to 240× per frame behind a black screen with a spinning clock. The world is genuinely simulated through the skipped hours, never teleported.

## Rendering pipeline (`render.go`)

1. Copy the visible rectangle of the map's pre-baked ground image. Terrain is painted once per pixel with noise-perturbed natural borders. Local re-bakes happen when terrain changes (fire, ice).
2. Animate water pixels with interfering sine waves.
3. Draw ground fires.
4. Draw shadows into a mask: sun-angle sheared silhouettes of trees, lamps, wells and stalls, plus blob shadows under actors. Then darken the masked pixels.
5. Draw flat props (rugs, flower beds).
6. Y-sort every drawable and draw it: props, furniture, beds with their blanket overlays, building exteriors (fading out when you're inside), interior back walls, and actors.
   - Actors and furniture inside a building are hidden unless you're in it.
   - Tree canopies go translucent when you stand behind them.
   - An occluded player gets a silhouette.
7. Draw particles and projectiles.
8. Weather overlays: rain streaks and splashes, fog.
9. Lighting:
   - a quarter-resolution RGB light buffer (time-of-day ambient × weather × indoor dimming, plus point lights from lamps, candles, hearths, windows, fires, spells, embers and the player's torch);
   - bilinearly upsampled and multiplied into the scene.
10. Lightning flash, scale to screen (zoom), then world-anchored UI: speech bubbles, damage numbers, name tags, Insight readings, quest markers.
11. HUD and UI panels.

## Simulation

See [NPC_SIMULATION.md](NPC_SIMULATION.md). Key structures:
- `Actor` (shared by player, NPC and monster), with an optional `NPC`, `Monster` and `PlayerData`;
- `Activity` → `[]*Step`;
- `Object.Spots` with reservations;
- `Event` (knowledge);
- `Stimulus` (perception);
- `Building.Stock`, `StockTarget`, `Waiting` and `Orders`.

## Saving (`save.go`)

- Saves are versioned JSON. The world is regenerated deterministically from its seed (identical object and actor IDs), then the saved state is applied: tiles, objects, buildings, villagers, player, events, quests and crime.
- Writes are atomic: temp file → fsync → rename. The previous save is kept as `.bak`, and a corrupted file falls back to the backup automatically (covered by a test).
- Time does not pass while the game is closed.

## Audio (`engine/audio.go`, `game/sound.go`)

- 44.1 kHz stereo mixer: one-shot voices with pan and pitch, cross-fading ambient loops (rain, wind, tavern crowd, fire) and a music sequencer.
- Sequencer instruments: Karplus-Strong pluck, flute, triangle bass, pulse lead, pad, kick, hat and snare.
- Six original tracks are written as note patterns. Sound effects are synthesised at startup.
- Positional attenuation, muffling between inside and outside, and random pitch variation.
- The Windows output uses `waveOut` with 4 × 1024-frame buffers fed from a goroutine.

## Performance

`TestFrameBudget` (busy tavern at night, storm in the square) runs update + render in about **4.6–4.8 ms per frame** on the single-core cloud CI machine, against a 16.7 ms budget at 60 FPS. The Windows blit adds GDI scaling cost on top.

Optimisations: baked ground, a quarter-resolution light buffer with row-interpolated sampling, fog at block resolution, tiered NPC updates and per-actor reservation lists.

## Application icon

`go run ./tools/mkrsrc` paints the icon with `game.PaintAppIcon` (16, 32, 64 and 256 px) and writes a COFF object, `cmd/legends/rsrc_windows_amd64.syso`. It contains `RT_ICON` and `RT_GROUP_ICON` resources with `ADDR32NB` relocations. The Go linker embeds it automatically into Windows builds.

## Build and CI

`.github/workflows/build.yml` has two jobs.

- **Ubuntu:** vet, then `go test ./...` (acceptance tests), then a headless screenshot tour (artifact).
- **Windows:**
  1. Build `Legends_of_Hearthmoor.exe` (`-H windowsgui -s -w -trimpath`).
  2. Run `--selftest`. It opens a real window, initialises audio and XInput, plays the opening through the scripted smoke scenario with live presentation, saves and loads, and writes `selftest.txt` and screenshots.
  3. Upload the exe. On `v*` tags, attach it to the release.

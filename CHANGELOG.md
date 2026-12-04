# Changelog

## 0.2.0-pre — Everwoven

- The game is now called **Everwoven**: window, title screen, credits, exe (`Everwoven.exe`) and save folder (`%APPDATA%\Everwoven`, with old saves copied over automatically).
- One-click download: every tested push to `main` publishes the exe as a GitHub release; the README links straight to it.
- New development plan for the Everwoven specification (DEVELOPMENT_ROADMAP.md) and a specification coverage table (FEATURE_CHECKLIST.md).

## 0.1.0 — first playable slice

- Custom Go engine: software renderer, pixel font, audio synth and sequencer, input actions.
- Win32 platform layer: window, integer scaling, borderless fullscreen, VSync and frame cap, keyboard, mouse, XInput, waveOut, crash log, self-test.
- Procedural art for characters (4 directions, ~28 animations), buildings, terrain, props, items and icon.
- The world of Thistledown: 13 buildings with furnished interiors, tavern upper floor, the mine, seeded wilderness.
- Living NPC simulation for 18 villagers: schedules, needs, emotions, utility AI, smart objects with reservations, 13 occupations with real production, tavern service, shops, conversations, gossip, memories, perception, alarms, rain shelter, festivals, caravans.
- Player: character creation, interaction wheel, gifts, trade, rent, lessons, sparring, inventory, hotbar, journal, map.
- Combat (combos, heavy, dodge, block/parry, hitstop) and 12 spells with environmental effects. Valor progression with diminishing returns. Insight.
- Crime with witnesses and 5 notoriety levels: fines, jail, knights.
- Prologue questline with the Hollow Alpha boss; 7 kinds of emergent requests.
- Saves: 3 slots, atomic, versioned, backup recovery. Settings and rebinding.
- Application icon embedded in the exe (generated `.syso` resource).
- Acceptance test suite and GitHub Actions CI (Linux tests and Windows self-test).

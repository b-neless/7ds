# Development roadmap

A playable build is kept at every milestone: CI builds `Legends_of_Hearthmoor.exe` on every push.

| # | Milestone | Status | Delivered / remaining |
|---|---|---|---|
| 1 | Native foundation | **Done** | Go engine, Win32 window, input, controller, audio, camera, collision, saves, settings, Windows exe + CI self-test |
| 2 | Visual identity | **Done** (v1) | Procedural characters, buildings, terrain, props; interiors with roof fade; lighting, weather, shadows. *Next:* exe file icon, more building variety, multi-height rendering |
| 3 | Living-world vertical slice | **Done** (v1) | Thistledown + tavern upstairs + mine; 18 villagers with routines, needs, memory, gossip, smart objects, economy, crime. *Next:* villagers who approach the player, more authored pair scenes, more random encounters |
| 4 | Sandbox foundation | **Partial** | Mining, logging, fishing, harvesting. *Missing:* crafting stations and recipes, building, storage UI beyond chests, more underground levels |
| 5 | Combat and magic | **Partial** | Melee, dodge, parry, 9 weapon styles, 12 spells, Valor, Insight, wolves, Alpha boss. *Missing:* more enemy families, ranged weapons, spell trees and combinations |
| 6 | Legendary characters / races | **Partial** | 5 races with mechanics. *Missing:* companions, transformations, legendary weapons |
| 7 | World expansion | Not started | Kingsbridge road, more villages, forests, dungeons |
| 8 | Story campaign | **Partial** | Prologue (7 stages + boss). *Missing:* Chapter I onward, cinematics |
| 9 | Advanced progression | Not started | Higher Warden ranks with exams, awakenings, endgame realms |
| 10 | Living-world expansion | **Partial** | Crime, trade, wolf raids, caravans, festival. *Next:* settlements, faction conflict, more events |
| 11 | Content and endgame | Not started | Items, recipes, bosses, achievements, New Game+ |
| 12 | Polish and release | Ongoing | Audio on real hardware, controller testing, code signing, accessibility (colour-blind indicators, subtitles) |

## Next tasks (in order)

1. Crafting: workbench, smithing and cooking recipes using the existing material items and stations.
2. Player housing: buy the Vacant Cottage, furnish it, and attract a resident (uses existing smart objects and schedules).
3. Companion (a Warden recruit) with follow, tavern seating and regroup behaviour.
4. Embed a Windows resource (`.syso`) so the exe shows its icon in Explorer.
5. Warden rank exams (sparring Tobin, then Kael, then Rhea).
6. Chapter I: the road to Kingsbridge.

# Test report — v0.1.0

Environment:
- **Automated tests** run on Linux (headless), on the same game code that ships in the exe.
- **Windows self-test** runs on a clean GitHub-hosted `windows-latest` runner, with no audio device and a 1024×768 desktop.
- **Visual checks** come from headless screenshots of scripted scenarios (`go run ./cmd/everwoven -script tour|ui`).

## Living-world acceptance tests (`game/sim_test.go`)

| # | Brief requirement | Test | Result |
|---|---|---|---|
| 1 | Follow a blacksmith through a full day | `TestBlacksmithDay`: Bram sleeps in his own bed, works the anvil with a hammer, eats, spends work hours inside the forge, goes home; forge stock increases | **Passed** |
| 2 | NPCs interact without the player | `TestSocialAndReservations`: ≥15 conversations across ≥8 pairs in one day with the player upstairs (20 conversations, 14 pairs) | **Passed** |
| 3 | Seats and workstations reserved correctly | Same test checks every 20 ticks that no two actors share a seat and every seated actor holds the reservation | **Passed** |
| 4 | Rain causes shelter-seeking | `TestRainShelter`: forced rain at 15:30; after 75 min at most ⅓ of non-rainproof villagers remain outdoors | **Passed** |
| 5 | Merchants open and close | `TestShopsOpenAndClose`: Oswin minds the store for most of 9:30–11:30; nobody minds it at 21:00; store and bakery closed at night | **Passed** |
| 6 | Memories persist after restart | `TestMemoryPersistsAcrossSave`: a gift memory and exact affinity survive save → load; a corrupted save recovers from `.bak` | **Passed** |
| 7 | Witnesses report crimes; guards respond | `TestWitnessReportsTheft`: the shopkeeper sees the theft, remembers it and dislikes you; within 4 game hours a Warden knows and notoriety ≥ 1 | **Passed** |
| 8 | Schedules adapt to unexpected events | `TestWolvesCausePanicAndResponse`: a wolf in the square makes villagers flee and shout, the alarm relays, a Warden comes and fights | **Passed** |
| 9 | Companions use tavern furniture and regroup | — | **Not applicable yet** (no companions). Villagers using tavern furniture is verified visually (patrons seated and served). |
| 10 | Time-of-day character change | `TestNightShift` (substitute: the night-shift Warden sleeps by day and patrols by night) | **Passed** |
| 11 | Characters keep identities and valid locations | `TestWorldRunsAndStaysValid`: over 2 days nobody ends up stuck inside walls or furniture | **Passed** |
| 12 | World keeps going while the player stands still | Same test, with the player idle in their room: ≥12 villagers walk >40 tiles | **Passed** |
| 13 | Player-built settlements get residents | — | **Not implemented** |
| 14 | NPCs recover from blocked routes | `TestBlockedNavigationRecovery`: a wall dropped across the road mid-walk; the NPC reroutes and arrives | **Passed** |
| 15 | Distant simulation consistent | Covered by test 11 (villagers on other maps run tier-3 updates and are valid on arrival) | **Passed** |

## Gameplay tests

| Area | Evidence | Result |
|---|---|---|
| Character creation | Screenshot `01_create`; headless smoke creates a hero on Windows | **Passed** |
| Movement, collision, portals | Screenshots (taproom, square, mine); `TestWorldRunsAndStaysValid` | **Passed** |
| Combat (melee, kill, progression) | `TestCombatKillsWolf` | **Passed** |
| Magic changes the world | `TestMagicTouchesTheWorld`: fire spreads and leaves scorched earth; frost turns water into walkable ice | **Passed** |
| Enemy AI (circle, telegraph, lunge) | Screenshot `16_combat`; the player was knocked out by 3 wolves when idle | **Passed (visual)** |
| Crime → arrest → fine/jail | `TestArrestFlow`: a reported theft gives notoriety ≥2; a pursuing Warden catches you; paying clears it; being unable to pay sends you to the cells | **Passed** (logic; the dialog UI is checked visually only) |
| Prologue quest and boss | `TestPrologueChain`: all 7 stages, from letter, training, Hollow wolf shard, Mira and the mine boss to Iron Warden | **Passed** (logic; balance not yet play-tested by hand) |
| Inventory, shop, journal, map, pause, settings | Screenshots `10`–`19` | **Passed (visual)** |
| Save/load + recovery | Test 6; Windows self-test reports `save/load: ok` | **Passed** |
| Performance | `TestFrameBudget`: 4.6–4.8 ms per frame (update + render) on a single cloud core | **Passed** |

## Windows self-test (GitHub Actions, clean `windows-latest`)

```
window: 640x360 client
audio: unavailable (waveOutOpen failed (2)) — game continues silently
xinput: loaded
screenshot: …\selftest_00_title.png … selftest_04_square_morning.png
save/load: ok
frames: 245 in 3.1s
exit code: 0
```

| Item | Result |
|---|---|
| Standalone exe launches with nothing installed | **Passed** |
| Native window creation, rendering, message loop | **Passed** |
| No audio device → graceful silent fallback | **Passed** |
| XInput DLL loads | **Passed** |
| Save/load on Windows paths (`%APPDATA%`) | **Passed** |

## Not yet tested — please report

- **Audio output on real sound hardware** (the CI machine has none).
- **A physical controller.**
- Fullscreen toggle, 1440p/4K scaling and multi-monitor setups.
- Long play sessions (memory growth over many in-game weeks).
- Frame rate on an actual mid-range Windows PC.
- Hand-played balance of the prologue and the Hollow Alpha fight.
- The arrest dialog and the 'resist' option in the real UI.

## Known issues

- The exe is unsigned, so SmartScreen warns on first launch.
- Fog is drawn in 6-pixel blocks, which can look slightly blocky.

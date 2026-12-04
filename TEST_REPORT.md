# Test report — v0.3.0-pre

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
| 9 | Companions use tavern furniture and regroup | `TestCompanionsFollowSitRegroupAndFight`: a friend agrees to come (a stranger doesn't), sits near you in the Kettle when you sit, catches up when you go upstairs, fights a wolf beside you, persists through a save, goes home when asked | **Passed** |
| 10 | Time-of-day character change | `TestNightShift` (substitute: the night-shift Warden sleeps by day and patrols by night) | **Passed** |
| 11 | Characters keep identities and valid locations | `TestWorldRunsAndStaysValid`: over 2 days nobody ends up stuck inside walls or furniture | **Passed** |
| 12 | World keeps going while the player stands still | Same test, with the player idle in their room: ≥12 villagers walk >40 tiles | **Passed** |
| 13 | Player-built settlements get residents | — | **Not implemented** (you can own and furnish a house, not found a settlement) |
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

## Everwoven systems (`game/everwoven_test.go`, `game/sin_test.go`)

| Requirement | Test | Result |
|---|---|---|
| Survival needs fall over time and food, drink and the well restore them | `TestNeedsFallAndAreRestored` | **Passed** |
| Equipment changes the sprite and the defence | `TestEquipmentChangesSpriteAndDefence` | **Passed** |
| Grip, carry and throw props | `TestCarryAndThrowProps` | **Passed** |
| Grip a person, restrain, hand in to the Wardens, prisoner persists in a save | `TestGripCarryHandInAndPrisonPersists` | **Passed** |
| The world lives without the player: 12 years of courtship, marriage, births, deaths; two seeds, two histories | `TestWorldLivesWithoutThePlayer` | **Passed** |
| Families persist across saves | `TestFamiliesPersistAcrossSave` | **Passed** |
| Every person has a different magic profile | `TestMagicProfilesDiffer` | **Passed** |
| Deep, different history per world; ruins tell theirs; books teach it | `TestWorldHasADeepAndDifferentHistory` | **Passed** |
| Finding a relic is recorded | `TestFindingARelicIsRecorded` | **Passed** |
| Crafting: stations, materials, timing, masterwork, skill, persistence | `TestCraftingAtStations` | **Passed** |
| Typed conversation answers from real knowledge (whereabouts, family, heard news, deaths, insults, hostility, no romance with children, scholars teach history, gibberish admitted) | `TestTypedConversationIsGrounded` | **Passed** |
| Character sheet equips and unequips real gear | `TestCharacterSheetEquips` | **Passed** |
| The realm lives: wars, rulers, parties over six years; news arrives later, never the same day; villagers only know delivered news; realm survives saves | `TestRealmLivesAndNewsTravels` | **Passed** |
| Illness: the sick take to bed, medicine helps and is remembered, it survives saves, the player can catch it, fever comes from a plague town | `TestIllnessSpreadsAndIsTreated` | **Passed** |
| Romance: no children, refusals, courtship, ring and proposal, Restday wedding, shared home and bed, a child, persistence, separation | `TestPlayerRomanceAndFamily` | **Passed** |
| Wounds land on every body part; a helm protects the head; bleeding and bandages; arm wounds weaken; iron arm; healing | `TestWoundsByBodyPart` | **Passed** |
| The scholar writes seasonal chronicles of only what she knows; they persist | `TestScholarWritesChronicles` | **Passed** |
| Relics lie where history put them: river (ice or a dive), grave (dig, a crime), shards (reforge), the last monk (trust and knowledge), abroad (a party, then the caravan) | `TestRelicsCanBeFoundWhereHistoryPutThem` | **Passed** |
| Anyone can swim, slowly; it tires; an empty breath is dangerous; no swimming while carrying | `TestSwimming` | **Passed** |
| Saves from builds with different internal IDs load with relationships intact | `TestLoadSurvivesShiftedIDs` | **Passed** |
| A home of your own: buy, craft and place furniture, sleep in your bed, rearrange and pack up, persist | `TestHomeOfYourOwn` | **Passed** |
| Horses: buy, ride (about 1.85x walking), get down at doors, whistle, persist | `TestHorses` | **Passed** |
| Rumours: sources recorded and told on request; retellings grow and misattribute; culprits never confess; opinion follows belief | `TestRumoursDistortAndHaveSources` | **Passed** |
| Warden promotion: lose the Captain's exam, nothing; win it, promoted and the Wardens hear | `TestWardenPromotionExam` | **Passed** |
| The vaults: generated under the ruin, linked by stairs, restocked with beasts and a guardian; dig sites need a pick, give one find each and stay dug after saves; the Archive takes finds and teaches their history | `TestBarrowsDigAndDonate` | **Passed** |
| Map pins: placed, written on without the typing leaking into the game, one followed at a time, removed, limited, kept in saves | `TestMapMarkers` | **Passed** |
| Population setting: Bustling draws settlers and stops when full; Quiet sends unattached newcomers to other towns, never the founders; neighbours say where they went; departures and the valley's founding size survive saves | `TestPopulationSetting` | **Passed** |
| Large text: reading surfaces double, lines fit the book, every spread of a book can be read to the end | `TestLargeText` | **Passed** |
| Guilds and parties: letters go by caravan and take days; admission rules; first dues; better prices for merchants; seasonal dues and ranks; struck off for unpaid dues; parties known only from delivered news; joining puts you on the roll; riding out pays a share; you're never listed among the dead of a fight you missed; membership survives saves | `TestGuildsAndParties` | **Passed** |
| Festivals: announced the day before; the square dressed and cleared; contests need the right entry, can be won or lost once a year, and the result is remembered; the footrace is timed between real checkpoints; an unentered contest still has a winner; Longnight gifts come once from each friend | `TestSeasonalFestivals` | **Passed** |
| Settings: every setting sits in exactly one section and has a description | `TestCaptionsAndSettings` | **Passed** |
| Banking: deposits survive a knockout and earn interest; trusted loans; unpaid debt goes to the Wardens | `TestBanking` | **Passed** |
| Sound captions appear for nearby sounds only when enabled and fade; the settings menu reaches survival difficulty, camera lens, captions, colour-blind markers, finishing the downed and SIN-per-launch | `TestCaptionsAndSettings` | **Passed** |
| Generations: the player dies; the grown child carries on with the family's house and savings and keeps their own friendships; the ancestor's grave persists; a newcomer can start over in the same world | `TestDeathAndSuccession` | **Passed** |
| Deeds recorded only once done; the family tab lists spouse and children | `TestDeedsAndFamilyTree` | **Passed** |
| Beginnings: traveller, orphan, noble and soldier start differently; only traveller and soldier begin the Wardens' story; anyone can ask to join later | `TestBeginnings` | **Passed** |
| Racial powers: each of the eleven works as described, with a cooldown | `TestRacialPowers` | **Passed** |
| Warmth: winter nights chill, a cloak helps, indoors warms; rare events (a dragon, falling stars) are chronicled and leave things to find | `TestWarmthAndRareEvents` | **Passed** |
| Prison: the cells offer choices; yard work halves the time; escaping frees you and makes you wanted | `TestPrisonChoicesAndEscape` | **Passed** |
| Eleven peoples paint and differ (size, health, armour, learning, Hollowing resistance, village wariness) | `TestElevenPeoples` | **Passed** |
| SIN commands change the real world and persist | `TestSinCommandsChangeTheRealWorld` | **Passed** |
| SIN undo/redo | `TestSinUndoAndRedo` | **Passed** |
| SIN hourly rewind and alternate realities | `TestSinRewindAndRealities` | **Passed** |
| SIN possession and the life viewer | `TestSinPossessionAndLifeViewer` | **Passed** |

Visual checks come from scripted screenshots of the 3D renderer (measured at about 2.5–4 ms per frame on the build machine at 320×180 internal, 2× upscaled): `-script vistas` (street, plaza and fountain, ledges and stairs, chapel, river crossing, farm, forest, cottages, night, winter, ruins), `-script tour` (tavern interior cutaway, night, rain, mine), `-script ui` (dialogue, inventory, journal, map, settings), `-script craft` (workbench, recipes, timing bar), `-script talk` (typed conversation, character sheet, iron arm), `-script realm` (realm map, chronicle, realm talk, bookshelf, an open book), `-script create` (new peoples), `-script sin`, `-script vistas`, `-script vaults` (the steps by the ruin, the vaults and their guardian), `-script guilds` (notice board, guilds and companies).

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
- Typing into the conversation window with a non-US keyboard layout.
- Hand-played pacing of the realm simulation over many in-game years.

## Known issues

- The exe is unsigned, so SmartScreen warns on first launch.
- Fog is drawn in 6-pixel blocks, which can look slightly blocky.

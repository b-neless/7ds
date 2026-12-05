# Changelog

## 0.3.0-pre — the living realm

Art study (new)
- ART_STUDY.md: measured comparison against genuine Diamond/Pearl captures (which references were and weren't available, character proportions, camera and tile projection, tall grass, water), the changes made and what is still different.
- Master character (Rowan) rebuilt to the measured proportions in all four facings with stand and step frames; egg-shaped heads, 2×3 eyes, a short body; walk frames follow distance travelled with a pixel of lift on each step. Every villager's head and body uses the same construction.
- Tall grass rebuilt as one leaf rosette per square in the measured greens; water and riverbanks matched to the route capture. `-ds` renders 256×192 comparison views; `cmd/artstudy` measures and compares sprites.

Art pipeline (new)
- Replace any art without rebuilding: PNGs (single sprites, or sheets with JSON manifests) in an `art` folder beside Everwoven.exe override the built-in art of the same slot at startup; the same files in `assets/art/` are compiled into the official build. Recoloured families (characters, trees, ground, walls, windows, doors, roofs) use exact key colours from `assets/palettes.json`; any other colour is kept as painted. Portraits (`portrait_<npc>`), item icons (`icon_<item>`), every prop and furniture kind or named object (`prop_<slot>`) and low-poly models (`model_<slot>.obj` + `.png`, Wavefront OBJ) are replaceable too.
- `Everwoven.exe --artkit DIR` writes the art kit: editable PNG sheets with manifests, every prop/icon/portrait slot, key palettes (.gpl, JSON, swatch), guides and ART_SPEC.md. Exporting and re-importing the sheets reproduces the game pixel for pixel (tested).
- Hand-authored pixel art now replaces code-drawn art where it exists. Sprites are drawn pixel by pixel in `assets/*.pxl` (grids of palette classes: skin, hair shade, cloth light, outline…), compiled into the exe and recoloured per character, the way handheld games palette-swap sprites. `tools/pxl.py` checks them, exports PNG sheets and imports PNGs painted with its preview palette, so a pixel artist can work in Aseprite, LibreSprite or Piskel.
- Authored so far: five heads (short, messy, long, bun, bald) in three facings; tunic, apron and dress bodies with a stand and two walk steps per facing (plate armour recolours the tunic); round, pine and birch trees (two variants each) with seasonal recolouring and a wind frame; a hedge; ground tiles (grass, path, paving, wood and stone floors); wall materials (plaster, stone, planks, brick), windows, shutters and doors for the building facades.
- Authored since: hats (nine kinds, four facings) and beards (five kinds) drawn over the heads; the dog, cat and fox (stand, two walk steps and a sitting pose; coats are palette swaps; a collar appears once tamed).
- Still code-drawn, to be replaced: race features (layered over the authored heads), bodies for work/sit/attack poses, children and giant-kin, props, furniture, roofs, timber framing, water, cliffs and portraits.
- Talk window, dialogue in white message windows, staffed market stalls, flower meadows, woods in packed masses, tall-grass patches.

Visuals
- Interiors are framed like handheld interior maps: step inside and the camera centres on the room (or keeps as much of it in view as fits), the world outside sinks into darkness, the back wall shows only a thin cut top, and the side and front walls are a low sill so the whole room reads at a glance. `-script rooms` captures every building from inside.
- Diamond/Pearl-style presentation: 16-pixel autotiled terrain with rounded edges and shorelines, cliffs and stairs, chibi sprites with outlines, hip-roofed buildings, a slight perspective lens (can be turned off), four seasons with seasonal palettes and snow.
- Layered sprites show equipment (helmets, armour, cloaks, shields, sheathed weapons), head bandages and lost or iron arms.

The world lives
- Businesses keep books: the inn, forge, bakery, store and herbalist record every real sale (the player, tavern orders, villagers buying bread and goods from their own purses, repairs at the forge) against deliveries, wages and upkeep. Three losing weeks with an empty purse shut a trade; a villager who has saved enough can reopen it. Ask a keeper about work to hear how business is.
- Villagers chase goals drawn from their ambitions: saving (they spend less), a shop of their own, mastering their trade or rising in the Wardens, finding a partner, travelling (they leave for days and come home with coins and stories). Successes go on the notice board.
- The post: letters come with the morning. Thanks (with a small gift) from people you helped or whose theft you solved, invitations from friends who are getting married, word from the family when someone you knew dies, a family recipe from a close friend in the trade (seven new dishes you can only cook once taught: sweet plait, herb bread, smoked eel, Kettle pottage, harvest bake, bramble pudding, Fisher's chowder), a note from a friend you haven't seen in a week, a few lines from whoever you're courting, and the elder's greeting at the turn of each season. Marta keeps your post at the Kettle until you have a house; then it goes in a post box by your door with its flag up while something waits. Guild and company news is filed too, and the journal has a Letters page to reread them. Birthdays you've learnt no longer clutter the Codex.
- Weddings and funerals: villagers who marry are wed the next day at eleven in the Chapel of the Dawn; someone who dies is laid to rest the next afternoon at three in the chapel yard. The notice board announces it and it goes on the calendar; family and friends set off in good time (the couple and the priest earliest), guests take the pews while the couple stand at the altar, mourners gather round the grave, and the priest speaks. Come along and everyone there remembers it.
- Sneaking and pickpocketing: toggle sneaking (Ctrl or T): half pace, a fainter figure, "Sneaking" on the HUD, and anything you do carries half as far, or barely at all to someone with their back to you. Creep up behind a villager (or find them asleep) and E tries their purse, with the odds shown: better if they're asleep, seated or talking, worse if suspicious or a Warden, better for thieves' guild members; once per person per day. Caught: theft, seen by your mark.
- Wildlife and hunting: rabbits graze the meadows and deer the forest edges, away from the village. They bolt when you come close (deer from much further off) and settle wherever they stop. Hunt them with a bow from range or by getting close enough to strike: rabbit meat, venison and deer hides (a good trade good); rabbit stew and roast venison at the stove; a hunting log in the Codex. Numbers recover a little each day. Hand-placed rabbit and deer art (`assets/wildlife.pxl`; the deer grazes).
- Fixed two sources of flaky tests: a hearsay tie-break that depended on map order, and a guild test whose "sure thing" party could still draw a deadly job.
- Play for your supper: with a lute, take the Gilded Kettle's stage when Lark isn't on it and play a tune: strike six notes as a swinging marker crosses the gold (each a little faster). Every listener in the room tips by the tune and their generosity and warms to you; a rough tune earns jeers and nothing. Once an evening.
- Shared moments: get close to someone and, on a quiet day, "Spend a while with them": every villager has two moments (the children one) unlocked by how fond of you they are: a memory, a worry, a secret, often a keepsake (Bram's war and his iron charm, Marta's Jory and the cellar key, Wen's river, Mira's violet map...). The journal shows how many you've shared with each person.
- Hens and eggs: Gil keeps three hens scratching about the farmhouse, and their eggs go into his crate and onto the produce stall. Once you own a house, buy a laying hen from him (25 coins, up to six); she scratches about your yard, and scattered grain (wheat or seeds) means an egg by morning, left where she roosts (in spring and summer she sometimes lays unfed). New egg and garlic omelette (stove); hand-placed hen art (stand, walk, peck) in two colourings.
- Weather forecasts that come true: each day has an outlook (fair, changeable, wet or stormy, leaning on the season) that weights the weather's turns, and tomorrow's is settled a day ahead. Ask Gil or Wen what tomorrow holds, farmers, fishers and elders mention it when you talk weather, and each evening at six the notice board carries Gil's word.
- Three Crowns, a dice game at the inn: sit down with a sociable villager relaxing at the Gilded Kettle (not the staff at work) for 5, 10 or 20 coins; three dice each, three of a kind beats a pair beats a high die, best of three takes the stake. Honest dice; a good loser warms to you, a hot-tempered one sulks, and everyone remembers the game.
- Wear and mending: every blade, axe and pick you swing at something wears; past halfway it bites less (more strokes to fell a tree, less damage), worn out it does barely half its work, with warnings when it turns blunt. The inventory shows each tool's condition, and the smith mends all your gear for a price that follows the wear; the fee goes through the forge's books.
- Foraging and the river's fish: each morning the woods and meadows offer the season's finds (wild garlic and flowers in spring, berries in summer, mushrooms and hazelnuts in autumn; woodland finds grow by trees), gone by the next morning if not gathered. The Wend now holds striped perch (summer and autumn days), eels (after dark), autumn salmon and pike (deep water, from the boat) as well as trout. The Codex keeps a fishing and foraging log. Three new dishes: forager's stew (stove), salmon pie and hazel honey cake (oven); good bakes are welcome gifts to anyone.
- Birthdays and a calendar: everyone's birthday falls on the day they were born; on it they're in high spirits, friends wish them well, the notice board says so, and the first present means twice as much (a favourite far more, remembered for a long time). Ask someone when their birthday is and it goes on the journal's new Calendar page, a month grid with the season's festival and the birthdays you know.
- Growing your own: seed packets were never usable; now you can sow them (use from the hotbar facing the soil) on the new village allotment by Gil's field, or in the garden round a house you own (the turf is turned for you). Water your rows each day (rain counts) and they grow three times as fast; nothing grows under winter snow; harvest carrots or cabbages and sow again. Your crops are yours (no theft, Gil leaves them alone) and they're saved. "Turnip seeds" are now "Vegetable seeds".
- Lessons and apprenticeships: on working mornings the younger children sit lessons at the Archive (the chapel if the Archive has no keeper); a few years before coming of age each child is taken on by a master whose trade suits their nature (a parent's trade pulls hardest), spends the master's working hours at their side doing the work, and comes of age in that trade, as a journeyman if they stuck at it. Children talk about it when asked about their ambitions; apprenticeships go on the notice board and into the chronicle.
- Fixed: the table in the two small cottages stood just inside the door, sealing Nan and Tam Fairweather in (and blocking the cottage you can buy); small cottages now keep the doorway clear with the table in the front corner. A test checks every door and that every chair and bed can be reached from it.
- Animals, boats, carts, cases and lessons roll their own dice, so they don't reshuffle the rest of the village's day.
- Investigations: a villager with an empty purse may steal food from a shop at night; the stock really goes and the thief really has it. Every clue is worked out from the real thief and the real village (footprint size and which way they lead home, a figure glimpsed by someone awake late, who has been asking for credit, a housemate who noticed what came through the door — told only to someone they like), and each fits a set of people. The Wardens find a clue a day; ask one for the case and work it faster yourself, then name the thief to their face (with a confirm step). Right: restitution, a reward and the Wardens' respect. Wrong: an offended villager, and after two the Wardens drop you. The journal's new Cases tab keeps your notes and who still fits them. Your own unseen thefts are investigated the same way: if the evidence ends up fitting only you, the Wardens come for you. Cases go cold after eight days.
- A rowboat is moored on the Wend. Board it from the bank and row anywhere the water goes, under the bridges too, faster than swimming and dry; fish from it (better odds, deeper water best) and step ashore at any bank, leaving the boat where it floats. Hand-placed boat art in `assets/boats.pxl` (side-on and end-on), drawn with the near gunwale in front of the rower.
- The village handcart can be borrowed: push it (it rolls ahead of you, slower than walking, never indoors), load and unload it, and park it in the square during market hours: while you stand by it, villagers with coin buy from it at market prices. The cart, its load and the boat are saved where you left them.
- Strays and pets: a dog by the square, the cat at the Gilded Kettle's door and a fox where the fields meet the woods. Offer food it likes once a day; after a few days it decides you're its person and you name it. Pets follow you (through doors too), stay or go home on command, growl and go for wolves (dog and fox), bring small finds when well fed, and drift back to the streets if left hungry for days. Villagers remark on the animal at your heel.
- Calendar (four 10-day seasons, years since the Age of Embers).
- Life simulation: courtship, marriage, children who inherit looks and magic, growing up, ageing, death, inheritance, migration. Runs with or without the player.
- Deep generated history: creation, old realms, the Dominion, seven relics, Hearthmoor, Thistledown, the peoples; ruins on the ridge.
- The world is now drawn in 3D: a software rasteriser with a fixed raised camera draws terrain with stepped ledges, painted water, bridges, and buildings with walls, facades, roofs, chimneys and cutaway interiors. Characters and trees are painted sprites placed in the same depth buffer at a fixed pixel size. The plaza is an oval round a fountain, with gardens. Character sprites have rounder heads, real eyes and shaded hair. The interface is slate and antique gold; the HUD has a portrait; the minimap shows the painted ground; settings are sorted into sections with real controls.
- Seasonal festivals on the fifth of each season: the Blossom Fair (flower crowns), the Midsummer Games (a timed footrace to the chapel and back), the Harvest Supper (best dish) and Longnight (a bonfire, and gifts from friends). Someone wins every year, and the village remembers who.
- Guilds and companies (from the notice board): write to any guild or adventuring party Thistledown has heard of; letters go with the caravan. Guilds have admission rules, seasonal dues, four ranks and a real benefit (merchants: prices; mages: arcana; masons: crafts; healers: medicine; thieves: sentences and bribes; adventurers: renown and hiring on with any party). Parties write before they ride; ride with them for days and come back with a share, or scars. The notice board no longer fills with old caravan notices.
- Settings: Large text (speech, conversation, books, captions and notices at double size; books reflow over extra spreads) and Village population (Quiet, Normal, Bustling), which changes who settles and who moves away.
- Map pins: click the valley map to drop a pin and write a note; right-click removes it; Shift+click (or E where you stand) follows it with an arrow and step count at the screen edge. Pins show on the minimap.
- The Watchtower Vaults: generated stone chambers under the ruined watchtower, different in every world, with Hollowed beasts, a Vault-warden, strongboxes and dig sites. Dig with a pick for Dominion coins, sherds, badges, seal rings, scrolls and death-masks; donate them to Mira for the Archive's lore.
- The wider realm: a generated continent with five kingdoms and their towns, simulated daily (successions, civil wars, wars, sackings, plagues, guilds, adventuring parties). News travels to the village with delays.
- Illness: colds, fevers and the wasting fever from the road; contagion, healers, medicine, deaths.
- A library compiled from the real history; the village scholar writes a new chronicle every season.

The player
- Survival needs (hunger, thirst, energy, hygiene), four difficulty settings, a 10-slot hotbar, starter kit.
- Equipment slots and 21 pieces of gear plus seven relics with real effects.
- Grip and carry props and people; restrain with rope; hand prisoners to the Wardens; prisoners persist.
- Crafting at five kinds of station: 31 recipes, timing game, skills, masterworks, owner fees.
- Typed natural-language conversation grounded in what each villager knows.
- Character sheet (C).
- Romance, marriage and children (adults only).
- Wounds by body part, bleeding, bandages, scars, lost limbs and iron arms.
- Eleven peoples (six new), with looks, lifespans, gifts and social standing.
- Regional renown and a ranking of famous adventurers.

SIN
- Hidden activation, command console with suggestions, panels (dashboard, player, god mode, people, items, world and time, crime, simulation, history and fate, save and reality), possession, life viewer, fate editor, undo/redo, hourly rewind, named backups and alternate realities, realm and illness commands.

Fixes
- Generating history no longer disturbs the world's random stream (villager behaviour stays seeded).
- Backspace no longer closes the SIN key panel; unsupported "…" glyphs replaced.
- Raiding wolves hunt by scent, so a raid always finds the village.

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

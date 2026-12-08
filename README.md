# Everwoven

An original pixel-art fantasy life RPG about a world that keeps living without you. Wake up in a rented room above the Gilded Kettle tavern. The village of Thistledown is already busy: the baker has been up since half past four, the smith is hammering, the Wardens are walking their rounds and the bard is tuning up for tonight.

> Status: **pre-alpha.** One valley is playable: the village of Thistledown with its interiors, a mine, the countryside and a prologue questline, inside a generated continent whose kingdoms, towns and history are simulated every day but can't be walked to yet. The long-term plan is in [DEVELOPMENT_ROADMAP.md](DEVELOPMENT_ROADMAP.md); [FEATURE_CHECKLIST.md](FEATURE_CHECKLIST.md) and [TEST_REPORT.md](TEST_REPORT.md) give an honest breakdown of what is done.

## Download and play

### **[⬇ Download Everwoven.exe](https://github.com/b-neless/7ds/releases/latest/download/Everwoven.exe)**

One file for Windows 10/11 (64-bit). Nothing to install, unzip or configure, and no internet needed.

1. Click the link above. It always gives you the newest build that passed every test. (The same file is under **Releases** on the right-hand side of this page.)
2. Double-click `Everwoven.exe`. The game opens straight to its title screen.
3. The file is **not code-signed**, so Windows may warn you the first time:
   - your browser may say the file "isn't commonly downloaded": choose *Keep*;
   - SmartScreen may say "Windows protected your PC": choose *More info → Run anyway*.
   - If Microsoft Defender or another antivirus flags or quarantines it, that is a false positive on an unsigned, rarely downloaded program. The game doesn't download or run other programs, doesn't change itself and only goes online when you press *Check for updates*. You can restore it from *Windows Security → Protection history*, and report it to Microsoft at <https://www.microsoft.com/en-us/wdsi/filesubmission> (choose *Incorrectly detected as malware*) so the detection is removed for everyone.

**Updating:** on the title screen choose **Check for updates**. It tells you whether a newer build is out and can open its download page in your browser; download the new `Everwoven.exe` and put it in place of the old one. Your saves carry over. The game only goes online when you press that button, and it never downloads or replaces program files itself.

Saves, settings, screenshots and crash logs go to `%APPDATA%\Everwoven\`. Saves from the earlier *Legends of Hearthmoor* builds are copied over automatically the first time you run Everwoven (the old folder is left untouched).

### Controls (rebindable in *Controls*)

| Action | Keyboard / mouse | Xbox-style controller |
|---|---|---|
| Move | WASD / arrows | Left stick / d-pad |
| Run | Shift | Left trigger |
| Interact / talk (then *Say something...* to type) | E | A |
| Attack (hold for heavy) · throw what you carry | J / left click | X |
| Dodge roll | Space | B |
| Jump (with Run: a running jump) · jump down from a tree | Y | — |
| Block (tap for parry) | L / right click | LB |
| Magic: your power's Move I / II / III (or put any on the hotbar) | N / Q / F | — / Y / RB |
| Insight (read Valor) | V (hold) | Right trigger |
| Grip, carry, set down (props, people, a small animal or child in your arms) | G | RB + A |
| Use the selected hotbar item | R | — |
| Hotbar | 1–0 / mouse wheel | — |
| Inventory (K in it: make by hand) · Journal · Map (Left/Right: the realm) · Character | I · U · M · C | Back · R-stick · L-stick · — |
| Whistle for your horse (E to ride, E again to get down) | H | — |
| Your people's power | X | — |
| Sneak (half pace, hard to notice; behind someone: pickpocket with E) | Ctrl / T | — |
| Gesture (wave, bow, laugh, cheer, dance, wink, rude; snowball in winter) | B | — |
| Photo mode (hide the HUD) | P | — |
| Speak aloud (Tab: whisper, say, call out, shout; name someone to talk to them) | Enter or / | — |
| Crafting: I searches, K shows only what you can make | (in the crafting list) | — |
| Build mode (or the hammer button by the hotbar): arrows move the cursor, E builds, R turns, G takes down, Q/F change kind, Tab searches, V marks a favourite, Z shows only what you can build | K | — |
| Zoom | Z / Shift + wheel | — |
| Pause | Esc | Start |
| Fullscreen · Screenshot | F11 or Alt+Enter · F12 | — |

**Graphics:** the world is drawn at 640x360 with smoothed texel edges, so it scrolls steadily rather than shimmering. Settings, Graphics, World resolution offers Classic 320x180 for slow machines and Fine or Finest for steadier still. Texel edges can be set to Hard for the old nearest-pixel look. Show FPS also shows how even the frames are.

## What's in this build

**A life from its first day**
- No hero to make. Begin a New World asks only about the world, then lives its history until one of its own pregnancies comes to term. You are that child: born at home to a real family, in your mother's arms.
- Play the baby on the world's one clock. Cry, look about, reach, babble and rest. Your family feeds, changes, rocks and carries you, and lays you in the cradle they made. Sit, crawl, stand, walk and talk at about the ages a child does, learning words and names by hearing them. Learn your letters at lessons. Find out whether you have any magic only when someone who knows looks.
- When a life ends, the next begins at the next birth in the valley.

**A world that lives without you**
- 18 named villagers, each with a home, bed, job, schedule, needs, emotions, personality, likes, family, friends and rivals. They work real jobs with real goods, shelter from rain, gossip, and remember what you did.
- Families over generations: villagers court, marry, have children who inherit looks and magic, grow up, take jobs, grow old and die; newcomers settle when houses stand empty. Over twelve simulated years with nobody playing, every world writes a different history.
- Illness and medicine: colds in winter and fevers that come up the road from sick towns spread through households and can kill the old and the very young. People also get hay fever, festering wounds, worms, toothache, the marsh fever and aching joints. Healers examine you, look things up and treat you for a fee; the village raises sick beds and boils its water after the flux; friends visit and neighbours mind the shop. Farm animals fall ill too. Across the realm, towns keep herbalists, infirmaries, hospitals and physicians' schools.
- A continent beyond the valley: five kingdoms and thirty-odd towns, simulated daily. Rulers die and heirs quarrel, wars are declared and fought, towns grow, empty or catch fevers, guilds rise and fall, adventuring parties set out and come back (or don't). News reaches Thistledown days later, by herald, caravan or traveller, and the village only knows what has arrived.
- A deep generated past: the weaving of the world, old realms, the Dominion and its Burning, seven relics passed hand to hand. Ruins on the ridge, books in the Archive, and old people's stories tell it, sometimes in disagreement.

**You**
- Eleven peoples to be born as: Human, Sylph, Stoneborn, Duskborn, Lumen, Wildkin, Faelorn, Cinderkin, Wyrmblood, Giant and the rare Hollowborn, each with its own look, lifespan, passive gifts, an active power (X: take wing, stone skin, infernal form, dragon's roar, earthshaker, hollow step...) and a place in people's opinions.
- Survival needs (hunger, thirst, energy, hygiene; four difficulty settings), a 10-slot hotbar, and equipment you can see on your sprite.
- Wounds by body part (head, body, arm, leg), bleeding, bandages, scars, and on Harsh, lost limbs and forged iron arms.
- Grip and carry anything light, including people: carry the injured to the chapel, or carry off a thief, restrained with rope, to the Warden Post.
- Crafting by hand and at the anvil, furnace, oven, stove, workbench, loom and campfire: 197 recipes with a timing game, skills and masterworks; seven family recipes are taught only by friends' letters. A proper meal leaves you well fed for half a day: hearty, warming, sweet-tempered or fish-minded, by what you ate.
- Keep your ears open: villagers' gossip can be overheard (sneak closer), and everything you hear goes in the journal's Rumours page.
- Talk to anyone by typing. Villagers answer from what they actually know: where someone is right now, their family, what they heard, old stories, wars far away.
- Faith: five original religions from the world's history; villagers devout, doubtful or indifferent, keeping their own observances; beliefs that change; the chapel's alms; pilgrimages; tales of real events that grow in the telling, with the Archive keeping the record beside them.
- Expeditions: plan one with Mira into the dark parts of the realm map: sign on warriors, a guide, a cartographer, a researcher, a physician, a cook, an interpreter, labourers, an animal handler and a merchant; provision it properly; go along or wait for pigeons; raise a base camp; find unknown places, beasts, ruins and their lost histories.
- Children grow up year by year, and faces show what people feel: tears, anger, joy, fear, shyness.
- Choose the kind of world: the realm's size, its peoples, the population, difficulty, how rare magic is, how often disaster strikes, how quarrelsome the kingdoms are, and how finely the world is simulated. SCALE.md reports what was actually measured.
- Death isn't the end of the world: go on as your child, grandchild, spouse, kin, a friend, anyone in the valley or a child born there, or come back centuries later to find what's left of you (your house, your town, a story half-remembered, or nothing at all).
- Hear the valley as it is: footsteps and hooves, the saw and the anvil, the river and the market; echoes in the mine, walls that dull the outside, and music only when someone's playing, with real quiet between.
- Invent things of your own: bakes, dishes, drinks, remedies, garments, furniture, tools, building plans, weaves of magic, songs, dances and board games, all built from what the world really does. Each keeps its full record (who, when, where, how it came about, who learnt it). Teach it, write it down, show it in the square, and watch it travel the roads, become part of village life, and come back as some far town's own version.
- Justice that works from evidence: the Wardens bring a case to a hearing only when their clues point to one person, and the elder or the crown's magistrate judges at the Warden Post with witnesses and an advocate (it can be you). It may be dismissed, pardoned, or end in compensation, fines, the cells or banishment, and afterwards people find work, pay their debts, win back trust and see their records spent. Your own record works the same way: make amends and ask for a pardon.
- The village governs itself: a spring moot in the square chooses the elder and council (stand yourself, and you can win), the elder judges quarrels and the moot votes on bylaws; buy or lease a plot to build on. Across the realm kingdoms govern themselves six ways and change, make treaties, trade agreements and alliances, divide and unite in peace, and found new places stage by stage, as you can too.
- Romance and marriage between adults: an engagement sets a wedding at the chapel on the next Restday (be there!); you share your spouse's home and can raise children in the village.
- Friends can come along as companions: they follow you, sit with you, and fight beside you.
- Fence pens and gardens with eight kinds of fence (wattle, palisade, post and rail, boarded, garden paling, dry stone, wrought iron) that join up into continuous fences with corners and gates, each keeping animals in, or not, by its own nature.
- Buy the Vacant Cottage, build furniture at the workbench and arrange your home. Buy a horse from Gil and ride it. Swim the river.
- Seven relics, each hidden where its generated history says it went (different in every world), with nothing on the map to point at them.
- Fighting arts learnt from the villagers who know them (the watch's Lantern Guard, a fell monk's Stone Root, a sword-for-hire's Willow Step, the Ember Veil from an old treatise, tavern brawling): each changes how you block, roll and strike, comes by degrees, fades if neglected, and can outgrow your teacher. Ask around to find a teacher; the journal's Arts page keeps your progress.
- Real-time combat, and the Seven Threads: magic is rare, but someone whose gift wakes has a personal power of their own, one of 69, each with three moves that really act on the world (lighting a hearth, filling flasks, growing crops, calling rain, wards, reversals, shapeshifting, invisibility, lie-sense, memory, going home). One person in the whole world can wake a sleeping gift in others. Valor grows from real fights.
- Crime with real witnesses, notoriety, fines, cells and pursuing knights.
- A prologue questline with a boss in the old mine, and personal requests that come from the simulation itself. There is no required main story after that: the valley is yours to live in.

**Village life**
- Weddings, namings and funerals that the village actually attends; a post that brings thank-yous, invitations, news, recipes and notes from friends; friends who call round of an evening; the hearth tax once you own a house.
- The Kettle: ale (merry, drunk, reeling, the morning after), a hot bath, a barber's chair, dice, and a bard who sings old songs and, once you're known, ballads about you.
- How you keep matters: hygiene (and blood from a fight) changes prices, charm and remarks; change clothes at a wardrobe; gestures (B) to wave, bow, laugh, cheer, dance, wink or be rude; villagers put on cloaks and hoods when it's cold or wet.
- Village life: neighbours sitting out on their doorsteps on summer evenings and the night watch calling the hours; the Restday service at the chapel and summer picnics on the meadow; the Midsummer fire in the square (leap it for luck); the knife-grinder at the square each season; the Wend Derby every autumn (enter with Wen, land the heaviest fish, be at the weigh-in); tales told by the Kettle fire on winter evenings; children flying kites, skimming stones and bowling hoops; the town crier's morning news by the well; the lamplighter's round at dusk; washday on Moonday with the washing out on the lines (and a run for it when it rains).
- Outdoors: summer scorchers (keep to the shade and drink; the children go paddling); weather lore you can learn and read in the sky (red skies, low swallows); haymaking on Gil's meadow, with haycocks until autumn; autumn gales that leave firewood lying in the woods; mist on the river at dawn, frost and dew on the grass; the dawn chorus and winter robins; owls, frogs and crickets after dark, bats at dusk and hedgehogs in the gardens; geese going over in spring and autumn; apples to pick in autumn; worms to dig up after rain for bait; trails of footprints in the snow and mud, puddles after rain, breath on cold mornings, ducks on the river; a living ecology where every rabbit, deer, boar, wolf, fox, hedgehog and duck is an individual with parents, inherited traits and a home (dens, warrens and nests you can find), animals that breed, starve, migrate, hibernate and can die out for good, wolves that hunt them and raid the farm only when their packs go hungry, and a bestiary that unlocks as you meet each species and tells you which are thriving and which are gone; eight insects to net for the Archive and a cabinet of the valley's fish, wild foods and insects to fill for Mira; snares, fish traps and beehives; pumpkins, strawberries and beans in your garden (mind the crows: put up a scarecrow); nineteen kinds of fish living as real stocks in the Wend, the marshes, brooks and fell tarns (they spawn, grow, eat each other's fry and run to and from the sea; fish any bank, from a boat or through the ice, let fish go from your keepnet, and watch the fishers close a reach they've fished too hard); hens and milking goats in your yard; Gil's sheep on the meadow and the spring shearing; a stove at home to keep fed with firewood through the winter; fresh food that goes off if you don't cook, preserve or store it (and compost for the garden when it does); treasure maps to buried strongboxes; spring floods over the river meadows (and great ones that move the river's bank for good); soil that tires with every harvest and rests in fallow; drought summers and hard winters, and the cistern, woodshed and flood bank the village builds after them; untended fields going back to scrub and trees; snowmen, snowball fights and a frozen river in winter, with ice fishing for burbot; horse care and trust.
- Birds: thirty-one kinds living as real numbers in every land (sparrows and robins to buzzards, herons, swans and golden eagles), with real nests on the valley's trees, eaves, reeds and crags that you can find, that hatch, fledge or fail, and that come down when a tree's felled. You see them about you as many and as they live where you stand: in the treetops, on roofs and posts, feeding, wading, swimming, circling and hovering, taking off as you come near. Scatter seed, put up a bird table, a seed feeder, a bird bath or a nest box, and the birds that live there will come to it in time. The dawn chorus is whatever sings there. Each bird you see goes in the bestiary's bird book.
- Smell what's on the air (bread from the bakery of a morning, the Kettle's cooking, smoke, something dead), roughly which way and never exactly where; villagers smell you too, and deer and boar catch your scent downwind, so stalk into the wind.
- Take passage with the caravan to Kingsbridge and beyond: trade at other towns' markets, sleep at their inns, and make friends on the road.
- Shoot a bow with real arrows, and work out fighting techniques of your own to teach and write down.
- Begin as a child of a village family, a youth, or one of the villagers themselves, and grow up: chores, lessons, play, and parents with their own hopes for you.
- Press O for Time: speed the world up, wait where you stand, or keep at training, study, fishing or the garden for days.
- Enter the Craft Fair, the Dancing Contest or the Minstrels' Contest, or put on a competition of your own with your own purse.
- Fight in the Bouts or the wrestling: register with the organiser or at the notice board, fight in the ring, and get your name on the Roll of champions.
- Keep a journal: buy or bind one, write in it (Journal, Notes, N), and leave it to the Archive.
- Sit down anywhere, lie down and rest, or look up at the sky (Body shelf, B).
- Show what you feel: press B for gestures, feelings and things to do with the person in front of you (pin favourites to 1-4).
- Start with nothing: gather what the land leaves lying, and make cord, tools, a shelter, a fishing rod and more by hand (open the bag and press K; left and right change shelf).
- Look out for your friends: people grieve, keep to themselves and come through it; sit with them, and leave them be when they ask.
- Take up falconry: get a glove, buy a young hawk from the caravan master, man her, train her to the lure, and fly her at rabbits.
- Write to friends who've moved away by the pigeon post at the Warden post: bird to Kingsbridge, courier onward, and the answer back the same way.
- Pick up your cat, a lamb, a hedgehog or (with their parents' trust) a small child: they answer to who you are to them.
- A rare few have a gift beyond the Threads (Beastspeech, Appraisal, Earthsense, Presence, Night Sight, Second Breath): be born with one, or be taught by the villager who has it.
- Choose how strong a magical gift you're born with, or none: a sleeping gift must be woken with Mira's lessons; spend all your mana and you're spent for a while.
- People tell you what they believe, which isn't always so, and lie only with a reason. Truthsense, a rare gift (born with it, or taught by the one who has it, if your valley has one), lets you feel a lie as it's told.
- Learn the tongues of other kingdoms from the pilgrims who pass through (word by word, by ear and by lessons), or have Mira translate.
- Arrange to meet someone in your own words ("Meet me at the well at noon tomorrow"): they'll come, unless they can't, and they'll remember if you don't.
- Speak aloud to whoever's in earshot: name someone, ask anyone, whisper or shout.
- Make a bench, a writing desk (write letters from home) or a crate; forge a cooking pot for boiling over a campfire; weave a rush basket to bring home more from the wild.
- Spin fleece into yarn, weave it on a loom at home, and sew wool tunics, cloaks and hoods with a needle: warmer than leather. A wool blanket makes a night out bearable.
- Use the privies (each house has one; the Kettle too), or out in the wilds step behind the trees, away from the water and anyone's eyes. Towns across the realm have the works their wealth allows.
- Brew ale, gruit (the valley's herb ale), bramble wine, mead or cider in a barrel over days: scrub it between brews, drink ale fresh, let mead and wine age. The Kettle brews its own ale from Gil's wheat; the caravan brings wine and beer.
- Drink from the river (it might give you the flux; boil it, or go to a well), fill your flasks and the watering can; gather dead sticks, flints, stones, reeds and stinging nettles; make cord, a flint axe, rush torches, a reed trap or a lean-to by hand anywhere (K in the bag).
- Gil sells horses, ponies, donkeys and mules, each with its own pace, nerve, stamina and load, and the tack to go with them (bridle, saddle, saddlebags, pack saddle): train a donkey on the lead rein, pack a mule, lead them behind you, or stable them with Gil.
- Mind the sinking mud on the soft river banks (there's a post by each patch): keep still and it lets you go, or shout for help.
- Jump low fences, troughs and ditches, or off a crag (Y; run for a longer jump; a long drop hurts), and climb any grown tree to see into its nests and out over the birds about you. How far and how surely depends on your breath, your armour, a hurt leg or arm, the rain, your people and practice.
- Odd jobs for coin: wait tables, knead dough, work the fields, split logs, pump the forge bellows or mend nets for a shift.
- A stall of your own on the market square: lay out what you've made, set your prices and mind the counter while villagers come to buy. Starday is market day.
- Village works: give materials to light the Wend road, build benches, a well, a wayside shrine and flower beds, and see them built.
- Sit on any bench, chair or by a fire and interact again to wait an hour, until noon, evening or morning.
- The moon waxes and wanes (watch the corner of the clock); full-moon nights are brighter and louder.
- A bedroll to sleep out under the stars beside a campfire you build yourself (and cook on); a summary of each day when you sleep through to morning, a Letters page in the journal, lockpicks for doors locked at night, and a photo mode (P).

**SIN**: a hidden world-administration system (\` or F1, then type SIN; on a controller, LB+RB+Back). A command console and panels for god mode, spawning, editing people and their fates, time, weather, crime, the wider realm, history, undo/redo, hourly rewind and alternate realities. It only changes the world through the same systems the simulation uses.

**Presentation**: a hybrid 2D/3D look in the spirit of the Nintendo DS era. A built-in software 3D renderer draws low-poly terrain with stepped ledges, painted water, plank bridges and buildings with real walls, facades, gabled roofs and chimneys from a fixed raised camera; step inside and the roof comes away. Characters and trees are painted sprites placed in the same depth buffer at a fixed pixel size, so scenery hides them correctly. Four seasons with snow, day and night (long summer evenings, short winter days), weather, local lights and an original synthesized soundtrack. The interface is slate and antique gold, with painted portraits. Every sprite, tile, building, sound and song is generated by the game's own code at startup: there are no external assets.

## Build from source

You need Go 1.24 or newer. There are no other dependencies.

```sh
# Windows executable (works from any OS)
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui" -o Everwoven.exe ./cmd/everwoven

# Headless simulation + screenshots (Linux/macOS)
go run ./cmd/everwoven -script tour -out shots

# Acceptance tests (living world, realm, families, illness, combat, magic, SIN, saves, performance)
go test ./... -count=1
```

CI (`.github/workflows/build.yml`) runs on every push:
- runs the test suite and a headless screenshot tour;
- builds the exe and runs `Everwoven.exe --selftest` on a clean Windows machine (real window, input, audio and save/load);
- on `main`, if everything passed, publishes the exe as a GitHub release, which is what the download link above points to.

## Repository layout

| Path | Contents |
|---|---|
| `engine/` | Software framebuffer, 3D rasteriser (depth buffer, perspective-correct pixel textures, sprites in depth), pixel font, input, RNG/noise, audio mixer and synthesiser |
| `game/` | World, procedural art, NPC simulation, combat, magic, crime, economy, quests, UI, saves |
| `cmd/everwoven/` | Win32 platform layer (`main_windows.go`) and headless runner (`main_other.go`) |
| `*.md` | Roadmap, design, architecture, simulation, art, lore, assets, tests |

## A note on intellectual property

Everwoven is an original world. It takes broad inspiration from several games and stories (the camera and charm of the Nintendo DS Pokémon games, Terraria's hotbar, life-sim and open-world games) but contains no characters, names, artwork, maps, music or text from any of them. The project began as a *Seven Deadly Sins* fan brief and was rebuilt around original characters and lore. See [ASSET_REGISTER.md](ASSET_REGISTER.md).

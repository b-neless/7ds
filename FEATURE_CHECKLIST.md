# Feature checklist

Status key: **Done** = implemented and exercised by tests or screenshots · **Partial** = works but smaller than the brief · **Not started** · **Changed** = deliberately different from the brief (reason given).

## Delivery and platform
| Feature | Status | Notes |
|---|---|---|
| Single standalone Windows `.exe`, no installer/runtime/zip | Done | Pure Go, no cgo; hand-authored sprites embedded, the rest of the art and all audio generated at startup (~4 MB) |
| Hand-authored art pipeline | Partial | `assets/*.pxl` + `tools/pxl.py`; authored: walking/standing characters (5 heads, 3 bodies + armour recolour), hats and beards, animals (dog, cat, fox, 10 frames each), trees, hedge, tall grass, ground tiles, wall materials, windows, shutters, doors, roofs. Other poses, props, furniture, water and portraits are still code-drawn (see CHANGELOG) |
| Offline single-player | Done | No network code at all |
| Native window, integer pixel scaling, letterboxing | Done | Win32 + GDI `StretchDIBits` |
| Windowed / borderless fullscreen, F11 / Alt+Enter | Done | |
| VSync (DWM) and frame cap 30/60/120/144/unlimited | Done | |
| Keyboard + mouse, full rebinding | Done | Bindings saved in `settings.json` |
| XInput controller | Partial | Mapped and loaded on CI, including SIN's letter picker and conversation suggestions; **not tested with a physical controller** |
| Audio (waveOut) | Partial | Fails gracefully with no device (CI); **not yet heard on real hardware** |
| Application icon | Done | Painted by the game's icon painter; embedded as a Windows resource (`tools/mkrsrc` → `.syso`) and set on the window |
| GitHub Actions build + Windows self-test + release on every passing push to main | Done | The README's download link always points to the newest passing build |
| Code signing | Not started | Unsigned: SmartScreen will warn |
| Godot engine | Changed | Godot could not be installed in the build environment; a custom Go engine gives the same single-exe result and headless testability |

## World and presentation
| Feature | Status | Notes |
|---|---|---|
| Elevated 3/4 top-down camera, smooth follow, look-ahead, zoom, shake | Done | DS-style perspective lens (toggle in settings) |
| 3/4 buildings with walls, roofs, unique styles per building | Done | 13 buildings, all different |
| Roof fade when entering; walk behind buildings/trees; see-through canopies | Done | |
| Interiors seamless with exteriors | Done | Same map; roof cutaway |
| Multiple floors | Partial | Tavern upper floor (stairs portal) |
| Underground level | Partial | One procedurally carved mine level |
| Elevation (plateau, cliffs, stairs) | Partial | Plateau with cliff faces and stairs; one height level |
| Rivers, bridges, sand banks, animated water | Done | |
| Organic terrain borders, cobbles, planks, farmland | Done | Baked per pixel with noise |
| Day/night, dynamic lighting, lamps, windows glow, fires | Done | Day length follows the season; lamps lit by the lamplighter |
| Weather: clear, cloudy, rain, storm with lightning, fog, snow and blizzards | Done | Rare happenings too: tremors, falling stars (with starmetal to find), a spirit among the graves, a dragon overhead |
| Sun-angle tree shadows, blob shadows | Done | |
| Particles: smoke, embers, leaves, fireflies, birds, bats, splashes, sparks | Done | |
| Worms and bait | Done | Rain brings up to eight worms around you (spring-autumn), gone two hours after; one baits each cast for better odds; hens eat them (TestWormsAfterRain, TestNoWormsDry) |
| Weather lore | Done | Sunset and dawn tint follow tomorrow's and today's outlook; swallows (new particle) fly low before rain and high in fair spells, late spring to early autumn; three villagers teach four sayings into the codex; codex shows readable labels and lore text (TestWeatherLore) |
| Keeping wild animals: fences, pens, capture | Partial | Hurdles, palisades, gates, troughs, hutches placed outdoors; enclosures recognised from what closes them in; rot and mending; box traps take real rabbits and hedgehogs of that part of the valley; carried traps; release to keep or to the wild; needs (food, water, shelter, room), stress, deaths, breeding with real parents, escapes back into the wild; extinct-in-the-wild; saved; SIN zoo census/inspect. an animal park with a sign, admission, villager visitors who pay, watch and judge, takings and a reputation. haye nets for deer and boar led on a rope (a boar may break free); deer jump hurdles, boar break them; loose boar talked about; keepers paid from the box who water, feed from a bin and mend each morning. Still to do: ducks and aviaries, zoos run by NPCs, school visits, zoo inheritance (TestKeepingWildAnimals, TestParkVisitors, TestNetsAndKeepers) |
| Living apart (hermits' homes) | Partial | Rare villagers leave to live apart, fell trees, build camp → lean-to → hut → cabin, sleep there; dwellings keep histories, fall to ruin when empty, can be reclaimed; saved. Treehouses, caves, underground homes, refugee villages still to do (TestHermitBuildsAHome) |
| Farm animal breeding | Done | Sheep, goats, hens: sexes, birthdays, parents, herdbook, inherited traits (eggs, milk, fleece, size), tupping and lambing, kidding, broody hens and chicks, young drawn small, old age, Gil's autumn market, buy a cockerel or billy, sell your young (TestFlockBreeds, TestHensHatch) |
| Bestiary | Done | Journal tab; locked until seen, hunted, heard or a home is found; standing from the real census including extinct; facts unlocked by how you met it (TestBestiary) |
| Persistent animal ecology | In progress | Individual records with parents, genes, homes, condition and memory; eight species with food webs, packs, seasons, dispersal, migration, hibernation, outbreaks and real extinction; saved with the game; runs alone via cmd/ecosim. The valley's creatures are its records (LOD by region, no respawn), homes on the map, caution memory, raids from hungry packs, night sounds from real packs. Still to come: more species, domestic lineages, SIN ecology tools (TestEcoLiveCreaturesAreRecords, TestEcoCaution, TestRaidsFromHungryPacks, TestEcoEveryAnimalHasParents, TestEcoNoRespawn, TestEcoExtinctionIsFinal, TestEcoInheritance, TestEcoSmallPopulationsAreFragile, TestEcoCenturyBalance, TestEcoSaveLoad) |
| Hedgehogs | Done | Up to 3 at dusk until just after dawn, spring to autumn, in home gardens; snuffle and amble, roll into a ball near the player and keep still; codex entry; gone by day, hibernate in winter; not game; new pxl sprites (TestHedgehogsAtDusk) |
| Naming days | Done | Births schedule a chapel naming three days on at 14:00: family and child at the altar with the priest, guests in pews; notice, crier, calendar, letter to a friend of the parents; attendance remembered (TestNamingDay) |
| Overhearing and the Rumours page | Done | Gossip heard within 4.5 tiles (6 sneaking) and not through walls, in the teller's distorted words; special caption when it's about you; caught listening at their elbow costs goodwill; journal Rumours tab with day, source and text for both told and overheard news (TestOverhearingGossip) |
| The knife-grinder | Done | Visiting tradesman on day 3 of each season (dry days), 9:00-16:00 at the square: grindstone with sparks; sharpens edged tools at about 55% of the smith's price, not hammers or picks; villagers queue and pay; carries realm news; crier and calendar; not saved (TestKnifeGrinderDay, TestNoGrinderInRain) |
| Sitting out on the doorstep | Done | Fine evenings from spring to early autumn: villagers (older ones especially) sit beside their door, greet passers-by and neighbours, pipe smoke; not in rain, wind, fog, dark or winter (TestSittingOut) |
| The night watch | Done | The night-shift Warden calls each hour from 22:00 to 05:00 with the handbell, with variants for weather, frost and wolves; heard from further off as a caption (TestNightWatchCalls) |
| Autumn gales and windfall | Done | Autumn storms or wet high-wind days are gales: leaf storm and villager remarks; next morning about 14 fallen branches in the woods near the village, gathered as firewood by the player, Dorrin, villagers at leisure and children; they rot after 3 days (TestGaleWindfall, TestNoGaleOutOfSeason) |
| Midsummer Eve fire | Done | Bonfire at 20:00 after the Games; ring dance and watchers; villagers and the player leap it in an arc with cheers; first leap gives renown, goodwill and a chronicle entry; ends 23:30; no fire in rain (TestMidsummerFire, TestMidsummerRain) |
| Haymaking | Done | Meadow near the farm grows through spring; crew of four mows it with scythes on the first fine day from summer day 6, then turns and rakes it; haycocks by supper until autumn; children play in them; haymaking shift; state from date plus saved mowing day (TestHayMeadowYear, TestMowingDay, TestHayIsSaved, TestHaymakingShift) |
| Living waters: fish as part of the ecology | Partial | 19 kinds stocked in every water (fry, young, grown; age and condition); spawning, growth, competition, predation, movement along waterways, sea runs; catches, traps, ice holes, derby and fishers all take real fish; bank fishing anywhere; tackle (hand line, hazel and ash rods with reach, strain and wear; hooks; landing net; keepnet); visible line and float; strike-and-reel fight with line tension, runs and fish stamina (or a simple mode); skill; sizes from the stock; baits (worms, grubs, paste, flies, live and dead fish, berries) gathered, crafted or netted, chosen in the bag, kept alive in a tin or spoiling; catch and release; digging for worms; stew ponds you dig, stock, feed, fish and net, that foul when crowded; fish tubs at home with individual fish that need feeding; real things on the riverbed to snag; lessons from the fisher, from what they've caught; fish visible in the shallows by their numbers; fishers move, put small fish back and close an overfished reach; bestiary fish pages. Still to do: more kinds and sea fish, NPC fish farming (TestRiverFindsLessonsAndShadows, TestStewPondAndTub, TestTackle, TestStrikeAndReel, TestBait, TestFishStocksPersist, TestOverfishingAndRecovery, TestSturgeonCanBeLost, TestTarnsDifferByWorld, TestCatchTakesFromWater, TestFishFromAnyBank, TestFishSaveLoad, TestCatchAndRelease, TestFishersRestAPoorReach) |
| Birds: populations, nests, sight, feeding, song and the bird book | Partial | 31 kinds counted in every land (grown, young, condition, their own seed, insect and mouse food by season); real habitats (woods, meadows, gardens, water, crags); predation on real voles, mice, small birds, pigeons, fish, young rabbits and ducks; scraps at wolf kills and a little carrion; hunters endure hunger longer; migration and leaving frozen water; lone birds seek mates, empty lands recolonised by neighbours' young; extinction without restocking. In the valley: real nests in real trees, holes, eaves, reeds, banks, grass and crags; laying, good and bad eggs, sitting, hatching, chicks fed or starved, fledging into the count; robbing by the real raiders, frost, abandonment, second broods; felled trees lose their nests and woodcutters spare used trees; nest boxes. Birds in sight drawn from the real counts by the habitat in view: perched on real trees, roofs, posts, bushes and rocks, feeding on the ground, walking, wading, swimming, flying with take-off, landing, flapping, gliding and shadows, soaring, hovering and stooping, flushing by kind and by flock, roosting, sheltering; every one seen goes in the book. Feeding: bird seed scattered, bird tables, hanging feeders and bird baths; food found in time by the seed-eaters that live there, eaten a peck at a time, feeding the region's birds; habitual spots; spoilage; Nanette's crumbs. Birdsong and calls from the birds really there. Still to do: cages and aviaries, falconry, messenger birds, NPC birdwatchers and books, birds of coasts, deserts and jungles (TestBirdsOfTheCountry, TestBirdFamily, TestTreeNests, TestNestBox, TestBirdsEatTheCountry, TestBirdsKeepGoing, TestBirdsSave, TestSinBirds, TestBirdsong, TestBirdsInSight, TestBirdsTakeFlight, TestBirdsKeepHours, TestWaterBirdsOnWater, TestBirdFeeding, TestFeedersAndBath, TestFoodEatenUnseen, TestFeedingHabit, TestNanetteFeedsTheBirds) |
| The Wend Derby | Done | Autumn day 8: weighing table, villagers fishing from pegs, 5 gold entry, catches weighed in lb and oz, two o'clock weigh-in that needs you present with the fish, purse, chronicle, crier and calendar (TestFishWeights, TestWendDerby, TestDerbyWeighInRules, TestDerbyOnTheCalendar) |
| Summer heat | Done | Scorchers from date and seed; sun exposure raises thirst and fatigue by clothing and race; shade, swimming and the well cool you; HUD status and a warning; villagers seek shade or the well, children paddle; faster spoilage, golden light, forecast (TestScorchers, TestHeatTellsOnYou, TestHotAfternoonInTheVillage, TestScorcherForecast) |
| Summer picnics | Done | Restday afternoons in fine summer weather, households with blanket, adults sit and eat, children play; packed away after (TestSummerPicnics) |
| Seasonal prices | Done | Ten seasonal goods priced by season for buying and selling (TestSeasonalPrices) |
| Restday chapel service | Done | Bell at 9:15, villagers attend by piety (pews then standing), sermon by season and events, resolve for attending, hushed greetings (TestRestdayService) |
| Fireside tales | Done | Autumn/winter evenings at the Kettle hearth, eldest free regular tells an unknown ancient chronicle entry; listeners cheered, you learn it (TestFiresideTale) |
| Dreams | Done | ~40% of nights, drawn from your life and the season, in the morning summary (TestDreams) |
| Fish rising | Done | Rings and plops on calm water, mostly at the dawn and dusk rise, when bites are better; as many as the surface-feeding fish in that reach (TestFishRising) |
| River mist and dew | Done | Dawn mist over water on still mornings spring-autumn, dew glints in summer (TestMistAndDew) |
| Hoarfrost mornings | Done | Clear cold mornings: cold tint and glittering grass for ~2.5h after sunrise; light colour follows the solar hour (TestHoarfrostAndSolarLight) |
| Spring floods | Done | 4h+ heavy spring rain floods the low meadows gradually (around people, not over them), 2 days after rain then drains; notice, crier, chatter; saved (TestSpringFlood, TestNoSummerFlood) |
| Seasonal day length | Done | Sunrise/sunset by time of year (solstices at the start of summer and winter); lights, wildlife, birdsong and lamp rounds follow; calendar shows the times (TestSeasonalDaylight) |
| Longnight lanterns | Done | Square lanterns lit at dusk, villagers' sky lanterns, your own once a Longnight naming lost friends and forebears (TestLongnightLanterns) |
| Archive specimen cabinet | Done | 19 specimens on three shelves, paid per specimen and per shelf, naturalist deed, Codex marks, saved (TestArchiveCabinet) |
| Apple picking | Done | Fruit from summer day 6 to the end of autumn shown on the trees; 2-4 a pick, once a tree a day; children scrump (TestApplePicking) |
| Children's games | Done | Kites in wind (spring-autumn), stone skimming at the bank (spring-summer), hoops, daisy chains; toys drawn in both renderers (TestKiteFlying, TestSkimmingStones, TestHoopsAndDaisies) |
| Sheep and shearing | Done | Gil's flock of six (new fleece and shorn sprites), grazing near the farm, bleats; spring shearing by Gil or as your odd job, fleece to the store, cloak recipe; saved, old saves get the flock (TestSheepFlock, TestShearing, TestShearingShiftAndSave) |
| Town crier | Done | 09:30 except Restday by the well; up to five prioritised items from festivals, ceremonies, market, birthdays, realm news, works and the forecast; heard within earshot (TestTownCrier, TestCrierNews) |
| Lamplighter rounds | Done | Dusk and dawn rounds lamp by lamp (Warden first, else a free adult), catch-up if broken off, fog still lights, set by the hour on load (TestLamplighter, TestLampsOnLoad) |
| Washday (washing lines) | Done | A line per house; Moonday hanging on dry mornings, taken in after 15:00, a run for it in the rain (TestWashday, TestRainOnTheWashing) |
| Home fire (stove needs firewood) | Done | Own house only: logs burn 6h (max 24h), heat/glow/light/chimney smoke follow the fire, cold-house note in winter, saved (TestHomeFire, TestHomeFireWinterAndSave) |
| Food spoilage, compost and scraps | Done | Perishables turn overnight by kind, place (bag, home pantry, stall), season and survival setting; spoiled food feeds hens or composts a crop (saved); morning summary line and keeping notes (TestFoodSpoils, TestSpoilageRates, TestCompostAndScraps) |
| Migrating geese | Done | Spring and autumn skeins in a V, honking, direction by season (TestGeeseMigrate) |
| Birdsong and dawn chorus | Done | Songs and calls of the birds that really live where you stand: the dawn chorus in spring and summer, evening song, robins through the winter, pigeons, woodpeckers, crows, raptors, gulls and geese through the day, owls at night where owls live; quiet in rain (TestBirdsong) |
| Winter doorsteps swept | Done | A household member clears the step each winter morning (TestSnowyDoorsteps) |
| Footsteps by surface | Done | Grass, stone, wood, snow, ice and splash footfalls (TestFootstepsByGround) |
| Night sounds (owls, frogs, crickets) and bats at dusk | Done | By season, hour and weather; outdoors only; captions (TestSummerNightSounds, TestNightSoundsInSeason) |
| Seasons, snow | Done | Four seasons with palettes, falling and lying snow, dormant crops in winter |
| Environmental destruction | Partial | Trees felled, rocks mined, grass burnt, water frozen; no building destruction |
| Biomes | Partial | ~7 walkable in the valley; 16 on the continent map (sea, coast, plains, forest, pine, hills, mountains, snow, tundra, desert, savanna, marsh, jungle, ashlands, Hollowed land, lakes) |
| Additional regions/kingdoms | Partial | Five kingdoms and ~35 towns simulated and on the realm map; **not walkable yet** |

## Characters
| Feature | Status | Notes |
|---|---|---|
| Procedural character sprites (face, eyes, hair, beard, outfit, hats, race features) | Done | 4 directions, ~28 animations |
| Distinct silhouettes per character | Done | Builds, heights; Stoneborn and giants are larger; ears, horns, tails, wings |
| 8-direction sprites | Changed | 8-direction movement with 4-direction sprites (DS-style) |
| Animated portraits for dialogue | Done | Talking mouth + moods |
| Character creation: name, race, beginning, body, height, skin, hair, eyes, beard, outfit, colours, headwear, marking, cloak, background, magic | Done | Four beginnings: traveller with a letter, orphan of the chapel, minor noble, returning soldier |
| 11 playable races with distinct mechanics | Done | Looks, lifespans, coming of age, magic leanings, stats, passive gifts and one active power each (including Sylph flight and the Cinderkin's infernal form); village attitudes per race |

## Living NPC simulation (see NPC_SIMULATION.md)
| Feature | Status | Notes |
|---|---|---|
| Identity, home, bed, workplace, family/friends/rivals, personality, likes/dislikes, wealth, inventory | Done |  |
| Needs (hunger, energy, social, fun, comfort) and emotions | Done |  |
| Schedules by occupation, rest days, night shifts | Done |  |
| Utility-based activity choice + step plans + reconsideration | Done |  |
| Smart objects with reservable spots (beds, chairs, counters, anvils, ovens…) | Done |  |
| Visible work loops for 13 occupations with real production | Done |  |
| Tavern table service, shop counters with waiting customers | Done |  |
| NPC–NPC conversations, greetings, gossip spreading knowledge | Done |  |
| Memories with severity and decay; opinions | Done |  |
| Perception with line of sight; information travels by witnesses and voice | Done |  |
| Reactions: rain shelter, wolves, fire, crime, magic, bells, festivals | Done |  |
| Simulation tiers (near/regional/other maps) | Done |  |
| Blocked-path recovery | Done | Busy spots mean a short wait, spots freed on moving on, every spot and inside point reachable from the door (TestEverySpotReachable, TestNoInstantFailLoops) |
| NPC-initiated approaches to the player | Done | Greetings, quest markers, spouses' news; friends walk over to say hello (with gossip) or bring a gift, people with a favour come to ask, curious children come to stare; one at a time, once a day each, never at bad moments (TestPeopleComeOver, TestFriendsBringGifts) |
| Romance | Done | Villager courtship and marriage; player romance with adults (see below) |
| Businesses rise and fail | Done | Weekly ledgers for the inn, forge, bakery, store and herbalist: real sales (player, tavern orders, villagers' everyday shopping, repairs) against deliveries, wages and upkeep; three bad weeks with an empty purse close the doors; a saver can take a shut trade on. Stipends for wardens, priest, scholar, elder and bard (TestVenturesAndGoals) |
| Personal goals from ambitions | Done | Saving, a business of one's own, mastering a trade or rising in the Wardens, finding a partner, travelling for days and coming home; progress shows in conversation and successes on the notice board |
| Snow days: snowmen and snowball fights | Done | Children build snowmen (max 3, saved, melt in spring) and throw snowballs; player snowballs from the gesture menu with mood- and role-based reactions and throw-backs (TestSnowDays) |
| Snares and beehives | Done | Craftable snares and hives placed on grass; overnight catches by location and rabbits nearby; seasonal honey with flower bonus and stings without smoke; saved (TestSnaresAndBeehives) |
| End-of-day summary | Done | Morning snapshot, summary of money, catches, skills, valor, friendships, renown and letters after sleeping to morning; saved (TestDayBehindYou) |
| Friends visit your home | Done | Evening calls arranged by friends, walk over and knock, come in and chat, thanks with a gift, a note if you're out; saved (TestFriendsCallRound) |
| Village works (community projects) | Done | Five sequential projects with material needs, player and villager contributions, visible construction, notices, thanks letter, renown, shrine blessing; saved and rebuilt on load (TestVillageWorks) |
| Insects and bug catching | Done | Eight species by season, hour, weather and habitat; bug net; catch chance by wariness, sneaking and skill; log page; selling to Mira with first-of-kind bonus (TestInsects) |
| Lockpicking | Done | Lockpicks from the anvil, locked-door prompt, timing minigame with pins by building, breakage, noise that wakes and reports, door open until morning, lockpicking skill (TestLockpicking) |
| Villagers dress for the weather | Done | Cloaks in cold or wet weather, hoods in rain and snow, removed when it clears; plain look saved (TestDressingForTheWeather) |
| Wild boars | Done | Charge within range, gore with knockback, back off and recharge, flee when badly hurt; meat, tusk, spit-roast recipe; hand-made pxl frames (TestBoarsCharge) |
| Horse care and trust | Done | Horse menu (ride, feed, brush, rename), grazing, hunger, bond from care and riding, pace and whistle speed by bond, refusal when neglected; saved (TestHorseCare) |
| Gestures | Done | Seven gestures with context-aware reactions (funerals, weddings, festive evenings), once-an-hour feelings, adult-only winks, remembered insults; rebindable key (TestGestures) |
| Hearth tax | Done | Seasonal letter from the Captain, pay any Warden, late fee, arrears, barred door until paid, calendar note, respect for paying on time (TestHearthTax) |
| Hygiene that matters, baths, barber, wardrobe | Done | Prices, charm, remarks and smell-detection by hygiene; dingy tint; river washing; paid bath; barber and wardrobe menus with preview; wardrobe kit; new-look remarks (TestLookingAfterYourself) |
| Ale and drunkenness | Done | Merry/drunk/reeling/blackout levels, sway (respects shake setting), veer, stumbles, wild swings, blackout wake-up with lost coins, hangover eased by water and food, tipsy villagers sway and hiccup home (TestAleAndDrunkenness) |
| The post (letters, gifts, family recipes, post box) | Done | Thank-you notes, invitations, funeral word, recipe letters unlocking 7 dishes, missing-you and courtship notes, seasonal greeting; innkeeper keeps post until you own a house, then a flagged post box; journal Letters page; saved (TestThePost) |
| Odd jobs | Done | Six trades offer 3-hour shifts during work hours; pay from the employer's purse, skill training, relationship; once a day each; refusals for drink, blood, exhaustion, hunger, dislike, an empty purse (TestOddJobs) |
| Market day | Done | Starday: stall hours 8-15, villagers browse the stalls, player stall trade x1.6, calendar mark, morning note (TestMarketDay) |
| Washstand and bathtub | Done | Furniture kits; wash (hygiene, blood) and a 40-minute home bath; saved (TestWashingAtHome) |
| Fish traps | Done | Bench-made trap set in shallow water; overnight it takes eels, crayfish and bottom fish from that reach's stock (nothing if it's fished out); empty and reset; ice stops it; saved (TestFishTrap) |
| Ducks on the river | Done | Mallards (new sprites) on open water spring-autumn, paddle and dabble, fly off when approached, gone in winter (TestDucks) |
| Ice fishing | Done | Axe or pick cuts a hole in the ice ahead (stamina, wear); winter catch table with burbot after dark; holes block walking and close overnight; Wen ice-fishes; frozen bank spots explain themselves (TestIceFishing, TestFishSpotsFreeze, TestWenFishesTheIce) |
| Winter ice | Done | Shallows freeze from winter day 3, thaw in spring; boats frozen in; children slide; derived from the original river so saves and spells can't leave stray ice (TestWinterIce, TestSpellIceThawsAfterLoad) |
| Campfires and campfire cooking | Done | Firewood builds a fire outdoors; 8h burn, rain shortens; warmth, light; campfire station with four recipes; sit/cook/put out menu; saved (TestCampfire) |
| Blood on clothes | Done | Physical blows stain you; bloodied tint, status, lower charm, once-a-day remarks by role, Warden respect; washed by well, swim, rain, bath; not from sparring (TestBloodOnYourClothes) |
| Villagers carry lights at night | Done | Adults outdoors after dark carry torches, by moonlight; not children, indoors or by day (TestVillagersCarryLights) |
| Meal buffs | Done | Cooked dishes give a 12-hour buff: hearty (stamina regen), warming (cold), sweet (charm), fishy (bites); one at a time; HUD and sheet; saved (TestMeals, TestWarmingMealInTheCold) |
| Lightning strikes | Done | Storm bolts sometimes strike a tree in view: bolt particles, flash, tree felled, fire at its foot, villagers react (TestLightningStrikes) |
| Fetch | Done | Throw a stick from the pet menu outdoors; dogs and foxes fetch it back; affection for the first three a day; cats decline (TestFetch) |
| Waiting on a seat | Done | Interact again while seated: wait an hour / until noon / evening / morning; world simulated; refused near danger, in a brawl or when pursued (TestWaitOnABench, TestNoWaitingInDanger) |
| Crows and scarecrows | Done | Morning crows set back unguarded player crops and wait in the rows until approached; scarecrow item (bench) guards six paces; put up/take down; saved (TestCrowsAndScarecrows, TestScarecrowSaved) |
| Moon phases | Done | 16-day cycle of eight phases; full moon brightens nights (cloud permitting), new moon darkens; howling under a full moon; HUD and calendar moons; villager remarks (TestMoonPhases, TestMoonDrawing) |
| Goats and cheese | Done | Nanny goats from Gil (three coats, new sprites, bleat); daily feed and milking; cheese in the crock; hungry goats escape and are coaxed home with food; saved (TestGoatMilk, TestGoatGetsOut) |
| Sleeping out (bedroll) | Done | Bedroll item (store, bench recipe); unroll outdoors only; sleep/nap/roll up; rougher rest, cold without a fire, damp in rain; refused near wolves or when pursued; saved where it lies (TestBedroll, TestCampingDangerAndCold, TestBedrollSaved) |
| Wolves hunt wildlife | Done | Hungry wolves stalk, sprint and kill rabbits and deer; prey bolt from wolves and tire; pack feeds at the kill; crows; carcass with venison and hide, gone in a day; wolves no longer target insects (TestWolvesHunt, TestDeerCarcass, TestDeerRunFromWolves, TestWolvesIgnoreInsects) |
| Puddles and cold breath | Done | Deterministic puddle hollows on dirt, fields and cobbles fill with rain and dry out, sky reflection, rain rings, splashes and wet feet; breath puffs in the cold from people, horses and pets; visual particles use the ambient RNG (TestPuddles, TestBreathInTheCold) |
| Footprints in snow and mud | Done | Boot, hoof and paw prints in winter snow, muddy prints on dirt after rain (ground dries over hours), wet prints after wading; fade with age, faster in falling snow; depth-tested in 3D, drawn in classic 2D (TestSnowTrails, TestMudAfterRain, TestWetFeet) |
| Your own market stall | Done | Rent the common stall (5g/day), lay out goods, fair/cheap/dear prices; villagers walk over and buy with their own coin by taste, trade and purse; errands for trade supplies; regulars; mind for an hour or until six with a sales report; counter art shows the goods; day summary; saved; a child can mind it for a fifth of the takings (TestRentAndLayOut, TestStallCustomersBuy, TestStallTastes, TestStallSaved, TestMindTheStall, TestCommonStallOnTheSquare, TestStallMinder) |
| Arrangements (paid services) | Done | Weekly firewood, daily bread, daily garden watering; weekly payment from purse or bank; deliveries by post; lapse letters (TestArrangements) |
| Legendary fish: the Old King of the Wend | Done | One per world, autumn dawn in deep water from a boat, chronicle and renown, trophy over the Kettle's bar, saved (TestTheOldKing) |
| Writing letters to villagers | Done | Notes, apologies and love letters with postage; next-morning effects by relationship and grievance; replies (TestWritingLetters) |
| Supper guests | Done | Invite a friend for tomorrow's supper; serve a cooked dish (favourites count more); standing them up hurts (TestSupperGuests) |
| Attire reactions | Done | Clothing changes charm, prices and respect, with once-a-day remarks from strangers, children and Wardens (TestDressedTheirPart) |
| Little happenings (lost ring, cat up a tree) | Done | Morning chance of a small trouble; notices, findable ring and return reward, child waiting under the tree and rescue; saved (TestLittleHappenings) |
| Tavern brawls | Done | Drunk or hostile patrons fight late at the Kettle; reactions; Wardens or the player break it up; memories and notices (TestTavernBrawls) |
| Preserves and brewing | Done | Crock and barrel furniture, seven products from garden and forage, day timers, stronger drinks, saved contents (TestPreservesAndBrewing) |
| Treasure maps | Done | From barrows and the caravan; worded clue and rough map cross; hidden turned earth; dig with pick or axe for gold and loot; chronicle; saved (TestTreasureMaps) |
| Stove kit for home cooking | Done | Anvil recipe, placed like furniture, free to use at home (TestStoveKit) |
| Seasonal crops (pumpkins, strawberries, beans) | Done | Seeds in the store, sowing seasons, growth speeds, crop art by stage, harvests, three recipes, farming skill (TestSeasonalCrops) |
| Bard's songs and ballads about the player | Done | Original valley songs; ballad verses from real deeds once renowned; daily notice and listener familiarity (TestBalladsAboutYou) |
| Photo mode | Done | Rebindable key hides the HUD, brief hint, menus still shown when open (TestPhotoMode) |
| The player's own wedding ceremony | Done | Engagement schedules a restday wedding with notice, letter and guests; marriage when present in the chapel; second chance, then broken engagement if missed (TestLeftAtTheAltar, TestPlayerRomanceAndFamily) |
| Weddings and funerals | Done | Scheduled after marriages and deaths, announced, attended by those close (pews/altar, round the grave), priest's words, the player's attendance remembered (TestWeddingAndFuneral) |
| Sneaking and pickpocketing | Done | Sneak toggle lowers how far crimes carry (more from behind); pickpocket from behind or asleep with shown odds; caught = witnessed theft (TestSneakAndPickpocket) |
| Wildlife and hunting | Done | Rabbits and deer that flee, hunted by bow or blade for meat and hides, daily recovery, two recipes, hunting log (TestWildlifeAndHunting) |
| Performing at the inn | Done | Lute on the inn's stage, timing minigame, tips from the real audience, once an evening (TestPlayTheLute) |
| Friendship moments | Done | Two authored moments per villager (one per child) unlocked by affection, one a day, with keepsakes; progress in the journal (TestSharedMoments) |
| Hens and eggs | Done | Gil's flock lays into his crate; buy hens for your own yard, feed grain, collect eggs; saved with the animals (TestHensAndEggs) |
| Weather forecast | Done | Daily outlooks drive the weather; tomorrow's is known a day ahead (talk, evening notice) (TestForecastComesTrue) |
| Tavern dice game | Done | Three Crowns with villagers at the inn: stakes, best of three, coins and relationships change (TestThreeCrowns) |
| Tool wear and mending | Done | Wear per hit, reduced effectiveness when blunt, condition in the inventory, mending at the smith through the forge's ledger; saved (TestToolWearAndMending) |
| Foraging and fish species | Done | Daily seasonal forage near trees and in meadows; fish by the stock in the water, season, light and depth; log in the Codex; recipes (TestForagingAndFish) |
| Birthdays and calendar | Done | Birthday notices, wishes between villagers, double birthday gifts, ask to learn a birthday, journal Calendar page (TestBirthdays) |
| Player gardening | Done | Sow seeds on the village allotment or your own garden, water daily, harvest; saved (TestSowWaterHarvest) |
| Lessons and apprenticeships | Done | Children's lessons at the Archive on working mornings; apprentices matched by nature and family to a master, working at the master's side in the master's hours; come of age in the trade (journeyman if diligent); saved (TestLessonsAndApprenticeships) |
| Investigations and evidence | Done | Night thefts by desperate villagers and the player's unseen thefts open cases; clues (traces, sightings, motive, goods) derived from the real culprit, each fitting a set of people; Wardens gather a clue a day; the player takes a case, asks around, reads the Cases tab and accuses (confirmed); outcomes for right and wrong accusations; saved (TestNPCTheftInvestigation, TestUnseenPlayerTheftIsInvestigated) |
| Boats | Done | A rowboat on the Wend: board, row on water and under bridges, fish from it, go ashore at any bank; saved aboard or moored (TestRowboat) |
| Carts | Done | The village handcart: push, load/unload, sell from it in the square during market hours to villagers with coin; saved (TestHandcartPushAndSell) |
| Strays and pets | Done | A stray dog, the tavern cat and a wild fox; trust grows with one meal a day over 3–5 days; a pet is named, follows through doors, stays or goes home on command, guards you (dog, fox), brings finds, and leaves if neglected; saved; villagers remark on it (TestPetsTameFollowGuardAndSave) |

## Player systems
| Feature | Status | Notes |
|---|---|---|
| Contextual interaction wheel (~20 options) + typed conversation | Done | Talk, say anything, day, rumours, trade, give, compliment, apologise, threaten, spar, lessons, directions, rent, quests, courtship |
| Real-time melee: combos, heavy, dodge, block/parry, hitstop, knockback | Done | |
| Opinions of the player | Partial | Chemistry from the player's shown nature (fighter, devout, mage, wrongdoer) against each person's traits, plus individual chemistry; gifts and compliments scaled by it; tiring of chatter; admiration, fear, distrust, kinship or indifference in what people say of you. Still to do: more shown natures (craft, trade, music), shared experiences weighting (TestOpinionsDiffer) |
| Manners of speech | Partial | Thirteen manners from traits, role and upbringing; formal and rustic registers; hesitation, self-correction, changing the subject, cutting in, repeating directions, jokes, half answers completed on asking again, occasional misunderstanding never twice running; others describe a person's manner. Still to do: regional tongues' accents, manner shifting with mood and relationship (TestMannersOfSpeech) |
| Lasting moods and boundaries | Partial | Lows from loss and being left, weighted by closeness, lifting daily and faster with company; staying home, appetite, sleep and pastimes affected; friends call; sitting with someone; brightness from weddings, births, achievements and homecomings; unease after frights; asking for space, stranger privacy, thanks for respect and resentment for pushing; late-night guests sent home; hugs offered and declined; quieter greetings and fewer chats for reserved people, housemates and crowds. Still to do: anxiety and other conditions not tied to an event, NPC-to-NPC boundaries (TestLowMoodsAndBoundaries, TestNotEveryoneTalks) |
| Falconry | Partial | Glove and mews; kestrel or goshawk bought from the caravan; manning by carrying, lure training day by day, free flight, entering after three recalls; casting off, recall by training, hunger and fullness, sitting in trees, being lost; hunting rabbits, sitting on the kill and trading a scrap; daily feeding or she leaves; a falconry skill; drawn on the fist and in flight. Still to do: taking a young hawk from a nest, other quarry, falconers in the realm, hoods and jesses as items (TestFalconry) |
| The pigeon post | Partial | Named homing birds with homes in Thistledown or Kingsbridge; letters by bird to Kingsbridge, courier on by road for the real distance, replies back by courier and a Thistledown bird; caravan swaps the birds and fills the grain bin; hunger weakens; storms and weakness lose birds and letters (TestPigeonPost). Still to do: training young birds, ravens, writing to realm figures (TestPigeonPost) |
| Picking up small animals and small children | Partial | Pets, hens, lambs, kids, rabbits, ducks and hedgehogs answer by trust, ownership and kind; lambs' mothers follow and bleat; children by kinship, familiarity and a trusting parent's leave; comfort, dozing and fretting; parents chasing and raising the alarm when a child is carried off; slower walking and no fighting, casting, jumping, climbing or swimming with full arms; held at the chest; parents carrying babies. Still to do: carrying on the back or in baskets, NPCs carrying pets, injured companions or goods by hand (TestPickingUpLittleOnes) |
| Rare gifts: Beastspeech, Appraisal, Earthsense, Presence, Night Sight, Second Breath | Partial | Born with one (one in forty), taught by a villager who has it over three days, or granted by SIN; animal feelings from real state; item magic read without history; buried things and sinking mud felt nearby; people behind walls felt at a mana cost; night brightened; faster healing. Still to do: Far Hearing, Concealment, Binding, enhanced movement, famous practitioners in the realm (TestRareGifts) |
| Magical gift: strength, waking and exhaustion | Partial | A creation choice of strong, modest, faint or no gift; sleeping gifts woken over days of lessons with Mira; weaker spells, higher costs and slower mastery for weaker gifts; no casting but more stamina and faster hardiness without one; being spent when mana runs dry (no casting, short breath, running hurts). Still to do: knightly magic institutions, regional magic cultures, individual specialisations within an affinity (TestMagicalGift) |
| Belief, lies and Truthsense | Partial | Every answer marked honest, lie, sincere mistake, guess, holding back, refusal or misunderstanding; lies only from motives (a thief's denials and night account, dislike hidden by fear or politeness); out-of-sight whereabouts guessed from the hour and sometimes wrong; Truthsense (rare, innate one in fifty or taught by a hidden practitioner in two valleys in five) senses the kind of statement but never the truth, costs mana, grows with use, shimmers on a lie. Still to do: lies about possessions and relationships, NPC truthsense advisers in the realm, others reacting when they learn of it (TestTruthAndTruthsense) |
| Tongues: foreign speech, learning, pilgrims and interpreters | Partial | A tongue per kingdom (Common at home); lines heard word by word as far as you know the tongue, consistent foreign words, names kept; little shared tongue limits what's understood; learning by talk and daily lessons; levels on the character sheet; a foreign pilgrim every ninth day; the scholar and caravan master interpret close by, with gaps. Still to do: books and writing in other tongues, sign language, dialects, isolated communities (TestTonguesAndThePilgrim) |
| Arranging meetings and other requests in plain words | Partial | Meetings by place and time parsed from what you say, refused for strangers, missing details, small hours, working hours, far dates and double bookings; the person really goes, waits an hour and greets you; standing them up costs liking and is remembered and mentioned; illness, storms or being caught up cancel it and they tell you why; supper invitations, gifts and sending someone away by words. Still to do: asking for training, building help or an expedition by words (TestArrangingToMeet) |
| Speaking aloud: a speech bar, earshot, volume, addressing and turn-taking | Partial | Enter or / opens a bar; typing never reaches movement or the hotbar; whisper, say, call and shout with distances; walls, crowd, music, rain, storms and old age cut hearing; sleepers wake only to shouts; addressing by first or full name, surname, nickname, trade or spouse terms at the start or end of a line; group questions answered by one chosen by knowledge, availability and liking; facing decides an unaddressed line; half-heard lines asked again; night shouting annoys; pronouns follow the last person discussed. Still to do: other languages, NPCs joining in a group talk, places as conversation context (TestSpeakingAloud) |
| Household furniture and utensils with uses | Partial | Bench seats two, writing desk for letters at home, storage crate, cooking pot needed over a campfire, rush basket for more from the wild, alongside beds, tables, chairs, stools, chests, wardrobes, shelves, bookcases, lamps, washstands, bathtubs, crocks, barrels and stoves. Still to do: plates, bowls and cups, jugs, mirrors, cabinets (TestHouseholdThings) |
| Wool, weaving and woollen clothes | Partial | Fleece spun by hand into yarn; a loom (bench-made furniture) weaves cloth and blankets; a needle (made or bought, kept) to sew a tunic, cloak or hood by hand; woollens warmer than leather and other cloaks; a blanket for nights out. Still to do: dyeing, wear and mending, linen, trousers, dresses, gloves, a village tailor (TestWoolToClothes) |
| Shops sell only what was made or brought; searchable crafting list | Done | The store's back room filled by the caravan only, its shelves from the back room only; the smith, baker and Kettle produce from materials; the crafting list searches products and ingredients, filters to what you can make, and shows yield, work, value, uses and family-recipe origin (TestStoreStockedByTrade, TestCraftCatalogue) |
| Privies, the call of nature and the realm's sanitation | Partial | A discreet need that grows with time and drink, slows you a little when urgent, and is never worse; privies beside houses and the Kettle placed away from the well, the river and the paths; chamber pots by beds; stepping behind the trees in the wilds only with cover, privacy and away from water, never among the houses; realm settlements with works by size and wealth (pits, privies, drains and bathhouses, conduits and garderobes) that rise and fall with prosperity and change how fevers start and spread. Still to do: villagers using the privies, a privy you build, bathhouses you can visit (TestPriviesAndTheWilds, TestRealmSanitation) |
| Brewing: home brews, aging and souring, and the Kettle's casks | Partial | Ale, gruit, bramble wine, mead and cider brewed over days in a barrel that must be scrubbed with water between brews; fresh brews turn to vinegar if left, mead and wine age to fine; a brewer's extra mug; juice and herb tea without a barrel; the Kettle's ale brewed by Marta in two casks from pantry grain (Gil delivers, the caravan brings malt), no restocking from nowhere; imported wine and beer. Still to do: player taverns, brewing as an NPC trade elsewhere, regional brews in other towns (TestHomeBrewing, TestKettleBrewsItsAle) |
| Water, flasks and the flux; living off the land | Partial | Flasks emptied and refilled (wells clean, the river not); drinking at the water's edge; water risk by open river, village reach, pools and foul ponds; the flux some hours later (thirst ×2, no immunity); boiling at a campfire or stove; Radiance purifying; a watering can of twelve; daily wild finds (sticks, flints, loose stones, reeds, nettles that sting and die back) capped by place; hand crafting anywhere (cord, flint axe that blunts ×3, rush torches, reed trap, rush mat, lean-to); a lean-to that keeps the rain off you and your bedroll; feeding a campfire. Still to do: buckets, barrels and clay pots, rain catching, wells and springs found in the wild, tents and cabins in the wild, NPCs living off the land (TestWaterAndTheFlux, TestWildFinds, TestMakingDoInTheWild) |
| Mounts: horses, ponies, donkeys, mules, tack, packs and stables | Partial | Four kinds with their own paces, loads, stamina, nerve, stubbornness, footing and keep; bridle, saddle, saddlebags and pack saddle (crafted or bought) with effects; training on the lead rein; leading; tiring and rest; throwing at wolves; balking; mud; Gil's stable at two coins a day; the caravan's pack mule stabled at Gil's. Still to do: mounting animations, mount injuries and water, cart harness, other travellers' animals (TestMountKinds, TestStablesAndTheCaravanMule, TestMountFrightAndMud) |
| Sinking mud and mud after rain | Partial | Rare sinking mud on soft river banks with warning posts; sinking by care, struggle, running and armour; stamina; stuck past the waist; floating out by keeping still; calling a villager to haul you out; a rope to an anchor; villagers path round it and warn you; mud slows paths and fields after heavy rain. Still to do: scree, slippery rocks, thin ice, steep slopes, dense undergrowth (TestSinkingMud) |
| Smell | Partial | Scents from real states (bakery, Kettle, fires, burning fields, flowers, animals, damp, spoiled food, the unwashed, drink, carcasses) carried by a shifting wind and kept in by walls; the player notices with a rough direction, rate-limited; villagers react (hunger, distaste, decay, smoke alarm from afar); wild animals smell you from downwind; carrion birds gather at carcasses. Still to do: magical smells, dogs tracking, villagers investigating a smell (TestSmellOfBread, TestNoticingSmells, TestDeerSmellYou, TestCarcassSmellAndCrows) |
| Varied trees, stumps and regrowth | Partial | Per-tree size, girth, crown, lean and limbs, ancient and ailing trees; felled trees leave stumps, saplings follow and grow over 60 days; timber by size; young trees hold no nests or apples and aren't climbed or felled; woodland for the birds counted by tree size. Still to do: forest kinds by climate and soil, bark, resin, nuts and seeds, squirrels (TestTreesDifferAndRegrow) |
| Jumping, climbing trees and falls | Partial | Jump key with standing and running jumps; clears low fences by kind, gates, troughs, hutches, stumps, ditches and narrow streams; refuses tall things, wide water and crags upward with reasons; drops off crags with fall damage and a chance of a leg wound; ice slips; reach from breath, armour, leg wounds, people, athletics skill and Gale magic. Tree climbing with a climbing skill, arm and leg wounds, rain and tiredness, slips that fall from height, nests seen close and birds seen from the branches, climbing down or jumping, felled trees bringing climbers down. Still to do: ladders, ropes, rock faces, walls and rigging, NPCs jumping and climbing, falling from great heights in the mountains (TestJumping, TestJumpOffACrag, TestGaleJump, TestClimbingTrees) |
| Building plans and builders | Partial | Eight small buildings marked out as plans in build mode with a whole-building preview, sites that need every material delivered and every hour worked (yours or a hired builder's, paid daily, quits unpaid), visible stages (stakes, footing, frame and boards, rafters), real owned buildings when finished with fittings, your own rent-free market stall, giving up returns unused materials, saved. Still to do: altering finished buildings (rooms, windows, doors, roofs), large modular structures, builders fetching materials (TestBuildingPlans, TestOwnMarketStall) |
| Build mode | Partial | K or the hammer button: a left-side panel of buildables in kinds (recent, favourites, fences, gates, animals, yard, furniture, storage, lighting, all), search, can-build filter, a ground cursor with a see-through green/red preview and the reason, turning, building from kits or on the spot from materials with a hammer and time, taking down to the kit, warnings for occupied pens and full chests; the world runs on meanwhile. Still to do: walls, floors and roofs (TestBuildMode) |
| Connected fences and fence kinds | Done | Fences and gates are low-poly geometry built from their neighbours (posts, rails, wattle, boards, stakes, stones, bars; corners, T-junctions, crossings, end posts, gates in line, open and shut); eight kinds with their own escape rules, rot and mending; snow and rot looks; benchmark scene (`-script fences`) (TestConnectedFences, TestFenceKinds) |
| Fighting styles, masters and apprenticeships | Partial | Five styles that change real fighting rules, techniques learnt by degrees, masters with histories seeded in the valley, asking who teaches, refusals, philosophies, trust, hour-long lessons, a training post, sparring as a lesson, teacher feedback from the real state, hidden aptitude, surpassing a teacher, fading, villagers training each other, lost and rediscovered techniques, a treatise for the lost art, the journal's Arts page. Still to do: inventing styles, schools and monasteries, competitions and titles, style animations (TestFightingStyleMasters, TestStylesChangeTheFight, TestVillagersFightWithTheirStyle, TestLearningFromATeacher, TestMastersStudentsAndLoss, TestVillagersLearnFromEachOther, TestEmberTreatiseAndJournal) |
| Weapon types | Done | Sword, greatsword, dagger, axe, pickaxe, hammer, war hammer, spear, staff, wand, bow, crossbow, fists, relic blade |
| Innate magic: 6 affinities × 2 spells with environment effects and mastery | Done | |
| Valor (Arcana+Vigor+Resolve), base/equipped/temporary, Insight readings with suppression | Done | |
| Diminishing returns vs weak enemies | Done | |
| Warden ranks | Done | Rank 1 via the prologue; higher ranks by the Captain's exam once your Valor qualifies |
| Crime: theft, trespass, assault, vandalism; 5 notoriety levels; fines, jail, resisting, knights | Done | |
| Sparring duels | Done | |
| Inventory with categories, 10-slot hotbar, equipment slots, character sheet | Done | About 70 items, not 1000 |
| Shops with dynamic prices, relationship discounts, refusal | Done | |
| Mining, logging, fishing, harvesting | Done | |
| Crafting stations / recipes | Done | 31 recipes at anvil, furnace, oven, stove and workbench; timing game, skills, masterworks |
| Building / settlements | Partial | Buy a house, build and arrange furniture; you can't construct new buildings |
| Companions / party | Done | Up to two villagers follow you, sit with you, fight beside you, regroup across maps, keep their own needs |
| Mounts, swimming, climbing, gliding | Partial | Horses (buy, ride, whistle), swimming for everyone, Sylph water-glide; no climbing |
| Carrying and gripping props and people, restraints | Done | Hand prisoners to the Wardens; prisoners persist |
| Survival needs | Done | Hunger, thirst, energy, hygiene and warmth (seasons, night, rain, snow, swimming; roofs, fires, cloaks; some peoples feel it less) with 4 difficulty settings |
| Wounds by body part, bleeding, scars, lost limbs, prosthetics | Done | |
| Illness | Done | Colds, fevers, the wasting fever; contagion, healers, medicine |

## Content and story
| Feature | Status | Notes |
|---|---|---|
| Prologue questline (7 stages + boss) | Done | |
| Emergent personal requests (7 kinds) with expiry and broken-promise memory | Done | |
| Chapters I–XII | Not started | |
| Bosses | Partial | 2 (Hollow Alpha, the Vault-warden) |
| Enemy types | Partial | Grey wolf, Hollow wolf, Hollow Alpha, Kingsbridge knight |
| Journal (quests, people, codex, chronicle, family, deeds), world map with fog of war, minimap | Done | |
| Achievements | Done | 21 deeds in the journal, recorded with the day you first did them |
| Books and libraries | Done | Books compiled from the generated history; the scholar writes seasonal chronicles |
| Multiplayer | Not started | Not advertised |

## Saving and settings
| Feature | Status |
|---|---|
| 3 slots, versioned JSON, atomic write, `.bak` recovery | Done |
| Persists NPC positions, needs, memories, relationships, knowledge, inventories, stocks, terrain changes, quests, crime | Done |
| Off-screen time | Changed: time does not pass while the game is closed (bounded, deterministic) |
| Settings: display, scale, VSync, frame cap, 4 volume sliders, shake, reduce flashing, name tags, text speed, day length, fire spread, FPS counter | Done |
| Colour-blind indicators, subtitles options, NPC density | Partial: sound captions and colour-blind markers (low-need warnings, crafting window edges); stats already use shapes. No NPC density option |

## Everwoven specification coverage

How the current build measures against the full Everwoven specification (*The Living Realms*, SIN, master requirements and the Diamond/Pearl visual lock). "M#" is the milestone in [DEVELOPMENT_ROADMAP.md](DEVELOPMENT_ROADMAP.md) that delivers or extends it.

| Area | Status | Where it lands |
|---|---|---|
| One-click Windows exe from GitHub (no installer, zip or runtime) | Done | Release link in README; built and self-tested by CI |
| Diamond/Pearl presentation (16 px tiles, chibi sprites, elevation, DS camera) | Partial: real 3D renderer in place (software rasteriser, fixed raised perspective camera, low-poly terrain with stepped ledges, water with painted shorelines, plank bridges, 3D buildings with full-storey facades, gabled roofs, chimneys and a chapel tower, cutaway interiors, projected shadows, painted billboard trees and 1:1 sprites in one depth buffer). Still to do: redrawn furniture, more architecture types, portraits, animation sets, the rest of the UI | M1, M2 |
| Layered sprites with visible armour, cloaks and injuries | Done (helmets, armour, cloaks, shields, sheathed weapons, bandages, lost and iron arms) | M2, M4 |
| Terraria-style hotbar, HUD with gold coin | Done (10 slots, wheel, number keys; HUD redone in slate and gold with a portrait, bars and needs; minimap drawn from the painted ground with a facing arrow) | M2 |
| Carrying objects, downed state, gripping and carrying characters, restraints | Done | M4 |
| Survival needs: hunger, thirst, fatigue, hygiene, temperature | Done | M4 |
| Persistent NPC identity, memory, relationships, schedules | Done at village scale | M3 extends to a continent |
| Village population setting | Done (Quiet, Normal, Bustling: settlers arrive up to 135% of the founding size, or unattached newcomers move away to real towns of the realm below 75%; the founding villagers and anyone close to you stay) | M3 |
| Simulation levels of detail (4 levels) | Partial (3 tiers inside one village) | M3 |
| Chunked world streaming, very large world | Not started | M3, M6 |
| Calendar: months, seasons, years | Done | M3 |
| Data-driven content and mod folder | Not started | M3 |
| Continent, kingdoms, 25 biomes, generated settlements | Partial (generated continent, 5 kingdoms, ~35 settlements, 16 biomes, simulated and mapped; only the valley is walkable) | M6, then M11 |
| World history generation and chronicle | Done (deep history, live chronicle, remote news marked known only when it arrives) | M6, M12 |
| World map with fog of war, markers, notes | Done (valley map with fog of war; realm map of known places and wars; up to 40 pins with written notes, shown on the minimap, one can be followed with an edge arrow and distance) | M6 |
| Travel: horses, carts, boats, swimming, climbing, flight | Partial (horses, swimming, Sylph water-glide; no carts, boats or flight) | M6, M9 |
| Families, genetics, childhood, ageing, death, inheritance, descendants | Done (including the player: you age and die, and can continue as your grown child or start a new life in the same world) | M7 |
| Romance and marriage (adults only) | Done | M7 |
| NPC knowledge with sources, rumour distortion, lies and secrets | Done (every piece of hearsay records who told whom; stories grow and can blame the wrong person; culprits keep quiet and lie; ask "how do you know?") | M8 |
| Typed natural-language conversation (offline) | Done (intent reader grounded in each villager's knowledge; no generative model) | M8 |
| Regional fame and rankings | Partial (fame in Thistledown and Hearthmoor; ranking of renowned adventurers) | M8 |
| 11 races with lifespans and racial powers | Done (lifespans, passive gifts and an active power each) | M9 |
| Magic profiles and 40 disciplines, training, schools, transformations | Partial (every person has a magic profile with rare gifts; 6 affinities × 2 spells for the player) | M9 |
| Injuries by body location, missing limbs, prosthetics | Done | M4, M9 |
| Dungeons, archaeology and collecting | Partial (one generated vault complex under the ruined watchtower, different per world, with beasts, a guardian, strongboxes and dig sites; 6 kinds of Dominion finds to dig up and donate to the Archive for lore and fame; one dungeon only) | M9, M12 |
| Seven original relics | Done (each hidden where its generated history says; different per world) | M9 |
| Banks, regional prices, businesses, hundreds of jobs | Partial (Oswin's strongbox: deposits with interest, loans and debt; 13 working occupations; prices that move with wars and plagues; no businesses rising and failing) | M10 |
| Crafting with quality, cooking/fishing minigames | Partial (crafting timing game with masterworks; fishing has a strike and a tension fight; no cooking minigame) | M10 |
| Housing, building and functional furniture | Partial (buy or inherit a house; 10 furniture kits that work; no construction) | M10 |
| Crime, witnesses, wanted levels | Done at village scale | M11 adds evidence and investigations |
| Prisons with prison life and escapes | Done (sit out the sentence, work it off, talk to other prisoners, bribe a night warden, pick the lock; escaping makes you wanted again) | M11 |
| Kingdoms, politics, wars, guilds, adventuring parties | Partial (simulated at realm scale; join any guild Thistledown has heard of by letter, with admission rules, seasonal dues, four ranks and a real benefit for each of the six kinds; join a party by letter and ride out with them for days while the valley goes on; no part in politics or wars yet) | M11 |
| Festivals | Done (four seasonal festivals with decorations, a contest each for three of them (flower crowns, a timed footrace, a supper dish), a winner every year whether you enter or not, Longnight gifts from friends; plus the Restday evening dance) | M12 |
| Event engine, generated quests, books, libraries | Partial (7 emergent request types; generated library) | M12 |
| SIN: activation, console, editors, god mode, spawning | Done | M5 |
| SIN: history and fate editors, rewind, alternate realities | Done | M13 |
| Settings screen | Done (seven sections with toggles, sliders and choices, and a description of what each setting changes) | M14 |
| Accessibility (text size, colour-blind, subtitles) | Done for reading (shake, flashing, rebinding, volumes, sound captions, colour-blind markers; Large text doubles speech, conversation, books, captions and notices; menus, the HUD and the journal stay at standard size) | M14 |
| macOS and Linux builds | Not started | M14 |

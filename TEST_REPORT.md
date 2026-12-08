# Test report — v0.3.0-pre

Environment:
- **Automated tests** run on Linux (headless), on the same game code that ships in the exe.
- **Windows self-test** runs on a clean GitHub-hosted `windows-latest` runner, with no audio device and a 1024×768 desktop.
- **Visual checks** come from headless screenshots of scripted scenarios (`go run ./cmd/everwoven -script tour|ui`).

## The Seven Threads (THREADS)

| What is checked | Test | Result |
|---|---|---|
| Seven threads with their names; 69 powers, 207 moves, each complete and none the same effect as another in its power; one unique power; nothing ever chooses the Awakening for someone; no two move icons alike | `TestSevenThreadsCatalogue` | **Passed** |
| Every one of the 207 moves is cast by a player who has it, in front of a villager, a rabbit, a crop, a candle and water: each either works (and takes its cost) or refuses with a real reason. None is a placeholder | `TestEveryMoveCasts` | **Passed** |
| Flame Touch lights a candle, warms you, and starts no grass fire | `TestFlameTouchLightsACandleNotTheGrass` | **Passed** |
| Water Bend fills flasks and waters a crop; a growing move brings the crop on | `TestWaterAndGrowth` | **Passed** |
| A ward stops a blow; stone skin takes part of it; a reversal sends magic back once; two counters don't loop | `TestWardsReversalsAndSkin` | **Passed** |
| Haste and roots change speed; statuses run out; poison works over time | `TestStatusesChangeHowPeopleMove` | **Passed** |
| Cloud Calling brings rain, and the sky goes its own way again after two hours | `TestWeatherMagicFades` | **Passed** |
| Blink moves you; Passage goes home or says why not; Beast Form makes a wordless wolf that turns back | `TestBlinkPassageAndForms` | **Passed** |
| Memory Veil takes a theft out of a villager's memory, kept aside; Deep Restoration puts it back | `TestMemoryVeilAndRestoration` | **Passed** |
| Living Trace names a rabbit to the east; Dispel Touch takes magic off you | `TestLifeSenseAndDispel` | **Passed** |
| Lie Sense: nothing without it; a culprit's own story felt as a lie with it | `TestLieSense` | **Passed** |
| A made life of Flame has Blaze, and its Move II is the old firebolt; a born life's power is fixed from birth | `TestFirstSpellsKeepTheirKeys` | **Passed** |
| A move put on the hotbar casts from it | `TestMovesOnTheHotbar` | **Passed** |
| Over eight worlds Mira has Discrimination, exactly one Awakening holder exists, and awakened villagers stay rare (about 0.5% of grown people besides Mira, measured over twelve) | `TestMagicIsRare` | **Passed** |
| The registry survives a save and load without a second holder; the Awakening can't be granted; its holder's death leaves nobody; SIN can make one, recorded as made; Awaken wakes a villager's own power | `TestAwakeningRegistryHolds` | **Passed** |
| Statuses on you and on a villager, your power and Mira's survive a save and load | `TestThreadsSurviveASave` | **Passed** |
| A farmer with Blaze sets about a wolf that comes for him with his fire; with Ocean he waters the rows by day, once in half an hour | `TestVillagersUseTheirPowers` | **Passed** |
| You can't ask for magic you don't know of; a friend owns to Healing Star; asked, he heals you and is paid; as a favour, it's owed and a gift squares it; someone who dislikes you refuses; seeing someone cast is knowing | `TestAskingForMagic` | **Passed** |
| Asked in your own words, a villager owns to a power and offers what it can do for you | `TestAskingForMagicInYourOwnWords` | **Passed** |
| Nobody holds a Law at the start; none can be woken or granted as a power; the keeper grants Truth; a mistake isn't a lie; a lie under a mark is noted, then judged when judgement is pronounced; stone stays still and takes no blow; dispelling can't undo it but the keeper can; Patience's dominion judges the first blow and not the answer; removing the Law takes its marks; the record is saved | `TestLegendaryLaws` | **Passed** |
| Peace ignores a death he didn't cause and judges one by his own hand; Silence ignores another's deed and takes his voice for telling yours; Purity judges a kept Hollow shard | `TestLawsJudgeRealDeeds` | **Passed** |
| A mastery move gathers; a blow breaks it and costs half; left alone it's cast, and it's in your story with magic | `TestMasteryMovesCanBeBroken` | **Passed** |
| An awakened villager who sees you cast comes over and owns to their power | `TestFellowPractitionersApproach` | **Passed** |
| Rewinding three times undoes a made holder, a Law, an enchantment and a status, and leaves the one natural holder | `TestMagicRewinds` | **Passed** |
| The search for the Awakening: a deep gift lessons can't wake, Mira stops charging, a parent begins, hears where, saves and books the first leg from home, books on toward the lead, and there the holder wakes it as the child's own power, with a passage home booked; an unaware holder, a dead one and a wrong town each end it differently | `TestTheSearchForTheAwakening` | **Passed** |
| The kingdoms' magic is uneven, with few knights and academies only where wealth and knowledge are; a woken villager is offered a place; you're offered one, join in the capital and draw one wage a season; a season at an academy wakes a gift but not a deep one | `TestMagicAcrossTheRealm` | **Passed** |
| A healer booked to meet you at the well comes at the time and heals you there, for the agreed fee | `TestScheduledMagicService` | **Passed** |
| A frost service costs the practitioner reserve and you coin, can't be had again at once or from an empty reserve, and food kept cold spoils far less; magic stays uncommon and the herbalist and the passages remain | `TestMagicalEconomy` | **Passed** |
| A warden beats a beginner with Flame Touch; an advanced practitioner of Great Thunder with a full reserve gets the better of him; with an empty reserve, not | `TestCombatFairness` | **Passed** |
| Sixty years without you: woken people stay few, the Awakening isn't duplicated or replaced, nobody gains a Law | `TestMagicStaysRareOverTheYears` | **Passed** |
| Magical teamwork: in a fight a healer heals the worse-off companion, a warder wards a hurt ally, the badly hurt get away | `TestMagicalTeamwork` | **Passed** |
| Magical builder: Earth Creation or Gravity adds three hours to a shift from the builder's reserve; another power adds nothing | `TestMagicalBuilder` | **Passed** |
| Magical sailor: becalmed, a ship loses a day; with a wind-worker aboard it doesn't, at a cost to their reserve | `TestMagicalSailor` | **Passed** |
| Riding with a little one: up in front in your arms, only saddled and sound; slower, tiring sooner, no gallop; a fright and you get down holding them; still held after a load | `TestRidingWithALittleOne` | **Passed** |
| Riding two up: a friend yes, a stranger no; no grown passenger on a pony; a child only with a parent's leave, then no gallop; slower, kept through a load, let down with thanks, asks down after hours; a fright throws a grown passenger but not a child | `TestRidingTwoUp` | **Passed** |
| Children taken in: parents both dead and nobody grown at home, a grandmother takes them in and stands as parent; with no kin, a household that knows them; lessons go on unseen, and at home with no teacher; an old widow alone goes to her son | `TestChildrenAreTakenIn` | **Passed** |
| Households change: the dead come off the roll; a crowded couple moves out with their child to a house of their own; nobody single is turned out | `TestHouseholdsChange` | **Passed** |
| Three hundred years, three worlds (EW_STABILITY=100,300 EW_SEEDS=7,8,9): 18–19 people throughout, 2–15 births each fifty years, households 5–9, no child ever left alone, every school-age child at lessons, the valley's woken people 0–2. Family lines narrow over time (to 2 surnames in one world by year 250, as marriages merge them) | `TestLongTermStability` (measurement) | **Measured** |
| Your family moves: told two days ahead, the old house's people due to say goodbye; on the day the family, your bed or cradle go to the new house and you're walked there; the old house keeps its people; the new neighbours come to say hello, once | `TestYourFamilyMoves` | **Passed** |
| Parents on expeditions: with a baby, both won't go; with an older child, left with a trusted friend and home again with a parent; with nobody to mind them, the parent says no | `TestParentsOnExpeditions` | **Passed** |
| Babies fed across worlds: the baby-care and fishing-outing tests pass in five born worlds (seeds 777–781, EW_TRYSEED), where before only world 777 did; a mother resting or asleep upstairs comes down to feed her baby | `TestBabiesAreCaredFor`, `TestFamilyOuting` | **Passed** |
| You orphaned as a child: with nobody willing and no kin, nobody takes you in and nobody new appears; a generous neighbour who knows you does; your birth parents kept, the guardian stands in, their home is yours, they're among your carers, kept through a load | `TestYouCanBeOrphaned` | **Passed** |
| Missing people: lost unseen, missing not dead, spouse still married; six years still hoping, seven taken for dead (the drowned counted dead then, the spouse freed); one who lived walks home after ten years to a spouse married again; SIN /missing shows the truth; dying far from home widows the spouse | `TestMissingPeople` | **Passed** |
| Help after a death: a father dies leaving a little one; the widow's mother sends coin and, widowed and alone, moves in; a neighbour brings bread from her pantry | `TestHelpAfterADeath` | **Passed** |
| Parents separate: a bad season that mends ends nothing; a soured year does; the owner stays, the other moves out, the child stays home with both parents on record, the history kept, both free to marry | `TestParentsCanSeparate` | **Passed** |
| Trades change hands: a kept bakery stays kept; the baker dies, the bakery stands vacant and her grown heir takes it up; with only a child heir and nobody else it waits; someone poor a year takes it; nobody invented | `TestTradesChangeHands` | **Passed** |
| A child given up: a mother alone with bread in the house keeps her baby; with nothing and nobody to take the baby she keeps them; with the chapel's priest one who'd take a foundling, the baby is left there and raised by him, her motherhood on record | `TestAChildGivenUp` | **Passed** |
| A child taken: a decent person in the same straits never takes one; a hard one does; the child stays themselves; an outcome follows from the world (in the test world, the family paid and the child came home) | `TestAChildTaken` | **Passed** |
| You can be taken: the same chance if you're out alone; pulled back in at the door while your taker is awake and near; you slip out while they sleep | `TestYouCanBeTaken` | **Passed** |
| Asking where you came from: given up at the chapel door as a baby, you can't ask until about eight; a stranger can't say; the priest knows only the door; your mother tells you | `TestAskingWhereYouCameFrom` | **Passed** |
| A ward inherits: a woman with no husband or children who raised a child leaves her house to that child | `TestWardsInherit` | **Passed** |
| The realm is people: every settlement's count is its living people, before and after three years; people are born out in the realm to mothers on record, each birth with its place; a family moves whole; settlers on a founding camp; the people survive a save | `TestTheRealmIsPeople` | **Passed** |
| The realm's size, people or counts: the same world over 150 years gives the same populations as before (46,615 → 44,985 → 46,692 → 47,649); over 20 years 37,240 births, 25,137 deaths of age, 6,321 arrivals and 4,009 hard-times deaths squared off | measurement | **Measured** |
| Every key at every age: each action pressed through the player's own bindings as a newborn, a toddler, a child, an adult and an elder; the journal, map, time, pack, character sheet and pause open and close (Esc, and their own key) without the next menu opening; every other key does something or says why not; the player moves afterwards | `TestEveryKeyAtEveryAge` | **Passed** |
| Keys after a save and a load: T, U and M open the time menu, the baby's journal and the map | `TestKeysAfterSaveAndLoad` | **Passed** |
| Rebinding: T is time, not sneaking; a key taken from another action moves off it with a message; no two actions in play share a default key; an old settings file is brought up to date once; a key the player chose is kept | `TestRebindingKeys` | **Passed** |
| Focus comes back: after speaking aloud, the time menu, the build menu and the pack, the player moves again | `TestFocusComesBack` | **Passed** |
| A baby carried to bed: two days at home watched tick by tick; the baby moves only in someone's arms, is picked up and laid down only within reach, and is laid in the cradle by someone at its side (about thirty times each way) | `TestBabyCarriedToBed` | **Passed** |
| A baby with nobody: not moved, not carried, not put in a cradle, nobody made up; asleep where they lie when worn out | `TestBabyWithNobody` | **Passed** |
| Sleeping in bed: every kind of bed, single and double, with sleepers drawn with the bed; a face on the pillow, nothing of the sleeper below the blanket's edge but their hands, two sleepers well apart, an empty bed empty | `TestSleepingInBed` | **Passed** |
| Into bed and out: sitting on the edge, lying down, lying; sitting up awake; a stretch on getting up, standing still a moment before setting off | `TestIntoBedAndOut` | **Passed** |
| A baby in the cradle: drawn lying in it, face on its pillow, not on their own; an empty cradle empty | `TestBabyInTheCradle` | **Passed** |
| The valley's birds are the country's own count of them, each with its own place in its part of the valley; walking the valley end to end makes and takes away none | `TestBirdsAreTheValleys` | **Passed** |
| Birds go up from anyone coming close, and grow used to someone about their place who leaves them be | `TestBirdsTakeFlight` | **Passed** |
| Birds roost at dark and shelter in heavy rain; owls the other way round | `TestBirdsKeepHours` | **Passed** |
| Water birds live on the valley's water | `TestWaterBirdsOnWater` | **Passed** |
| The birds are saved: the same birds, homes and flocks after a load; a damaged save refuses to load | `TestBirdsAreKept` | **Passed** |
| Birds fly up over roofs and tree crowns, not through them | `TestBirdsFlyOverThings` | **Passed** |
| A flock lands spread out, and follows one of its own down to feed | `TestFlocksKeepTheirSpace` | **Passed** |
| The valley isn't crowded: a few hundred birds in all, land animals within what it holds, about five birds on a screen | `TestTheValleyIsNotCrowded` | **Passed** |
| An animal stops and watches before it runs, head up and facing you; standing still a way off, it settles | `TestAnimalsWatchBeforeTheyRun` | **Passed** |
| Running puts animals up from further off than walking; creeping gets you nearer | `TestRunningScaresThemSooner` | **Passed** |
| The villagers frighten animals as the player does | `TestOthersScareThemToo` | **Passed** |
| Animals grow used to someone, and only to them; one that's been chased is warier | `TestAnimalsGetUsedToYou` | **Passed** |
| Ducks are the valley's own; pressed, they fly to other water rather than vanishing; frozen water drives them off | `TestDucks` | **Passed** |
| Hedgehogs come out of their own nests at dusk and go back into them at first light | `TestHedgehogsAtDusk` | **Passed** |
| Furniture drawn at the game's own scale with shadows; chairs facing four ways; a candle on a table, on the wall or on a stand; something put down on a table lies on its top, and stays over a save | `TestFurniture` | **Passed** |
| The furniture inspector notices a piece placed over another, and reports what it is, its footprint, whose it is and how it's placed | `TestFurnitureInspector` | **Passed** |
| A baby knows their family: Mum and Dad named as such, in the family tree; their age reads in days, then months; the baby HUD and the family tree pages draw | `TestBabyKnowsTheirFamily` | **Passed** |
| A content baby held a good while at home is put down to play, somewhere safe, on the floor; on the floor they can roll and scoot, and the next milestone shows | `TestBabyPutDownToPlay` | **Passed** |
| Births across the realm (controlled): a capital, a village, hill country, a desert town, rented rooms, a family with no roof, a founding's camp; each the real household's child at their real home, nobody made up, the valley's people not told, the baby fed there | `TestBirthsAcrossTheRealm` | **Passed** |
| Births follow the people: 3 worlds, 120 births chosen day by day from 52,092 eligible pregnancies; by kind of place, home and kingdom within 4σ of the pregnancies' own shares; valley chosen 0 times, expected 0.0 | `TestBirthsFollowThePeople` | **Passed** |
| The birth is where she is: a household that moves and gets there before her time has the child there; the place left is never made live | `TestTheBirthIsWhereSheIs` | **Passed** |
| A birth on the road: a household still travelling when her time comes has the child by their cart on the road, recorded there; days later they arrive where they were going, the baby with them, the road let go | `TestABirthOnTheRoad` | **Passed** |
| A place never walked, made live for a birth: its people as the realm had them that morning, nobody added, laid out as it stood, grandparents on the tree, the child counted next day | `TestTheirPlaceIsAsItWas` | **Passed** |
| Born abroad, saved and loaded: same baby, same family in the same house, store kept, place laid out the same, life going on there | `TestABirthAbroadSavesAndLoads` | **Passed** |
| A family abroad lives its days: to work and back with pay, food bought, meals at home, nobody off to the valley | `TestAFamilyAbroadLivesItsDays` | **Passed** |
| The title is the world: no valley named, no region to choose, several kinds of place in its scenery | `TestTheTitleIsTheWorld` | **Passed** |
| SIN sees the world's births: /births, /live, /realm person | `TestSinSeesTheWorldsBirths` | **Passed** |
| A child learns the world: nothing as a baby, home by four, more by twelve but never all; anywhere they've been | `TestAChildLearnsTheWorld` | **Passed** |
| Kingdoms have their own ways: kinds of country differ in building, dress, names, greeting, carrying babies and everyday food (sold at their markets); a capital's houses built its way, its people in its robes and colours, its born children named in its sounds | `TestKingdomsHaveTheirOwnWays` | **Passed** |
| Lessons where there are any: a town with a faith's school teaches its children there; a place without one doesn't scold for lessons that don't exist | `TestLessonsWhereThereAreAny` | **Passed** |
| Families who explore: households in the towns live by it; in three years of the realm some set out for a site in the wild, camp there with a home to go back to and come home, every place's count right each day with its explorers away | `TestExplorersSetOutAndComeHome` | **Passed** |
| A child born at the family's camp in the wild (controlled: a town household due in a few days sent out by the realm's own setting-out): born at the camp, tent and the site there, recorded at the camp, kept over a save, then home along the road to the house they left, the baby with them | `TestABirthInTheWild` | **Passed** |
| A family living as itself goes exploring (controlled day): the house kept, the baby carried along the road to the camp, a bedroll there, and home again to the same house | `TestAFamilyGoesExploring` | **Passed** |
| Market stalls, the one-tile settle, the hutch, mews and pigeon loft, the yard's pieces, every kind of fence (rot showing), and the street's and camp's things (signposts, wells, graves, racks, dummies, rugs, plants, stairs, tents, carts, campfires, lamps, shrines, scarecrows, hay) drawn at the game's scale wherever they're put | `TestFurniture` | **Passed** |
| The Midwinter Vigil: a villager who leaves the common is placed as going in, and the cold is felt out there | `TestMidwinterVigil` | **Passed** |
| Neighbours become real: a passer-by you talk to and their household step out of the records into their house in the street (a house front until then), with their things; a small child gets to know the family of a child near their age; a death among them is buried in their own place, not the valley's yard; houses, street and grave kept over a save | `TestNeighboursBecomeReal` | **Passed** |
| The realm's people marry: a free grown person matched from the place's records (other sex, same people, not kin), living together, the wife taking the family's name, the wedding in their own place | `TestTheRealmsPeopleMarry` | **Passed** |
| A tool's wear on the hotbar: no bar when never used, short and amber when blunting, red when worn out | `TestToolWearOnTheHotbar` | **Passed** |
| A family out in the realm has its own place's days out: planned on a rest day on its own map (market, walk, temple or grandparents), walked there and back, remembered | `TestDaysOutInTheirOwnPlace` | **Passed** |
| A sign of a gift out in the realm: the parent who saw it takes the child to a scholar of their own place who knows the threads (made a real person), who finds a strong gift; never Mira | `TestAScholarLooksAtASign` | **Passed** |
| The journal grows with the child: family, memories and places first, more tabs at six and eight, all by twelve; a tab not yet theirs opens one that is | `TestTheJournalGrowsWithTheChild` | **Passed** |
| Travelling merchants: households living on the roads between markets, in rooms while in a town, going round more than one market, counts right each day | `TestTravellingMerchants` | **Passed** |
| A travelling merchant's child: born in a market town, carried along the road with the family and into the next market, rooms taken there | `TestATradersChild` | **Passed** |
| A comfortable household out in the realm: a larger house, finer cloth, a servant of the place living in who keeps the house in working hours | `TestAComfortableHousehold` | **Passed** |
| An isolated childhood: knows its own country, not the far cities or other kingdoms; the first city seen is remembered once and known from then | `TestAnIsolatedChildhood` | **Passed** |
| A child the Wardens want is marched home to their parents (who hear of it), not arrested; still wanted no longer | `TestAChildIsTakenHome` | **Passed** |
| The family at a birth: a brother or sister there meets the baby by their age and remembers it; a grandparent remembers it too, there or told | `TestTheFamilyMeetsTheBaby` | **Passed** |
| Parents tell others: a milestone a parent sees becomes news they tell, in their own words, and it's passed on | `TestParentsTellOthers` | **Passed** |
| Meeting people is marked: the first time a little one comes to know a face it's kept with the day and remembered, once | `TestMeetingPeopleIsMarked` | **Passed** |
| A baby's sleep goes by faster: several times the pace asleep, the ordinary pace awake or with a menu open | `TestABabysSleepGoesBy` | **Passed** |
| A child's HUD comes piece by piece: coins at six, quests at eight, valor at twelve, mana once a gift's found; all of it grown | `TestTheHUDComesPieceByPiece` | **Passed** |
| A child's bestiary is what they've seen: a newborn doesn't know which kinds are gone, a grown-up has heard | `TestAChildsBestiaryIsTheirs` | **Passed** |
| A whole childhood end to end: born, a childhood's years lived by the world unseen, grown and come of age, the same life | `TestAWholeChildhood` | **Passed** |
| A tutor at home: a comfortable household engages a scholar of the place, who comes on a working morning to teach; the child's lessons are with them | `TestATutorAtHome` | **Passed** |
| A child learns their place's tongue: realm people speak their kingdom's tongue (kept over a save and load, given an older save's people on load); a child there learns it by hearing, not Common; hears home's tongue plainly and the valley's Common as foreign, in speech and talk; learns Common by hearing it; a scholar teaches their Common, a teacher no tongue they don't know | `TestAChildLearnsTheirPlacesTongue` | **Passed** |
| A child at the stall: asked to help a merchant parent, half an hour beside them at the stall (not from across the square), the goods named, trading taken up and remembered, some Common picked up, and a fairer price at a counter after | `TestAChildAtTheStall` | **Passed** |
| Babies carried their people's way: each carry style by its people, placed by the way the carrier faces (on the back: behind them from the front, in view from behind), cloth, furs or board drawn with the baby, straps on the carrier, drawn in both views; a toddler on the shoulders | `TestBabiesCarriedTheirPeoplesWay` | **Passed** |
| Older children go along: not into the mountains; on a short company into gentle country, brought along, unpaid and not counted, not left to be minded, kept from harm, and home with the company | `TestOlderChildrenGoAlong` | **Passed** |
| Born away from home: at the market by the stalls, and at the mother's kin's house; recorded so, the family there, remembered | `TestBornAwayFromHome` | **Passed** |
| Nomads move with the year: herding households of herding country live at their grazing, counted as their village's people every day, moving between summer and winter grazing; they conceive there | `TestNomadsMoveWithTheYear` | **Passed** |
| Born among nomads: at the community's grazing, the tents for its households and the herd's hurdles, isolated, named as their people; carried along the road to the other grazing when the half-year turns | `TestBornAmongNomads` | **Passed** |
| Rocks and stumps native: boulders, ore veins (showing their ore) and stumps at the one scale, in a handful of flat colours | `TestRocksAndStumpsNative` | **Passed** |
| Crops native: every crop at every stage at the one scale, filling out as it grows, in flat colours | `TestCropsNative` | **Passed** |
| The crown's family: ruler and heir in the records at the capital, spared the year's lot; a child of theirs of the blood; their palace (bigger, comfortable) and titles; the heir takes the crown at the ruler's death, at their own age, the next heir from the family | `TestTheCrownsFamily` | **Passed** |
| Born to the crown: controlled (the consort made due), born in the palace; parents hope for a child fit to rule; the court's talk of the kingdom reaches the child | `TestBornToTheCrown` | **Passed** |
| Flowers and banners native: their frames, at the one scale, in the world | `TestFlowersAndBannersNative` | **Passed** |
| Ships sail port to port: seafaring households in ports, at sea for another port, round more than one port; the places' counts right every day | `TestShipsSailPortToPort` | **Passed** |
| Born at sea: controlled (a sailor's wife due, the longest passage), born aboard the ship at sea, recorded so; the ship makes port, the baby with them | `TestBornAtSea` | **Passed** |
| The lands counted: every land square in a landmass, every settlement on one, the census saying so | `TestTheLandsCounted` | **Passed** |
| Animals by country: goats in the south and no sheep, sheep and fewer hens in the north, both in the hills | `TestAnimalsByCountry` | **Passed** |
| Great houses keep two seats: a manor in a village of their kingdom and a house in the city, both kept through the year, the counts right; a townhouse or manor, its means, lords and ladies | `TestNobleHousesKeepTwoSeats` | **Passed** |
| Small props native: drying rack, stake, box trap, haye net, fish tub, privy, lean-to and bonfire at the one scale, showing their state | `TestSmallPropsNative` | **Passed** |
| Companions of the road: a travelling family's child meets the other travelling households in the next market town, who become people; met again, known again | `TestCompanionsOfTheRoad` | **Passed** |
| The first outing and the farm's seasons: the first time out of doors kept once, with whoever carried them; a farmer wants a child's hand most at planting and harvest | `TestFirstOutingAndTheFarmsSeasons` | **Passed** |
| A toddler gets into things: out of the pantry onto the floor when alone, taken off them and put back with a parent by, the first time kept | `TestAToddlerGetsIntoThings` | **Passed** |
| Brothers and sisters: a big one minds a little one; near in age they play and squabble; kept | `TestBrothersAndSisters` | **Passed** |
| A child's grief: a grandparent dies; a child of six is told, misses them for days, and keeps it, and the easing | `TestAChildsGrief` | **Passed** |
| Keepsakes: a parent's birthday toy kept as a keepsake (who and when); let go of, remembered as let go | `TestKeepsakes` | **Passed** |
| Home is known: time at home makes it known; away is marked; coming home a comfort, the first homecoming kept | `TestHomeIsKnown` | **Passed** |
| A carer plays: peekaboo, a toy, a clapping song started by the carer; comfort, familiarity; the first peekaboo kept | `TestACarerPlays` | **Passed** |
| Aunts, uncles and cousins: an aunt or uncle away is told; a cousin there meets the baby; family from the first | `TestAuntsUnclesAndCousins` | **Passed** |
| Household talk: of an evening, two of the household talk of real things; a child tells a parent about their day | `TestHouseholdTalk` | **Passed** |
| A child who loves animals: feeding and holding them grows into wanting a life with animals at coming of age | `TestAChildWhoLovesAnimals` | **Passed** |
| Childhood friends: coming of age, the closest friend of childhood is one for life, remembers it, and greets you as an old friend | `TestChildhoodFriends` | **Passed** |
| Growing as a childhood makes you: the same chores build more strength in a well-fed, well child than one kept short or ill | `TestGrowingAsAChildhoodMakesYou` | **Passed** |
| A young child's clothes: a birthday under ten brings new clothes chosen by a parent, remembered; none chosen from ten | `TestAYoungChildsClothes` | **Passed** |
| Your own apprenticeship: not by a stranger; taken on, mornings at the forge teach smithing from nothing; a journeyman only if stuck at | `TestYourOwnApprenticeship` | **Passed** |
| A grandparent visits: of a rest day afternoon, a grandparent of another house comes round and spends the hour; kept by the child | `TestAGrandparentVisits` | **Passed** |
| Bird cages and aviaries: a sparrow from the valley's own goes in after seed, never one conjured; a cage holds one, an aviary six; starved, it dies; let go, it's the land's again; on show at a park | `TestBirdCages` | **Passed** |
| Caged birds' needs: a robin wants worms and gets thin and fails on seed; no water kills; a blackbird only in the aviary; snow on an open cage; worn wicker and a gale let them out | `TestCagedBirdsNeeds` | **Passed** |
| Riding out with a parent: four, held up in front; eight, up behind and holding on, the mount slower and tiring sooner; lame or near, they walk | `TestRidingOutWithAParent` | **Passed** |
| Childhoods far away: a child far off is cared for by a parent, fed worse in a plague and a sacking, taken in when orphaned and remembers it, schooled and taught a trade; lived at last, all of it theirs | `TestChildhoodsFarAway` | **Passed** |
| The last props at the one scale: rubble, cisterns, animal homes, shrines, wild finds, bushes and hedges, charcoal heap, washing lines, bathtub, the tourney's pieces and more are native; nothing in a new world is drawn from halved detail | `TestLastPropsNative` | **Passed** |
| Snoring: a snorer breathes out loud every few seconds asleep, heard near them and captioned; a quiet sleeper and a child never; not awake, not from far off | `TestSnoring` | **Passed** |
| Deer and boar keep hours: both lying at midday (drawn lying), the deer up at dusk, the boar out after dark; too close, and up it gets | `TestDeerAndBoarKeepHours` | **Passed** |
| Feeding a wild deer: one of the valley's deer comes to apples put down at dusk with nobody near, eats them a mouthful at a time, and grows used to who put them there; a stone it leaves | `TestFeedingWildDeer` | **Passed** |
| Perches: a bird can sit on top of a wayside shrine, a headstone, a scarecrow, a cairn or the post box | `TestBirdsPerchOnShrinesAndStones` | **Passed** |
| Winter coats: a deer, a rabbit and a boar look different in winter, in the coat they grow for it | `TestWinterCoats` | **Passed** |
| Birds squabble over patches: a robin on its neighbour's ground is driven off and the owner lands in its place; not again at once; a pair or sparrows never; chaffinches not in winter | `TestBirdsSquabbleOverPatches` | **Passed** |
| A table laid for a meal: someone sat eating has a bowl and cup at their place; cleared when they've eaten | `TestTableLaidForAMeal` | **Passed** |
| Born at the inn: labour finds her at the inn; the innkeeper's room upstairs, the family come, recorded and remembered so | `TestBornAwayFromHome` | **Passed** |
| Homeware: a home's pantry is drawn with its water bucket, a basket with something in it and the cooking pot, at the one scale | `TestHomeware` | **Passed** |
| Carrion birds gather: a crow that finds a carcass circles over it, then comes down to it | `TestCarrionBirdsGather` | **Passed** |
| Water vessels: buckets and jars filled clean at the well and not at the river, heavy full; carried water fills a far trough; a rain butt fills in the rain, waters a trough, fills flasks, dries in summer, and is saved | `TestWaterVessels` | **Passed** |
| A loose boar is hunted: posted; the Wardens go out by day, come up with it in the fields and kill it; posted; one off in the country given up after three days | `TestLooseBoarIsHunted` | **Passed** |
| One seed, one world for a fortnight: two worlds of the same seed, compared every day for fourteen days, match in every person's place, health, coins and belongings and every shop's stock | `TestOneSeedOneFortnight` | **Passed** |

## Camera and rendering stability (CAMERA)

**What caused the jitter**, found by measurement:

1. The world was rasterised at 320x180 and every pixel doubled, so it moved in steps of two screen pixels (six on a 1080p display).
2. Texels were sampled nearest-neighbour at about one texel per pixel. As the camera slid by fractions of a pixel, texel edges jumped whole pixels at different moments in different places, which is the crawling of floorboards and brickwork.
3. Characters, shadows and props were rounded to whole art pixels while the ground under them moved finely, so they jittered against it.
4. The game steps 60 times a second and drew each frame as of the last step. A frame arriving a little early or late, or on a 59.94, 75 or 144 Hz display, showed the world moved by one step, none or two.

Not causes: the camera's coordinates were already unrounded floats, and the window is scaled by whole numbers.

**Shimmer by setting.** This is the mean difference, in grey levels, between each frame's change and the true change shown by a 2560x1440 reference. It is averaged over three places, eight directions and two speeds. Lower is steadier.

| World resolution | Texels | Shimmer |
|---|---|---|
| 320x180 (before) | nearest | 7.05 |
| 640x360 | nearest | 4.20 |
| **640x360 (new default)** | **smoothed** | **1.35** |
| 960x540, averaged down | smoothed | 1.71 |
| 1280x720, averaged down | nearest | 2.23 |
| 1280x720, averaged down | smoothed | 1.15 |

**Cost of drawing the world** (the square; Linux container, two cores, parallel bands): 320x180 about 2 ms, 640x360 about 6 to 8 ms, 960x540 about 18 to 22 ms, 1280x720 about 18 to 25 ms. 1920x1080 measured 70 to 95 ms, too slow for software. Update plus render at the default is 8.2 ms in the tavern at night and 6.9 ms in a storm (`TestFrameBudget`). The Windows self-test prints the same figures, and the frame pacing, for the machine it runs on.

**On Windows** (the build's self-test, a hosted Windows VM without a graphics card): world render 1.6 ms at 320x180, 5.1 ms at 640x360, 15.3 ms at 960x540 and 18.5 ms at 1280x720. Frame pacing on that VM measured 22.5 ms mean, 7.8 ms deviation, worst 33.8 ms, because its desktop composition isn't a real 60 Hz display. The figure that matters is from your own machine: turn on Show FPS and it shows the mean, spread and worst frame live.

**Recording.** `TestRecordCameraComparison` records 12 seconds at 60 fps, before above and now below, on a 60 Hz display with timing wobble: the title camera drifting, then walking and running across the square.

## Lifetime pacing (BIRTH §40)

The clock is the same at every age: one real second is one game minute. A game day is 24 real minutes, a season (10 days) 4 real hours, a year (40 days) 16 real hours. Nothing skips infancy or childhood. You can pause, sleep, wait, or run the whole world at double or four times speed from the time menu, the same choices at any age.

| For a human child | Game age | Real time at normal speed | At four times speed |
|---|---|---|---|
| Sitting | about 6 months | about 8 hours | about 2 hours |
| Crawling | about 8 months | about 11 hours | about 3 hours |
| First steps (walking) | about 12 to 13 months | about 17 hours | about 4 hours |
| First words | about 12 months | about 16 hours | about 4 hours |
| Running | 2 years | 32 hours | 8 hours |
| Old enough for lessons | 5 years | 80 hours | 20 hours |
| Grown (16) | 16 years | 256 hours | 64 hours |
| A full human life (about 78) | 78 years | about 1,250 hours | about 310 hours |

Longer-lived peoples grow in proportion to their adulthood (a Stoneborn child, grown at 40, takes two and a half times as long). Each child's own pace varies by about a tenth either way, and slower when they're poorly fed.

How long the wait for a birth takes on the loading screen is also real. The world is lived day by day until one of its pregnancies comes to term; with seed 777 that was 284 world days, run in about a minute of loading.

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
| Warmth: winter nights chill, a cloak helps, indoors warms; rare events (a dragon, a red moon) are chronicled, and nothing lands | `TestWarmthAndRareEvents` | **Passed** |
| Prison: the cells offer choices; yard work halves the time; escaping frees you and makes you wanted | `TestPrisonChoicesAndEscape` | **Passed** |
| Eleven peoples paint and differ (size, health, armour, learning, Hollowing resistance, village wariness) | `TestElevenPeoples` | **Passed** |
| SIN commands change the real world and persist | `TestSinCommandsChangeTheRealWorld` | **Passed** |
| SIN undo/redo | `TestSinUndoAndRedo` | **Passed** |
| SIN hourly rewind and alternate realities | `TestSinRewindAndRealities` | **Passed** |
| SIN possession and the life viewer | `TestSinPossessionAndLifeViewer` | **Passed** |

Visual checks come from scripted screenshots of the 3D renderer (measured at about 2.5–4 ms per frame on the build machine at 320×180 internal, 2× upscaled): `-script vistas` (street, plaza and fountain, ledges and stairs, chapel, river crossing, farm, forest, cottages, night, winter, ruins), `-script tour` (tavern interior cutaway, night, rain, mine), `-script ui` (dialogue, inventory, journal, map, settings), `-script craft` (workbench, recipes, timing bar), `-script talk` (typed conversation, character sheet, iron arm), `-script realm` (realm map, chronicle, realm talk, bookshelf, an open book), `-script create` (new peoples), `-script sin`, `-script vistas`, `-script vaults` (the steps by the ruin, the vaults and their guardian), `-script guilds` (notice board, guilds and companies).

## Village life systems (`game/*_test.go`)

| Requirement | Test | Result |
|---|---|---|
| Strays and pets: tame with food, name, follow/stay/home, guard you, only wild things hurt them, saved | `TestPetsTameFollowGuardAndSave`, `TestPetsOnlyHurtByWildThings` | **Passed** |
| Investigations: thefts leave clues; ask around; accuse the right person; a wrong accusation costs; unseen player thefts are investigated | `TestNPCTheftInvestigation`, `TestUnseenPlayerTheftIsInvestigated` | **Passed** |
| Rowboat: board, row only on water, fish from it, go ashore, saved | `TestRowboat` | **Passed** |
| Handcart: push, carry goods, sell at the square, saved | `TestHandcartPushAndSell` | **Passed** |
| Lessons and apprenticeships; doorways in furnished houses stay clear | `TestLessonsAndApprenticeships`, `TestDoorwaysClear` | **Passed** |
| Gardening: sow on the allotment or your garden (not Gil's field), water, harvest, saved mid-growth | `TestSowWaterHarvest` | **Passed** |
| Seasonal crops: sowing seasons, growth pace, harvests and recipes | `TestSeasonalCrops` | **Passed** |
| Birthdays on the calendar, gifts count double | `TestBirthdays` | **Passed** |
| Foraging by season and fish by water and season; the catch log | `TestForagingAndFish` | **Passed** |
| Tool wear and mending at the smithy | `TestToolWearAndMending` | **Passed** |
| Three Crowns dice at the Kettle | `TestThreeCrowns` | **Passed** |
| Weather forecast comes true | `TestForecastComesTrue` | **Passed** |
| Hens lay eggs; buying a hen | `TestHensAndEggs` | **Passed** |
| Shared moments (friendship scenes) with every villager | `TestSharedMoments` | **Passed** |
| Playing the lute at the Kettle for tips | `TestPlayTheLute` | **Passed** |
| Wildlife: rabbits and deer flee, can be hunted, numbers recover | `TestWildlifeAndHunting` | **Passed** |
| Wild boars charge, gore, back off, flee when hurt; meat and tusk | `TestBoarsCharge` | **Passed** |
| Sneaking and pickpocketing | `TestSneakAndPickpocket` | **Passed** |
| Weddings and funerals are attended; the player's own wedding at the chapel, with a second chance if missed | `TestWeddingAndFuneral`, `TestLeftAtTheAltar`, `TestPlayerRomanceAndFamily` | **Passed** |
| The post: thanks with gifts, recipe letters teach dishes, innkeeper keeps post until you have a post box, invitations, guild letters filed, journal Letters page, saved | `TestThePost` | **Passed** |
| Ale and drunkenness: levels, sway (respects shake setting), veer, blackout morning, hangover eased by water; tipsy villagers | `TestAleAndDrunkenness` | **Passed** |
| Hygiene affects prices, charm, sneaking; swimming washes; bath; barber and wardrobe | `TestLookingAfterYourself` | **Passed** |
| Hearth tax: letters, late fee, arrears, barred door, paying | `TestHearthTax` | **Passed** |
| Gestures and reactions, including funerals and adult-only winks | `TestGestures` | **Passed** |
| Horse care: feeding, brushing, grazing, trust and pace, refusal when neglected, saved | `TestHorseCare` | **Passed** |
| Villagers dress for the weather; plain look saved | `TestDressingForTheWeather` | **Passed** |
| Lockpicking: pins, breaking picks, waking sleepers, door open till morning | `TestLockpicking` | **Passed** |
| Insects by season, hour, weather and habitat; netting; selling to Mira | `TestInsects` | **Passed** |
| Village works: donations, villager contributions, construction, shrine, saved | `TestVillageWorks` | **Passed** |
| Friends call round; a note if you're out | `TestFriendsCallRound` | **Passed** |
| Supper guests: invite, serve a dish, standing them up hurts | `TestSupperGuests` | **Passed** |
| Writing letters: notes, apologies, love letters, replies | `TestWritingLetters` | **Passed** |
| The Old King of the Wend: only at autumn dawn over deep water, only once; trophy at the Kettle survives saves | `TestTheOldKing` | **Passed** |
| Arrangements: firewood, bread and watering, weekly payment, lapse when unpaid | `TestArrangements` | **Passed** |
| A friend at leisure walks over and says hello, once a day; nobody comes with a wolf about | `TestPeopleComeOver` | **Passed** |
| A close friend brings a gift, at most once a week | `TestFriendsBringGifts` | **Passed** |
| A friend's hello carries the latest news they know | `TestFriendBringsNews` | **Passed** |
| A villager at work offers a shift; drunk or bloody you're refused; the shift lasts three hours and is paid from their purse; once a day | `TestOddJobs` | **Passed** |
| Starday is market day: longer stall hours, brisker trade at your stall, villagers go browsing; not on other days | `TestMarketDay` | **Passed** |
| A plan that fails at once over and over makes a villager pause after half an hour, while a few quick failures just retry | `TestNoTightFailLoops` | **Passed** |
| Every furniture and work spot on every map can be walked to from the way in | `TestEverySpotReachable` | **Passed** |
| Two days of village life with no villager failing the same plan over and over (busy spots wait, spots freed on moving on) | `TestNoInstantFailLoops` | **Passed** |
| Points chosen inside a building can be reached from its door | `TestInsidePointsReachable` | **Passed** |
| Standing on the goal is an empty path, and a bed can be got into from beside it | `TestPathWhenAlreadyThere` | **Passed** |
| A washstand and a bathtub at home clean you up and stay through a save | `TestWashingAtHome` | **Passed** |
| A trap in the shallows catches overnight, keeps its catch through a save, empties and resets; ice stops it | `TestFishTrap` | **Passed** |
| Ducks paddle about, never leave the water, fly off when you come close, and go south for the winter | `TestDucks` | **Passed** |
| The shallows freeze on winter's third day (not the deep channel), boats are frozen in, children slide, a loaded winter keeps its ice, spring thaws it | `TestWinterIce` | **Passed** |
| Cutting a hole needs an axe or pick and ice ahead; the prompt, stamina and wear; the hole blocks walking; winter fish only through it, burbot mostly after dark; holes close overnight; no holes in grass | `TestIceFishing` | **Passed** |
| A bank spot facing ice says so and won't fish; with a hole cut there it fishes through it | `TestFishSpotsFreeze` | **Passed** |
| Wen walks to a frozen spot, cuts a hole and fishes it; with a hole there he doesn't cut another | `TestWenFishesTheIce` | **Passed** |
| Every fishing spot stands on a bank facing water | `TestFishSpotsOnTheBank` | **Passed** |
| Spell ice on the river doesn't outlast a save out of season | `TestSpellIceThawsAfterLoad` | **Passed** |
| Firewood makes a fire outdoors (not indoors) that warms you, cooks, is saved, burns down (faster in rain) and goes out | `TestCampfire` | **Passed** |
| Blows leave you bloodied: it shows, charm falls, people remark once a day; the well washes it off; sparring doesn't | `TestBloodOnYourClothes` | **Passed** |
| Villagers out after dark carry lights, more on a moonless night; none at noon; no child with a torch | `TestVillagersCarryLights` | **Passed** |
| Dishes give their buff (hearty stamina, sweet charm, warming), the latest replaces the last, plain food gives none, it wears off | `TestMeals` | **Passed** |
| A warming broth keeps the winter cold out | `TestWarmingMealInTheCold` | **Passed** |
| Lightning fells a tree in view (not beside you) and fires its foot; storms strike on their own; nothing struck while you're indoors | `TestLightningStrikes` | **Passed** |
| A distant flash comes before its thunder | `TestThunderAfterTheFlash` | **Passed** |
| A summer night by the river has owls, frogs and crickets, and a summer dusk has bats | `TestSummerNightSounds` | **Passed** |
| Winter nights have owls only; noon, rain and indoors are quiet | `TestNightSoundsInSeason` | **Passed** |
| A spring day sees a V of geese go over north-west, honking, flying on together; none in summer | `TestGeeseMigrate` | **Passed** |
| Footfalls match the ground (grass, cobbles, bridge boards, water, winter snow) and each has a sound | `TestFootstepsByGround` | **Passed** |
| Winter mornings see households sweep the snow from their doorsteps | `TestSnowyDoorsteps` | **Passed** |
| Raw fish and milk go off over days into spoiled food while cooked food, apples and cheese keep; you're told once; spoiled food isn't food | `TestFoodSpoils` | **Passed** |
| Nothing spoils with needs off; winter and Gentle slow it, summer quickens it; a home pantry halves it | `TestSpoilageRates` | **Passed** |
| Spoiled food composts a crop (faster growth, once), hens take it after grain, and both survive a save | `TestCompostAndScraps` | **Passed** |
| A bought house's stove starts cold; firewood lays a fire (warmer, lit art), four logs fill it, it burns out with a note; villagers' stoves stay warm | `TestHomeFire` | **Passed** |
| A cold house in winter says so once; a lit fire survives a save and the stove comes back lit | `TestHomeFireWinterAndSave` | **Passed** |
| Every house has its own line; a dry Moonday sees most households hang out the washing and bring it in by evening; nothing goes out on a Tideday | `TestWashday` | **Passed** |
| Rain on the washing sends someone running to bring it in | `TestRainOnTheWashing` | **Passed** |
| A crate walling off the store counter is shifted aside, staying in the shop | `TestShopFloorsKeptClear` | **Passed** |
| At dusk a villager lights the lamps one at a time (some lit, some not), all are lit by night, and a morning round puts them out | `TestLamplighter` | **Passed** |
| A game loaded at night has its lamps lit | `TestLampsOnLoad` | **Passed** |
| On a market morning a crier rings the handbell and cries the news (market first) where you can hear it; none on Restday | `TestTownCrier` | **Passed** |
| The news names tomorrow's wedding and the works' wants, and stays short | `TestCrierNews` | **Passed** |
| Item names pluralise properly ("4 iron ingots", "6 firewood", "2 bread loaves") | `TestPluralNames` | **Passed** |
| Six sheep (one black) graze near the farm and keep together; fleece and shorn sprites differ; labelled as Gil's | `TestSheepFlock` | **Passed** |
| Gil shears the flock from spring day 7 (the crier says so), the wool goes to the store, summer finds them shorn and autumn woolly; fleece makes a cloak | `TestShearing` | **Passed** |
| The shearing shift shears the rest and gives you a fleece; shorn state survives a save; an old save gets its flock | `TestShearingShiftAndSave` | **Passed** |
| On a windy day a child goes out with a kite, launches it and flies it high on its line, and puts it away after | `TestKiteFlying` | **Passed** |
| A child at the riverbank skims stones: splashes land out on the water | `TestSkimmingStones` | **Passed** |
| Hoops roll with their child; daisy chains in the spring meadow; no games in the rain | `TestHoopsAndDaisies` | **Passed** |
| No apples in spring; in autumn the trees show red fruit, a pick gives 3-4 once a day, the tree is bare till morning; children go scrumping | `TestApplePicking` | **Passed** |
| Rain brings worms up near you, you can pick them, they go down after the rain; a worm baits the next cast; hens take worms before scraps | `TestWormsAfterRain` | **Passed** |
| Mira takes one of each missing specimen and pays; finished shelves pay more; sold insects count; the full cabinet is a deed and survives a save | `TestArchiveCabinet` | **Passed** |
| Longnight hangs lanterns round the square, lit at dusk; sky lanterns go up from the bonfire; you light one (naming a dead friend) once | `TestLongnightLanterns` | **Passed** |
| The first spring morning is as light as before; midsummer evenings stay light past nine; midwinter is dark by half six and at seven in the morning; lamps go on later in summer | `TestSeasonalDaylight` | **Passed** |
| Heavy spring rain floods the meadows (nobody drowned where they stood), the crier and villagers talk of it, a save keeps it, and it drains back to grass after dry days | `TestSpringFlood` | **Passed** |
| Summer storms don't flood the meadows | `TestNoSummerFlood` | **Passed** |
| Making six more worlds (as loads do) doesn't grow the heap: the old world is let go | `TestWorldsDontLeak` | **Passed** |
| A clear late-autumn dawn has frost that's gone by mid-morning; none under cloud or in summer; a winter evening after sunset is lit as night and noon as noon | `TestHoarfrostAndSolarLight` | **Passed** |
| Mist lies on the water at a still spring dawn (never on land), gone by mid-morning, none in wind or winter; summer mornings have dew | `TestMistAndDew` | **Passed** |
| Fish rise far more at dusk than at noon | `TestFishRising` | **Passed** |
| Some nights bring dreams, including of a dead friend and the flood; long summary lines wrap inside the panel | `TestDreams` | **Passed** |
| An autumn evening at the Kettle: a regular tells a tale by the fire and you, listening, learn a piece of history | `TestFiresideTale` | **Passed** |
| Restday: the bell rings, the chapel fills, Aldo preaches, and being there for the service steadies you; no service on working days | `TestRestdayService` | **Passed** |
| Apples cheaper at harvest, firewood dearer in winter, strawberries cheaper in summer, bread unchanged; selling follows the season | `TestSeasonalPrices` | **Passed** |
| A fine summer Restday afternoon brings picnics on the meadow; the blankets are gone afterwards | `TestSummerPicnics` | **Passed** |
| Only summer has scorchers; heat builds to mid-afternoon, fades by evening, and never comes in the rain | `TestScorchers` | **Passed** |
| In plate in the open sun you get thirsty far faster than under a tree; there is a warning and a HUD status, and a splash cools you for a while | `TestHeatTellsOnYou` | **Passed** |
| On a hot afternoon villagers rest in the shade, children paddle, and nobody gets stuck on these plans | `TestHotAfternoonInTheVillage` | **Passed** |
| The evening forecast warns of a scorcher | `TestScorcherForecast` | **Passed** |
| Fish weights stay in range and read as anglers say them ("an eel of 1 lb 4 oz") | `TestFishWeights` | **Passed** |
| Derby day: the crier announces it, the table goes up, villagers fish from pegs, the player enters and wins the weigh-in, and it is all packed away | `TestWendDerby` | **Passed** |
| A best fish counts only if it is still in your bag at the table | `TestDerbyWeighInRules` | **Passed** |
| The derby is on the autumn calendar | `TestDerbyOnTheCalendar` | **Passed** |
| The hay meadow is stubble in early spring and long from day 3, mown on a fine summer day (not in the rain), in haycocks only after supper, cleared by autumn and grown back next spring | `TestHayMeadowYear` | **Passed** |
| On mowing day the crew mows with scythes, turns and rakes, has the meadow in haycocks by supper and does not get stuck; children play in the hay | `TestMowingDay` | **Passed** |
| Hay tufts are not saved, the mowing day is, and a reloaded summer has its haycocks | `TestHayIsSaved` | **Passed** |
| Gil offers a haymaking shift while he mows | `TestHaymakingShift` | **Passed** |
| On Midsummer evening the fire is lit, villagers dance and leap it, the player leaps it and lands on the far side, and it is all over by midnight | `TestMidsummerFire` | **Passed** |
| No Midsummer fire in the rain | `TestMidsummerRain` | **Passed** |
| An autumn storm is a gale; next morning branches are down; you can gather them for firewood, villagers go out for the rest, and any left rot after a few days | `TestGaleWindfall` | **Passed** |
| A summer storm is not a gale, and there is no windfall without one | `TestNoGaleOutOfSeason` | **Passed** |
| On a fine summer evening several villagers sit out within two tiles of their own door without getting stuck; not in rain or winter | `TestSittingOut` | **Passed** |
| The watch calls at least four night hours including midnight; rain and wolves change the call; no daytime calls | `TestNightWatchCalls` | **Passed** |
| The grinder comes on his day, villagers bring knives, he sharpens the player's sword (not the pick) for less than the smith, and he leaves by evening | `TestKnifeGrinderDay` | **Passed** |
| No grinder in the rain | `TestNoGrinderInRain` | **Passed** |
| Gossip is overheard from 3 tiles but not 9, from 5.5 while sneaking, flagged when about you, resented at their elbow, and both overheard and told rumours appear on the Rumours page | `TestOverhearingGossip` | **Passed** |
| A birth schedules a naming with a letter and the crier; on the day the family and priest are at the altar, and the player's attendance is noted | `TestNamingDay` | **Passed** |
| Every creature in the valley is a living record of the part of the valley it stands in; a part emptied of rabbits shows none; dens, warrens and nests are on the map and describe themselves | `TestEcoLiveCreaturesAreRecords` | **Passed** |
| Killing a deer kills its record and makes the other deer of that part of the valley warier | `TestEcoCaution` | **Passed** |
| A solitary unmarried adult (and only a few villagers at most) has reason to live apart; they make camp in the woods away from houses, fell real trees, build a shelter, sleep at it, and the home's history and residency survive a save; the hermit's bedroll isn't mistaken for the player's | `TestHermitBuildsAHome` | **Passed** |
| Every kind of bird lives in the country from the start and the common ones in the valley; two worlds grown from one country don't share their birds and the birds' chances are seeded; the bestiary has a locked page for every bird that opens once one is seen | `TestBirdsOfTheCountry` | **Passed** |
| A bird family: chaffinch pairs build nests in real trees, lay two days later, hatch only good eggs after their sitting time, feed the chicks and fledge them into the count (the young go up by exactly the number fledged); a starving pair raises none | `TestBirdFamily` | **Passed** |
| A tree with a nest offers "Look up into the tree" and shows the eggs; woodcutters sometimes spare it; felling it destroys the nest and its eggs | `TestTreeNests` | **Passed** |
| A nest box is an empty box until blue tits, with every hole in the trees taken by starlings, settle in it; looking in shows them and notes the nest in the bird book | `TestNestBox` | **Passed** |
| Kestrels take voles out of the country's count, and herons take small fish out of the water they live by | `TestBirdsEatTheCountry` | **Passed** |
| Thirty years left alone: no kind of bird dies out, and the swallows go in autumn and come back in spring | `TestBirdsKeepGoing` | **Passed** |
| A region's bird numbers, its nests and your bird book come through a save | `TestBirdsSave` | **Passed** |
| SIN: `eco birds` lists every kind, `eco birdset` refuses indoors and sets a kind's numbers outdoors, refuses a bird that isn't one, `eco insight` and `eco nests` answer | `TestSinBirds` | **Passed** |
| Dawn in spring brings a chorus of the birds that live there (well over twice midday's songs, blackbirds and others among them); winter has robins and no blackbirds or finches; rain silences the song birds; with the blackbirds gone from that part of the valley none sing but others do; the robin heard is in the bird book | `TestBirdsong` | **Passed** |
| Birds in sight on a spring morning among trees: some perched (above the ground, on real perches), some on the ground; only kinds living there; seen birds noted in the bird book; with the blackbirds gone from that part of the valley none stay or turn up, and with every bird gone nothing is in sight | `TestBirdsInSight` | **Passed** |
| Walking up to a sitting bird puts it up, to somewhere further from you or away; its flock goes with it; a bird in flight lands where it was going | `TestBirdsTakeFlight` | **Passed** |
| At night only owls are about (none of the day's birds), and with owls living there some are seen; heavy rain means fewer birds about; none indoors | `TestBirdsKeepHours` | **Passed** |
| By the river, swans swim only on water and herons wade at the edge | `TestWaterBirdsOnWater` | **Passed** |
| Seed scattered is a real pile taken from the bag; with you stepped back, seed-eaters that live there come and eat it a peck at a time, no bird that isn't a seed-eater or doesn't live there; no bird numbers rise; with no seed-eaters living there it lies untouched and nobody comes | `TestBirdFeeding` | **Passed** |
| A hanging feeder and a bird table filled from the bag (refused with no seed); only small birds at the hanging feeder, birds at the table, seed taken from both; a bath dries out by the day; seed on the ground survives a save | `TestFeedersAndBath` | **Passed** |
| Seed left where you aren't is found and eaten by the birds of that part of the valley; none where no seed-eaters live | `TestFoodEatenUnseen` | **Passed** |
| Food put out at the same spot four days running is expected there (found at once); a new spot isn't | `TestFeedingHabit` | **Passed** |
| Nanette scatters crumbs on the ground from her bench (when she sits out in the days run) | `TestNanetteFeedsTheBirds` | **Passed** |
| Jumping: over a wattle hurdle (costing breath, landing beyond it, athletics learnt), refused at a palisade by name; a running jump goes further than a standing one; refused on a bad leg and when winded; a ditch a tile wide is cleared and a stream five wide isn't | `TestJumping` | **Passed** |
| Off a crag: the jump down lands below and costs health; jumping back up is refused as too high | `TestJumpOffACrag` | **Passed** |
| A Gale-born jumps further on a gust, and it costs mana | `TestGaleJump` | **Passed** |
| Climbing: a grown tree offers "Climb the tree"; refused with one arm; once up, the nest in the tree is seen and noted and climbing is learnt; "Climb down" is offered and brings you back where you went up; jumping from the branches costs health; a tree felled under you brings you down | `TestClimbingTrees` | **Passed** |
| Trees differ (many sizes, ancient, ailing and leaning trees); a felled tree takes from its land's woodland at once, stands as a stump, comes back as a sapling that gives less timber, can't be climbed and holds no nest, and grows back to its full size and timber | `TestTreesDifferAndRegrow` | **Passed** |
| The bakery smells of bread at its door of a morning while there's bread, not at midnight; with a wind, the smell reaches fourteen paces downwind and not fourteen upwind | `TestSmellOfBread` | **Passed** |
| Walking up to the bakery you're told of the bread once, not again in the next ten minutes; unwashed, you don't smell yourself but someone beside you does | `TestNoticingSmells` | **Passed** |
| A deer seven paces off, outside the distance it would see you at, bolts if the wind blows from you to it, and not with the wind in your face | `TestDeerSmellYou` | **Passed** |
| A carcass smells of death to anyone near; with crows living there, crows come down to it | `TestCarcassSmellAndCrows` | **Passed** |
| Sinking mud lies only by the water; running sinks you faster than walking and both slow you; stuck to the waist you can't walk and are offered a call for help; keeping still floats you up, but not in plate; a villager comes and pulls you out onto firm ground; a rope round something solid lets you out; villagers' paths never cross the mud | `TestSinkingMud` | **Passed** |
| A horse gallops faster than a pony, a pony than a donkey; an unbroken donkey won't be ridden until three days on the rein (once a day), nor without a bridle; bareback is slower than saddled; a pack saddle won't go over a riding saddle, a packed donkey carries more than a horse's bags and isn't ridden, loads to exactly its capacity, and a led donkey follows; a long gallop blows a horse and slows her, rest recovers her; a save keeps the donkey, her pack and her training | `TestMountKinds` | **Passed** |
| Gil's stable charges two coins a day, feeds the mount and turns it out unpaid; the caravan arrives with a laden pack mule, unloads and stables it at Gil's (bringing the Kettle malt, wine and beer), and the mule leaves when the caravan does | `TestStablesAndTheCaravanMule` | **Passed** |
| A nervous horse throws you at a wolf beside her; on a sodden path a horse goes slower and a mule doesn't | `TestMountFrightAndMud` | **Passed** |
| SIN sets your bladder and a villager's fun; the catalogue lists the sword with its iron's mines and damage, and every recipe's materials have a source; history finds Kingsbridge and the Kettle; a family line; the gifted; an overlay showing everyone | `TestSinInspection` | **Passed** |
| Every one of 25 major features: found in the game's own words or tips, a real control, every item comes from somewhere, a SIN-free test of the player and of the villagers, saved, and a real failure message | `TestGameplayAccessibilityAudit` | **Passed** |
| A crown sends real families from its capital; they found a place stage by stage, with a road, rules, its crown over it, and it develops for thirty years | `TestNPCsFoundASettlement` | **Passed** |
| Eight years of the realm's markets: every day, every good changes by exactly what was made, used, sent and received; trade, dear goods and new workshops all happen | `TestRegionalEconomyOverYears` | **Passed** |
| Five days waited through the ordinary time control: crops grow, animals live, the chronicle fills; kept through save and load | `TestTimeSkipDevelopsAndPersists` | **Passed** |
| A child's body grows through three stages and comes of age; the drawn figure is really taller; the player as a child grows too | `TestChildrenGrowYearByYear` | **Passed** |
| On the road you get hungry and can eat from your pack | `TestJourneyToKingsbridgeAndBack` | **Passed** |
| Several seeds run for centuries, measuring population, wildlife, magic, money, the realm, the save and the time taken (EW_STABILITY) | `TestLongTermStability` | Measurement |
| Eleven acceptance scenes rendered in the engine (EW_SCENES) | `TestAcceptanceScenes` | Rendered; see docs/acceptance |
| A villager gets parched and drinks, gets grimy and washes of an evening, gets cold on a winter night and is warmed by the fire; kept through a save | `TestVillagersThirstGrimeAndCold` | **Passed** |
| Anger, embarrassment, fear, sadness, suspicion, pride and puzzlement each show in a villager's own gestures | `TestFeelingsShowUnprompted` | **Passed** |
| The couple lead the wedding dance in the chapel yard and guests join | `TestDancesAtWeddingsAndHolyDays` | **Passed** |
| The Lantern round is danced about the Longnight fire | `TestLanternRoundOnLongnight` | **Passed** |
| Two days working for hire (shifts paid from employers' purses) and a day keeping a stall (real customers buy) through the routine control | `TestWorkAndStallRoutines` | **Passed** |
| A friend told of your dislikes never asks you to them or brings them; asks you to something they enjoy, goes, and takes your not coming lightly | `TestRememberedDislikesAndInvitations` | **Passed** |
| A storm wears a house; a worn roof leaks and a ruinous one loses warmth; the household buys timber from the woodcutter and mends; you mend with a hammer; saved | `TestBuildingsWeatherAndAreMended` | **Passed** |
| A Warden's gear and spear are real: mail and a helm take some of a blow; on death they lie with the body and are no longer on them | `TestVillagersGearIsReal` | **Passed** |
| A lost journal turns up by the tower decades on, is taken without it being theft, keeps its words, and is sold to the Archive for real coin | `TestLostJournalsFoundAndSold` | **Passed** |
| After an accident a villager goes straight to wash their clothes and is no longer mortified once clean | `TestVillagersWashAfterAccidents` | **Passed** |
| A kinless body's things kept at the chapel and its coin to the poor box; not sold early; an auction posted, surviving a save, cried lot by lot with you and villagers bidding; sold lots handed over, money into the poor box, unsold back to the chapel | `TestChapelAuction` | **Passed** |
| A new life knows only its own: someone only the last life knew, lore, map marks and books read don't carry over; the people this person knows do | `TestNewLifeKnowsOnlyItsOwn` | **Passed** |
| After a flood: driftwood along the banks, your axe carried off the meadow and stranded, a notice, an honest villager brings your axe back, and the banks are salvaged over the next hours | `TestSalvageAfterTheFlood` | **Passed** |
| Dead far in the woods: not laid to rest unfound, mourned as missing and chronicled, covered by leaves in a season, uncovered by you, nothing that wasn't theirs, then laid to rest with the family getting their things | `TestTheLostInTheWilds` | **Passed** |
| The far countries' small life: populations by country with primates where there's jungle or savanna, the realm told when one's scarce, growing back towards the land's hold over years, kept through a save | `TestFarCountrySmallLife` | **Passed** |
| Dead out in the woods: a close friend sets out by daylight, brings the sword and the keepsake home to the widow, nothing left with the body, and the family remember who did it | `TestFriendBringsTheirThingsHome` | **Passed** |
| After an expedition: unmarried members marry someone real from the town, brought home to live in the valley or settled together there, chronicled; another takes up their road trade in the town | `TestLivesAfterExpedition` | **Passed** |
| A faith's house: not without leave or the right things, raised, a villager of the faith gathers there on Restday at dusk, keeping it together counts, and it stands after a load | `TestFaithHouseInTheValley` | **Passed** |
| Not wanted until a traveller's hurt; then noticed, posted and the work wanted; built, a cot kept for travellers where the hurt traveller is nursed, and a hurt fighter doesn't leave | `TestTravellersRest` | **Passed** |
| The Archive closes when its keeper is gone (locked, not open, notice posted, not kept), stays shut through a save, opens when you take it on, and is kept only while you visit | `TestArchiveClosesWithoutAKeeper` | **Passed** |
| Your plot let: the first season paid, a garden to see, each season's rent from the tenant's purse, a tenant who can't pay gives it up; a boundary quarrel settled for coins, and one judged against you moves the stakes | `TestLettingAndBoundaries` | **Passed** |
| A plot on credit: not without the money down, a quarter down into the chest, one at a time, payments taken when due and paid early, grace then repossession, no credit after; the chest buys for the works | `TestLandOnCredit` | **Passed** |
| Each family kind asked for gives a household of that kind where one exists; a foundling is taken in and chronicled | `TestBirthFamilies` | **Passed** |
| A newborn start: born to a household and chronicled, the first years offered as soon as play starts, four moments chosen, pastimes, a parent and a Warden shaped by them, not asked twice, play at about four | `TestNewbornFirstYears` | **Passed** |
| The Wendrun: registered, no book or hat at the table, a bracket played out game by game by the rules at the Kettle with you at the table, a champion, nobody hurt; skill really tells over two hundred games | `TestWinterWendrun` | **Passed** |
| The archery: registered, a bow and arrows lent at the line, six real arrows scored where they strike, villagers' arrows the same, a champion crowned, the lent bow returned | `TestSummerArchery` | **Passed** |
| Not with a stranger; a plan with a friend made, they stay on for it, are aboard on the day and in Kingsbridge after; a plan not kept lapses and matters | `TestPlanJourneyTogether` | **Passed** |
| No letters for someone who's won nothing; a champion's letter from a friendly or knightly ground, with time to get there; nothing to fight away from the town or off the day; the fight offered in town on the day; decided once; a win pays the purse, adds the title, tells the realm and makes you known there | `TestInvitedToFightAbroad` | **Passed** |
| A fighter with a name opens a school, the realm hears, they stop visiting, and a lesson at the school in their town teaches their style; one saving for a farm buys it | `TestFightersRetire` | **Passed** |
| A ferry joins two places across water daily, cheap, both ways, with a landing on the route; booked and crossed the same day; an older save gets its ferries | `TestFerryCrossing` | **Passed** |
| A mage's sending: between capitals, one seat, dear and seldom; booked, there within the hour, drained | `TestMagesSending` | **Passed** |
| Privacy: the modest walk to a privy, others use the trees nearer and out of everyone's sight, never where you stand; a traveller won't use a household's privy, the household will; a traveller keeps a hamlet's or a town's custom; chamber pot at home; a side passage underground | `TestPrivacyChoices` | **Passed** |
| Three days of the village: privies and the trees, almost never just stepping aside | `TestNoOneUsesTheStreet` | **Passed** |
| Your favourite animal is remembered; the invitation to see horses goes where horses are, a fox lover's only where a fox is; a friend carves you one; the keepsake remembers who made it | `TestFavouriteAnimalRemembered` | **Passed** |
| Not put up by a near stranger or at midday; a friend lays a pallet and asks how you sleep, moves it by the fire when told, through a save; a night as you like it rests you fully, woken at first light through the real sleep menu; a hot sleeper by the fire sleeps badly | `TestStayingTheNight` | **Passed** |
| A friend lends the cloak off their back and goes without until it's back (handed back while you wear it); a hood you lend is worn and returned | `TestLendingClothes` | **Passed** |
| Hiring Gil's horse: the fee, whose it is and until when, riding it, through a save, returned only where he can see it, free to a friend, minded when kept too long | `TestBorrowingAHorse` | **Passed** |
| The camera in every mode: walking, running, diagonally, on horseback, observing someone and carried as a baby, at 75 Hz with timing wobble. Frame-to-frame unevenness fell from 49% to 4% in each | `TestCameraFollowsEveryWay` | **Passed** |
| Helping at work: a smith's child half an hour at the forge beside them has done the chore, picked up some craft and remembers it | `TestHelpingAtWork` | **Passed** |
| Leaving and coming back: a grown child buys the cottage and leaves home; a season away brings a letter from home; years later a parent recalls the fishing and a childhood friend the knights-and-dragons; it's said once, not every time you talk | `TestLeavingAndComingBack` | **Passed** |
| Work and parenting: a smith holding the baby as the forge day begins hands them to someone at home to mind (or would take them along with nobody there) | `TestWorkAndParenting` | **Passed** |
| Parents act on a sign: the father who saw it plans an afternoon visit to Mira; they walk there; she finds the strong gift | `TestParentsActOnASign` | **Passed** |
| Demonstration: 24 s of a new life recorded as played (birth night, a hungry cry answered on foot, the cradle) | `TestRecordInfancy` (recording, run on request) | **Recorded** |
| Asking and ambitions: a ten-year-old may play at a friend's by day but not go to another town alone, nor out at dusk after skipping lessons; asking through talk is recorded; at twelve, years of fishing make them want to be a fisher | `TestAskingAndAmbitions` | **Passed** |
| Lessons attended: on a working morning a parent walks a six-year-old to lessons; in the room with the teacher the child learns minute by minute and counts as present | `TestSchooling` | **Passed** |
| SIN sees childhood: /child, /household, /family, /care and /childhood show a newborn's stage, abilities to come, care and hidden magic, their family and home, every baby's carers, and the valley's children by age | `TestSinSeesChildhood` | **Passed** |
| A child asks and remembers: a four-year-old asks a stranger's name and learns it, and asks what something is and is told; a parent's story can be a true one from the chronicle; a grown-up back where a childhood memory happened remembers it, but not from across the square | `TestChildAsksAndRemembers` | **Passed** |
| A growing body: at three, no fighting, riding, climbing, swimming the deep river or tools. An attack key does nothing, a tree and a horse refuse, the deep river stops you, and talk is words, not conversation. By nine it has all come | `TestAGrowingBody` | **Passed** |
| Family time: every toy can be made and bought; playing with one is remembered; a parent's story, once accepted, really happens and leaves a memory and closeness; a parent with coin gives a birthday toy and the birthday is remembered; memories from before three come back only as a feeling | `TestFamilyTime` | **Passed** |
| Outings: a baby is carried. A six-year-old walks to the river and back, is lent a rod there, hands it back, and remembers the day. A child who runs off is gone back for, and the outing is called off | `TestFamilyOuting` | **Passed** |
| Shimmer: pans in eight directions, slow (0.3 px a frame) and fast (3 px), over the square, the inn upstairs and the chapel. Each setting's frame-to-frame change is compared with a 2560x1440 reference averaged down. The new default shimmers well under 0.6 of the old | `TestCameraShimmer` | **Passed** |
| Sprites move smoothly: a figure slid a tenth of an art pixel at a time moves on 100% of frames, at most 0.12 px off steady motion (before: 7% of frames, 1.02 px) | `TestSpritesMoveSmoothly` | **Passed** |
| Frames show their moment: at 60, 59.94, 75 and 144 Hz with timing wobble, the camera's movement per frame stays even (2%, 3%, 5% and 9%, against 54%, 3%, 39% and 116% before) | `TestFramesShowTheirMoment` | **Passed** |
| One seed, one world: two worlds of seed 777, one grown fresh and one from the cached country, lived two days, save to identical files | `TestOneSeedOneWorld` | **Passed** |
| A new world asks only about the world: the title starts with Begin a New World; the world screen offers no name, race, family, background, appearance or magic | `TestNewGameAsksOnlyAboutTheWorld` | **Passed** |
| Born into the world: a living mother who could bear a child and was grown long before you; her child is you (one record, one name, carried in her arms at the family home); the birth is in the chronicle once; magic is unknown; the same seed gives the same birth | `TestBornIntoTheWorld` | **Passed** |
| One seed, one country: a second world of the same seed isn't changed by the first one's seasons | `TestOneSeedOneCountry` | **Passed** |
| A baby can't do what a grown-up can: walking, running, fighting, casting, bags, doors, tools, reading and talk refused; attack and inventory keys do nothing; crying cries; three hours of play is three hours of life and age; infancy isn't skipped | `TestABabyCantDoWhatAGrownUpCan` | **Passed** |
| Babies are cared for: the family makes a cradle; fourteen hours bring at least two feeds and changes, nobody is left crying more than an hour and a half, and carers grow practised; nobody at the far end of the valley hears crying; a carer close by walks over rather than appearing; villagers' babies are cared for too | `TestBabiesAreCaredFor` | **Passed** |
| A baby learns by hearing: a newborn understands nothing and doesn't know their mother's name; weeks of "Mama" teach both; saving and loading keeps the baby, their words, their care and their age | `TestABabyLearnsByHearing` | **Passed** |
| Letters are learned: a seven-year-old born in the world can't read a book or write in a journal; reading comes after 15 to 40 mornings of lessons, and then the book can be read | `TestLettersAreLearned` | **Passed** |
| Magic is found, not given: a newborn can't cast or be assessed; Mira finds a modest gift and names its thread, once a season; she finds nothing in someone without one; an early sign reveals nothing | `TestMagicIsFoundNotGiven` | **Passed** |
| Another life is a birth: a newborn knows almost none of the map; after a death the next life is a different newborn with their own mother; the world goes on; the map and codex aren't remembered | `TestAnotherLifeIsABirth` | **Passed** |
| A baby's time: none of the time menu's routines (training, study, fishing, gardening, lessons, work, the stall) is offered to a newborn, and lessons refuse them | `TestABabysTime` | **Passed** |
| Check for updates: the newest build is told from this one; up to date says so; a newer one is named with its download page, which Enter opens in the browser; a release without its download yet, or no connection, is said plainly; the game never fetches or runs a program | `TestCheckForUpdates` | **Passed** |
| Hero creation fits the screen: the rows scroll inside the panel clear of the help line, every row can be reached, and the always-visible Begin button starts the game when clicked | `TestCreateScreenFits` | **Passed** |
| A guild holds the Craft Fair: its factor arrives the day before and judges at the table, the guild's purse, the notice names it; the champion is offered a place and is admitted by letter without the bar or the first dues; the factor goes home | `TestGuildHoldsAContest` | **Passed** |
| A villager of means puts on their own contest: their coin, their name, a free day ahead; they run it and the purse is paid; never twice a year | `TestPatronPutsOnAContest` | **Passed** |
| The Bloomtide Mêlée: sides drawn (odd one out sits it out), a real team fight with villagers taking foes from the other side, fighters put out by blows, the side left standing wins, the purse to its best, honours for the side, the sword back | `TestBloomtideMelee` | **Passed** |
| Mêlée rules: the one you strike turns on you; a blow at your own side or with a real weapon puts you out; an odd lot sits out with the fee back | `TestMeleeRules` | **Passed** |
| The Shield Shove: pressing in behind your shield drives a villager out of the circle; standing with your shield down sees you driven out; villagers shove each other; the forge's shield goes back | `TestShieldShove` | **Passed** |
| A blow in the shove is a foul | `TestShoveNoStriking` | **Passed** |
| The Midsummer Tilt: the lists go up; villagers ride courses on horses under them; your lance brought down too soon strikes nothing; lances broken and riders unhorsed decide the bracket; the Wardens' string and lance go back | `TestMidsummerTilt` | **Passed** |
| Tilt rules: a shield keeps the saddle more often; a swing at the lists hurts nobody; a lance at the bench | `TestTiltRules` | **Passed** |
| Every competition falls in its own season, none on a festival day, no two on one day | `TestContestsKeepTheirSeasons` | **Passed** |
| Shields: wood and iron let less through and cost less wind than a bare guard; the Lantern Guard holds better behind one; a shield-bearing Warden turns some blows | `TestShieldsBlock` | **Passed** |
| Tongues: a grammar teaches a little a day and only so far; a stranger pays more at a foreign market until an interpreter is hired; speaking the court's tongue warms an envoy's answer | `TestTonguesInTradeStudyAndDiplomacy` | **Passed** |
| Shearing your own sheep: not without shears, shears from the anvil, the fleece, not twice | `TestShearYourOwnSheep` | **Passed** |
| Children climb trees: up a grown tree near them at play, really up it, and down first when called away | `TestChildrenClimbTrees` | **Passed** |
| A jump's reach by strength and age: stronger goes further, seventy-two and nine go less far than twenty-five | `TestJumpByStrengthAndAge` | **Passed** |
| Weeds round your crops: they come up, choke it past a point, are pulled by hand (tiring) or hoed clean, and keep through a save | `TestWeedsAndTheHoe` | **Passed** |
| A mount's water and lameness: dry in a field she thirsts and won't gallop; she drinks only by water; galloped blown she goes lame and walks only; a poultice once a day; kept through a save; mends overnight | `TestMountsDrinkAndGoLame` | **Passed** |
| Mounting and dismounting: a spring from where you stand into the saddle where she stands, her standing still for it; down beside her | `TestMountingTakesAMoment` | **Passed** |
| The Midwinter Vigil: a winter night on the common in the real cold, villagers going in as their nerve gives out, you placed for seeing midnight above all who went in, a winner | `TestMidwinterVigil` | **Passed** |
| The vigil's rules: a fire lit on the common puts you out | `TestVigilRules` | **Passed** |
| A dead Warden's spear and mail: back to the armoury at the funeral, not to the kin; taking them seen and remembered by a Warden; handed back, on the rack | `TestWardensKit` | **Passed** |
| Elder of your own place: chosen at its founding, a wagon runs there, a house for each family and its hall walked to; quarrels each season, the witnesses heard and judged (justly steadies it, unjustly drives a family out); a law's real effect over a season; dues once per season; stepping down | `TestElderOfYourOwnPlace` | **Passed** |
| The Harvest Gallop: the farmer holds it, lends horses from his string, villagers ride the course with their horses under them, your flags counted in order, placed by time, the string returned and everyone down from the saddle | `TestHarvestGallop` | **Passed** |
| The Archive's Roll of Pupils and Register of the Weave on its shelves, from real lessons, apprenticeships, weaves and duels | `TestArchiveRecords` | **Passed** |
| The Staff Bout: a fight with staves, a quarterstaff lent and taken back, your opponent fighting the staff bout, a champion | `TestStaffBout` | **Passed** |
| The Martial Showing: no style, no entry; forms shown in turn and marked by real progress in the style; your showing from the training post; a champion | `TestMartialShowing` | **Passed** |
| The Weaving Duel: held by the Archive's keeper, only the gifted may enter, the ward stones in the square, every duel woven out to a broken ward or the stronger ward, your weaves costing your mana, nobody hurt, a champion | `TestWeavingDuel` | **Passed** |
| A town's streets walked: houses, the market square with a stall for each of its market's goods, the inn, notices, physician, coach yard, privies and bathhouse all reached on foot; its people walk about and answer true things; the stall opens the market and the inn only the inn's business; the watch fines fouling a town of drains; the privy and the bath work; a save keeps you where you stood; the gate returns to the inn yard; the coach leaving takes you from the streets | `TestWalkAboutATown` | **Passed** |
| Pits, privies, drains with a bathhouse, or conduits with fountains and public latrines, by the town's sanitation; a place of pits doesn't fine you | `TestTownCustoms` | **Passed** |
| A colosseum walked: wall, seating, sand, stairs, royal box, cells, stalls, office, ticket office, surgeon, armoury, training posts; climb to a seat and sit; down to the sand by the gate; one half-built and stopped, with its board; every other kind of ground stands as its kind | `TestWalkTheColosseum` | **Passed** |
| The night's stop on the road walked, each stop with what's built there doing its job (water, shelter, guide post, inn, stables, market), kept through a save, the coach waiting | `TestStretchYourLegsOnTheRoad` | **Passed** |
| A ferry landing walked: shore, jetty, ferry, the ferryman's hut and bell | `TestWaitAtTheFerryLanding` | **Passed** |
| Two realms from one seed, run side by side for sixty years of history, never part ways (fixed: relations drifted in a map's random order) | `TestRealmHistoryIsDeterministic` | **Passed** |
| A marshal engaged who isn't fighting or organising, keeping the ring through the day and paid from the organiser's purse; the council's share taken from the chest | `TestMarshalAndCouncilPurse` | **Passed** |
| The keeper's book: odds favour the stronger fighter, a fighter can't bet on their own bout, your stake moves to the keeper and is paid or lost by the result, watchers bet over the day, the hat goes into the champion's purse | `TestTheBookAndTheHat` | **Passed** |
| Called off after the hat and a bet: you get every penny back | `TestCalledOffGivesStakesBack` | **Passed** |
| Rain soaks a villager out in the open but not under a cover; wet makes the cold worse; they say so; they plan to dry by a fire once it stops; they dry quicker indoors; drops fall from them | `TestVillagersGetWetAndDryOff` | **Passed** |
| Six hours soaked rusts a carried sword but not an ash staff; the smith will mend it; once dry it stops | `TestIronRustsWhenSoaked` | **Passed** |
| A hired guide leads you to the old watchtower, waits when you lag, and is paid on arrival; the place is remembered | `TestHireAGuide` | **Passed** |
| A young child's parent pays two fares, travels with them out of the valley, and comes home with them | `TestChildTravelsWithAParent` | **Passed** |
| Every item's description says what it's for | `TestEveryItemSaysWhatItDoes` | **Passed** |
| A hard-up villager borrows from a friend, the coins really move, it's paid back, and an unpaid debt costs trust and is remembered | `TestVillagersLendToOneAnother` | **Passed** |
| A villager in the mine is simulated coarsely but is the same person, still getting hungry, two hours on | `TestSimulationLevels` | **Passed** |
| An invention half worked out, a journal, needs, a meeting, honey, a death, a chronicle line, a friendship, an ambition and a tournament entry all come back from a save | `TestSavePersistsEverything` | **Passed** |
| Talk offers teaching, asking about the past and speaking at a hearing; the journal has Inventions; the stations have ideas; the village menu has the court; creation has the world's kind | `TestNewSystemsHaveEntryPoints` | **Passed** |
| High contrast changes and restores the colours; forgiving timing widens the window; a tip shows once; the accessibility settings are all there | `TestAccessibilityOptions` | **Passed** |
| A vast realm is bigger with seven kingdoms, a compact one smaller; harsh has more wars than peaceful, frequent more droughts than rare, common magic more gifted people, a mostly human world sends humans; the world's kind survives a save; a harsh world's villager still runs from a wolf | `TestWorldConditions` | **Passed** |
| Two seeds give different geography, settlements, rulers, guilds, history and gifted villagers | `TestUniqueWorlds` | **Passed** |
| After a death you become the smith with the smith's own skills and friends, not yours; the widow(er) has the house, the savings and the journal and remembers you | `TestBecomeAnyone` | **Passed** |
| Born into a household: four years pass and you're a child with parents | `TestBornIntoTheValley` | **Passed** |
| A century on: your cottage still stands, the valley still lives, the young tell your story as remembered, legend or nothing; a life with nothing to keep it is forgotten | `TestReturningCenturiesLater` | **Passed** |
| The green is open ground, the Kettle a tavern, the chapel a hall, the mine a cave, the woods a wood; a cave echoes, a wall dulls, the open field leaves a sound alone | `TestPlacesSoundLikeThemselves` | **Passed** |
| No music at the Kettle until the bard plays, then quieter further off; the valley's airs play a session and rest; a sleeping house and the deep woods are quiet | `TestMusicAndQuiet` | **Passed** |
| A villager walking past is heard; a horse's hooves; the bench saws and the stove sizzles; the mine drips; the river is heard beside it | `TestSoundsFromActivity` | **Passed** |
| Swimming, riding, climbing and cooking move; a jump springs; walking shown whenever feet move, keeping pace with the ground; a rider moves with the horse; stations have their own work | `TestMovementShowsAsItHappens` | **Passed** |
| Every seat and bed in the valley puts its sitter at the seat, facing its way, and seated stays seated | `TestSeatsAreOccupied` | **Passed** |
| Ripe wheat is lit stalks, not a dark block; the smithy's charcoal heap is charcoal | `TestBetterPropArt` | **Passed** |
| A dish worked out at the stove in sessions from real ingredients, with its record; names out of time and iron in a stew refused; it cooks at the stove after; bettering it is recorded | `TestInventADish` | **Passed** |
| A dyed cloak warms and looks dyed, a lighter axe swings quicker, a wider cottage costs more, a ladder chair sets down named; all survive a save; a new world has none | `TestInventionsSaveAndUse` | **Passed** |
| Taught to the cook, read from a journal, picked up by an apprentice, learnt at a demonstration, part of the village at eight, carried by trade and by someone moving away; a far place's own version with its ancestry, brought back by the caravan and taught | `TestSharingInventions` | **Passed** |
| A song's notes, notation and sound; the bard sings along; a board game played out the same by its rules, skill telling, and a friend taught while playing; broken rules refused | `TestSongsAndBoardGames` | **Passed** |
| A tight weave costs less and hits softer; a villager without the gift can't take it up | `TestWeaveOfYourOwn` | **Passed** |
| The cook works out a dish, announces a showing, you watch at the well and have it; the cook makes it from the pantry | `TestNPCInventorsDemonstrate` | **Passed** |
| A dance of your own is danced, recorded as others pick it up, and Kingsbridge makes its own version | `TestInventADance` | **Passed** |
| The Wardens won't bring a case that fits two people and do when it fits one; the hearing sits at ten and is posted; a second offence means the cells | `TestWardensBringCaseToHearing` | **Passed** |
| Weak evidence is dismissed; a well-known advocate in the room sways a middling case | `TestEvidenceAndAdvocates` | **Passed** |
| The court waits for you as elder and you pardon; arrest leaves a record and a compensation order; no pardon while you owe, amends, then a pardon | `TestElderRulesAndPardons` | **Passed** |
| A hungry thief is found work in the fields, pays off the debt and is forgiven; the record is spent after two years; the shunned leave; the thrice-caught are sent over the hills; you make good what you took | `TestLifeAfterPunishment` | **Passed** |
| Small creatures live across the valley; butterflies grow in summer and die back in winter while frogs sleep; toads eat pests; the last snails die out and come back from the country round about | `TestSmallLifePopulations` | **Passed** |
| Beans with no bees grow worse than cabbages and well with them; caterpillars slow a garden; no pollinators in spring, no apples; seed reaches a stump slowly with nothing to carry it | `TestPollinationAndSeedRain` | **Passed** |
| Anthills stand in the meadows; beavers dam the water into a pond that survives a save with its dam | `TestBeaversAndAnthills` | **Passed** |
| A summer's day in the meadows puts small life in the bestiary with a page of its own | `TestSmallLifeBestiary` | **Passed** |
| Reefs only in warm water; a huge fleet thins a town's shoals; whales hunted out of every sea are gone for good and the Archive knows it | `TestSeas` | **Passed** |
| Villagers hold their faith in different ways; Aldo is devout; the kingdoms keep different faiths, each with an origin, an observance and a holy city; a fire-keeper keeps the fire at dusk instead of going to chapel | `TestFaithsAndBelievers` | **Passed** |
| Married to a devout Quiet, someone takes up the Quiet Way in time and it's recorded; the Hollowed land changes a traveller's belief | `TestBeliefsChange` | **Passed** |
| Alms feed a hungry villager with no coin; the realm's faiths found houses of three kinds or more; a pilgrimage to Kingsbridge deepens your devotion; the five scriptures are in the Archive | `TestReligiousInstitutions` | **Passed** |
| Tales of a relic-weaver and the Burning come from the history, which is untouched; ancient ones have grown; the Archive sets tale beside record; a tale grows within four centuries; Aldo tells one | `TestMythsFromHistory` | **Passed** |
| An expedition with nothing can't leave, nor without wages; well found it goes, members away (and still away after a save), raises a camp, sends pigeons, charts the dark, finds things, and its people come home, settle abroad or die and are mourned; the Archive reports it | `TestExpeditionGoesAndReturns` | **Passed** |
| Without a researcher a ruin is just strange stones, with one it's understood and its inscriptions read; without an interpreter strangers can't be spoken to, with one they can | `TestExpeditionRolesMatter` | **Passed** |
| A camp with keepers becomes a founding; the cities send expeditions of their own, which find things | `TestCampsAndRealmExpeditions` | **Passed** |
| Going along, five days at a time, until you're home in the valley | `TestExpeditionAlong` | **Passed** |
| The elder, two councillors and a captain from the start; a newcomer can't stand; a year's resident householder can; folk gather in the square at six bells; well liked and present, you're chosen elder and it's posted | `TestVillageMoot` | **Passed** |
| An NPC elder settles a quarrel in two days; as elder you rule on one and the winner warms to you; a generous village votes in the tithe, which feeds the works; the council's choice of work comes first | `TestElderBusiness` | **Passed** |
| Plots surveyed; the common needs leave and others' plots are closed; a bought plot is staked and free to build on; a lease's rent is paid and an unpaid one lapses; the council gives leave to someone it likes; all of it survives a save | `TestLandAndLeave` | **Passed** |
| A century and a half brings trade agreements and treaties by named envoys, laws, governors and foundings that took time and agreed rules; trade agreements lift tolls; a failing monarchy turns to a council | `TestRealmPolitics` | **Passed** |
| A kingdom divides into a principality with a treaty; the two unite again with no towns left behind | `TestUnionAndPartition` | **Passed** |
| Crown land isn't granted to a nobody; a known name gets it; nothing appears at once; no work without tools and timber; funded and peopled, weeks of work found the place on the map as yours; a letter carried to a court in time is paid | `TestPlayerFoundsAPlace` | **Passed** |
| The same crop twice tires the ground more; a season's rest and manure restore it; with the whole farm tired Gil rests half the rows and says so | `TestSoilTiresAndRests` | **Passed** |
| A drought year has mostly fair days; the wells are kept for drinking; an unwatered crop stands still; the village puts a cistern first; the next dry summer the cistern waters the field | `TestDroughtAndCistern` | **Passed** |
| A hard winter is colder; it's recorded; the woodshed comes first; Dorrin fills it in autumn and you can take firewood | `TestHardWinterAndWoodshed` | **Passed** |
| A great flood takes meadow squares for good that an ordinary draining doesn't give back; the flood bank comes first, is built along the meadow, stops more being taken, and it all survives a save | `TestGreatFloodMovesTheRiver` | **Passed** |
| With no farmer, every field is scrub after a year and a young tree after three more, still there after a save | `TestFieldsGoWild` | **Passed** |
| A century of the realm brings several kinds of hazard, only where the land allows; towns learn defences; most places survive; forest covers an abandoned place's fields | `TestRealmEnvironment` | **Passed** |
| A road shut by a landslide refuses bookings, shows on the map, stops trade runs setting out and holds up a traveller | `TestRoadsShut` | **Passed** |
| Hay fever isn't caught from anyone; aching joints stay for 500 days but never turn dangerous; the marsh fever comes back on its day; a festering wound worsens untreated; raw venison gives you worms | `TestIllnessKinds` | **Passed** |
| Elsie knows more than Brother Aldo; Aldo looks up the marsh fever in his book and knows it after; Elsie treats it for 4 coins and looks in after; her purge clears worms; the smith pulls a tooth for 3 coins; the talk options are offered | `TestHealersExamineAndTreat` | **Passed** |
| The sick-beds work builds two cots in the chapel; a feverish Oswin goes to one; while he's ill a neighbour is hired to mind the store's counter and does; the cots survive a save | `TestInfirmaryAndCare` | **Passed** |
| Three cases of the flux in a season set the village boiling its water, posted by the elder, and the risk falls | `TestFluxLesson` | **Passed** |
| A sick goat gives no milk and the herdbook says so; no herbs, no dose; a dose mends her within days; over three years the animals have their sick spells | `TestLivestockIllness` | **Passed** |
| Hospitals are staffed with enough healers, and physicians' schools exist; a town that's had the sickness opens an infirmary; better care eases the sickness; a town's physician treats you for a fee; two months in a marsh town bring the marsh fever | `TestRealmHealthcare` | **Passed** |
| Sixty years of the realm before play leave dated entries for rulers, wars, disasters and foundings, all before the start and already known; six maps that can be compared; a census; an answer about Thistledown and an honest no about a style you don't have; a book worn past reading is lost | `TestPrehistoryAndRecords` | **Passed** |
| Passage to Kingsbridge is booked and paid for and the seat held, leaving on a caravan day; you set out from the east road with real fellow travellers who have something to say; days pass and you arrive; you buy timber at Kingsbridge's market; passage home brings you back to the valley | `TestJourneyToKingsbridgeAndBack` | **Passed** |
| A busy road grows a campsite and an inn | `TestRoadsideGrows` | **Passed** |
| The lands give different goods; in a season loads are bought, carried and sold; a market with no salt makes it dear; a worked-out mine gives no ore; your 50 goes into a run, Corin knows where it is, and it comes back with an account; the economy survives a save | `TestRealmTrade` | **Passed** |
| Thirty years of the realm in two worlds: towns average between 30 and 80 in prosperity, no more than half the merchants are bankrupt, and every price stays sane | `TestRealmEconomyHoldsUp` | **Passed** |
| No arrows, no shot; an arrow flies and strikes a wolf; arrows at nothing fall at the end of their flight, some whole; a greatsword slows you, a dagger doesn't, drawing a bow does | `TestArchery` | **Passed** |
| A villager badly hurt fighting you yields, and striking them after turns onlookers against you; badly hurt by a wolf they back off, but not when unhurt | `TestCombatSelfPreservation` | **Passed** |
| A beginner can't invent; an advanced practitioner's guard changes how they block; an impossible technique is refused; it's taught to a student, written down, lost when nobody knows it, learned back from the writing, and kept across a save | `TestInventedTechniques` | **Passed** |
| A child start has two parents who know you as their child, a bed at home and the family name; a nine-year-old is refused ale, a room, property, the Wardens and a steel sword, which comes at twelve | `TestChildhoodStart` | **Passed** |
| The morning chore is set and counted when done; supper comes from the pantry, or bought when it's bare; out after dark, a parent comes looking | `TestChildDays` | **Passed** |
| Lessons on a working morning count; playing with a child makes a friend; coming of age as a fisher at heart changes your look and ambition, begins the Wardens' story, and your parents have feelings about it | `TestGrowingUp` | **Passed** |
| Starting as one of the villagers: they're gone and you're them, with their home and the village knowing you | `TestBecomeAVillager` | **Passed** |
| Four-times speed runs the world at least three and a half times as fast, and drops to normal when a wolf comes close | `TestFastForward` | **Passed** |
| Waiting stops an hour before a meeting, runs on when that interruption's turned off, and stops for a death in the family | `TestPassTimeInterruptions` | **Passed** |
| Two days at the yard: the days pass, strength grows, you eat from your pack and sleep, and there's an account; with no food and no money it stops | `TestLongTermRoutine` | **Passed** |
| Parents differ in how they bring children up; a parent can say what they hope and a child what they want; a keen parent really buys a book from the store; a strict parent's hope pulls on the trade; a child coming of age against an impatient parent's hopes is a remembered falling-out, while an easy-going parent comes round | `TestParentsHopesAndChildrensLeanings` | **Passed** |
| The Craft Fair: villagers' work is marked; you show a practice sword you made, it's marked and you keep it; there's a winner and the purse is paid | `TestCraftFair` | **Passed** |
| The Dancing Contest: on your turn, the reel you dance is marked | `TestDancingContest` | **Passed** |
| The Minstrels' Contest: the stage offers your turn and your tune is marked | `TestMinstrelsContest` | **Passed** |
| Your own wrestling: your coins go in the purse, the notice is in your name, you can't enter it, and you can't run two at once; stay away and it's called off with your money back; be there and it runs to a champion | `TestOrganiseYourOwn` | **Passed** |
| The Bouts are announced with a purse from the organiser's own coins and a sword off the smith's shelves; the notice, crier and calendar carry it; the registration page shows every field; registering takes the fee and withdrawing refunds it; on the day every bout is decided; the champion is paid and given the sword and goes on the roll; the record survives a save | `TestTournamentRunsForReal` | **Passed** |
| The player is called to the ring, handed a practice sword, wins by making the villager yield, is given the honour and the Wardens' offer, and gets their own weapon back; steel in the ring disqualifies; not turning up forfeits; yielding ends it | `TestTournamentPlayerBouts` | **Passed** |
| Entrants practise the day before; villagers fight their bouts out; the crowd watches for more than one kind of reason; someone nearly down yields and someone fresh doesn't | `TestTournamentVillagersAndCrowd` | **Passed** |
| With one fighter the wrestling is called off and the fees go back | `TestTournamentCalledOff` | **Passed** |
| A travelling fighter has a home elsewhere and a history, arrives to lodge at the Kettle and goes home again | `TestTravellingFighter` | **Passed** |
| Kingdoms keep different customs, with at most one cruel one and never the valley's own; there are grounds only where fighting is allowed; a colosseum takes years and stops with an empty treasury; captives are freed when the custom ends; the map and the news say so | `TestRealmArenas` | **Passed** |
| SIN creates, enters, funds and inspects a competition marked as a test; a controlled captivity is held and then freed by the realm's own workings | `TestArenaSIN` | **Passed** |
| Without a book nothing's written; with one an entry is written, the book put down and picked up with its words, saved, and given to the Archive where it can be read; the priest's diary records a grief, is among his things when he dies, and can be taken and read; a meeting shows on the calendar and is reminded of an hour before | `TestJournalsAndDiaries` | **Passed** |
| The village's favourite places vary; a trip to one is planned and described; the loved season lifts the mood and is praised; a villager steps out of a campfire's smoke; in the cold they head for a fire; a messy short-tempered household quarrels about the floor, is overheard of an evening, and makes it up next day | `TestPlacesSeasonsAndQuarrels` | **Passed** |
| Two flints put down lie together, survive a save and are picked up; a lent axe comes back from a diligent friend; a borrowed hammer kept past due costs trust, is remembered and stops further lending; a shared loaf feeds you both; the first taste is recorded; a priest reads with you; a friend told your favourite brings it | `TestSharingThings` | **Passed** |
| An hour of rain soaks you and makes the cold worse, and a fire dries you faster than the open; a sneeze is blessed; hiccups are remarked on; a generous neighbour shares bread with a growling stomach; you sit on the grass and the seat goes when you stand; you lie down and get up; the night sky shows the moon or stars; a cheerful villager hums | `TestSmallThings` | **Passed** |
| A married villager struck down leaves a body with their dagger, purse and keepsake, owed to their spouse; examining names them, the dagger and violence; taking from it in front of the spouse is remembered and charged; giving back the keepsake moves the spouse; the body survives a save; after the burial wait, what's left goes to the heir | `TestRemainsAndBelongings` | **Passed** |
| A meal fills the bowels; the rented room has a chamber pot; in someone's home it's seen, the floor is fouled, the householder demands an apology and a nuisance is charged; by the river it fouls the water; at bursting point there's an accident within two hours, which a wash at the well cleans; fouled bedding needs cloth; a villager in need plans a privy trip; turned off, nothing comes up | `TestBodilyNeeds` | **Passed** |
| Fouling a person costs affection and trust, is remembered and charged, and sends them to wash; a fouled crate spoils its food and needs water to scrub; animals leave muck that piles into a heap, keeps across a save, and is mucked out with a shovel into manure | `TestFoulingAndMuck` | **Passed** |
| Villagers know different dances; one starts the jig at the Kettle in the evening and merry ones who know it join; a shy watcher and the player learn by watching; the player dances what they know but not what they don't; a partner who knows the step teaches it and remembers the dance; asked in words, someone teaches the lantern round; a traveller's stamp spreads through the crowd over many nights; dance knowledge survives a save | `TestDancing` | **Passed** |
| Every new animation draws differently from standing; the menu has shelves and quick slots; a nod is answered; tears bring a friend over; pointing turns a head; anger frightens the timid; a handshake works with an acquaintance but a kiss and holding hands don't, and a kiss works when courting; nothing romantic is possible with a child, though a high five is; comfort eases someone low; a worn-out villager yawns; a wolf nearby startles people | `TestEmotesAndTouch` | **Passed** |
| Walking a wet dirt path muddies your boots and your hygiene; muddy boots print and dirty a house floor; the householder objects and likes you less; the dirt keeps across a save; residents plan to sweep; a broom sweeps it clean, and won't sweep a clean floor | `TestMudAndBrooms` | **Passed** |
| A rough workbench is a free workbench; a fire ring lights, burns half as long again and stays; a tent warms more than a lean-to, which warms more than the open; a rain shelter shelters and falls apart in three days; a rack dries fish that then never spoils; a spit adds a portion of roast; you can sit on a reed mat; a sign is lettered; a cairn goes on the map; a bundle and a bark box hold things; all of it, the sign's words and a launched raft survive a save, and shouldering the bundle brings its contents back | `TestCampPieces` | **Passed** |
| Every essential hand recipe can be reached from what the land gives, through hand recipes alone, with tools that are themselves reachable; every hand recipe is shelved, described and has an icon | `TestHandCraftingHasNoDeadEnds` | **Passed** |
| From an empty pack in summer: gather fibre, branches, flint, stone, reeds and sticks over a few days; make cord, a flint axe, a stone hammer and a scraper; fell a tree; carve a cup and a bowl; make a lean-to; light a fire; drink a fuller drink with the cup | `TestFromNothingByHand` | **Passed** |
| A straw mat lies out and rolls up, leaves last one night; a splint eases a leg; a walking stick eases running; a large basket gathers two more; leaf wraps save fish; a stone pick breaks a boulder but not ore; a shovel digs; a horse eats a feed bundle; catch cheers a child once a day; a toy delights a child; a bracelet means much more to a friend; a flute plays on the stage; tinder lights a fire in a downpour; the menu has shelves, batches and makes time pass | `TestHandMadeThingsWork` | **Passed** |
| A fighter sits better with the brave than the timid, kindness lands differently, and each says so (admire / frighten); the devout warm more to a giver; a short-tempered reserved soul complains and cools after thirty remarks in a day while a sociable one doesn't; twelve chats build familiarity, not affection | `TestOpinionsDiffer` | **Passed** |
| The village holds at least six manners; formal speakers keep their letters and fishers say aye; the same words differ by speaker; flourishes appear sometimes but not on most lines; an impatient soul cuts a long answer short and gives it all when asked again; misunderstandings are occasional and never twice running | `TestMannersOfSpeech` | **Passed** |
| A loss brings a low that shows in the mood reply, makes a friend want to call, takes the appetite, keeps them home, and lifts within forty days; a low person asks for space but still trades; pushing costs affection and ends the talk; leaving them be is thanked; a hug from an acquaintance is declined and asking again costs; finishing an apprenticeship brings pride | `TestLowMoodsAndBoundaries` | **Passed** |
| Reserved people nod rather than speak; housemates at home don't greet; among four talkers a passer-by keeps quiet; two quiet people chat less | `TestNotEveryoneTalks` | **Passed** |
| A hawk needs a glove; a goshawk is manned by a long day on the fist, trained to the lure once a day (never twice) until she flies free, then entered after coming down on three days; flying, she takes a rabbit and gives it up for a scrap when called; days unfed and she's gone; untrained kestrels cast off sometimes go and sometimes come back | `TestFalconry` | **Passed** |
| The loft stands by the Warden post with three Kingsbridge birds; a friend who moved to another town can be written to; the letter costs the postage, flies, rides on by courier and the answer arrives by pigeon post (a bird lost on the way is sent again); the caravan brings birds up; an empty bin weakens a bird and bird seed fills it; with no Kingsbridge bird in the loft the letter is refused | `TestPigeonPost` | **Passed** |
| Your trusting cat is lifted, and you can't jump or climb with it and walk at under full pace; set down it's free; a stray cat claws you and bolts; a wild rabbit kicks free; a hedgehog curls up and can be carried; a newborn whose parents are far off won't be lifted by a stranger, and will with her trusting mother by; a familiar carrier lets a tired baby doze; twenty steps from her parents they come after you, forty and the alarm is raised and the mother's liking falls; her mother then picks her up herself | `TestPickingUpLittleOnes` | **Passed** |
| About one in forty born with a gift; Beastspeech says an unfed horse is hungry, a trusted one trusts you, a fleeing deer is frightened, and reads no person; Appraisal needs the gift, names a relic's thread and finds no magic in bread; Earthsense feels the sinking mud two steps off only while Insight is held; Presence drains mana and fails without; Night Sight lifts the small hours; Second Breath heals a leg at least two and a half times as fast; a villager with Stonevoice refuses an acquaintance and teaches a close friend Earthsense in three sittings | `TestRareGifts` | **Passed** |
| With no gift casting is refused, stamina is higher and mana lower, and vigor grows faster; a modest gift can't cast until three of Mira's lessons on different days wake it, then casts weaker than a strong gift and masters slower; casting to the last drop leaves you spent, casting while spent is refused, and it passes in a minute | `TestMagicalGift` | **Passed** |
| A thief's denial and night account are lies and a witness's aren't; a frightened dislike is hidden behind a lie and a blunt one isn't; an out-of-sight guess about someone away from work names their workplace and is a sincere mistake; without the gift nothing is sensed; mastered, lies, mistakes, guesses, misunderstandings and holding back are told apart, each costing mana and none naming the truth; with no mana nothing; use grows it; the practitioner lies to an acquaintance, owns up to a friend, and teaches over three days; about one in fifty are born with it | `TestTruthAndTruthsense` | **Passed** |
| Home speaks Common and there are other tongues; knowing none a line is foreign but names come through, fluent it's plain, the same word always the same foreign word, half the tongue half the words; a pilgrim with a fifth of Common answers a greeting but not a hard question; talk teaches a little, a lesson more, and a second lesson that day is refused; the scholar beside you translates; the pilgrim leaves at evening and isn't saved; the sheet lists the tongue | `TestTonguesAndThePilgrim` | **Passed** |
| A stranger won't meet; no place gets "where", no time "when", three in the morning a no, and working hours a no; at an hour she's free tomorrow Marta agrees, goes to the well, waits and greets you when you come (liking up); stood up the next day she's at the square, you're not, her liking falls and she says you never came; taken ill before a third she doesn't go and says why; a gift in words opens giving; asked to leave she goes | `TestArrangingToMeet` | **Passed** |
| With Marta and Bram near, naming Marta gets Marta's answer and "Blacksmith" gets Bram's; a whisper isn't heard four steps off; a question to anyone gets one answer; twenty steps off a plain word isn't heard and a shout is; a midnight shout lowers a sleeper's liking; through a wall a plain word isn't heard and a shout is; calling in empty woods gets "No answer"; after asking where Gil is, "Is he married?" is about Gil | `TestSpeakingAloud` | **Passed** |
| A bench at home has two seats; a desk at home offers and opens letter-writing; a crate is storage; four wild finds picked with a basket give at least eight, without at most eight | `TestHouseholdThings` | **Passed** |
| Three fleeces spin six yarn by hand; a loom set up at home is a weaving station and weaves cloth; a tunic can't be sewn without a needle, a needle is made from a fang, the tunic is sewn and the needle kept; a wool tunic is warmer than a leather jerkin; a blanket in the bag leaves you warmer after a winter night out | `TestWoolToClothes` | **Passed** |
| With the store's back room emptied nothing reaches its shelves however often it's restocked; the caravan fills the back room and the shelves fill from it | `TestStoreStockedByTrade` | **Passed** |
| Searching "rope" at the bench lists only recipes making or using rope; with an empty bag the can-make filter shows nothing and with a timber something; timber and honey list their uses | `TestCraftCatalogue` | **Passed** |
| The village has at least four privies, none near the water, the well or on a path; two ales and ten hours make the need show; held too long it slows you; the privy relieves it and says so, and isn't used without need; among the houses stepping aside is refused; out in the woods it's refused with someone in sight and offered and done without | `TestPriviesAndTheWilds` | **Passed** |
| The realm's places have works by kind (no hamlet with drains), not all alike; pits are worse for fevers than conduits; a rich town builds its drains in time and a poor village lets them go; the map line names them | `TestRealmSanitation` | **Passed** |
| Wheat and a herb make gruit in four days; taking it out leaves lees, and the barrel won't brew again until scrubbed with water (and not without it); ale left nine days turns to vinegar; bramble wine left sixteen days ages to fine; a foul barrel stays foul through a save; aged wine is worth over twice the young; herb tea at a fire needs a cooking pot, gives the flask back and warms you; juice spoils | `TestHomeBrewing` | **Passed** |
| No ale reaches the Kettle's shelves by restocking; in a week Marta brews from the pantry grain into an empty cask and taps the ready ones; ten days with no grain anywhere and the ale runs out; with wheat in Gil's crate he brings some over | `TestKettleBrewsItsAle` | **Passed** |
| A drunk flask leaves an empty flask; the well fills it clean and the river with river water; at the water's edge you drink, fill flasks and fill the can at once; open water far from the village is safe-ish and the village reach riskier; there's a recipe to boil river water over a fire; bad water brings the flux hours later even when immune to fevers, doubles thirst, passes and leaves no immunity; a Radiance-born fills a flask clean for mana; an empty can won't water and a full one does | `TestWaterAndTheFlux` | **Passed** |
| Twelve mornings of wild finds: sticks and reeds turn up, each kind only where it would be and never more than the place holds; nettles give fibre and sting; in winter the nettles are gone | `TestWildFinds` | **Passed** |
| The by-hand list holds cord, flint axe, fish trap, bedroll, lean-to and torches and nothing from a station; cord and an axe are made from fibre, flint and a stick; the flint axe fells a tree and blunts three times as fast; a lean-to can be stood under, warms you in the rain, has room for a bedroll and you wake dry; more wood on a fire lengthens it, never past twice a fresh fire | `TestMakingDoInTheWild` | **Passed** |
| A century of the waters left alone: no kind of fish dies out, every Wend kind is still in the valley, the salmon still run up it in autumn, and the moor's peat pools stay fishless | `TestFishStocksPersist` | **Passed** |
| Eight years of hard angling in the valley cut its trout and perch and the yearly catch; fifteen years' rest brings them back from spawning and fish moving in, with no restocking | `TestOverfishingAndRecovery` | **Passed** |
| Netting every sturgeon that runs up the rivers wipes them out within decades, the loss is noted, and none come back in thirty years more | `TestSturgeonCanBeLost` | **Passed** |
| Cut-off tarns hold different fish in different worlds | `TestTarnsDifferByWorld` | **Passed** |
| Landing a fish takes exactly that fish out of its reach (nothing else changes); it's logged in the bestiary with its weight and place, the list shows it, and fishing skill grows | `TestCatchTakesFromWater` | **Passed** |
| Facing open water from any bank offers "Fish here" and casts into that reach; facing dry land doesn't | `TestFishFromAnyBank` | **Passed** |
| Fish stocks in every water and the sea survive a save exactly; an older save without them gets its waters stocked | `TestFishSaveLoad` | **Passed** |
| A cottage plan is marked out free with a site board, refused on the tavern or on top of itself; no work without materials; delivered timber, stone and thatch are used up as the hours go in and the stage advances; a hired builder has a morning shift that does four hours, once a day, is paid from the site, and stops after three unpaid days; finished, it's a building of the player's at the planned spot with a bed; it and a half-built shed survive a load; giving up the shed returns what wasn't used | `TestBuildingPlans` | **Passed** |
| A built market stall is where you sell from, with no rent, and opens the stall menu | `TestOwnMarketStall` | **Passed** |
| K opens build mode and closes it; every kind has pieces; building from nothing, too far, furniture outdoors and fences at a doorway or against a wall are refused with their reasons; a kit builds a turned rail fence; on top of a fence is refused; on the spot needs a hammer, uses the timber and takes time; taken down it's a kit again and no timber comes back; recent pieces are kept; a pen's gate warns before it comes down and comes down on the second go; V marks a favourite | `TestBuildMode` | **Passed** |
| A lone panel stands a whole length; neighbours link north, east, south and west into corners, T-junctions and a crossing; rails meet exactly at the shared edge for every kind; the cache rebuilds when a neighbour comes; a gate lies in the line of a north-south fence and swings when opened | `TestConnectedFences` | **Passed** |
| A stone wall lets nothing through, never rots and is mended only with stone; a rail fence lets rabbits slip through and deer jump, and rots; garden paling is dug under, broken by boar and easily jumped, and the pen report says so | `TestFenceKinds` | **Passed** |
| The valley's masters exist from the start with histories (the captain in the Lantern Guard, a Stone Root priest, a secret Willow Step master), nobody knows the Ember Veil, and the same seed gives the same masters | `TestFightingStyleMasters` | **Passed** |
| Stone Root blocks leak less, cost less and don't knock back, parry longer, roll shorter and breathe faster standing; Willow Step rolls cheaper and longer and is exposed when winded; Lantern Guard hits lighter; a style does nothing with the wrong weapon; a new technique comes off only sometimes | `TestStylesChangeTheFight` | **Passed** |
| A trained villager turns aside blows an untrained one takes, and hits harder | `TestVillagersFightWithTheirStyle` | **Passed** |
| A stranger is refused, so is a lesson at night or for a wanted troublemaker; the secret master owns up only to a friend; a lesson takes an hour, teaches a little, once a day; forty days of lessons build trust, ceiling, level and the student bond; past the ceiling practice is slow; feedback names the real rank | `TestLearningFromATeacher` | **Passed** |
| A teacher notices being surpassed; an unpractised art fades to three fifths and no further; when the master dies the student keeps what they had and takes up the unfinished technique as an ambition, the deeper techniques are announced lost, and a student who works one out again is posted | `TestMastersStudentsAndLoss` | **Passed** |
| Wardens improve drilling under the captain; a child learns their parent's art | `TestVillagersLearnFromEachOther` | **Passed** |
| Cinderhand's treatise teaches nothing without the ember affinity and the first forms with it; the Ember Veil is then the style in hand with a sword; the Arts page lists it; the training post teaches; it all comes through a save | `TestEmberTreatiseAndJournal` | **Passed** |
| SIN's arts census lists the captain and no Ember Veil practitioner; arts set changes a level; arts of shows a record | `TestSinArts` | **Passed** |
| A haye net in deer country takes a real deer or boar; taken up, it's led on a rope and follows you; a deer goes over the fence into a palisade pen and stays a month; a boar behind hurdles breaks out and the notice goes up; a hired keeper's morning round fills the trough with water and feed from the bin, is paid from the box, and quits after three unpaid days | `TestNetsAndKeepers` | **Passed** |
| A park sign by well-kept rabbit pens has appeal; within days villagers visit, pay the fee and leave remarks; neglected, frightened animals drag the rating down with remarks about the shame of it | `TestParkVisitors` | **Passed** |
| A fenced patch with a shut gate is an enclosure and an open gate opens it; a box trap takes a real animal out of the wild count; taken up and let out over a fence it's kept, with a creature in the pen; with no water it dies; a pair with food, water and a hutch settles and breeds young with them as parents; pens and kept animals come through a save; an open gate lets them back into the wild as the same animals; a kind alive only in captivity is gone from the wild, not extinct | `TestKeepingWildAnimals` | **Passed** |
| A world's riverbed holds six lost things, all in water; a cast near one snags it once and never again; a stranger won't teach you, a friend teaches once a day about the kinds they've caught (not others) and your skill grows; emptying a reach leaves fewer fish to see in its shallows | `TestRiverFindsLessonsAndShadows` | **Passed** |
| A spade digs worms after rain but not twice from the same spot; pond stakes and twelve spits of digging make a pond the river fills, empty of fish and not counted as river; tench and roach let in from the keepnet live there and spawn within a year; a rod cast from its bank fishes the pond's own water; four hundred bream foul it; it survives a save; a fish put in a tub dies when nobody feeds it | `TestStewPondAndTub` | **Passed** |
| A hand line casts one tile, a hazel rod two, an ash rod three; better rods take more strain and worn ones less; a rod worn through cracks when a line parts; without a landing net some big trout flap off at the bank, with one none do; a fish dies out of the water within half an hour without a keepnet but not with one; the store sells rods and hooks | `TestTackle` | **Passed** |
| A bite left unstruck goes, leaving the fish in the water; struck and played (reeling only while it rests) fish come to the bank; a big pike hauled through its runs snaps the line and stays in the river; Simple fishing never asks for a strike | `TestStrikeAndReel` | **Passed** |
| Grubs come from the woodpiles (not twice in a day); only a pocketful of live bait without a tin; the chosen bait goes on the hook; flies, paste and minnows each draw their own fish; a fly isn't used up by a cast; a net brings minnows out of the reach's stock; loose worms die faster than tinned | `TestBait` | **Passed** |
| A fresh fish let go at the water rejoins its reach and is noted as released; one kept too long can't be | `TestCatchAndRelease` | **Passed** |
| Thin catches make the fishers close the worst-fished reach with a notice; they keep off it, mind you fishing it, and open it again when its time is up | `TestFishersRestAPoorReach` | **Passed** |
| No in-game text (items, books, dialogue, notices) mentions industrial, modern or science-fiction things; the setting stays strictly medieval | `TestStaysMedieval` | **Passed** |
| Gil's flock has one ram, lambs a season after autumn tupping with both parents on the herdbook and a coat between theirs, draws lambs smaller, sells down to ten in autumn, and loses a very old ewe to age | `TestFlockBreeds` | **Passed** |
| Your hens with a cockerel go broody and hatch chicks; the chicks and their lines survive a save; Gil buys the young you bred | `TestHensHatch` | **Passed** |
| SIN's ecology tools: census, species, inspect and ancestry read the real records; a cull everywhere makes a species extinct for good; accelerating keeps the country in step with the world; introductions are explicit and logged; a spawned wolf is a real record | `TestSinEcology` | **Passed** |
| The bestiary starts locked, unlocks by sighting, tells less of a creature only heard, and marks an undiscovered extinct species | `TestBestiary` | **Passed** |
| Well-fed wolves don't raid; a starving pack next to the valley does, with at most three of its own real wolves | `TestRaidsFromHungryPacks` | **Passed** |
| Every animal born after the founding has a real mother of its own species, born before it, and a father that is male | `TestEcoEveryAnimalHasParents` | **Passed** |
| Rabbits killed in one region never come back alive; nothing is recreated to fill the gap | `TestEcoNoRespawn` | **Passed** |
| Kill every wolf: none ever return and the wolf is recorded extinct | `TestEcoExtinctionIsFinal` | **Passed** |
| Young inherit their mother's size closely (traits are inherited, not rolled) | `TestEcoInheritance` | **Passed** |
| Three boar left alone stay a small fragile population; rabbits halved recover within fifteen years | `TestEcoSmallPopulationsAreFragile` | **Passed** |
| Seeds 777 and 2 keep every species alive for a century with nobody touching them | `TestEcoCenturyBalance` | **Passed** |
| The ecology saves and loads with identical populations, keeps running, refuses a damaged record and grows anew for an older save | `TestEcoSaveLoad` | **Passed** |
| Hedgehogs come out near home gardens at a summer dusk, go in the codex, roll into a still ball when the player is close, are gone by noon and stay in during winter | `TestHedgehogsAtDusk` | **Passed** |
| Red sky before fair, watery before wet, red dawn on a wet day; swallows low before rain and high when fair; the sayings are taught and shown in the codex | `TestWeatherLore` | **Passed** |
| No worms in winter | `TestNoWormsDry` | **Passed** |
| A thrown stick flies, the dog fetches it back and is fonder of you; cats won't; not indoors | `TestFetch` | **Passed** |
| Sitting on a bench and waiting until evening runs the world for nine hours; you stay seated and get hungrier | `TestWaitOnABench` | **Passed** |
| No waiting with a wolf beside you | `TestNoWaitingInDanger` | **Passed** |
| Crows set back unguarded crops (never below a seedling), wait in the rows and fly off when you come; a scarecrow keeps them off | `TestCrowsAndScarecrows` | **Passed** |
| A scarecrow stays up through a save and comes down into your pack | `TestScarecrowSaved` | **Passed** |
| Eight moon phases of two days each, repeating; full moon brightens and new moon darkens the night, not the day; the small hours keep the night's moon; cloud hides it | `TestMoonPhases` | **Passed** |
| The moon icon: new dark, full lit, first quarter right, last quarter left | `TestMoonDrawing` | **Passed** |
| Buying a goat (with a house and the coin), feeding, milking once a day, cheese from three jugs | `TestGoatMilk` | **Passed** |
| A hungry goat gets out, is saved loose, and goes home when fed | `TestGoatGetsOut` | **Passed** |
| A bedroll unrolls outdoors only, takes you to morning a little stiff, and rolls up again | `TestBedroll` | **Passed** |
| No camping with wolves about; a winter night in the open chills you unless there's a fire | `TestCampingDangerAndCold` | **Passed** |
| A bedroll left out is still there (once, and yours) after a save | `TestBedrollSaved` | **Passed** |
| A hungry wolf stalks a rabbit, which bolts; the wolf sprints, kills and eats, the pack joins; the carcass is picked clean and goes in a day | `TestWolvesHunt` | **Passed** |
| A deer carcass still gives a haunch and a hide, once | `TestDeerCarcass` | **Passed** |
| Deer run from a nearby wolf, and tire after a few seconds | `TestDeerRunFromWolves` | **Passed** |
| Wolves don't target insects | `TestWolvesIgnoreInsects` | **Passed** |
| Puddles fill with rain on paths and the square (not in buildings or the river), splash and wet your feet, dry out, and don't lie on snow | `TestPuddles` | **Passed** |
| Breath shows in winter, not on a summer noon or indoors, without touching the world's random numbers | `TestBreathInTheCold` | **Passed** |
| Snow trails: alternating boot prints, hooves and paws; they last hours, and falling snow fills them | `TestSnowTrails` | **Passed** |
| Mud after rain on dirt paths, not grass or dry ground; the paths dry out | `TestMudAfterRain` | **Passed** |
| A few wet prints after wading out of the water, then they dry | `TestWetFeet` | **Passed** |
| The common stall stands on clear cobbles, once, with art | `TestCommonStallOnTheSquare` | **Passed** |
| Renting by the day, laying out and taking back goods; quest items and worn clothes can't be sold | `TestRentAndLayOut` | **Passed** |
| Villagers walk to the counter and buy with their own coin while you mind it; nothing sells when you're away | `TestStallCustomersBuy` | **Passed** |
| Buyers' tastes: loves, hates, their own trade, children, an empty purse | `TestStallTastes` | **Passed** |
| Goods, prices, takings and regulars survive a save; the counter shows the goods | `TestStallSaved` | **Passed** |
| Minding the stall through the afternoon runs the world and reports the sales | `TestMindTheStall` | **Passed** |
| A child minds the stall while you're away, keeps a fifth, and hands over the rest | `TestStallMinder` | **Passed** |
| Talk choices scroll and stay on screen | `TestWheelScrolls` | **Passed** |
| End-of-day summary after sleeping to morning | `TestDayBehindYou` | **Passed** |
| Snares and beehives, saved | `TestSnaresAndBeehives` | **Passed** |
| Snow days: snowball fights and snowmen, saved, melt in spring | `TestSnowDays` | **Passed** |
| Photo mode hides the HUD | `TestPhotoMode` | **Passed** |
| The bard's ballads about the player | `TestBalladsAboutYou` | **Passed** |
| Stove kit for home cooking | `TestStoveKit` | **Passed** |
| Treasure maps: clue, rough cross, dig with a pick, saved | `TestTreasureMaps` | **Passed** |
| Preserves and brewing: crock and barrel, saved contents, stronger drinks | `TestPreservesAndBrewing` | **Passed** |
| Tavern brawls and breaking them up | `TestTavernBrawls` | **Passed** |
| Little happenings: lost ring and cat up a tree, saved | `TestLittleHappenings` | **Passed** |
| Attire reactions: respect, wariness, charm and prices | `TestDressedTheirPart` | **Passed** |
| Every item has a definition and an icon that isn't blank | `TestEveryItemHasAnIcon` | **Passed** |
| A day and a half of village life with every new system active (house, post, horse, treasure hunt, friends): no panics, nobody off the map, nothing piling up, saves cleanly | `TestVillageLifeSoak` | **Passed** |
| Wildlife art round-trips through the art kit | `TestWildArtRoundTrip` | **Passed** |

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
- Hand-played balance of the new village-life systems (prices, chances and timings are tuned by reasoning and tests, not yet by long play).
- Frame rate on an actual mid-range Windows PC.
- Hand-played balance of the prologue and the Hollow Alpha fight.
- The arrest dialog and the 'resist' option in the real UI.
- Typing into the conversation window with a non-US keyboard layout.
- Hand-played pacing of the realm simulation over many in-game years.

## Known issues

- The exe is unsigned, so SmartScreen warns on first launch.
- Fog is drawn in 6-pixel blocks, which can look slightly blocky.

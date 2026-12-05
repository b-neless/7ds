# EVERWOVEN ecosystem report

How the persistent animal ecology behaves when it is left alone for 100, 500, 1,000 and 10,000 in-game years (a year is 40 days), across several world seeds, with no player and no artificial safeguards. Every run is reproducible: `go run ./cmd/ecosim -seed S -years N -csv out.csv`, then `python3 tools/ecoreport.py DIR` for the tables below.

## What is simulated

- **The country:** the valley in nine parts plus ten outer lands (woods, hills, moors, marsh, fens, downs), each with its own meadow, woodland, water and gardens. The valley is measured from the real map every day, so felled woods feed fewer animals.
- **Food:** grass, browse, insects and pond weed grow by season. Each year has its own character: some summers are droughts, some winters hard or mild, some autumns are mast years.
- **Animals:** eight species. Seven of them (rabbit, roe deer, wild boar, grey wolf, red fox, hedgehog, mallard) are individual records with parents and six inherited traits, and every trait has a cost. Field voles are a counted swarm.
- **Life events:** animals breed by season, carry or brood their young, wean them and die of age, hunger, sickness, misadventure or predators. They disperse when grown, migrate from frozen water and hibernate.
- **Wolves:** they live in packs, and only the leading pair breeds; a she-wolf takes an unrelated male over her son. A pack short of a breeder draws in a lone wolf. New packs form only where the woods and game will hold them, and wolves eat carrion.
- **How hunters choose:** a hunter picks prey by preference and abundance and can come home with nothing. Scarce prey therefore gets a refuge: roe deer are scattered and wary, rabbits and foxes have bolt-holes, and grown ducks off the nest fly away. Foxes fall back on worms, beetles and berries.
- **Lean years:** food that falls short goes to the strongest, so a lean year thins a population instead of starving every animal at once.

## No safeguards

Nothing in the model keeps a species alive except its own biology:

- no respawning;
- no minimum populations;
- no immortal breeding pairs;
- no hidden reserves or immigration from outside the simulated country.

When the last animal of a species dies, the species is extinct for good, and a part of the country that loses a species only gets it back if animals walk in or are born there. The test suite checks this directly:

- `TestEcoNoRespawn`, `TestEcoExtinctionIsFinal` and `TestEcoEveryAnimalHasParents` check that nothing comes back once gone.
- `TestEcoSmallPopulationsAreFragile` shows a handful of isolated boar staying fragile while a halved rabbit population recovers.
- `TestEcoCenturyBalance` keeps the century check in every build.

## Results

Six seeds ran for 1,000 years and two seeds for 10,000 years (the 100- and 500-year windows are the start of each run). No species was lost for good in any run. Every species crashed at times, after droughts, hard winters or predator peaks, and every crash recovered through births. The ducks and wolves of the valley itself came and went hundreds of times over 10,000 years as animals moved in and out.

| Seed | Years | Species lost for good | Lowest count (rabbit / deer / boar / wolf / fox / hedgehog / mallard) |
|---|---:|---|---|
| 2 | 1,000 | none | 760 / 106 / 347 / 28 / 160 / 684 / 283 |
| 3 | 1,000 | none | 789 / 72 / 258 / 8 / 173 / 666 / 272 |
| 4 | 1,000 | none | 686 / 69 / 270 / 5 / 180 / 665 / 226 |
| 5 | 1,000 | none | 731 / 44 / 292 / 24 / 175 / 675 / 272 |
| 99 | 1,000 | none | 750 / 84 / 386 / 16 / 184 / 675 / 301 |
| 777 | 1,000 | none | 774 / 80 / 344 / 29 / 173 / 676 / 262 |
| 2 | 10,000 | none | 115 / 37 / 347 / 28 / 134 / 684 / 166 |
| 777 | 10,000 | none | 177 / 46 / 250 / 9 / 99 / 676 / 133 |
Wolves are the most precarious species, as a top predator should be. The country holds about 80 of them in a handful of packs, and in two runs they fell below ten before recovering. Hedgehogs are the steadiest, held by crowding and having no predators in this model. Rabbits swing widely from year to year and never come close to vanishing. Vole deaths in the tables count only those taken by predators; the swarm's other losses are counted in its yearly total.

## What the long runs found, and what was fixed

Each problem below was a real flaw in the biology, and each was fixed in the biology rather than by propping populations up:

1. **Burn-in sickness.** The years simulated before the story began ran on negative day numbers, and day 0 meant "never". Every region counted as in an outbreak for the whole burn-in, so deer fell from 534 to 46 and the wolves died out before the game began. The country now keeps its own positive calendar.
2. **Lean years starved everyone at once.** Food was shared evenly, so a drought starved every animal together: rabbits fell from 2,400 to 8 and deer to 22. Food that falls short now goes to the strongest; the weak and the young starve or leave.
3. **Hyperpredation.** Foxes kept alive by other food kept hunting rabbits, voles and ducks at full rate as those grew scarce, and wiped out rabbits, voles and ducks in one seed. Hunters now often find nothing when prey is scarce and turn to other food.
4. **Wolves died out over centuries (4 of 7 runs, at years 223 to 2,087).** Their food was fine. The breeding pairs had been scattered across regions by a bug: an animal that moved away on a given day could still join a pack back where it had come from. With that fixed, packs also avoid inbreeding, and a pack missing a breeder draws in lone wolves from next door.
5. **Rabbits pinned low by foxes (as few as 62).** Warrens now give rabbits a bolt-hole, and colony animals find mates in the next region.
6. **Once-a-year breeders bred only every other year.** The wait after a birth was a full year, so deer, boar, wolves, foxes and mallards missed every second season. Roe deer then fell to wolves fed on plentiful boar, so they were made scattered and hard to find when few, as roe deer really are.

Extinction remains real. The test suite shows a handful of isolated animals dying out. A species culled to nothing with SIN never returns. In the game, hunting, felling the woods or a run of hard years can still drive a part of the valley's population to nothing.

## The waters

The fish were added to the same country after the land animals' runs above, and run with them in the same simulator, a day at a time. There are nineteen kinds in every water that suits them: the three reaches of the Wend in the valley, the brooks of the woods and hills, the Southern Marsh and the Fenlands, the Kingsbridge river and the fell tarns. The Western Moor's peat pools hold none. Each water holds counted fish of each kind (this year's fry, the growing young and the grown fish, with their mean age and condition). They spawn on their own grounds in their own season, the young grow up, they compete for the water's insects, weed, plankton and bottom food, the hunters eat the fry and small fish, and whole fish wander along the waterways towards less crowded water. Salmon and sturgeon grow up at sea and run up the rivers to spawn; eels grow up in fresh water and go down to the sea to spawn. The sea holds only the fish that went down to it, so nothing comes into the country from outside. The tarns are cut off, and each holds only the kinds that happened to reach it, which differs from world to world.

### Left alone for 1,000 years

Three seeds ran for 1,000 years with nobody fishing. No kind of fish died out. Only one was ever lost from the valley's reaches: in seed 2 the fen carp, which barely lives in the Wend, twice dwindled to nothing there and came back from the marsh. The populations below count fish big enough to catch, in all waters and the sea, from year 10.

| Fish | Seed 777 (min / mean / max) | Seed 2 | Seed 3 |
|---|---|---|---|
| trout | 3,286 / 4,392 / 5,102 | 3,385 / 4,278 / 5,081 | 3,346 / 4,441 / 5,150 |
| perch | 1,676 / 2,584 / 3,318 | 1,925 / 2,622 / 3,182 | 1,768 / 2,616 / 3,281 |
| eel | 3,104 / 3,490 / 3,705 | 3,101 / 3,494 / 3,718 | 3,086 / 3,492 / 3,772 |
| salmon | 478 / 788 / 988 | 522 / 784 / 1,023 | 480 / 782 / 981 |
| pike | 117 / 169 / 213 | 135 / 174 / 211 | 123 / 170 / 215 |
| burbot | 499 / 674 / 819 | 506 / 687 / 819 | 532 / 716 / 871 |
| roach | 1,812 / 3,100 / 4,331 | 2,099 / 3,165 / 4,082 | 1,897 / 3,113 / 4,190 |
| bream | 2,783 / 3,884 / 4,763 | 3,130 / 3,946 / 4,636 | 2,862 / 3,895 / 4,696 |
| tench | 1,171 / 1,563 / 1,885 | 1,267 / 1,583 / 1,834 | 1,170 / 1,567 / 1,863 |
| carp | 446 / 607 / 756 | 506 / 622 / 744 | 456 / 609 / 758 |
| chub | 596 / 721 / 806 | 641 / 730 / 795 | 622 / 723 / 808 |
| gudgeon | 3,917 / 5,416 / 6,324 | 4,217 / 5,473 / 6,343 | 4,045 / 5,429 / 6,401 |
| minnow | 8,708 / 12,883 / 15,414 | 9,070 / 12,690 / 15,110 | 8,878 / 13,080 / 15,919 |
| grayling | 1,059 / 1,302 / 1,550 | 1,083 / 1,314 / 1,522 | 1,052 / 1,308 / 1,545 |
| sturgeon | 100 / 106 / 111 | 103 / 107 / 111 | 101 / 106 / 111 |
| crayfish | 6,806 / 9,195 / 10,814 | 7,345 / 9,301 / 10,755 | 7,180 / 9,319 / 10,918 |
| char | 804 / 975 / 1,112 | 438 / 534 / 611 | 268 / 337 / 383 |
| glimmerdace | 3,392 / 4,664 / 5,482 | 3,638 / 4,711 / 5,483 | 3,454 / 4,676 / 5,583 |
| bogjaw | 928 / 1,059 / 1,175 | 974 / 1,071 / 1,166 | 928 / 1,061 / 1,174 |

The fish are steadier than the land animals: a population of fish is spread over many year classes, and a bad spawning year only thins one of them. The swings come from the weather: hard winters scour the trout's and salmon's autumn spawning gravel, and warm summers bring on the roach, bream, tench and carp. The pike, as the top hunters, are fewest: about 170 in the whole country, and fifteen or so in the valley. The fell char differ most from seed to seed, because each world's tarns hold whichever fish happened to reach them.

### A century of hard angling, and after

Two runs added heavy angling from year 50 to year 150: sixty casts a day, with a worm, in each of the valley's three reaches, about 2,600 fish a year taken out of the valley. The figures below are fish big enough to catch in the valley's reaches: before the angling (years 30 to 50), at its end (years 130 to 150), the first ten years after it stopped, and fifty and a hundred and fifty years on.

| Fish | Before | Fished | Next 10 years | 50 years on | 150 years on |
|---|---:|---:|---:|---:|---:|
| trout | 1,276 | 344 | 1,090 | 1,225 | 1,196 |
| perch | 268 | 45 | 154 | 259 | 267 |
| pike | 16 | 4 | 3 | 9 | 17 |
| chub | 333 | 44 | 186 | 322 | 324 |
| grayling | 498 | 140 | 452 | 513 | 529 |
| roach | 823 | 230 | 621 | 807 | 808 |

That is seed 777; seed 2 ran the same way. Hard angling cut the valley's game fish to between an eighth and a third of their numbers, and the catch fell with them. Nothing was fished out completely, because fish kept swimming in from the North Woods' brooks and the Southern Marsh. Once the angling stopped, trout, chub, grayling and roach were back within ten years. The pike, slow to grow and few to begin with, took 30 to 50 years.

### What the long runs found in the fish, and what was fixed

1. **Fish that could never come back.** The first version moved fish between waters as fractions of a fish. A fished-out reach next to a marsh full of pike received a quarter of a pike a day, and the rule that clears away the last fraction of a population erased it every night, so the valley's pike, once fished out, never returned. Fish now move as whole fish (a quarter of a fish is one fish on one day in four, drawn from the fish's own random stream). In the same run the pike came back over decades.
2. **Fractions of fish spawning.** A reach could keep a remnant of 0.7 of a sturgeon, and that remnant spawned. Spawning now takes a pair. `TestSturgeonCanBeLost` checks that netting every sturgeon run wipes them out within decades and that none return.
3. **No years good or bad.** At first, how the year treated the eggs was applied before the spawning grounds' limit, which hid it, so every year class was the same size. The year now decides how many of the fry the grounds raised survive.

`TestFishStocksPersist`, `TestOverfishingAndRecovery`, `TestSturgeonCanBeLost` and `TestTarnsDifferByWorld` keep these checks in every build. The run summaries are in `docs/ecoruns/` (the `*_press` files are the angling runs); `go run ./cmd/ecosim -seed 777 -years 300 -fishing 60 -fishfrom 50 -fishto 150 -csv out.csv` reproduces the angling run with every year's numbers, and the `fish_` columns of any run's CSV hold each kind's numbers, the valley's share and the catch.


## Detailed tables

Columns:
- **Crashes:** times a population fell below half its long-run mean.
- **Recovered:** times it then climbed back above nine tenths of that mean.
- **Lost from valley:** times the valley's own population of that species hit zero.

### Seed 2: 10,000 years


**First 100 years** (100 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 1096 | 2041 | 2507 | 0 | 0 | 250,287 | 249,676 | 0 | no |
| deer | 196 | 323 | 517 | 0 | 0 | 11,549 | 11,663 | 0 | no |
| boar | 347 | 540 | 732 | 0 | 0 | 28,428 | 28,438 | 0 | no |
| wolf | 59 | 83 | 118 | 0 | 0 | 2,230 | 2,194 | 0 | no |
| fox | 160 | 267 | 330 | 0 | 0 | 11,435 | 11,521 | 0 | no |
| hedgehog | 684 | 754 | 821 | 0 | 0 | 30,976 | 30,987 | 0 | no |
| duck | 307 | 428 | 576 | 0 | 0 | 30,067 | 30,074 | 3 | no |
| vole | 486 | 737 | 979 | 0 | 0 | 157,490 | 79,474 | 0 | no |

Food (mean standing grass and browse): min 1625, mean 4978, max 7435. Climate: 4 drought summers, 11 hard winters, 21 mast autumns.

**First 500 years** (500 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 835 | 1939 | 2507 | 8 | 8 | 1,318,374 | 1,317,977 | 0 | no |
| deer | 113 | 269 | 517 | 3 | 3 | 48,425 | 48,515 | 0 | no |
| boar | 347 | 556 | 775 | 0 | 0 | 141,617 | 141,546 | 0 | no |
| wolf | 28 | 80 | 134 | 3 | 3 | 10,985 | 10,958 | 7 | no |
| fox | 160 | 271 | 363 | 0 | 0 | 56,710 | 56,743 | 0 | no |
| hedgehog | 684 | 757 | 845 | 0 | 0 | 156,609 | 156,597 | 0 | no |
| duck | 291 | 431 | 576 | 0 | 0 | 154,294 | 154,326 | 17 | no |
| vole | 421 | 691 | 979 | 0 | 0 | 740,273 | 356,220 | 0 | no |

Food (mean standing grass and browse): min 1053, mean 5136, max 8476. Climate: 28 drought summers, 38 hard winters, 112 mast autumns.

**First 1,000 years** (1000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 760 | 1911 | 2548 | 18 | 18 | 2,739,910 | 2,739,713 | 0 | no |
| deer | 106 | 266 | 517 | 4 | 4 | 95,147 | 95,318 | 0 | no |
| boar | 347 | 576 | 775 | 0 | 0 | 271,377 | 271,239 | 0 | no |
| wolf | 28 | 77 | 134 | 2 | 2 | 20,645 | 20,616 | 15 | no |
| fox | 160 | 279 | 369 | 0 | 0 | 113,379 | 113,426 | 0 | no |
| hedgehog | 684 | 771 | 885 | 0 | 0 | 317,818 | 317,700 | 0 | no |
| duck | 283 | 436 | 601 | 0 | 0 | 306,405 | 306,313 | 42 | no |
| vole | 356 | 648 | 979 | 0 | 0 | 1,396,721 | 669,160 | 0 | no |

Food (mean standing grass and browse): min 963, mean 4704, max 8476. Climate: 61 drought summers, 75 hard winters, 225 mast autumns.

**All 10,000 years** (10000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 115 | 1380 | 2619 | 35 | 35 | 22,540,824 | 22,540,286 | 0 | no |
| deer | 37 | 239 | 726 | 35 | 35 | 927,204 | 927,310 | 2 | no |
| boar | 347 | 621 | 981 | 0 | 0 | 3,168,994 | 3,168,827 | 0 | no |
| wolf | 28 | 89 | 152 | 12 | 12 | 244,394 | 244,365 | 45 | no |
| fox | 134 | 274 | 396 | 1 | 1 | 1,110,400 | 1,110,393 | 0 | no |
| hedgehog | 684 | 810 | 933 | 0 | 0 | 3,195,562 | 3,195,559 | 0 | no |
| duck | 166 | 433 | 653 | 6 | 6 | 3,183,812 | 3,183,731 | 478 | no |
| vole | 348 | 603 | 1395 | 0 | 0 | 12,949,103 | 5,642,478 | 0 | no |

Food (mean standing grass and browse): min 858, mean 4590, max 8928. Climate: 775 drought summers, 800 hard winters, 2313 mast autumns.

### Seed 777: 10,000 years


**First 100 years** (100 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 985 | 1887 | 2611 | 0 | 0 | 241,856 | 243,046 | 0 | no |
| deer | 170 | 284 | 446 | 0 | 0 | 10,801 | 11,206 | 0 | no |
| boar | 438 | 563 | 802 | 0 | 0 | 30,768 | 30,822 | 0 | no |
| wolf | 43 | 83 | 114 | 0 | 0 | 2,332 | 2,296 | 0 | no |
| fox | 199 | 261 | 308 | 0 | 0 | 10,960 | 10,970 | 0 | no |
| hedgehog | 676 | 753 | 817 | 0 | 0 | 31,601 | 31,594 | 0 | no |
| duck | 330 | 439 | 561 | 0 | 0 | 31,729 | 31,742 | 1 | no |
| vole | 467 | 737 | 883 | 0 | 0 | 153,851 | 73,638 | 0 | no |

Food (mean standing grass and browse): min 1732, mean 5460, max 9032. Climate: 9 drought summers, 4 hard winters, 17 mast autumns.

**First 500 years** (500 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 824 | 1873 | 2611 | 7 | 7 | 1,303,235 | 1,303,735 | 0 | no |
| deer | 89 | 230 | 447 | 2 | 1 | 42,648 | 43,217 | 0 | no |
| boar | 360 | 569 | 812 | 0 | 0 | 154,746 | 154,803 | 0 | no |
| wolf | 36 | 79 | 114 | 2 | 2 | 10,917 | 10,893 | 3 | no |
| fox | 175 | 258 | 335 | 0 | 0 | 53,058 | 53,104 | 0 | no |
| hedgehog | 676 | 756 | 849 | 0 | 0 | 155,915 | 155,831 | 0 | no |
| duck | 262 | 433 | 573 | 0 | 0 | 151,936 | 152,034 | 24 | no |
| vole | 422 | 703 | 1019 | 0 | 0 | 743,818 | 358,355 | 0 | no |

Food (mean standing grass and browse): min 1574, mean 5469, max 9973. Climate: 46 drought summers, 41 hard winters, 107 mast autumns.

**First 1,000 years** (1000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 774 | 1878 | 2611 | 30 | 30 | 2,721,236 | 2,722,111 | 0 | no |
| deer | 80 | 201 | 447 | 4 | 4 | 74,796 | 75,311 | 0 | no |
| boar | 344 | 589 | 827 | 0 | 0 | 315,396 | 315,259 | 0 | no |
| wolf | 29 | 79 | 114 | 3 | 3 | 21,858 | 21,852 | 9 | no |
| fox | 173 | 255 | 337 | 0 | 0 | 102,752 | 102,762 | 0 | no |
| hedgehog | 676 | 769 | 876 | 0 | 0 | 320,861 | 320,781 | 0 | no |
| duck | 262 | 443 | 582 | 0 | 0 | 300,415 | 300,462 | 61 | no |
| vole | 376 | 672 | 1019 | 0 | 0 | 1,430,679 | 686,610 | 0 | no |

Food (mean standing grass and browse): min 1199, mean 5392, max 9973. Climate: 89 drought summers, 77 hard winters, 212 mast autumns.

**All 10,000 years** (10000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 177 | 1525 | 2611 | 47 | 47 | 25,005,669 | 25,005,651 | 0 | no |
| deer | 46 | 184 | 585 | 54 | 54 | 731,047 | 731,484 | 0 | no |
| boar | 250 | 610 | 919 | 5 | 5 | 3,320,476 | 3,320,414 | 0 | no |
| wolf | 9 | 81 | 143 | 39 | 39 | 229,850 | 229,822 | 134 | no |
| fox | 99 | 261 | 385 | 1 | 1 | 1,049,272 | 1,049,226 | 0 | no |
| hedgehog | 676 | 812 | 925 | 0 | 0 | 3,190,082 | 3,190,054 | 0 | no |
| duck | 133 | 445 | 660 | 5 | 5 | 3,130,745 | 3,130,806 | 496 | no |
| vole | 347 | 608 | 1242 | 0 | 0 | 13,131,081 | 5,768,237 | 0 | no |

Food (mean standing grass and browse): min 939, mean 5091, max 9973. Climate: 782 drought summers, 884 hard winters, 2289 mast autumns.

### Seed 2: 1,000 years


**First 100 years** (100 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 1096 | 2041 | 2507 | 0 | 0 | 250,287 | 249,676 | 0 | no |
| deer | 196 | 323 | 517 | 0 | 0 | 11,549 | 11,663 | 0 | no |
| boar | 347 | 540 | 732 | 0 | 0 | 28,428 | 28,438 | 0 | no |
| wolf | 59 | 83 | 118 | 0 | 0 | 2,230 | 2,194 | 0 | no |
| fox | 160 | 267 | 330 | 0 | 0 | 11,435 | 11,521 | 0 | no |
| hedgehog | 684 | 754 | 821 | 0 | 0 | 30,976 | 30,987 | 0 | no |
| duck | 307 | 428 | 576 | 0 | 0 | 30,067 | 30,074 | 3 | no |
| vole | 486 | 737 | 979 | 0 | 0 | 157,490 | 79,474 | 0 | no |

Food (mean standing grass and browse): min 1625, mean 4978, max 7435. Climate: 4 drought summers, 11 hard winters, 21 mast autumns.

**First 500 years** (500 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 835 | 1939 | 2507 | 8 | 8 | 1,318,374 | 1,317,977 | 0 | no |
| deer | 113 | 269 | 517 | 3 | 3 | 48,425 | 48,515 | 0 | no |
| boar | 347 | 556 | 775 | 0 | 0 | 141,617 | 141,546 | 0 | no |
| wolf | 28 | 80 | 134 | 3 | 3 | 10,985 | 10,958 | 7 | no |
| fox | 160 | 271 | 363 | 0 | 0 | 56,710 | 56,743 | 0 | no |
| hedgehog | 684 | 757 | 845 | 0 | 0 | 156,609 | 156,597 | 0 | no |
| duck | 291 | 431 | 576 | 0 | 0 | 154,294 | 154,326 | 17 | no |
| vole | 421 | 691 | 979 | 0 | 0 | 740,273 | 356,220 | 0 | no |

Food (mean standing grass and browse): min 1053, mean 5136, max 8476. Climate: 28 drought summers, 38 hard winters, 112 mast autumns.

**All 1,000 years** (1000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 760 | 1911 | 2548 | 18 | 18 | 2,739,910 | 2,739,713 | 0 | no |
| deer | 106 | 266 | 517 | 4 | 4 | 95,147 | 95,318 | 0 | no |
| boar | 347 | 576 | 775 | 0 | 0 | 271,377 | 271,239 | 0 | no |
| wolf | 28 | 77 | 134 | 2 | 2 | 20,645 | 20,616 | 15 | no |
| fox | 160 | 279 | 369 | 0 | 0 | 113,379 | 113,426 | 0 | no |
| hedgehog | 684 | 771 | 885 | 0 | 0 | 317,818 | 317,700 | 0 | no |
| duck | 283 | 436 | 601 | 0 | 0 | 306,405 | 306,313 | 42 | no |
| vole | 356 | 648 | 979 | 0 | 0 | 1,396,721 | 669,160 | 0 | no |

Food (mean standing grass and browse): min 963, mean 4704, max 8476. Climate: 61 drought summers, 75 hard winters, 225 mast autumns.

### Seed 3: 1,000 years


**First 100 years** (100 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 1021 | 1991 | 2455 | 0 | 0 | 255,081 | 255,449 | 0 | no |
| deer | 98 | 297 | 444 | 1 | 0 | 10,776 | 11,314 | 0 | no |
| boar | 269 | 533 | 747 | 0 | 0 | 28,946 | 29,254 | 0 | no |
| wolf | 31 | 89 | 122 | 2 | 1 | 2,526 | 2,556 | 2 | no |
| fox | 202 | 266 | 332 | 0 | 0 | 10,985 | 11,037 | 0 | no |
| hedgehog | 685 | 749 | 812 | 0 | 0 | 31,681 | 31,664 | 0 | no |
| duck | 301 | 417 | 545 | 0 | 0 | 30,579 | 30,871 | 3 | no |
| vole | 465 | 727 | 1016 | 0 | 0 | 151,716 | 72,171 | 0 | no |

Food (mean standing grass and browse): min 1303, mean 5205, max 8861. Climate: 9 drought summers, 8 hard winters, 22 mast autumns.

**First 500 years** (500 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 832 | 1930 | 2535 | 4 | 4 | 1,313,981 | 1,314,353 | 0 | no |
| deer | 72 | 194 | 603 | 2 | 2 | 35,143 | 35,649 | 0 | no |
| boar | 258 | 525 | 750 | 1 | 1 | 146,544 | 146,494 | 0 | no |
| wolf | 10 | 79 | 134 | 5 | 5 | 11,917 | 11,929 | 9 | no |
| fox | 173 | 263 | 344 | 0 | 0 | 53,986 | 53,999 | 0 | no |
| hedgehog | 666 | 754 | 839 | 0 | 0 | 156,180 | 156,119 | 0 | no |
| duck | 272 | 430 | 578 | 0 | 0 | 149,479 | 149,655 | 21 | no |
| vole | 428 | 692 | 1016 | 0 | 0 | 737,786 | 350,284 | 0 | no |

Food (mean standing grass and browse): min 1303, mean 6038, max 9143. Climate: 43 drought summers, 50 hard winters, 108 mast autumns.

**All 1,000 years** (1000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 789 | 1928 | 2535 | 13 | 13 | 2,699,143 | 2,699,878 | 0 | no |
| deer | 72 | 178 | 603 | 4 | 4 | 65,049 | 65,524 | 0 | no |
| boar | 258 | 567 | 914 | 3 | 3 | 305,240 | 305,251 | 0 | no |
| wolf | 8 | 83 | 134 | 8 | 8 | 24,824 | 24,781 | 18 | no |
| fox | 173 | 270 | 361 | 0 | 0 | 107,949 | 107,949 | 0 | no |
| hedgehog | 666 | 766 | 877 | 0 | 0 | 316,721 | 316,661 | 0 | no |
| duck | 272 | 441 | 588 | 0 | 0 | 293,539 | 293,745 | 36 | no |
| vole | 393 | 656 | 1016 | 0 | 0 | 1,411,360 | 669,275 | 0 | no |

Food (mean standing grass and browse): min 1303, mean 5775, max 9143. Climate: 89 drought summers, 88 hard winters, 227 mast autumns.

### Seed 4: 1,000 years


**First 100 years** (100 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 931 | 1882 | 2481 | 1 | 1 | 236,366 | 236,813 | 0 | no |
| deer | 160 | 301 | 588 | 0 | 0 | 11,495 | 11,678 | 0 | no |
| boar | 270 | 519 | 727 | 0 | 0 | 27,128 | 27,028 | 0 | no |
| wolf | 5 | 71 | 121 | 1 | 0 | 1,913 | 1,951 | 4 | no |
| fox | 192 | 266 | 359 | 0 | 0 | 10,811 | 10,775 | 0 | no |
| hedgehog | 694 | 753 | 819 | 0 | 0 | 31,698 | 31,758 | 0 | no |
| duck | 320 | 412 | 539 | 0 | 0 | 29,822 | 29,789 | 4 | no |
| vole | 454 | 732 | 931 | 0 | 0 | 154,980 | 74,535 | 0 | no |

Food (mean standing grass and browse): min 1159, mean 5436, max 8975. Climate: 7 drought summers, 9 hard winters, 26 mast autumns.

**First 500 years** (500 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 758 | 1856 | 2481 | 5 | 5 | 1,283,340 | 1,283,472 | 0 | no |
| deer | 69 | 241 | 588 | 2 | 1 | 44,001 | 44,501 | 0 | no |
| boar | 270 | 533 | 735 | 0 | 0 | 143,000 | 143,042 | 0 | no |
| wolf | 5 | 78 | 128 | 2 | 2 | 11,006 | 10,992 | 12 | no |
| fox | 180 | 260 | 359 | 0 | 0 | 53,638 | 53,656 | 0 | no |
| hedgehog | 687 | 756 | 836 | 0 | 0 | 156,635 | 156,678 | 0 | no |
| duck | 305 | 426 | 568 | 0 | 0 | 153,446 | 153,426 | 17 | no |
| vole | 438 | 697 | 931 | 0 | 0 | 743,594 | 349,633 | 0 | no |

Food (mean standing grass and browse): min 1009, mean 5561, max 8975. Climate: 38 drought summers, 38 hard winters, 116 mast autumns.

**All 1,000 years** (1000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 686 | 1855 | 2617 | 19 | 19 | 2,698,164 | 2,698,492 | 0 | no |
| deer | 69 | 185 | 588 | 6 | 5 | 67,672 | 68,204 | 0 | no |
| boar | 270 | 533 | 745 | 0 | 0 | 287,936 | 288,018 | 0 | no |
| wolf | 5 | 77 | 128 | 8 | 8 | 22,553 | 22,548 | 23 | no |
| fox | 180 | 264 | 368 | 0 | 0 | 112,595 | 112,623 | 0 | no |
| hedgehog | 665 | 756 | 836 | 0 | 0 | 309,560 | 309,631 | 0 | no |
| duck | 226 | 427 | 568 | 0 | 0 | 304,120 | 304,149 | 48 | no |
| vole | 373 | 665 | 931 | 0 | 0 | 1,428,002 | 662,783 | 0 | no |

Food (mean standing grass and browse): min 1009, mean 5823, max 8975. Climate: 69 drought summers, 78 hard winters, 234 mast autumns.

### Seed 5: 1,000 years


**First 100 years** (100 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 926 | 1965 | 2361 | 2 | 2 | 255,268 | 255,396 | 0 | no |
| deer | 155 | 285 | 466 | 0 | 0 | 11,162 | 11,698 | 0 | no |
| boar | 379 | 508 | 696 | 0 | 0 | 28,272 | 28,353 | 0 | no |
| wolf | 48 | 84 | 119 | 0 | 0 | 2,366 | 2,361 | 0 | no |
| fox | 208 | 267 | 330 | 0 | 0 | 10,838 | 10,941 | 0 | no |
| hedgehog | 680 | 754 | 828 | 0 | 0 | 31,273 | 31,270 | 0 | no |
| duck | 272 | 430 | 547 | 0 | 0 | 31,080 | 31,041 | 2 | no |
| vole | 460 | 718 | 950 | 0 | 0 | 152,673 | 72,071 | 0 | no |

Food (mean standing grass and browse): min 1173, mean 5153, max 8049. Climate: 8 drought summers, 9 hard winters, 25 mast autumns.

**First 500 years** (500 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 790 | 1866 | 2546 | 8 | 8 | 1,332,936 | 1,333,992 | 0 | no |
| deer | 76 | 198 | 466 | 2 | 2 | 37,450 | 37,968 | 0 | no |
| boar | 292 | 538 | 757 | 0 | 0 | 146,998 | 147,016 | 0 | no |
| wolf | 24 | 78 | 119 | 2 | 2 | 10,952 | 10,938 | 4 | no |
| fox | 188 | 255 | 330 | 0 | 0 | 51,525 | 51,528 | 0 | no |
| hedgehog | 675 | 762 | 854 | 0 | 0 | 158,545 | 158,486 | 0 | no |
| duck | 272 | 433 | 576 | 0 | 0 | 154,332 | 154,280 | 18 | no |
| vole | 411 | 691 | 988 | 0 | 0 | 733,922 | 344,871 | 0 | no |

Food (mean standing grass and browse): min 1173, mean 5724, max 9103. Climate: 40 drought summers, 44 hard winters, 118 mast autumns.

**All 1,000 years** (1000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 731 | 1844 | 2546 | 19 | 18 | 2,776,970 | 2,778,470 | 0 | no |
| deer | 44 | 183 | 466 | 5 | 5 | 68,979 | 69,565 | 0 | no |
| boar | 292 | 571 | 787 | 0 | 0 | 297,882 | 297,682 | 0 | no |
| wolf | 24 | 76 | 119 | 2 | 2 | 21,336 | 21,345 | 10 | no |
| fox | 175 | 257 | 357 | 0 | 0 | 100,875 | 100,944 | 0 | no |
| hedgehog | 675 | 785 | 897 | 0 | 0 | 326,503 | 326,436 | 0 | no |
| duck | 272 | 436 | 576 | 0 | 0 | 296,760 | 296,744 | 38 | no |
| vole | 380 | 657 | 988 | 0 | 0 | 1,405,936 | 651,968 | 0 | no |

Food (mean standing grass and browse): min 857, mean 5421, max 9103. Climate: 84 drought summers, 81 hard winters, 238 mast autumns.

### Seed 777: 1,000 years


**First 100 years** (100 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 985 | 1887 | 2611 | 0 | 0 | 241,856 | 243,046 | 0 | no |
| deer | 170 | 284 | 446 | 0 | 0 | 10,801 | 11,206 | 0 | no |
| boar | 438 | 563 | 802 | 0 | 0 | 30,768 | 30,822 | 0 | no |
| wolf | 43 | 83 | 114 | 0 | 0 | 2,332 | 2,296 | 0 | no |
| fox | 199 | 261 | 308 | 0 | 0 | 10,960 | 10,970 | 0 | no |
| hedgehog | 676 | 753 | 817 | 0 | 0 | 31,601 | 31,594 | 0 | no |
| duck | 330 | 439 | 561 | 0 | 0 | 31,729 | 31,742 | 1 | no |
| vole | 467 | 737 | 883 | 0 | 0 | 153,851 | 73,638 | 0 | no |

Food (mean standing grass and browse): min 1732, mean 5460, max 9032. Climate: 9 drought summers, 4 hard winters, 17 mast autumns.

**First 500 years** (500 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 824 | 1873 | 2611 | 7 | 7 | 1,303,235 | 1,303,735 | 0 | no |
| deer | 89 | 230 | 447 | 2 | 1 | 42,648 | 43,217 | 0 | no |
| boar | 360 | 569 | 812 | 0 | 0 | 154,746 | 154,803 | 0 | no |
| wolf | 36 | 79 | 114 | 2 | 2 | 10,917 | 10,893 | 3 | no |
| fox | 175 | 258 | 335 | 0 | 0 | 53,058 | 53,104 | 0 | no |
| hedgehog | 676 | 756 | 849 | 0 | 0 | 155,915 | 155,831 | 0 | no |
| duck | 262 | 433 | 573 | 0 | 0 | 151,936 | 152,034 | 24 | no |
| vole | 422 | 703 | 1019 | 0 | 0 | 743,818 | 358,355 | 0 | no |

Food (mean standing grass and browse): min 1574, mean 5469, max 9973. Climate: 46 drought summers, 41 hard winters, 107 mast autumns.

**All 1,000 years** (1000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 774 | 1878 | 2611 | 30 | 30 | 2,721,236 | 2,722,111 | 0 | no |
| deer | 80 | 201 | 447 | 4 | 4 | 74,796 | 75,311 | 0 | no |
| boar | 344 | 589 | 827 | 0 | 0 | 315,396 | 315,259 | 0 | no |
| wolf | 29 | 79 | 114 | 3 | 3 | 21,858 | 21,852 | 9 | no |
| fox | 173 | 255 | 337 | 0 | 0 | 102,752 | 102,762 | 0 | no |
| hedgehog | 676 | 769 | 876 | 0 | 0 | 320,861 | 320,781 | 0 | no |
| duck | 262 | 443 | 582 | 0 | 0 | 300,415 | 300,462 | 61 | no |
| vole | 376 | 672 | 1019 | 0 | 0 | 1,430,679 | 686,610 | 0 | no |

Food (mean standing grass and browse): min 1199, mean 5392, max 9973. Climate: 89 drought summers, 77 hard winters, 212 mast autumns.

### Seed 99: 1,000 years


**First 100 years** (100 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 961 | 2018 | 2509 | 1 | 1 | 244,133 | 243,786 | 0 | no |
| deer | 166 | 283 | 542 | 0 | 0 | 10,633 | 11,052 | 0 | no |
| boar | 407 | 561 | 699 | 0 | 0 | 29,140 | 29,305 | 0 | no |
| wolf | 43 | 87 | 126 | 1 | 1 | 2,432 | 2,413 | 0 | no |
| fox | 229 | 270 | 335 | 0 | 0 | 10,960 | 10,974 | 0 | no |
| hedgehog | 684 | 754 | 813 | 0 | 0 | 30,778 | 30,766 | 0 | no |
| duck | 332 | 433 | 562 | 0 | 0 | 30,763 | 30,861 | 0 | no |
| vole | 464 | 737 | 923 | 0 | 0 | 157,909 | 75,163 | 0 | no |

Food (mean standing grass and browse): min 1438, mean 5423, max 7812. Climate: 5 drought summers, 9 hard winters, 21 mast autumns.

**First 500 years** (500 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 852 | 1917 | 2509 | 9 | 9 | 1,276,543 | 1,276,729 | 0 | no |
| deer | 110 | 243 | 561 | 1 | 1 | 44,402 | 44,758 | 0 | no |
| boar | 386 | 564 | 758 | 0 | 0 | 147,611 | 147,750 | 0 | no |
| wolf | 43 | 87 | 126 | 1 | 1 | 12,341 | 12,307 | 2 | no |
| fox | 209 | 269 | 348 | 0 | 0 | 54,127 | 54,181 | 0 | no |
| hedgehog | 679 | 753 | 835 | 0 | 0 | 156,555 | 156,547 | 0 | no |
| duck | 301 | 432 | 567 | 0 | 0 | 155,468 | 155,670 | 14 | no |
| vole | 393 | 699 | 946 | 0 | 0 | 746,610 | 354,950 | 0 | no |

Food (mean standing grass and browse): min 872, mean 5361, max 8397. Climate: 34 drought summers, 45 hard winters, 121 mast autumns.

**All 1,000 years** (1000 years)

| Species | Min | Mean | Max | Crashes | Recovered | Births | Deaths | Lost from valley | Extinct |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---|
| rabbit | 750 | 1897 | 2630 | 29 | 28 | 2,665,244 | 2,666,276 | 0 | no |
| deer | 84 | 204 | 561 | 3 | 2 | 73,549 | 74,046 | 0 | no |
| boar | 386 | 578 | 790 | 0 | 0 | 297,862 | 297,948 | 0 | no |
| wolf | 16 | 82 | 132 | 1 | 1 | 23,733 | 23,738 | 6 | no |
| fox | 184 | 263 | 348 | 0 | 0 | 104,042 | 104,133 | 0 | no |
| hedgehog | 675 | 756 | 836 | 0 | 0 | 311,891 | 311,902 | 0 | no |
| duck | 301 | 439 | 619 | 0 | 0 | 318,415 | 318,545 | 41 | no |
| vole | 367 | 669 | 946 | 0 | 0 | 1,433,091 | 683,435 | 0 | no |

Food (mean standing grass and browse): min 872, mean 5299, max 8397. Climate: 85 drought summers, 86 hard winters, 247 mast autumns.

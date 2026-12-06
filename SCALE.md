# What EVERWOVEN actually handles

These numbers were measured, not estimated. They come from `TestMeasuredScale`
(run it with `EW_MEASURE=1 go test ./game -run TestMeasuredScale -v`).

**Machine:** a Linux container with 2 cores of an Intel Xeon at 2.30 GHz and
7 GB of memory, running Go 1.24. It drew no graphics: these are simulation
times only. The Windows build is made from the same code, but it hasn't been
timed on Windows hardware here, so no Windows figures are claimed.

## The world

| What | Measured |
|---|---|
| The valley | 112 × 84 tiles across 4 maps (the overworld, the inn's upper floor, the mine and the barrows) |
| Villagers at the start of a new game | 18 |
| Population over time (Quiet / Normal / Bustling) | tends toward 14 / 18 / 24 people |
| Compact realm | 64 × 38 cells, 5 kingdoms, 33 settlements; made in about 0.5 s |
| Standard realm (default) | 80 × 48 cells, 5 kingdoms, 33 settlements; made in about 0.13 s |
| Vast realm | 104 × 62 cells, 7 kingdoms, 46 settlements; made in about 0.14 s |

## History and time

| What | Measured |
|---|---|
| 30 years of realm history before you arrive | about 0.24 s |
| 100 years | about 1.0 s |
| 300 years | about 3.8 s |
| One game day of the full valley simulation (no drawing) | about 1.7 s at full speed. The game normally runs a day over 24 real minutes, so this is the headroom. |
| A hundred years passing after a death (valley, realm and wildlife) | about 12 s. Shown a year at a time on screen. |
| A thousand years | about 4 to 6 minutes per seed, measured end to end on three seeds (below). Each fifty-year stretch takes 7 to 30 s, slowing as the realm and its records grow. |
| Ten thousand years | not run end to end. At the rate measured near year 1,000 it would take well over an hour per seed. |

## Long-term stability

`TestLongTermStability` (run with `EW_STABILITY=100,500,1000 EW_SEEDS=7,8,9`)
lets a world's years pass after a death, measuring as it goes. Seeds 7 and 9
below were run before far-off everyday news began to wear out of the valley's
record; seed 8 was run again after it (its earlier run reached 67,000
chronicle entries and an 18.8 MB save at year 1,000).

| Seed, year | Valley people (children) | Mean age | Gifted | Coins in purses | Realm people | Wildlife | Chronicle | Save | Time for the last 50 years |
|---|---|---|---|---|---|---|---|---|---|
| 7, 0 | 18 (2) | 42 | 44% | 1,320 | 42,522 | 4,753 | 139 | 681 KB | |
| 7, 100 | 21 (8) | 61 | 76% | 709 | 40,215 | 4,687 | 7,070 | 3.3 MB | 7.3 s |
| 7, 500 | 18 (3) | 102 | 67% | 723 | 37,765 | 3,179 | 10,057 | 5.6 MB | 9.7 s |
| 7, 1,000 | 18 (2) | 152 | 33% | 1,464 | 59,228 | 3,707 | 19,913 | 10.1 MB | 14.6 s |
| 8, 500 | 18 (0) | 104 | 56% | 2,077 | 98,286 | 3,514 | 7,294 | 4.7 MB | 11.6 s |
| 8, 1,000 | 19 (4) | 71 | 63% | 1,498 | 96,889 | 3,504 | 11,292 | 8.3 MB | 21.4 s |
| 9, 500 | 18 (0) | 90 | 78% | 970 | 73,901 | 3,738 | 14,438 | 7.1 MB | 15.3 s |
| 9, 1,000 | 17 (1) | 73 | 71% | 2,006 | 138,947 | 4,154 | 29,669 | 14.4 MB | 29.5 s |

What the runs showed, and what was done about it:

- **A hang.** A family that had used every given name could never name
  another child, and the game froze (seed 8, year ~700). Names are now looked
  for a bounded number of times, then numbered as the old houses do.
- **No courting in passed years.** Without the minute-by-minute life, no
  friendships formed while years passed, so marriages and children stopped.
  Passed years now keep the valley's ordinary days in summary.
- **Unburied dead.** Funerals weren't held in passed years, so the dead lay
  with their purses and the money left circulation. Ceremonies and burials
  now happen on their day.
- **Runaway records.** A dance's learners' list grew to ten thousand (the dead
  kept "relearning" it), every step of an invention's trade was chronicled,
  and distant towns' fevers and floods piled up. All bounded now.
- **Runaway towns.** The realm's towns grew without limit (a quarter of a
  million people by year 300 on one seed). They now live on the land round
  them; growth slows as they fill it.
- **Still to watch.** The valley holds at about 18 people, as its population
  setting asks, but long-lived peoples come to dominate (mean ages of 150 to
  200 on some seeds). Magic stays common rather than rare (a third to three
  quarters of villagers have some gift). Wolves died out on seed 9 by year
  1,000, and one other species on seed 8 in its first century: extinction is allowed, and no
  species is propped up. The realm still grows slowly where new places are
  founded. Saves grow by about 1 MB a century.

## Saves

| What | Measured |
|---|---|
| A new game's save | about 735 KB |
| The same world a century on | about 2.7 MB |

## Not claimed

- No larger valley, and no realm bigger than the "Vast" option, is supported.
- No frame rate is claimed for any particular graphics card, because the
  renderer's speed on real Windows machines hasn't been measured here.
- "Light" simulation detail thinks for people away from you less often (every
  second step on your map, every eighth elsewhere). It's meant for slower
  machines, but how much faster it makes any particular machine hasn't been
  measured.

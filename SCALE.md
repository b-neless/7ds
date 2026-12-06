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
| A thousand years | not timed. At the measured rate it should take about two minutes, but no one has waited it out end to end. |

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

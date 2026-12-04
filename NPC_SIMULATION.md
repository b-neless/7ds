# NPC simulation

Code: `game/npc*.go`, `game/crime.go`, `game/economy.go`, `game/path.go`.

## Layers

1. **Identity.** Each `NPC` has:
   - role, title, age and pronoun;
   - personality traits: sociable, diligent, brave, temper, curious, pious, generous, cheerful;
   - likes and dislikes, home, bed and bed spot, workplace and wealth;
   - relationships per actor: affinity, trust, respect, familiarity and a tag (spouse, family, friend, rival, mentor, crush, distrust);
   - memories, known events and the current activity.
2. **Needs and emotions.**
   - Needs (hunger, energy, social, fun, comfort) change every game minute according to what the NPC is doing. Sleeping restores energy, chatting restores social, rain outdoors drains comfort.
   - Emotions (happiness, anger, fear, sadness, stress, suspicion, confidence, embarrassment) drift back to a baseline set by personality and needs.
   - Mood feeds dialogue, portraits and choices.
3. **Schedule.** Each occupation has daily blocks: sleep, morning, work, lunch, leisure, play and go home.
   - Restday gives most people the day off.
   - Kael works the night shift.
   - The innkeeper works until 1 a.m.
4. **Activity choice (utility AI).** When an activity ends or fails, `chooseActivity` decides in this order:
   - urgent needs first (exhaustion, hunger, injury);
   - then the schedule block;
   - during leisure, options are scored by personality, needs, time, weather and coins: tavern, relax, pray, read, stroll, visit a friend, restock the pantry, go home, Nan's grave visit, children's play and the festival.

   `reconsider` runs every 6–12 game minutes. It ends activities when the block changes, a need becomes urgent, rain starts during outdoor work or leisure, or the festival begins.
5. **Plans.** An activity is a list of steps:
   - `SGo` (walk), `SGoObj` (walk to and reserve a spot on a smart object), `SUse` (animate with a held item for N game minutes, then apply an effect), `SWait`, `SSay`;
   - `SFollow` (chase an actor, then act), `SWaitKeeper` (queue at a counter until the shopkeeper arrives).

   Looping activities (work, fights, firefighting) rebuild their steps each cycle.
6. **Reactions (event-driven).** `World.Broadcast(stimulus)` reaches NPCs who can perceive it:
   - same map, within radius, awake (or a loud enough event), and line of sight when needed;
   - walls, rock and cliffs block sight;
   - night shortens sight.

   Stimuli: crime, shout, monster, fire, spell, bell, rain start, festival, combat, transformation.

## Smart objects

Every interactive object has spots with a position, facing and kind (sit, sleep, use, customer, keeper). A spot holds a reservation (`Spot.Res`), which:
- is taken when an NPC sets off for it;
- is held while they sit;
- is released when they leave or the activity ends.

The acceptance test checks every 20 ticks of a full day that no two actors ever share a seat.

Objects include beds (single and double), chairs (4 facings), stools, benches, pews, tables, counters, stalls, kegs, hearths, stoves, ovens, furnaces, anvils, quench barrels, bookshelves, desks, altars, bell ropes, pantries, crates, chests, wells, fishing spots, crops, herb beds, chopping stumps, training dummies, graves and campfires.

## Work loops (real production)

| Role | Loop |
|---|---|
| Smith (Bram) | Take ingot from crate → heat at furnace → hammer at anvil (sparks, clangs) → quench (steam) → product stock +1. With only ore: smelt it first. With neither: grumble, sweep, mind the counter. |
| Baker (Hettie) | Knead at table → bake at oven (uses flour from pantry) → bread or pie stock. Mans the counter when customers wait. |
| Innkeeper (Marta) | Serves orders: takes ale from a keg or stew from the stove, carries it to the seated patron and takes payment. Chats with patrons, wipes tables, tends the hearth. |
| Cook (Pip) | Cooks stew from pantry fish and vegetables. Thin stew if the pantry is empty. Helps serve when orders pile up. |
| Bard (Lark) | Busks in the square by day and plays the tavern stage at night (notes, tips, raises listeners' fun). |
| Merchant (Oswin) | Counter, restocking shelves, hawking at the door. |
| Priest (Aldo) | Prays at the altar, sweeps, rings the noon bell (village-wide stimulus), tends graves, heals patients on the cot. |
| Scholar (Mira) | Takes a book from a shelf, reads at her desk. |
| Wardens | Patrol waypoints (torch at night), train at dummies, guard the east gate; the captain does paperwork. Respond to alarms. |
| Farmer (Gil) | Waters and harvests crops (crops really grow per day), delivers produce to the tavern pantry for payment. |
| Fisher (Wen) | Fishes at river spots, sells the catch to the tavern pantry. |
| Herbalist (Elsie) | Tends the herb beds, minds the herb stall, delivers herbs to the chapel. |
| Woodcutter (Dorrin) | Chops at stumps, sometimes fells a real tree (which regrows in 3 days), delivers firewood. |

Customers queue at counters and the keeper comes over. Prices react to stock. A caravan restocks the store, forge and bakery every third day.

## Social life

- **Greetings** depend on relationship tags and opinion of the person ("There you are, love." / "Hmph.").
- **Conversations** start when two available NPCs meet, weighted by social need, personality and affinity. Topics are chosen by weight:
  - gossip (an event the speaker knows and the listener doesn't);
  - authored pair scenes (Pip and Lark, Bram and Elsie, Marta and Oswin's feud…);
  - weather, work, complaints, opinions of the player, arguments and jokes.

  Lines appear as speech bubbles, about 2.8 s each.
- **Effects.**
  - Social need is restored and familiarity grows.
  - Affinity rises, or falls after arguments.
  - Gossip moves `Knows[event]` from one head to another, with opinion changes about the subject.
  - Gossip about a crime that reaches a Warden raises notoriety.
- **Memories** have a kind, subject, severity and strength. Strength decays daily, more slowly for severe memories. Dialogue, greetings, refusals and gossip draw on them.

## Information flow

- No NPC knows everything. Crimes are known only to witnesses, who must see them with line of sight.
- Witnesses then shout, which alerts others in earshot, and confront you or run to report to the nearest Warden.
- Monster alarms are relayed by voice from villager to villager. One brave villager runs to fetch a Warden.
- Wardens on duty also spot monsters themselves.

## Simulation tiers

| Tier | Who | Update |
|---|---|---|
| 1 | Same map, within 24 tiles of the player | Every tick, full animation |
| 2 | Same map, farther away | Every tick (movement), same logic |
| 3 | Other maps (upstairs, mine) | Every 4th tick with a 4× step; still walking real paths |

Distant NPCs never teleport. They follow real paths at a coarser rate, so they are always somewhere plausible when you arrive. A full simulated day takes about 1–2 s of CPU headless.

## Navigation

- A* on the tile grid with 8 directions and no corner cutting. Roads are cheaper, so people keep to paths.
- Goals on furniture snap to the nearest enterable tile in the same building. The final step onto a seat is allowed only with a clear line (never through walls).
- Cross-map trips go through a BFS over portals (stairs, mine entrance).
- When stuck: repath with the blocking tile penalised, give up after 6 tries and choose something else. Anyone overlapping something solid can always walk out of it.

## Known limits

- Ordinary villagers do not yet walk up to the player of their own accord (quest givers show a `!` marker instead).
- There are no player-built buildings for NPCs to move into.
- Offline time does not pass.

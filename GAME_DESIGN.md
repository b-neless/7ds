# Game design

## Vision

You live in a medieval fantasy village that keeps going without you, and over many sessions you grow from a nobody with a letter of introduction into one of the kingdom's great warriors. A player should be able to spend a whole session simply living in Thistledown, working, training, trading, eating, gossiping and watching, without touching the main quest.

## Pillars

1. **A world that doesn't wait.** Every villager has a life: a bed, a job, friends, rivals, needs and memories. Systems interlock: the fisher's catch becomes the cook's stew, which becomes the patron's supper.
2. **Consequences that travel.** NPCs know only what they saw or were told. Your reputation spreads through gossip, one conversation at a time.
3. **Power that feels extraordinary.** Valor grows from real danger, not grinding. Magic changes the world.
4. **Nostalgic and warm, but modern.** DS-era three-quarter top-down charm, Escapists-style expressive little people, modern lighting, weather and particles.

## How the brief's inspirations map onto this game

| Inspiration | What we took |
|---|---|
| DS-era three-quarter towns | Camera, building perspective, tile density, cosy palette |
| Expressive prison-sim characters | Chunky, readable people with faces, idles and visible held items; interiors as cutaways |
| Sandbox crafting games | Mining, logging, layered maps (crafting and building are next) |
| Open-world crime sandboxes | Witnesses, notoriety levels, escalating response, interaction wheel |
| Frontier life sims | Routines, environmental storytelling, wildlife |
| Farming life sims | Relationships, occupations, gifts, festivals |
| Action roguelites | Responsive combat with hitstop, telegraphs and dodges |
| Falling-sand sims | Elemental interactions (fire spread, freezing water) |
| Survival sims | Persistent world state, interactive objects |
| Anime power fantasies | Innate magic, power readings, ranks, power that feels huge |

## Setting: the kingdom of Hearthmoor

See [LORE_REFERENCE.md](LORE_REFERENCE.md). The current slice is the valley village of **Thistledown**: tavern, bakery, smithy, store, chapel on the hill, archive, Warden Post, farm, river, woods and the old mine.

## Permanent setting rule: strict medieval fantasy

EVERWOVEN stays medieval fantasy however many years pass, in every world. Civilisations may grow ever more refined in architecture, metallurgy, agriculture, sailing, mechanical craft (mills, clocks, aqueducts), medicine, alchemy and magic, but none ever reaches an industrial, steampunk, modern or futuristic age: no electricity or electrical devices, engines, vehicles, firearms, factories, electronics or modern machinery, and no technology disguised as magic. Lightning is a magical affinity and never becomes a technology. The world is grounded: no floating islands, aliens, meteorites, other dimensions or time distortions (SIN's time controls are administrative powers, not phenomena of the world). There is no technology tree. `TestStaysMedieval` scans every piece of in-game text for anachronisms, so the rule is checked on every build.

## Player

- **Races** (distinct mechanics, not just stats):
  - **Human:** +10% growth, balanced.
  - **Sylph:** faster, glides over water, quicker mana.
  - **Stoneborn:** huge, tough, double mining yield, mines without a pickaxe, resists knockback.
  - **Duskborn:** regenerates and grows stronger at night, sees in the dark.
  - **Lumen:** sheds light, heals faster.
- **Backgrounds:** Farmhand, Squire, Apprentice mage, Street urchin, Hunter. Each sets a starting weapon and stat lean.
- **Innate magic:** one affinity for life, with a primary spell, a secondary spell at mastery 2 and an empowered primary at mastery 3.

| Affinity | Primary | Secondary | World interaction |
|---|---|---|---|
| Ember | Firebolt (×3 at M3) | Ring of Flame | Ignites grass, crops and hay; fire spreads and scorches |
| Frost | Ice Shard (slows) | Glacial Path | Freezes water into walkable ice for 40 s |
| Gale | Gust (knockback) | Gale Step (dash, i-frames) | Blows out fires |
| Stone | Stone Spike (line, stun) | Earthen Wall | Raises temporary rock walls (mineable) |
| Spark | Chain Lightning | Static Field | Hits everything standing in water |
| Radiance | Light Lance (×2.2 vs corrupted) | Mending Light | Heals allies, wakes the knocked-out |

## Valor

`Valor = Arcana + Vigor + Resolve`, plus equipped weapon and temporary effects. It is shown as base, equipped and temporary values in the inventory.

- **Growth:**
  - Vigor comes from hits, kills, mining and dummy training (capped per day).
  - Arcana comes from spell hits, books and Mira's lessons.
  - Resolve comes from taking hits, parries, surviving defeat, prayer and Aldo's meditation.
- **Diminishing returns:** targets under 15% of your Valor give 5%; targets above 150% give 180%.
- **Insight (hold V)** shows approximate readings. Accuracy improves with Arcana, and suppressed targets (Mira) read low. You can suppress your own presence.
- **Reference bands** (design targets): villager 10–50, Warden 140–260, captain ~800, wolf 28, Hollow wolf 70, Hollow Alpha 260, Kingsbridge knight 1,400+.
- **Warden ranks:** Iron, Bronze, Silver, Gold, Mithril, Starsteel. Iron is earned in the prologue.

## Combat

- **Basics:** light combo ×3 (third hit stronger), hold for a charged heavy, dodge roll (i-frames, stamina), block (25% damage) with a 0.2 s parry window that staggers the attacker.
- **Feedback:** hitstop, shake, flashes, knockback, damage numbers.
- **Wolves:** circle, telegraph (crouch and a red "!"), lunge, recover, and flee when hurt. Hollow wolves never flee. The Alpha's lunge ends in a shockwave.
- **Fighting styles:** five disciplines (Stone Root, Willow Step, Lantern Guard, Ember Veil, Hearth Brawling) change the rules above: block leak, block cost, knockback, parry window, roll cost, length and distance, counters, damage dealt and taken, wind and magic. Each technique has a proficiency threshold; its chance to come off rises from now-and-then to always over about fourteen points past it, scaled by fitness (wind, health, age). Styles are taught by villagers to a ceiling set by their own level and their trust in the student; practice past the ceiling runs at an eighth of the rate. Unpractised styles fade after twenty days to three fifths of the best ever reached. Villagers who know a style use it: they block, step aside and counter by level and fitness.
- **Villagers** are knocked out, never killed. They recover injured and walk to the chapel to be healed. Hitting a villager is assault.

## Crime and the Wardens

Offences: theft (containers, kegs, crops, gardens), trespass (lingering in an occupied home), assault, vandalism, resisting arrest.

| Level | Response |
|---|---|
| 1 | Wardens investigate the scene |
| 2 | Wardens chase you on sight |
| 3 | Every Warden hunts you; shops refuse service |
| 4 | Knights arrive from Kingsbridge |
| 5 | More knights and a larger bounty |

When caught, you choose: pay the fine, go to the cells (8 hours, stolen goods confiscated) or resist. Notoriety fades if you lie low.

## Economy

- Shops hold real stock with targets. Prices range from 0.75× to 1.6× depending on scarcity. Opinion gives up to 15% off, or 30% on top if they dislike you.
- Producers sell to each other (fish and vegetables to the tavern, firewood to the forge and bakery, herbs to the chapel).
- Fish are stocks, not a loot table: every water holds counted fish of each kind, and the fisher's catch, the player's, the traps' and the derby's all come out of them. A reach fished hard gives fewer, smaller fish until spawning and fish moving in refill it; the fishers notice and respond.
- Birds are counted the same way: every land holds grown birds and young of thirty-one kinds that eat its seed, insects, mice, voles, fish and carrion, and in the valley each pair's nest sits on a real tree, hole, eave, reed bed, bank or crag. Fell a tree and its nest goes with it; put up a box and the birds may take it; what you hear singing is what lives there.
- The caravan restocks every third day at 10:00.

## Quests

- **Prologue, "A Letter for the Wardens":** deliver the letter → training → hunt Hollow wolves → the scholar's analysis → the mine's deep chamber → the Hollow Alpha → Iron Warden.
- **Personal requests** come from world state (ore, flour, fish, wolves, a grave, timber, crystal). They expire after 3 days, and failing one leaves a broken-promise memory.

## The day

| Time | What's happening |
|---|---|
| 04:30 | Hettie lights the oven |
| 06:00–07:00 | Most of the village wakes, eats breakfast and goes to work |
| 07:00 | Bakery opens |
| 08:00 | The store and the forge open |
| 09:00 | The Kettle opens |
| 12:00 | Aldo rings the noon bell; lunch |
| 15:00 | The bakery closes |
| 17:00–19:00 | Work ends; people head to the tavern, the benches and the campfire |
| 18:00 (Restday 17:00–22:00) | The festival in the square, if it isn't raining |
| 19:00–24:00 | Wardens change shift: Kael walks the night watch with a torch |
| 22:00 | Homes lock once everyone is asleep |
| 01:00 | The Kettle closes |

## Next design steps

Crafting and building (player-built homes that attract residents), companions, more Warden rank exams, Chapter I beyond the valley, more enemies and bosses, seasons.

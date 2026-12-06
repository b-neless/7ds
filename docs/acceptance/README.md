# Graphical acceptance scenes (LIFE §204)

These are real frames from the game, rendered by `TestAcceptanceScenes`
(`EW_SCENES=docs/acceptance go test ./game -run TestAcceptanceScenes`, which also runs `TestAcceptanceScenesAbroad` for scenes 12 to 15). Each
scene is set up with the game's own systems: a new game on seed 7, the
player teleported to the place, the clock set, and the world run for a while
before the frame is drawn. Nothing here is painted for the occasion.

| Scene | What it shows | Inspection |
|---|---|---|
| `01_village_life.png` | Noon outside the Gilded Kettle | The Kettle's timbered front, the square, its fountain, a villager and the inn cat. Coherent; the square is quieter than a market day. |
| `02_furnished_home.png` | Ironvale House at seven in the evening, its family in | A stove, a rug, a chair, a candle, a pot and a window, with Bea at home. Family homes now also get a washstand (which the family really wash at), a chest of linen and a shelf along the back wall where there's room, but this narrow house still shows little of it from the door. Still **sparse**; open. (The player is marked "wanted" for walking into someone's house uninvited, which is the game working.) |
| `03_dancing.png` | A jig started by a villager at the Kettle, five of six dancing | The crowd is there and talking, but at the default zoom and evening light the dance is **hard to read**. Open. |
| `04_emotions.png` | Tears, anger and joy on three villagers | Closed eyes with tears and a frown; a flushed frowning face; creased smiling eyes with arms up. This scene found that the hand-drawn heads never showed any feeling (only blinking); feelings are now painted onto them. The painted emotion bodies didn't match the hand-drawn standing ones (a smock's apron vanished mid-gesture; coats changed shape): smocks are now painted with their apron and coats drawn the same standing or moving. Dresses and robes are still a little longer in gesture than standing. |
| `05_crafting.png` | Forging an arming sword at the anvil | The station screen with the recipe, materials and the strike window. Clear. |
| `06_tournament_crowd.png` | The Warden's Bouts in the yard ring | Fighters in the ring, spectators round it, the stakes. The crowd is **thin** for a festival day. |
| `07_arena_combat.png` | A bout, closer | Captain Rhea Stonehart and Bram fighting, with a shout from the crowd. Clear. |
| `08_animals.png` | The player with Gil's sheep | The pen, the flock and the player reaching out. Coherent. |
| `09_campfire.png` | A campfire after dark | The fire lights the grass round it; night falls on the meadow. The fire itself is **small** at this zoom. |
| `10_transport.png` | The rowboat on the Wend | The player rowing; river, woods and the farm. Clear. |
| `11_architecture.png` | The chapel and its yard | Stone walls, tall windows, the graveyard stones, steps, woods and roofs; a deer by the path. Coherent. |
| `12_town_square.png` | A market town's square abroad, walked (`TestAcceptanceScenesAbroad`) | A stall for each of its market's goods, the well, benches, the notice board and a townsperson. Busy and coherent. |
| `13_colosseum.png` | A seat in a colosseum's stands | Stone seating with benches, the royal box's canopy, the stairs, the walls and the sand below. The walls use the valley's rock, which reads more like cut earth than dressed stone: **open**. |
| `14_roadside_stop.png` | The stables at a roadside inn, the coach in the road | The inn and stables, the coach, the road, trees. Coherent. |
| `15_ferry_landing.png` | Waiting at a ferry landing | The jetty over the river, the bell on its post, the ferryman's hut, the bank. Clear. |

Audio is not captured here: no recording of the game's sound has been made
for acceptance.

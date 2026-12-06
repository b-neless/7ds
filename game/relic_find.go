package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Where the seven relics ended up follows the history each world generates:
// a relic whose keeper drowned crossing the Wend lies in the riverbed; one
// that went into the deep places is in the mine; one buried with its owner
// is in an unmarked grave on chapel hill; one hidden by monks is kept by the
// last of that order; one taken north may be found by an adventuring party
// and come down the road with the caravan; one broken to pieces must be
// gathered and reforged. Nothing marks any of this. The books, the ruins
// and old people's stories are the only guide.

var relicWheres = []string{"river", "deep", "tomb", "monks", "north", "shards"}

// relicWhereFor returns the relic index hidden a given way, or -1.
func (w *World) relicWhere(where string) int {
	for i, r := range w.Relics {
		if r.Where == where && !r.Found {
			return i
		}
	}
	return -1
}

// placeRelics hides each relic as its history dictates.
func (w *World) placeRelics(over, mine *Map) {
	deepSpots := 0
	for i, rl := range w.Relics {
		if i >= len(relicItems) {
			break
		}
		id := relicItems[i]
		switch rl.Where {
		case "deep":
			if mine != nil {
				w.mineStrongbox(mine, deepSpots, map[ItemID]int{id: 1, ICrystal: 2})
				deepSpots++
			}
		case "river":
			w.placeGlint(over, id)
		case "tomb":
			// the oldest unmarked graves at the back of the yard first
			var pick *Object
			for _, o := range over.Objects {
				if o.Kind == OGrave && o.Name == "" && len(o.Items) == 0 && (pick == nil || o.TY > pick.TY || (o.TY == pick.TY && o.TX > pick.TX)) {
					pick = o
				}
			}
			if pick != nil {
				pick.Items = map[ItemID]int{id: 1}
			}
		case "shards":
			if mine != nil {
				w.mineStrongbox(mine, deepSpots, map[ItemID]int{IRelicShard: 1})
				deepSpots++
			}
			for _, o := range over.Objects {
				if o.Kind == ORuin {
					r := w.put(over, ORubble, o.TX+3, o.TY, 1, 1, single(PaintRubble(), 9, 13))
					r.Name = "Charred rubble"
					r.Items = map[ItemID]int{IRelicShard: 1}
					r.useBelow()
					break
				}
			}
		}
	}
}

// mineStrongbox places a chest in the mine, the n-th one far from the others.
func (w *World) mineStrongbox(mine *Map, n int, items map[ItemID]int) {
	targets := [][2]int{{44, 36}, {20, 12}, {60, 20}, {12, 40}}
	t := targets[n%len(targets)]
	best, bd := -1, 1e9
	for y := 0; y < mine.H; y++ {
		for x := 0; x < mine.W; x++ {
			if mine.Walkable(x, y) && mine.Walkable(x, y+1) && w.objAtTile(mine, x, y) == nil {
				d := float64((x-t[0])*(x-t[0]) + (y-t[1])*(y-t[1]))
				if d < bd {
					best, bd = y*mine.W+x, d
				}
			}
		}
	}
	if best < 0 {
		return
	}
	c := w.container(mine, OChest, best%mine.W, best/mine.W, PaintChest(), items)
	c.Name = "Ancient strongbox"
}

// placeGlint puts a relic in the riverbed, out of reach from the banks.
func (w *World) placeGlint(m *Map, id ItemID) {
	for y := 30; y < m.H-4; y++ {
		for x := 2; x < 30; x++ {
			ok := true
			for dy := -2; dy <= 2 && ok; dy++ {
				for dx := -2; dx <= 2 && ok; dx++ {
					if !m.At(x+dx, y+dy).IsWater() {
						ok = false
					}
				}
			}
			for _, g := range m.Objects {
				if g.Kind == OGlint && abs(g.TX-x)+abs(g.TY-y) < 8 {
					ok = false
				}
			}
			if ok {
				o := w.put(m, OGlint, x, y, 0, 0, &Art{Frames: []*Img{PaintGlint(0), PaintGlint(1)}, OX: 5, OY: 9})
				o.AnimRate = 2
				o.Name = "Something in the water"
				o.Items = map[ItemID]int{id: 1}
				return
			}
		}
	}
}

// PaintGlint: a glimmer under the water.
func PaintGlint(f int) *Img {
	m := e.NewImage(10, 10)
	c := e.Hex(0xfff6c0)
	if f == 0 {
		m.Set(5, 2, c)
		m.Set(5, 6, c)
		m.Set(3, 4, c)
		m.Set(7, 4, c)
		m.Set(5, 4, e.Hex(0xffffff))
	} else {
		m.Set(4, 3, e.WithAlpha(0xfff6c0, 160))
		m.Set(6, 5, e.WithAlpha(0xfff6c0, 160))
		m.Set(5, 4, e.Hex(0xffffff))
	}
	return m
}

// PaintRubble: burnt stones from the watchtower.
func PaintRubble() *Img {
	m := e.NewImage(18, 14)
	for i := 0; i < 7; i++ {
		x := 1 + (i*5)%14
		y := 4 + (i*3)%7
		c := e.Mix(e.Hex(0x4a4640), e.Hex(0x8a847a), float64(i%3)/3)
		m.FillEllipse(x, y, 5, 4, c)
	}
	m.FillRect(5, 8, 3, 2, e.Hex(0x1e1a18))
	chibiOutline(m)
	return m
}

// knowsRelic: the player has read about this relic or heard its story.
func (w *World) knowsRelic(i int) bool {
	p := w.Player.P
	rl := w.Relics[i]
	short := strings.TrimPrefix(rl.Name, "the ")
	if p.ReadTitles["On "+strings.Title(short)] {
		return true
	}
	for t := range p.Lore {
		if strings.Contains(strings.ToLower(t), strings.ToLower(short)) {
			return true
		}
	}
	return false
}

// relicObjectAction is the interaction offered by relic hiding places.
func (w *World) relicObjectAction(a *Actor, o *Object) string {
	switch o.Kind {
	case OGlint:
		if len(o.Items) == 0 {
			return ""
		}
		tx, ty := int(o.X)/TS, int(o.Y-1)/TS
		if !o.Map.At(tx, ty).IsWater() && o.Map.At(tx, ty) != TIce {
			return "Pick up " + strings.ToLower(o.Name)
		}
		return "Reach for the glint"
	case ORubble:
		if len(o.Items) == 0 {
			return ""
		}
		return "Clear the rubble"
	case OGrave:
		if o.Name == "" {
			if baseItem(a.P.Weapon) == IPickaxe && o.Stage == 0 {
				return "Dig up the grave"
			}
			return "Read the worn stone"
		}
	}
	return ""
}

// useRelicObject handles the hiding places.
func (w *World) useRelicObject(a *Actor, o *Object) (string, bool) {
	p := a.P
	switch o.Kind {
	case OGlint:
		tx, ty := int(o.X)/TS, int(o.Y-1)/TS
		if !o.Map.At(tx, ty).IsWater() && o.Map.At(tx, ty) != TIce {
			return w.takeRelicFrom(a, o, "You pick it up. It's still warm."), true
		}
		frozen := o.Map.At(tx, ty) == TIce
		if frozen {
			return w.takeRelicFrom(a, o, "You kneel on the ice and chip it free."), true
		}
		if !a.Swimming {
			return "Something glints on the riverbed, far out in the current. If only the river would hold still...", true
		}
		if a.St < 60 {
			return "You'd need more breath than you have to dive this deep in the current.", true
		}
		a.St -= 60
		if !w.Admin.On(CheatGod) {
			a.HP = math.Max(1, a.HP-8)
		}
		return w.takeRelicFrom(a, o, "You fill your lungs and dive. The current drags at you, the cold bites, and your fingers close on something hard."), true
	case ORubble:
		wp := p.Weapon
		if wp != IPickaxe && wp != IAxe && wp != IHammer && wp != IHammerWar {
			return "Heavy charred stones, fused by old fire. You'd need a pick or a hammer to shift them.", true
		}
		a.PlayAnim(AnWork, HHammer, 1)
		return w.takeRelicFrom(a, o, "You break the fused stones apart. Something glints in the ash."), true
	case OGrave:
		if o.Name != "" {
			return "", false
		}
		if baseItem(p.Weapon) == IPickaxe && o.Stage == 0 {
			o.Stage = 1
			a.PlayAnim(AnWork, HPick, 1.2)
			w.CrimeEvent(a, CrimeVandal, o, nil)
			if len(o.Items) > 0 {
				return w.takeRelicFrom(a, o, "You dig until the pick strikes stone. Inside the old tomb, among the bones..."), true
			}
			return "Only old bones, and the shame of having disturbed them.", true
		}
		if o.Stage == 1 {
			return "The grave has been dug up. Someone should put it right.", true
		}
		// worn names: the relic's grave keeps a few letters of its keeper
		if len(o.Items) > 0 {
			if i := w.relicFromItems(o.Items); i >= 0 {
				h := w.Relics[i].Holder
				hint := h
				if len(h) > 4 {
					hint = h[:3] + "..."
				}
				return fmt.Sprintf("The name is almost worn away. You can make out \"%s\", and a carved shape like a %s.", hint, relicGlyph(w.Relics[i].Thread)), true
			}
		}
		return "The name has worn away entirely.", true
	}
	return "", false
}

func relicGlyph(thread string) string {
	switch thread {
	case "flame":
		return "flame"
	case "frost":
		return "snowflake"
	case "wind":
		return "harp string"
	case "stone":
		return "crown"
	case "lightning":
		return "eye"
	case "radiance":
		return "sunrise"
	}
	return "knot"
}

func (w *World) relicFromItems(items map[ItemID]int) int {
	for i, id := range relicItems {
		if items[id] > 0 {
			return i
		}
	}
	return -1
}

func (w *World) takeRelicFrom(a *Actor, o *Object, msg string) string {
	for id, n := range o.Items {
		a.Inv.Add(id, n)
		w.Float(a.Map, a.X, a.Y-40, "+"+Items[id].Name, 0xffe080)
	}
	o.Items = map[ItemID]int{}
	if o.Kind == OGlint || o.Kind == ORubble {
		w.HideObject(o)
	}
	for i, s := range w.FallenStars {
		if s[0] == o.TX && s[1] == o.TY {
			w.FallenStars = append(w.FallenStars[:i], w.FallenStars[i+1:]...)
			break
		}
	}
	w.checkRelics()
	return msg
}

// AskMonkRelic: the last of the order decides whether you may have it.
func (w *World) AskMonkRelic(priest *Actor) string {
	i := w.relicWhere("monks")
	if i < 0 {
		return "I know nothing of such things."
	}
	rl := w.Relics[i]
	r := priest.NPC.R(w.Player.ID)
	if !w.knowsRelic(i) {
		return "Relics? Stories for children, my friend."
	}
	if r.Aff < 80 || r.Trust < 30 {
		priest.NPC.Emo.Stress = math.Min(1, priest.NPC.Emo.Stress+0.2)
		return "You've read about " + rl.Name + ", then. ...There are oaths I cannot break for someone I barely know. Ask me again, one day."
	}
	w.Player.Inv.Add(relicItems[i], 1)
	priest.NPC.Remember(w, MemHelped, w.Player.ID, 1, "trusted with the order's secret")
	w.checkRelics()
	return "I am the last of the order that swore to keep " + rl.Name + ". I am old, and the oath ends with me unless I pass it on. Take it. Use it better than its last keeper did."
}

// altar: after the last monk dies, the relic is still under the altar.
func (w *World) altarRelic(a *Actor) string {
	i := w.relicWhere("monks")
	if i < 0 || !w.knowsRelic(i) {
		return ""
	}
	if aldo := w.ByName["Brother Aldo"]; aldo != nil && !aldo.NPC.Dead {
		return ""
	}
	a.Inv.Add(relicItems[i], 1)
	w.CrimeEvent(a, CrimeTheft, nil, nil)
	w.checkRelics()
	return "Beneath the altar stone, wrapped in old vestments, is " + w.Relics[i].Name + "."
}

// shardsLeft: how many shards of the broken relic are still out there.
func (w *World) shardDrop(t *Actor) {
	i := w.relicWhere("shards")
	if i < 0 || t.Mon == nil || !t.Mon.Corrupt {
		return
	}
	rl := w.Relics[i]
	if rl.Shards >= 1 || !w.Rng.Chance(0.07) {
		return
	}
	rl.Shards++
	w.Player.Inv.Add(IRelicShard, 1)
	w.Float(t.Map, t.X, t.Y-36, "+Relic shard", 0xffe080)
	w.Toast("Among the Hollow beast's remains: a shard of something old, warm to the touch.", 0xffe0a0)
}

// shardRecipe: three shards reforge the broken relic at an anvil.
func (w *World) shardRecipe() *Recipe {
	i := w.relicWhere("shards")
	if i < 0 {
		return nil
	}
	return &Recipe{Out: relicItems[i], N: 1, Station: StAnvil, In: map[ItemID]int{IRelicShard: 3}, Strikes: 5}
}

// partyFindsRelic: a party abroad may turn up the relic taken north.
func (w *World) partyFindsRelic(p *Party, day int, rng *e.Rand) {
	i := -1
	for j, rl := range w.Relics {
		if rl.Where == "north" && !rl.Found && rl.Party == "" {
			i = j
			break
		}
	}
	if i < 0 || (p.JobKind != 0 && p.JobKind != 3) || !rng.Chance(0.08) {
		return
	}
	rl := w.Relics[i]
	rl.Party = p.Name
	nw := w.realmNews(day, w.Realm.S(p.Home), 0.9, HDiscovery, fmt.Sprintf("%s came back from %s with %s, lost for centuries! They mean to sell it to the highest bidder.", p.Name, strings.TrimPrefix(p.Job, "to "), rl.Name))
	nw.Relic = rl.Name
}

// caravanRelicPrice: once word has reached the valley, the caravan carries it.
const caravanRelicPrice = 1200

func (w *World) relicForSale() int {
	for i, rl := range w.Relics {
		if rl.ForSale && !rl.Found {
			return i
		}
	}
	return -1
}

func (w *World) BuyRelic() string {
	i := w.relicForSale()
	if i < 0 {
		return ""
	}
	p := w.Player
	if p.Coins < caravanRelicPrice && !w.Admin.On(CheatInfGold) {
		return fmt.Sprintf("%s? %d gold, and not a coin less. The party wanted more.", w.Relics[i].Name, caravanRelicPrice)
	}
	if !w.Admin.On(CheatInfGold) {
		p.Coins -= caravanRelicPrice
	}
	if w.Caravan != nil {
		w.Caravan.Coins += caravanRelicPrice
	}
	p.Inv.Add(relicItems[i], 1)
	w.checkRelics()
	return "Pleasure doing business. Mind you, I'd keep that out of sight."
}

func (w *World) altarRelicReady() bool {
	i := w.relicWhere("monks")
	if i < 0 || w.Player == nil || !w.knowsRelic(i) {
		return false
	}
	aldo := w.ByName["Brother Aldo"]
	return aldo == nil || aldo.NPC == nil || aldo.NPC.Dead
}

// relicNamed finds a relic named in a sentence.
func (w *World) relicNamed(u *utter) int {
	for i, rl := range w.Relics {
		for _, part := range strings.Fields(strings.ToLower(strings.TrimPrefix(rl.Name, "the "))) {
			if len(part) > 4 && u.set[part] {
				return i
			}
		}
	}
	return -1
}

package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Crafting. Recipes are data: a station, inputs, an output and a skill.
// Working a station plays a short timing game (strike the hot iron, stir
// the pot, plane the board): good timing earns extra output and more skill;
// skill makes the timing window wider. Using someone else's station while
// their shop is open costs a small fee paid to the owner; using it while
// they're closed is trespassing.

type Station int

const (
	StAnvil Station = iota
	StFurnace
	StOven
	StStove
	StBench
	StCampfire
)

var StationNames = []string{"anvil", "furnace", "oven", "stove", "workbench", "campfire"}
var stationVerb = []string{"Strike", "Pump the bellows", "Watch the bake", "Stir", "Plane", "Turn the spit"}
var stationSkill = []string{"smithing", "smelting", "cooking", "cooking", "woodcraft", "cooking"}

type Recipe struct {
	Out     ItemID
	N       int
	Station Station
	In      map[ItemID]int
	Strikes int
}

var Recipes = []Recipe{
	{IIronIngot, 1, StFurnace, map[ItemID]int{IIronOre: 2, IFirewood: 1}, 2},
	{ISword, 1, StAnvil, map[ItemID]int{IIronIngot: 2, IWood: 1}, 3},
	{IDagger, 1, StAnvil, map[ItemID]int{IIronIngot: 1}, 2},
	{IAxe, 1, StAnvil, map[ItemID]int{IIronIngot: 1, IWood: 1}, 2},
	{IPickaxe, 1, StAnvil, map[ItemID]int{IIronIngot: 1, IWood: 1}, 2},
	{IHammer, 1, StAnvil, map[ItemID]int{IIronIngot: 1, IWood: 1}, 2},
	{ISpear, 1, StAnvil, map[ItemID]int{IIronIngot: 2, IWood: 2}, 3},
	{IGreatsword, 1, StAnvil, map[ItemID]int{IIronIngot: 4, IWood: 1}, 4},
	{IHammerWar, 1, StAnvil, map[ItemID]int{IIronIngot: 3, IWood: 2}, 4},
	{IIronHelm, 1, StAnvil, map[ItemID]int{IIronIngot: 3}, 3},
	{IChainShirt, 1, StAnvil, map[ItemID]int{IIronIngot: 4}, 4},
	{IPlateArmour, 1, StAnvil, map[ItemID]int{IIronIngot: 6, IPelt: 1}, 5},
	{IIronShield, 1, StAnvil, map[ItemID]int{IIronIngot: 3, IWood: 1}, 3},
	{IIronArm, 1, StAnvil, map[ItemID]int{IIronIngot: 5, IPelt: 1}, 5},
	{IBloomBlade, 1, StAnvil, map[ItemID]int{IBloomSteel: 1, IIronIngot: 2, IWood: 1}, 5},
	{IBread, 2, StOven, map[ItemID]int{IFlour: 1}, 1},
	{IPie, 1, StOven, map[ItemID]int{IFlour: 1, IApple: 2, IHoney: 1}, 1},
	{IStew, 2, StStove, map[ItemID]int{IFish: 1, ICarrot: 1, ICabbage: 1}, 2},
	{IForagerStew, 2, StStove, map[ItemID]int{IMushroom: 2, IRamsons: 1}, 2},
	{IOmelette, 1, StStove, map[ItemID]int{IEgg: 2, IRamsons: 1}, 1},
	{IRabbitStew, 2, StStove, map[ItemID]int{IRabbitMeat: 1, ICarrot: 1}, 1},
	{IRoastVenison, 2, StStove, map[ItemID]int{IVenison: 1, IFirewood: 1}, 1},
	{ISalmonPie, 1, StOven, map[ItemID]int{ISalmon: 1, IFlour: 1}, 2},
	{IHazelCake, 1, StOven, map[ItemID]int{IHazelnuts: 2, IFlour: 1, IHoney: 1}, 2},
	{IPotion, 1, StStove, map[ItemID]int{IHerb: 2, IWater: 1}, 2},
	{IWoodShield, 1, StBench, map[ItemID]int{IWood: 2}, 2},
	{ILute, 1, StBench, map[ItemID]int{IWood: 3, IResin: 1, IFibre: 3}, 4}, // a bowl-backed lute with twisted strings
	{ILeatherJerkin, 1, StBench, map[ItemID]int{IPelt: 2}, 3},
	{ILeatherCap, 1, StBench, map[ItemID]int{IPelt: 1}, 2},
	{IBoots, 1, StBench, map[ItemID]int{IPelt: 2}, 2},
	{ITravelCloak, 1, StBench, map[ItemID]int{IPelt: 1, IWheat: 2}, 2},
	{IBow, 1, StBench, map[ItemID]int{IWood: 2, IPelt: 1}, 3},
	{IBow, 1, StBench, map[ItemID]int{IWood: 2, ISinew: 2}, 3}, // strung with sinew
	{IWand, 1, StBench, map[ItemID]int{IWood: 1, ICrystal: 1}, 3},
	{IRope, 2, StBench, map[ItemID]int{IWheat: 3}, 1},
	{IBandage, 2, StBench, map[ItemID]int{IWheat: 1, IHerb: 1}, 1},
	{IAmulet, 1, StBench, map[ItemID]int{IFang: 2, IPelt: 1}, 2},
	{IRing, 1, StBench, map[ItemID]int{ICopperOre: 2}, 2},
	{ISilverRing, 1, StBench, map[ItemID]int{ICopperOre: 2, ICrystal: 1}, 3},
	{IFirewood, 3, StBench, map[ItemID]int{IWood: 1}, 1},
	{IChairKit, 1, StBench, map[ItemID]int{IWood: 2}, 2},
	{ITableKit, 1, StBench, map[ItemID]int{IWood: 3}, 2},
	{IBedKit, 1, StBench, map[ItemID]int{IWood: 4, IWheat: 2, IPelt: 1}, 3},
	{IChestKit, 1, StBench, map[ItemID]int{IWood: 3, IIronIngot: 1}, 3},
	{IRugKit, 1, StBench, map[ItemID]int{IPelt: 2}, 2},
	{ILampKit, 1, StAnvil, map[ItemID]int{IIronIngot: 1, IFirewood: 1}, 2},
	{IShelfKit, 1, StBench, map[ItemID]int{IWood: 2}, 1},
	{IBookcaseKit, 1, StBench, map[ItemID]int{IWood: 3, IBook: 1}, 2},
	{IStoolKit, 1, StBench, map[ItemID]int{IWood: 1}, 1},
	{IPlantKit, 1, StBench, map[ItemID]int{IHerb: 1, IWood: 1}, 1},
}

func stationOf(k ObjKind) (Station, bool) {
	switch k {
	case OAnvil:
		return StAnvil, true
	case OFurnace:
		return StFurnace, true
	case OOven:
		return StOven, true
	case OStove:
		return StStove, true
	case OWorkbench:
		return StBench, true
	case OLoom:
		return StLoom, true
	}
	return 0, false
}

func (r Recipe) canMake(a *Actor) bool {
	if t, ok := recipeTool[r.Out]; ok && a.Inv.Count(t) == 0 {
		return false
	}
	if !handToolOK(r, a) || !skillOK(r, a) {
		return false
	}
	if t := stationTool(r); t != INone && a.Inv.Count(t) == 0 {
		return false
	}
	for id, n := range r.In {
		if a.Inv.Count(id) < n {
			return false
		}
	}
	return true
}

func (r Recipe) inputs() string {
	var parts []string
	for _, id := range sortedIDs(r.In) {
		parts = append(parts, fmt.Sprintf("%d %s", r.In[id], Items[id].Name))
	}
	return strings.Join(parts, ", ")
}

func sortedIDs(m map[ItemID]int) []ItemID {
	var ids []ItemID
	for id := range m {
		ids = append(ids, id)
	}
	for i := 1; i < len(ids); i++ {
		for j := i; j > 0 && ids[j] < ids[j-1]; j-- {
			ids[j], ids[j-1] = ids[j-1], ids[j]
		}
	}
	return ids
}

// stationAccess checks the right to use a station. It returns a fee to pay
// (and to whom), or an error message.
func (w *World) stationAccess(a *Actor, o *Object) (int, *Building, string) {
	if o == nil || o.Bld < 0 || o.Bld >= len(w.Buildings) {
		return 0, nil, ""
	}
	b := w.Buildings[o.Bld]
	if b.Owner == a || o.Owner == a {
		return 0, nil, ""
	}
	if !b.IsOpen(w.Hour()) {
		return 0, b, "It's closed. Using it now would be trespassing."
	}
	return 2, b, ""
}

// CraftMenu lists the recipes of one station and runs the timing game.
type CraftMenu struct {
	Obj       *Object
	St        Station
	search    string // typed filter (I to search)
	searching bool
	onlyCan   bool // only what you have the makings of (K)
	cat       int  // the shelf shown (0: everything; left and right to change)
	cats      []string
	qty       int // how many batches to make (- and +)
	batch     int // the batch being made
	l         list
	recs      []Recipe
	playing   bool
	rec       Recipe
	t         float64
	hits      int
	strikes   int
	result    string
	flash     float64
}

func (m *CraftMenu) Name() string { return "craft" }

func (m *CraftMenu) window(p *PlayerData) float64 {
	sk := p.Skill(stationSkill[m.St])
	w := 0.11 + math.Min(0.12, sk/400)
	if forgivingTiming {
		w = math.Max(w, 0.3) // (accessibility.go)
	}
	return w
}

func (m *CraftMenu) Update(g *Game) bool {
	w := g.W
	a := w.Player
	in := g.In
	if m.playing {
		m.t += 1.0 / 60 * (1.2 + float64(m.strikes)*0.15)
		m.flash = math.Max(0, m.flash-1.0/60*3)
		if in.Pressed(e.AConfirm) || in.Pressed(e.AInteract) || in.Pressed(e.AAttack) || in.MouseClicked(0) {
			in.Consume(e.AConfirm)
			in.Consume(e.AInteract)
			pos := 0.5 + 0.5*math.Sin(m.t*3)
			if math.Abs(pos-0.5) < m.window(a.P) {
				m.hits++
				m.flash = 1
				w.Sound(stationStrikeSound(m.St, m.hits), a)
			} else {
				w.Sound("thwack", a)
			}
			m.strikes++
			if m.strikes >= m.rec.Strikes {
				m.finish(g)
			}
		}
		if in.Pressed(e.ACancel) {
			// set the work down: materials go back in the pack
			for id, n := range m.rec.In {
				a.Inv.Add(id, n*max(1, m.batch))
			}
			m.playing = false
		}
		return false
	}
	// typing a search
	if m.searching {
		for _, r := range in.Text {
			if r >= 32 && r < 127 && len(m.search) < 20 {
				m.search += string(r)
			}
		}
		for i := 0; i < in.Backspace && len(m.search) > 0; i++ {
			m.search = m.search[:len(m.search)-1]
		}
		if in.Pressed(e.AConfirm) || in.Pressed(e.ACancel) || in.Pressed(e.AMenu) {
			in.Consume(e.AConfirm)
			in.Consume(e.ACancel)
			in.Consume(e.AMenu)
			m.searching = false
		}
		m.l.sel, m.l.top = 0, 0
	} else {
		if in.Pressed(e.AInventory) {
			in.Consume(e.AInventory)
			m.searching, m.search = true, ""
		}
		if in.Pressed(e.ABuild) {
			in.Consume(e.ABuild)
			m.onlyCan = !m.onlyCan
			m.l.sel, m.l.top = 0, 0
		}
	}
	// the shelves at this station
	if m.cats == nil {
		m.cats = []string{"All"}
		seen := map[string]bool{}
		for _, c := range append(append([]string{}, craftCats...), "Weapons", "Tools", "Clothing and armour", "Food and drink", "Materials", "Goods") {
			for _, r := range Recipes {
				if r.Station == m.St && recipeCategory(r) == c && !seen[c] {
					seen[c] = true
					m.cats = append(m.cats, c)
				}
			}
		}
		if len(m.cats) == 2 {
			m.cats = m.cats[:1] // one shelf: no need for tabs
		}
	}
	if !m.searching && len(m.cats) > 1 {
		if in.Pressed(e.ARight) {
			m.cat = (m.cat + 1) % len(m.cats)
			m.l.sel, m.l.top = 0, 0
		}
		if in.Pressed(e.ALeft) {
			m.cat = (m.cat - 1 + len(m.cats)) % len(m.cats)
			m.l.sel, m.l.top = 0, 0
		}
		if in.MouseClicked(0) && mouseIn(g, 143, 60, 12, 12) {
			in.ConsumeMouse(0)
			m.cat = (m.cat - 1 + len(m.cats)) % len(m.cats)
			m.l.sel, m.l.top = 0, 0
		}
		if in.MouseClicked(0) && mouseIn(g, 282, 60, 12, 12) {
			in.ConsumeMouse(0)
			m.cat = (m.cat + 1) % len(m.cats)
			m.l.sel, m.l.top = 0, 0
		}
	}
	if m.qty < 1 {
		m.qty = 1
	}
	if !m.searching {
		for _, r := range in.Text {
			switch r {
			case '+', '=':
				m.qty++
			case '-', '_':
				m.qty--
			}
		}
		if in.MouseClicked(0) && mouseIn(g, 486, 262, 12, 12) {
			in.ConsumeMouse(0)
			m.qty--
		}
		if in.MouseClicked(0) && mouseIn(g, 540, 262, 12, 12) {
			in.ConsumeMouse(0)
			m.qty++
		}
	}
	q := strings.ToLower(strings.TrimSpace(m.search))
	m.recs = m.recs[:0]
	var items []string
	var off []bool
	for _, r := range append(append([]Recipe(nil), Recipes...), w.inventedRecipes(m.St)...) {
		if r.Station != m.St || !w.knowsRecipe(r.Out) {
			continue
		}
		if q != "" && !recipeMatches(r, q) {
			continue
		}
		if m.cat > 0 && m.cat < len(m.cats) && q == "" && recipeCategory(r) != m.cats[m.cat] {
			continue
		}
		if m.onlyCan && !r.canMake(a) && !w.Admin.On(CheatInstantCraft) {
			continue
		}
		m.recs = append(m.recs, r)
		label := Items[r.Out].Name
		if r.N > 1 {
			label += fmt.Sprintf(" x%d", r.N)
		}
		if sameOut(r, m.St) {
			label += " (" + recipeInputs(r) + ")"
		}
		items = append(items, label)
		off = append(off, !r.canMake(a) && !w.Admin.On(CheatInstantCraft))
	}
	if m.St == StAnvil {
		if r := w.shardRecipe(); r != nil && a.Inv.Count(IRelicShard) > 0 {
			m.recs = append(m.recs, *r)
			items = append(items, "Reforge "+Items[r.Out].Name)
			off = append(off, !r.canMake(a))
		}
	}
	idea := w.stationIdeas(m.St)
	if idea {
		items = append(items, "Work out something new here...")
		off = append(off, false)
	}
	items = append(items, "Done")
	off = append(off, false)
	m.l.items, m.l.off = items, off
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 60, 78, 230, 14, 13
	// no more batches than you have the makings of
	if m.l.sel < len(m.recs) {
		most := m.recs[m.l.sel].batches(a)
		if w.Admin.On(CheatInstantCraft) {
			most = 20
		}
		m.qty = max(1, min(m.qty, max(1, most)))
	}
	if m.searching {
		return false // keys go to the search while typing
	}
	c := m.l.update(g)
	if idea && c == len(m.recs) {
		g.UI.open(&IdeaMenu{St: m.St})
		return false
	}
	if c == -2 || c == len(m.recs) || idea && c == len(m.recs)+1 {
		return true
	}
	if c >= 0 && c < len(m.recs) {
		r := m.recs[c]
		fee, b, refuse := w.stationAccess(a, m.Obj)
		if refuse != "" {
			w.CrimeEvent(a, CrimeTrespass, m.Obj, nil)
		}
		if fee > 0 && a.Coins >= fee && b != nil {
			a.Coins -= fee
			w.payOwner(b, fee)
		}
		if w.Admin.On(CheatInstantCraft) {
			m.rec, m.hits, m.strikes = r, r.Strikes, r.Strikes
			m.finish(g)
			return false
		}
		if !handToolOK(r, a) {
			w.Toast("You need one of these on you for that: "+handToolWords(r)+".", 0xffb0a0)
			return false
		}
		if !skillOK(r, a) {
			l, _ := w.knowledgeLine(r, a)
			w.Toast("You don't know enough yet. "+l, 0xffb0a0)
			return false
		}
		if !r.TakeMaterials(a) {
			w.Toast("You don't have the materials.", 0xffb0a0)
			return false
		}
		m.batch = 1
		for m.batch < m.qty && r.TakeMaterials(a) {
			m.batch++ // the rest of the batches, set out on the bench
		}
		m.rec, m.playing, m.t, m.hits, m.strikes = r, true, 0, 0, 0
		an, held := stationAnim(m.St)
		if m.Obj != nil {
			a.FaceToward(m.Obj.X, m.Obj.Y) // at the station, facing it
		}
		a.PlayAnim(an, held, 1)
	}
	return false
}

func (m *CraftMenu) finish(g *Game) {
	w := g.W
	m.playing = false
	n := max(1, m.batch)
	m.result = w.FinishCraft(w.Player, m.rec, m.hits)
	for i := 1; i < n; i++ {
		w.FinishCraft(w.Player, m.rec, m.hits) // the same care in every one
	}
	if n > 1 {
		m.result = fmt.Sprintf("%d batches: %s", n, m.result)
	}
	m.batch = 0
	w.Toast(m.result, 0xa0ffa0)
	// it takes as long as it takes, and the world goes on meanwhile
	if mins := float64(recipeMinutes(m.rec) * n); mins >= 10 && !w.Admin.On(CheatInstantCraft) {
		g.SkipTime(w.Clock+mins, "Working...", nil)
	}
}

// batches: how many times over you have the makings of a recipe.
func (r Recipe) batches(a *Actor) int {
	if !r.canMake(a) {
		return 0
	}
	n := 99
	for id, k := range r.In {
		n = min(n, a.Inv.Count(id)/max(1, k))
	}
	return n
}

// FinishCraft hands over the product of a recipe whose materials were
// already used, given how many strikes landed well.
func (w *World) FinishCraft(a *Actor, r Recipe, hits int) string {
	if a == w.Player {
		w.hobby("crafting", 0.5)
	}
	n := r.N
	quality := float64(hits) / float64(max(1, r.Strikes))
	extra := ""
	if quality >= 1 && r.Strikes > 1 {
		n++
		extra = " Masterwork: you made an extra one!"
	} else if quality < 0.34 && r.Strikes > 1 && w.Rng.Chance(0.4) {
		n = max(1, n-1)
		extra = " Rough work, but it holds."
	}
	if b := spitBonus(a, r); b > 0 {
		n += b
		extra += " Turned on the spit, none of it burnt."
	}
	a.Inv.Add(r.Out, n)
	if v := w.inventionForItem(r.Out); v != nil {
		v.Made = true
	}
	waterLeavesFlask(a, r)
	if a.P != nil {
		a.P.GrowSkill(stationSkill[r.Station], 1+quality*2)
	}
	w.Sound("levelup", a)
	if r.Out == IPlateArmour || r.Out == IGreatsword {
		w.ChronicleKind(HPlayer, 1, a.Name+" forged "+Items[r.Out].Name+" at the "+StationNames[r.Station]+".", a.ID)
	}
	return fmt.Sprintf("Made %d %s.%s", n, Items[r.Out].Name, extra)
}

// TakeMaterials removes a recipe's inputs; false if something is missing.
func (r Recipe) TakeMaterials(a *Actor) bool {
	if !r.canMake(a) {
		return false
	}
	for id, n := range r.In {
		a.Inv.Take(id, n)
	}
	return true
}

func (m *CraftMenu) Draw(g *Game, fb *Img) {
	w := g.W
	a := w.Player
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x60000000)
	panel(fb, 40, 40, 560, 280)
	if m.St == StHand {
		header(fb, 56, 46, "By hand")
	} else {
		header(fb, 56, 46, strings.Title(StationNames[m.St]))
	}
	sk := a.P.Skill(stationSkill[m.St])
	fb.Text(200, 50, fmt.Sprintf("%s skill %.0f", strings.Title(stationSkill[m.St]), sk), uiInk2, 1)
	// the search and the filter
	sq := m.search
	if sq == "" && !m.searching {
		sq = "Search (I)"
	}
	if m.searching && int(g.Time*2)%2 == 0 {
		sq += "_"
	}
	fb.FillRect(330, 47, 120, 12, uiParch2)
	fb.RectLine(330, 47, 120, 12, uiInk2)
	fb.Text(333, 50, sq, uiInk, 1)
	flt := "All (K: what I can make)"
	if m.onlyCan {
		flt = "What I can make (K: all)"
	}
	fb.Text(458, 50, flt, uiInk2, 1)
	if len(m.cats) > 1 {
		shelf := m.cats[min(m.cat, len(m.cats)-1)]
		if strings.TrimSpace(m.search) != "" {
			shelf = "All (searching)"
		}
		fb.Text(146, 63, "<", uiSel, 1)
		fb.TextCentered(218, 63, fmt.Sprintf("%s (%d/%d)", shelf, m.cat+1, len(m.cats)), uiInk, 1)
		fb.Text(286, 63, ">", uiSel, 1)
	}
	if len(m.recs) == 0 {
		fb.Text(60, 80, "Nothing here matches.", uiInk2, 1)
	}
	m.l.draw(fb, uiInk)
	if m.l.sel < len(m.recs) {
		r := m.recs[m.l.sel]
		x := 310
		fb.Draw(Items[r.Out].Icon, x, 76)
		fb.Text(x+22, 80, Items[r.Out].Name, uiSel, 1)
		y := 100
		for _, l := range e.Wrap(Items[r.Out].Desc, 270) {
			fb.Text(x, y, l, uiInk, 1)
			y += 10
		}
		y += 6
		fb.Text(x, y, "Needs:", uiInk2, 1)
		y += 12
		for _, id := range sortedIDs(r.In) {
			have := a.Inv.Count(id)
			col := uiInk
			if have < r.In[id] {
				col = e.Hex(0xb04030)
			}
			fb.Draw(Items[id].Icon, x, y-3)
			fb.Text(x+20, y+1, fmt.Sprintf("%s  %d/%d", Items[id].Name, have, r.In[id]), col, 1)
			y += 16
		}
		// how long, how many, what it's for, where it was learnt
		strokes := "strokes"
		if r.Strikes == 1 {
			strokes = "stroke"
		}
		fb.Text(x, y+2, fmt.Sprintf("Makes %d · about %d minutes · %d %s · worth about %d", r.N, recipeMinutes(r), r.Strikes, strokes, Items[r.Out].Price), uiInk2, 1)
		y += 10
		if r.Strikes > 1 {
			fb.Text(x, y+2, "Quality: every stroke true makes a masterwork (one extra).", uiInk2, 1)
			y += 10
		}
		if kl, ok := w.knowledgeLine(r, a); kl != "" {
			col := uiInk2
			if !ok {
				col = e.Hex(0xb04030)
			}
			fb.Text(x, y+2, kl, col, 1)
			y += 10
		}
		if tw := handToolWords(r); tw != "" {
			col := uiInk2
			if !handToolOK(r, a) {
				col = e.Hex(0xb04030)
			}
			for _, l := range e.Wrap("Needs on hand (kept): "+tw+".", 270) {
				fb.Text(x, y+2, l, col, 1)
				y += 10
			}
		}
		y += 2
		if uses := recipeUses(r.Out); uses != "" {
			for _, l := range e.Wrap("Used for: "+uses, 270) {
				fb.Text(x, y+2, l, uiInk2, 1)
				y += 10
			}
		}
		t, ok := recipeTool[r.Out]
		if st := stationTool(r); st != INone {
			t, ok = st, true
		}
		if ok {
			col := uiInk2
			if a.Inv.Count(t) == 0 {
				col = e.Hex(0xb04030)
			}
			fb.Text(x, y+2, "Needs a "+lower(Items[t].Name)+" on hand (kept).", col, 1)
			y += 10
		}
		// how many to make
		fb.Text(440, 264, "Make:", uiInk2, 1)
		fb.Text(488, 264, "-", uiSel, 1)
		fb.TextCentered(516, 264, fmt.Sprintf("%d", m.qty), uiInk, 1)
		fb.Text(542, 264, "+", uiSel, 1)
		if fee, _, refuse := w.stationAccess(a, m.Obj); refuse != "" {
			fb.Text(x, y+4, refuse, e.Hex(0xb04030), 1)
		} else if fee > 0 {
			fb.Text(x, y+4, fmt.Sprintf("The owner charges %d gold to use it.", fee), uiInk2, 1)
		}
	}
	if m.playing {
		// timing bar
		bx, by, bw := 160, 270, 320
		fb.FillRect(bx-2, by-2, bw+4, 16, e.Hex(0x2a1e18))
		fb.FillRect(bx, by, bw, 12, e.Hex(0x5a4030))
		win := m.window(a.P)
		gw := int(float64(bw) * win * 2)
		fb.FillRect(bx+bw/2-gw/2, by, gw, 12, e.Hex(0x6ac04a))
		// edges marked by shape too, not only colour
		fb.FillRect(bx+bw/2-gw/2-1, by-3, 2, 18, cWhite)
		fb.FillRect(bx+bw/2+gw/2-1, by-3, 2, 18, cWhite)
		pos := 0.5 + 0.5*math.Sin(m.t*3)
		mx := bx + int(pos*float64(bw))
		fb.FillRect(mx-1, by-4, 3, 20, e.Hex(0xffe060))
		if m.flash > 0 {
			fb.BlendRect(bx, by, bw, 12, e.WithAlpha(0xffffff, uint8(m.flash*120)))
		}
		fb.TextCentered(ScreenW/2, by-16, fmt.Sprintf("%s when the marker is in the green!  (%d/%d)", stationVerb[m.St], m.strikes, m.rec.Strikes), uiSel, 1)
	} else if m.result != "" {
		fb.TextCentered(ScreenW/2, 290, m.result, e.Hex(0x3a7a2a), 1)
	}
}

// Skill returns a crafting or life skill (0..100+).
func (p *PlayerData) Skill(name string) float64 {
	if p.Skills == nil {
		return 0
	}
	return p.Skills[name]
}

// GrowSkill raises a skill with diminishing returns.
func (p *PlayerData) GrowSkill(name string, amt float64) {
	if p.Skills == nil {
		p.Skills = map[string]float64{}
	}
	cur := p.Skills[name]
	if p.Guild != nil && p.Guild.Kind == "masons" {
		amt *= 1.25 + 0.1*float64(p.Guild.Rank())
	}
	p.Skills[name] = cur + amt*(1/(1+cur/40))
}

// PaintWorkbench paints a carpenter's bench for the 16px grid.
func PaintWorkbench() *Img {
	m := e.NewImage(30, 22)
	wood := e.Hex(0xb07a44)
	m.FillRect(1, 6, 28, 6, wood)
	m.FillRect(1, 6, 28, 1, e.Lighten(wood, 0.25))
	m.FillRect(1, 11, 28, 1, e.Shade(wood, 0.7))
	m.FillRect(3, 12, 3, 9, e.Shade(wood, 0.8))
	m.FillRect(24, 12, 3, 9, e.Shade(wood, 0.8))
	m.FillRect(4, 3, 6, 3, e.Hex(0x8a8a90))  // vice
	m.FillRect(14, 4, 8, 2, e.Hex(0xd8b878)) // plank
	m.FillRect(23, 2, 2, 4, e.Hex(0x6a4428)) // saw handle
	m.Line(20, 5, 26, 3, e.Hex(0xb8c2cc))
	chibiOutline(m)
	return m
}

// placeWorkbenches puts a bench in the smithy's yard and in the woodcutter's cabin.
func (w *World) placeWorkbenches(m *Map) {
	spots := [][2]int{}
	for _, bn := range []string{"Ironvale Smithy", "Ashby Cabin"} {
		b := w.buildingNamed(bn)
		if b == nil {
			continue
		}
		// a spot with clear floor all round, so nobody's work or path is blocked
		if s, ok := w.clearSpot(m, b.X+1, b.Y+1, b.X+b.W-1, b.Y+b.H-1); ok {
			spots = append(spots, s)
		} else if s, ok := w.clearSpot(m, b.X-4, b.Y+b.H, b.X+b.W+4, b.Y+b.H+4); ok {
			spots = append(spots, s)
		}
	}
	for _, s := range spots {
		o := w.put(m, OWorkbench, s[0], s[1], 2, 1, nativeArt(15, 20, PaintWorkbench()))
		o.Name = "Workbench"
		o.useBelow()
	}
}

// clearSpot finds a 2x1 tile pair in the rectangle whose surrounding 4x4
// block is open floor with no objects and no doorway.
func (w *World) clearSpot(m *Map, x0, y0, x1, y1 int) ([2]int, bool) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			ok := true
			for yy := y - 1; yy <= y+2 && ok; yy++ {
				for xx := x - 1; xx <= x+2 && ok; xx++ {
					if !m.In(xx, yy) || !m.Walkable(xx, yy) || w.objAtTile(m, xx, yy) != nil || m.BldAt(xx, yy) != m.BldAt(x, y) {
						ok = false
					}
				}
			}
			if ok {
				return [2]int{x, y}, true
			}
		}
	}
	return [2]int{}, false
}

func (w *World) objAtTile(m *Map, x, y int) *Object {
	for _, o := range m.Objects {
		if o.Hidden {
			continue
		}
		tw := max(o.TW, 1)
		th := max(o.TH, 1)
		if x >= o.TX && x < o.TX+tw && y >= o.TY && y < o.TY+th {
			return o
		}
	}
	return nil
}

// sameOut: another recipe at this station makes the same thing.
func sameOut(r Recipe, st Station) bool {
	n := 0
	for _, o := range Recipes {
		if o.Station == st && o.Out == r.Out {
			n++
		}
	}
	return n > 1
}

// recipeInputs: "3 gudgeon", "1 striped perch".
func recipeInputs(r Recipe) string {
	var parts []string
	for _, id := range sortedItems(r.In) {
		n := r.In[id]
		name := lower(Items[id].Name)
		if n > 1 {
			parts = append(parts, fmt.Sprintf("%d %s", n, name))
		} else {
			parts = append(parts, name)
		}
	}
	return strings.Join(parts, ", ")
}

// recipeMatches: a search hits the product or anything that goes in.
func recipeMatches(r Recipe, q string) bool {
	if strings.Contains(strings.ToLower(Items[r.Out].Name), q) {
		return true
	}
	for id := range r.In {
		if strings.Contains(strings.ToLower(Items[id].Name), q) {
			return true
		}
	}
	return false
}

// recipeUses: what else an item goes into, as words (a few).
func recipeUses(id ItemID) string {
	seen := map[ItemID]bool{}
	var names []string
	for _, r := range Recipes {
		if r.In[id] > 0 && !seen[r.Out] && r.Out != id {
			seen[r.Out] = true
			names = append(names, lower(Items[r.Out].Name))
		}
	}
	for _, ar := range artisanRules {
		if (ar.In == id || ar.In2 == id) && !seen[ar.Out] {
			seen[ar.Out] = true
			names = append(names, lower(Items[ar.Out].Name))
		}
	}
	if len(names) > 5 {
		names = append(names[:5], "and more")
	}
	return strings.Join(names, ", ")
}

// setStation names a station added outside this file (files' init
// functions run in name order, so by index, not by appending).
func setStation(st Station, name, verb, skill string) {
	for len(StationNames) <= int(st) {
		StationNames = append(StationNames, "")
		stationVerb = append(stationVerb, "")
		stationSkill = append(stationSkill, "")
	}
	StationNames[st], stationVerb[st], stationSkill[st] = name, verb, skill
}

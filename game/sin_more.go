package game

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

// More SIN tools: everyone's bodily state (to read and to set), the whole
// crafting catalogue with where each material comes from and what's wrong
// with it, a search through the world's actual history, the directory of
// those with magic, and overlays laid over the world.

// gatherRoutes: how raw things are come by in the world, besides being
// made at a station or bought.
var gatherRoutes = map[ItemID]string{
	IWood: "felling trees with an axe", IFirewood: "split from timber; woodpiles", IStone: "breaking rock with a pick",
	ICopperOre: "mining copper seams", IIronOre: "mining iron seams", ICrystal: "mining glimmer seams",
	IPelt: "skinning wolves", IFang: "from wolves", IHerb: "herb beds and the wild", IFlowers: "picked in meadows",
	IBerries: "foraged", IMushroom: "foraged in woods", IHazelnuts: "foraged", IRamsons: "foraged by streams",
	IApple: "picked in the orchard", IFish: "fishing the Wend", IPerch: "fishing", ISalmon: "fishing", IEel: "fishing",
	IEgg: "hens", IMilk: "goats", IHoney: "beehives", IFleece: "shearing at Gil's", IWheat: "Gil's fields and your own",
	ICarrot: "fields and gardens", ICabbage: "fields and gardens", IPumpkin: "gardens", IStrawberry: "gardens", IBeans: "gardens",
	IWater: "wells and the river", IRiverWater: "the river", IReed: "riverbanks", IFibre: "nettles and grass by hand",
	IFlint: "stream beds", IStraightBranch: "the woods' floor", IWithy: "willows", IPlantFibre: "by hand from plants",
	IBark: "from felled trees", ILeaves: "from trees", IDryGrass: "meadows", IMoss: "woods", IClay: "riverbanks", IResin: "pines",
	IFeather: "where birds have been", IShell: "the river's edge", IBone: "carcasses", IRabbitMeat: "hunting and snares",
	IVenison: "hunting deer", IBoarMeat: "hunting boar", IDeerHide: "hunting deer", ITusk: "boar", ISalt: "the caravan",
	ISpice: "the caravan", ICheese: "the Kettle and the market", IStarmetal: "a fallen star", IWorm: "digging", IGrub: "rotten logs",
}

// CatalogueEntry: one recipe, as SIN shows it.
type CatalogueEntry struct {
	Out      ItemID
	Station  string
	Inputs   string
	Routes   []string // for each input, where it comes from
	Does     string   // what the thing does
	Issues   []string
	Invented bool
}

// catalogue: every recipe in the game (and the world's own inventions).
func (w *World) catalogue() []CatalogueEntry {
	made := map[ItemID]string{}
	all := append(append([]Recipe(nil), Recipes...), w.allInventedRecipes()...)
	for _, r := range all {
		if _, ok := made[r.Out]; !ok {
			made[r.Out] = StationNames[r.Station]
		}
	}
	sold := map[ItemID]string{}
	for _, b := range w.Buildings {
		for id, n := range b.Stock {
			if n > 0 || b.StockTarget[id] > 0 {
				sold[id] = b.Name
			}
		}
		for id := range b.StockTarget {
			if b.StockTarget[id] > 0 {
				sold[id] = b.Name
			}
		}
	}
	for _, a := range w.Actors {
		if a.NPC != nil && (a.NPC.Role == RoleMerchant || a == w.Caravan) {
			for id, n := range a.Inv.Items {
				if n > 0 && sold[id] == "" {
					sold[id] = a.Name
				}
			}
		}
	}
	var out []CatalogueEntry
	for _, r := range all {
		if !itemOK(r.Out) {
			continue
		}
		ce := CatalogueEntry{Out: r.Out, Station: StationNames[r.Station], Inputs: recipeInputs(r), Invented: r.Out >= InvSlot0}
		for _, id := range sortedIDs(r.In) {
			var how []string
			if st, ok := made[id]; ok {
				how = append(how, "made at the "+st)
			}
			if s := sold[id]; s != "" {
				how = append(how, "sold by "+s)
			}
			if g, ok := gatherRoutes[id]; ok {
				how = append(how, g)
			}
			for _, f := range Fishes {
				if f.Item == id {
					how = append(how, "fishing ("+f.Plural+")")
					break
				}
			}
			name := itemBaseName(id)
			if len(how) == 0 {
				ce.Issues = append(ce.Issues, "no known source for "+strings.ToLower(name))
				how = append(how, "no known source")
			}
			ce.Routes = append(ce.Routes, name+": "+strings.Join(how, "; "))
		}
		it := Items[r.Out]
		ce.Does = itemDoes(it)
		if it.Desc == "" {
			ce.Issues = append(ce.Issues, "no description")
		}
		if t, ok := recipeTool[r.Out]; ok {
			ce.Inputs += " (needs a " + strings.ToLower(itemBaseName(t)) + " to hand)"
		}
		out = append(out, ce)
	}
	sort.SliceStable(out, func(i, j int) bool { return Items[out[i].Out].Name < Items[out[j].Out].Name })
	return out
}

// allInventedRecipes: every invention's recipe, known by you or not.
func (w *World) allInventedRecipes() []Recipe {
	var l []Recipe
	for _, v := range w.Inventions {
		if r := slotRecipes[v.Slot]; r != nil && v.Done {
			l = append(l, *r)
		}
	}
	return l
}

// itemDoes: what an item really does, from its definition.
func itemDoes(it *ItemDef) string {
	var l []string
	if it.Food > 0 {
		l = append(l, fmt.Sprintf("food %.0f", it.Food))
	}
	if it.Drink > 0 {
		l = append(l, fmt.Sprintf("drink %.0f", it.Drink))
	}
	if it.Heal > 0 {
		l = append(l, fmt.Sprintf("heals %.0f", it.Heal))
	}
	if it.Mana > 0 {
		l = append(l, fmt.Sprintf("mana %.0f", it.Mana))
	}
	if it.Weapon != nil {
		l = append(l, fmt.Sprintf("%s, damage %.0f, reach %.0f", strings.ToLower(it.Weapon.Style), it.Weapon.Dmg, it.Weapon.Reach))
	}
	if it.Slot != SlotNone {
		l = append(l, fmt.Sprintf("worn, armour %.0f", it.Armour))
	}
	if len(l) == 0 {
		return strings.ToLower(itemCatName(it.Cat))
	}
	return strings.Join(l, ", ")
}

func itemCatName(c ItemCat) string {
	switch c {
	case CatFood:
		return "food"
	case CatMaterial:
		return "material"
	case CatWeapon:
		return "weapon"
	case CatTool:
		return "tool"
	}
	return "other"
}

// bodyLines: everything about someone's body SIN can read.
func (w *World) bodyLines(a *Actor) []string {
	if a.P != nil && a.NPC == nil {
		pd := a.P
		n := pd.Needs
		l := []string{
			fmt.Sprintf("hunger %.0f, thirst %.0f, energy %.0f, hygiene %.0f, warmth %.0f", n.Hunger, n.Thirst, n.Energy, n.Hygiene, n.Warmth),
			fmt.Sprintf("bladder %.0f, bowels %.0f, wet %.0f%%, soiled %v", pd.Relief, pd.Bowel, pd.Wet*100, pd.Soiled),
			fmt.Sprintf("health %.0f/%.0f, stamina %.0f/%.0f, mana %.0f/%.0f", a.HP, a.MaxHP, a.St, a.MaxSt, a.MP, a.MaxMP),
		}
		if pd.Sick != nil {
			l = append(l, fmt.Sprintf("ill with %s (%.0f%%, %.1f days)", pd.Sick.Name(), pd.Sick.Sev*100, pd.Sick.Days))
		}
		return l
	}
	n := a.NPC
	var parts []string
	for i := Need(0); i < NumNeeds; i++ {
		parts = append(parts, fmt.Sprintf("%s %.0f", strings.ToLower(NeedNames[i]), n.Needs[i]))
	}
	l := []string{strings.Join(parts, ", "), fmt.Sprintf("bladder %.0f, health %.0f/%.0f", n.Relief, a.HP, a.MaxHP)}
	if n.Sick != nil {
		l = append(l, fmt.Sprintf("ill with %s (%.0f%%, %.1f days)", n.Sick.Name(), n.Sick.Sev*100, n.Sick.Days))
	}
	return l
}

// setBody: a bodily value set by SIN.
func (w *World) setBody(a *Actor, what string, v float64) error {
	v = math.Max(0, math.Min(100, v))
	if a.P != nil && a.NPC == nil {
		pd := a.P
		switch what {
		case "hunger":
			pd.Needs.Hunger = v
		case "thirst":
			pd.Needs.Thirst = v
		case "energy":
			pd.Needs.Energy = v
		case "hygiene":
			pd.Needs.Hygiene = v
		case "warmth":
			pd.Needs.Warmth = v
		case "bladder":
			pd.Relief = v
		case "bowels":
			pd.Bowel = v
		case "wet":
			pd.Wet = v / 100
		default:
			return fmt.Errorf("unknown: %s (hunger, thirst, energy, hygiene, warmth, bladder, bowels, wet)", what)
		}
		return nil
	}
	n := a.NPC
	if what == "bladder" {
		n.Relief = v
		return nil
	}
	for i := Need(0); i < NumNeeds; i++ {
		if strings.EqualFold(NeedNames[i], what) {
			n.Needs[i] = v
			return nil
		}
	}
	return fmt.Errorf("unknown: %s (hunger, energy, social, fun, comfort, bladder)", what)
}

// historySearch: the world's actual history, searched.
func (w *World) historySearch(q string) []string {
	q = strings.ToLower(strings.TrimSpace(q))
	var out []string
	hit := func(s string) bool { return q == "" || strings.Contains(strings.ToLower(s), q) }
	add := func(kind, s string) {
		if hit(s) || hit(kind) {
			out = append(out, kind+": "+s)
		}
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.Kind == KNPC {
			state := "living"
			switch {
			case a.NPC.Dead:
				state = "dead"
			case a.NPC.Away != "":
				state = "moved to " + a.NPC.Away
			}
			add("person", fmt.Sprintf("%s, %s, born %s, %s", a.Name, strings.ToLower(RoleTitles[a.NPC.Role]), dateOfDay(a.NPC.Born), state))
		}
	}
	for _, lg := range w.Legacies {
		add("past life", fmt.Sprintf("%s, died %s (%s)", lg.Name, dateOfDay(lg.Died), deathPhrase(lg.Cause)))
	}
	if w.Realm != nil {
		for _, k := range w.Realm.Kingdoms {
			st := "standing"
			if k.Fallen {
				st = "fallen"
			}
			add("government", fmt.Sprintf("%s, a %s ruled by %s from %s, %s", k.Name, k.Gov, k.Ruler, k.Capital, st))
		}
		for _, gd := range w.Realm.Guilds {
			add("institution", fmt.Sprintf("%s (%s), seated at %s, founded %d", gd.Name, gd.Kind, gd.Seat, gd.Founded))
		}
		for _, wr := range w.Realm.Wars {
			add("war", fmt.Sprintf("%s: %s against %s, over %s", wr.Name, wr.A, wr.B, wr.Cause))
		}
	}
	for _, b := range w.Buildings {
		owner := "nobody"
		if b.Owner != nil {
			owner = b.Owner.Name
		}
		add("building", fmt.Sprintf("%s, owned by %s, %d living there", b.Name, owner, len(b.Residents)))
	}
	for _, t := range w.Tourneys {
		add("competition", fmt.Sprintf("%s, %d, %d entrants", t.Key, t.Year, len(t.Entrants)))
	}
	for _, c := range w.creations() {
		add("invention", fmt.Sprintf("%s: %s, by %s, %s", c.au().Name, c.what(w), c.au().ByName, dateOfDay(c.au().Day)))
	}
	for _, h := range w.History {
		kind := "chronicle"
		switch h.Kind {
		case HDiscovery:
			kind = "discovery"
		case HDisaster:
			kind = "disaster"
		}
		if strings.Contains(h.Text, "drought") || strings.Contains(h.Text, "flood") || strings.Contains(h.Text, "regrow") || strings.Contains(h.Text, "soil") {
			kind = "environment"
		}
		add(kind, fmt.Sprintf("%d: %s", h.Year, h.Text))
	}
	return out
}

// familyLine: someone's forebears and descendants, as far as known.
func (w *World) familyLine(a *Actor) []string {
	var l []string
	var up func(x *Actor, depth int)
	up = func(x *Actor, depth int) {
		if x == nil || x.NPC == nil || depth > 6 {
			return
		}
		for _, id := range x.NPC.Parents {
			if p := w.actorByID(id); p != nil {
				l = append(l, strings.Repeat("  ", depth)+"parent: "+p.Name)
				up(p, depth+1)
			}
		}
	}
	var down func(x *Actor, depth int)
	down = func(x *Actor, depth int) {
		if x == nil || x.NPC == nil || depth > 6 {
			return
		}
		for _, id := range x.NPC.Children {
			if c := w.actorByID(id); c != nil {
				l = append(l, strings.Repeat("  ", depth)+"child: "+c.Name)
				down(c, depth+1)
			}
		}
	}
	up(a, 0)
	down(a, 0)
	if len(l) == 0 {
		l = append(l, "no family on record")
	}
	return l
}

// magicUsers: everyone with a gift, strongest first.
func (w *World) magicUsers() []string {
	var who []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && (a.NPC.Magic.Affinity >= 0 || a.NPC.Magic.Rare != "") {
			who = append(who, a)
		}
	}
	sort.Slice(who, func(i, j int) bool { return who[i].NPC.Magic.Potential > who[j].NPC.Magic.Potential })
	var l []string
	for _, a := range who {
		m := a.NPC.Magic
		aff := "no affinity"
		if m.Affinity >= 0 {
			aff = AffNames[m.Affinity]
		}
		s := fmt.Sprintf("%s: %s, potential %.0f%%, control %.0f%%", a.Name, aff, m.Potential*100, m.Control*100)
		if m.Rare != "" {
			s += ", rare gift: " + m.Rare
		}
		l = append(l, s)
	}
	if p := w.Player; p != nil && p.P != nil && p.P.Gift < 3 {
		l = append([]string{fmt.Sprintf("%s (you): %s, gift %s, mastery %d", p.Name, AffNames[p.P.Aff], giftNames[p.P.Gift], masteryLevel(p.P.Mastery))}, l...)
	}
	return l
}

// SIN overlays: laid over the world while on.
const (
	OverlayNone = iota
	OverlayPeople
	OverlayAnimals
	OverlayOwners
	OverlaySoil
)

var overlayNames = []string{"off", "people", "animals", "owners", "soil"}

// overlayLabels: what the overlay puts where (world positions).
func (w *World) overlayLabels(kind int) []overlayLabel {
	var l []overlayLabel
	p := w.Player
	switch kind {
	case OverlayPeople:
		for _, a := range w.Actors {
			if a.NPC != nil && !a.Removed && a.Map == p.Map {
				what := "idle"
				if a.NPC.Act != nil {
					what = a.NPC.Act.Label
				}
				l = append(l, overlayLabel{a.X, a.Y - 40, firstName(a.Name) + ": " + what, 0xffe0a0})
			}
		}
	case OverlayAnimals:
		for _, a := range w.Actors {
			if a.NPC == nil && a != p && !a.Removed && a.Map == p.Map && (a.Wild != nil || a.Mon != nil || a.Horse != nil || a.Pet != nil) {
				l = append(l, overlayLabel{a.X, a.Y - 24, a.Name, 0xa0e0ff})
			}
		}
	case OverlayOwners:
		for _, b := range w.Buildings {
			if b.Map == p.Map {
				x, y := b.Center()
				o := "nobody's"
				if b.Owner != nil {
					o = b.Owner.Name + "'s"
				}
				l = append(l, overlayLabel{x, y, o, 0xe0c0ff})
			}
		}
	case OverlaySoil:
		for _, o := range p.Map.Objects {
			if o.Kind == OCrop {
				l = append(l, overlayLabel{o.X, o.Y - 10, fmt.Sprintf("%.0f%%", w.soilAt(o)*100), 0xc0ffa0})
			}
		}
	}
	return l
}

type overlayLabel struct {
	X, Y float64
	Text string
	Col  uint32
}

// drawOverlay: the SIN overlay over the view.
func (g *Game) drawOverlay(fb *Img) {
	if g.overlay == OverlayNone || g.W == nil || g.W.Player == nil {
		return
	}
	for _, lb := range g.W.overlayLabels(g.overlay) {
		sx, sy := g.worldToScreen(lb.X, lb.Y)
		if sx < 0 || sy < 0 || sx > ScreenW || sy > ScreenH {
			continue
		}
		fb.TextCentered(sx, sy, lb.Text, 0xff000000|lb.Col, 1)
	}
	fb.Text(8, ScreenH-22, "SIN overlay: "+overlayNames[g.overlay], 0xffffa0a0, 1)
}

func init() {
	reg("Health", "body", "body [name] [what value]", "Everything about someone's body: needs, hygiene, bladder and bowels, wetness, health, illness. Give a need and a value to set it.", true, func(c *sinCtx, a []string) (string, error) {
		who := c.w.Player
		rest := a
		if len(a) == 1 || len(a) == 3 {
			x, err := c.findActor(a[0])
			if err != nil {
				return "", err
			}
			who, rest = x, a[1:]
		}
		if len(rest) == 2 {
			v, err := parseNum(rest[1])
			if err != nil {
				return "", err
			}
			if err := c.w.setBody(who, norm(rest[0]), v); err != nil {
				return "", err
			}
		}
		return who.Name + ": " + strings.Join(c.w.bodyLines(who), "; "), nil
	})
	reg("Items", "recipes", "recipes [filter]", "The crafting catalogue: every recipe, its materials and station, where each material comes from, what it does, and anything wrong with it.", false, func(c *sinCtx, a []string) (string, error) {
		q := strings.ToLower(strings.Join(a, " "))
		var l []string
		issues := 0
		for _, ce := range c.w.catalogue() {
			name := Items[ce.Out].Name
			if q != "" && !strings.Contains(strings.ToLower(name+" "+ce.Station+" "+ce.Inputs), q) && !(q == "issues" && len(ce.Issues) > 0) {
				continue
			}
			s := fmt.Sprintf("%s at the %s from %s; does: %s; sources: %s", name, ce.Station, ce.Inputs, ce.Does, strings.Join(ce.Routes, " | "))
			if len(ce.Issues) > 0 {
				s += "; ISSUES: " + strings.Join(ce.Issues, ", ")
				issues++
			}
			l = append(l, s)
		}
		if len(l) == 0 {
			return "", errors.New("no recipe matches")
		}
		return fmt.Sprintf("%d recipes (%d with issues):\n%s", len(l), issues, strings.Join(l, "\n")), nil
	})
	reg("History", "history search", "history search <words>", "Search the world's actual history: people living and dead, past lives, governments, institutions, wars, buildings, competitions, inventions, discoveries, disasters and changes to the land.", false, func(c *sinCtx, a []string) (string, error) {
		l := c.w.historySearch(strings.Join(a, " "))
		if len(l) == 0 {
			return "", errors.New("nothing found")
		}
		if len(l) > 80 {
			l = append(l[:80], fmt.Sprintf("... and %d more", len(l)-80))
		}
		return strings.Join(l, "\n"), nil
	})
	reg("History", "family", "family <name>", "Someone's family line: forebears and descendants, living or dead.", false, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		x, err := c.findActor(strings.Join(a, " "))
		if err != nil {
			return "", err
		}
		return x.Name + ":\n" + strings.Join(c.w.familyLine(x), "\n"), nil
	})
	reg("Magic", "magic users", "magic users", "The directory of everyone with a gift, strongest first: affinity, potential, control and any rare gift.", false, func(c *sinCtx, a []string) (string, error) {
		l := c.w.magicUsers()
		if len(l) == 0 {
			return "No one in the valley has the gift.", nil
		}
		return strings.Join(l, "\n"), nil
	})
	reg("Simulation", "overlay", "overlay <off|people|animals|owners|soil>", "Lay an administrative overlay over the world: what everyone's doing, the animals, who owns each building, the soil in the fields.", false, func(c *sinCtx, a []string) (string, error) {
		if err := need(a, 1); err != nil {
			return "", err
		}
		for i, n := range overlayNames {
			if norm(a[0]) == n {
				c.g.overlay = i
				return "Overlay: " + n + ".", nil
			}
		}
		return "", fmt.Errorf("unknown overlay \"%s\"", a[0])
	})
}

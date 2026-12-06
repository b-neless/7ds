package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Inventions. People in the valley, you among them, work out things of
// their own: a bake or a dish, a drink, a remedy, a garment, a piece of
// furniture, a tool, a building plan, a weave of magic, a song, a board
// game, and (at the post) a fighting technique (techniques.go). Each is
// built only from what the world already does: a dish is ingredients that
// really feed you, cooked at a real stove by the craft game; a garment is
// a real one recut and dyed with what grows here; a tool is a real head on
// a real haft, weighted differently; a plan is a real building drawn wider
// or roofed otherwise; a weave spends mana and power by the same rules as
// any spell; a song is notes the game really plays; a board game is rules
// the game really plays out. Nothing in it reaches past the medieval: the
// knowledge can grow fine and deep, never into engines or the like.
//
// Every invention keeps its record: who made it, when and where, what it
// takes to make, how it came about, what it was first called, what's been
// changed since, and everyone who's learnt it and how. It spreads the ways
// knowledge does: taught by someone who has it, read from a journal or a
// book in the Archive, picked up by an apprentice or a child at their
// parent's side, carried by traders down the roads and by people who move
// away, and shown at a demonstration in the square. Something enough
// people know becomes part of how a place lives; carried far enough, a
// place makes its own version of it, and its ancestry is kept.

// Learnt: one person who has it, and how they came by it.
type Learnt struct {
	ID  int
	Who string
	Day int
	How string
}

// Authorship: the record every made thing keeps (inventions and the
// fighting techniques alike).
type Authorship struct {
	Name        string
	By          int
	ByName      string
	Day         int
	Place       string   `json:",omitempty"` // where it was worked out
	Needs       string   `json:",omitempty"` // the knowledge it asks of whoever makes it
	History     []string `json:",omitempty"` // how it came about
	Mods        []string `json:",omitempty"` // changes made since
	Learned     []Learnt `json:",omitempty"`
	LearnedMore int      `json:",omitempty"` // learners past the first two hundred, counted
	Known       []int
	Places      []string `json:",omitempty"` // the realm's settlements where it's known
	PlaceDay    []int    `json:",omitempty"` // when it reached each
	Parent      string   `json:",omitempty"` // what it came from
	Region      string   `json:",omitempty"` // the place whose own version this is
	Significant bool     `json:",omitempty"`
	Written     bool     `json:",omitempty"`
	Lost        bool     `json:",omitempty"`
}

// Invention: something someone made.
type Invention struct {
	ID   int
	Kind string
	Authorship
	Done     bool           `json:",omitempty"`
	Progress float64        `json:",omitempty"` // while it's still being worked out
	Slot     ItemID         `json:",omitempty"` // the item it makes
	Made     bool           `json:",omitempty"` // one has been made (its slot is never reused)
	Base     ItemID         `json:",omitempty"` // the existing thing it's built from
	In       map[ItemID]int `json:",omitempty"`
	Station  Station        `json:",omitempty"`
	N        int            `json:",omitempty"`
	Food     float64        `json:",omitempty"`
	Drink    float64        `json:",omitempty"`
	Heal     float64        `json:",omitempty"`
	Price    int            `json:",omitempty"`
	Ill      int            `json:",omitempty"` // a remedy: the illness it's for, +1
	Ease     float64        `json:",omitempty"`
	C1       uint32         `json:",omitempty"`
	C2       uint32         `json:",omitempty"`
	Mod      string         `json:",omitempty"` // a tool's weighting, a weave's shape, a finish
	Plan     string         `json:",omitempty"` // a building plan's base
	Aff      int            `json:",omitempty"` // a weave's affinity, +1
	Dance    string         `json:",omitempty"` // a dance's base step
	Occasion string         `json:",omitempty"` // and what it's for
	Song     *SongDef       `json:",omitempty"`
	Game     *GameRules     `json:",omitempty"`
	Quality  float64        `json:",omitempty"`
}

type invKind struct {
	Key, Name, Noun string
	Skill           string
	Level           float64
	Station         Station
	Where           string // "station", "anywhere", "instrument", "magic", "post"
	Bases           []ItemID
}

var invKinds = []invKind{
	{"bake", "Recipe (a bake)", "a bake", "cooking", 20, StOven, "station", []ItemID{IBread, IPie, IHazelCake, ISalmonPie}},
	{"dish", "Meal (a dish)", "a dish", "cooking", 20, StStove, "station", []ItemID{IStew, IForagerStew, IRabbitStew, IOmelette}},
	{"drink", "Beverage", "a drink", "cooking", 10, StStove, "station", []ItemID{IHerbTea, IAppleJuice}},
	{"remedy", "Medicine", "a remedy", "healing", 20, StStove, "station", []ItemID{IPotion}},
	{"garment", "Clothing design", "a garment", "weaving", 15, StHand, "station", []ItemID{IWoolTunic, IWoolCloak, IHoodItem, ILeatherJerkin, ILeatherCap, IBoots, ITravelCloak}},
	{"furniture", "Furniture design", "a piece of furniture", "woodcraft", 15, StBench, "station", []ItemID{IChairKit, ITableKit, IStoolKit, IShelfKit, IChestKit, IBenchKit, IBookcaseKit, IRugKit}},
	{"tool", "Tool", "a tool", "smithing", 20, StAnvil, "station", []ItemID{IAxe, IPickaxe, IHammer}},
	{"plan", "Building plan", "a building plan", "woodcraft", 25, 0, "anywhere", nil},
	{"weave", "Magical technique", "a weave", "arcana", 20, 0, "magic", nil},
	{"song", "Song", "a song", "music", 5, 0, "instrument", nil},
	{"dance", "Dance", "a dance", "dancing", 50, 0, "anywhere", nil},
	{"game", "Board game", "a board game", "", 0, 0, "anywhere", nil},
	{"technique", "Martial technique", "a technique", "", inventLevel, 0, "post", nil},
}

func invKindOf(k string) *invKind {
	for i := range invKinds {
		if invKinds[i].Key == k {
			return &invKinds[i]
		}
	}
	return nil
}

// the ingredients a cook can work with
var foodStuffs = []ItemID{IFlour, IApple, ICarrot, ICabbage, IFish, IPerch, ISalmon, IEel, IMushroom, IBerries, IRamsons, IHazelnuts,
	IEgg, IMilk, IHoney, ICheese, IRabbitMeat, IVenison, IBoarMeat, IPumpkin, IStrawberry, IBeans, IHerb, ISalt, ISpice, IWater}

// the dyes that grow here, and undyed
var dyes = []struct {
	Name string
	C    uint32
}{{"undyed", 0}, {"woad blue", 0x3a5a8a}, {"madder red", 0x9a3a2a}, {"weld yellow", 0xc8a83a}, {"walnut brown", 0x5a3a24},
	{"oak-gall black", 0x2a2628}, {"lichen purple", 0x6a4a7a}, {"nettle green", 0x4a6a3a}}

var finishes = []struct {
	Name string
	C    uint32
}{{"plain", 0}, {"dark-stained", 0x4a2e1c}, {"limewashed", 0xe8e0d0}, {"painted red", 0x9a3a2a}, {"painted blue", 0x3a5a8a}, {"painted green", 0x4a6a3a}}

var toolMods = []struct{ Key, Name, What string }{
	{"light", "lighter head", "quicker to swing, a little less weight behind it"},
	{"heavy", "heavier head", "more weight behind each blow, slower to swing"},
	{"long", "longer haft", "reaches further, a touch slower"},
	{"balanced", "balanced head", "quick and true (it takes a fine hand: smithing 50)"},
}

var weaveMods = []struct{ Key, Name, What string }{
	{"tight", "a tight weave", "costs less mana, a little less power"},
	{"deep", "a deep weave", "more power, more mana"},
	{"quick", "a quick weave", "ready again sooner, a little less power"},
}

var planMods = []struct{ Key, Name string }{{"same", "as drawn"}, {"wide", "a bay wider"}, {"deep", "a bay deeper"}}

var danceMoves = []struct{ Key, Name, What string }{
	{"quick", "quicker", "the same figures, twice as quick"},
	{"slow", "slower", "slow and grave, every step held"},
	{"line", "in a long line", "everyone in a line, hand to hand"},
	{"pairs", "in pairs", "partners facing, changing at the turn"},
}

var danceOccasions = []struct{ Key, Name string }{{"tavern", "the Kettle of an evening"}, {"festival", "festivals"}, {"wedding", "weddings"}, {"holy", "holy days"}}

func danceMoveWhat(k string) string {
	for _, m := range danceMoves {
		if m.Key == k {
			return m.What
		}
	}
	return ""
}

func occasionName(k string) string {
	for _, o := range danceOccasions {
		if o.Key == k {
			return o.Name
		}
	}
	return k
}

// the words that have no place in this world (names are checked: the
// world stays medieval whatever someone calls a thing)
var outOfTime = []string{"electr", "engine", "motor", "steam", "machine", "robot", "laser", "gun", "rifle", "pistol", "computer",
	"radio", "phone", "battery", "rocket", "plastic", "atomic", "nuclear", "factory", "industrial", "petrol", "diesel", "turbine", "mecha", "cyber", "alien", "space"}

// inventName: a name fit to give something.
func inventName(name string) (string, string) {
	name = strings.TrimSpace(strings.Join(strings.Fields(name), " "))
	if len(name) < 3 {
		return "", "It needs a name."
	}
	if len(name) > 30 {
		return "", "That's a long name for it. Something shorter."
	}
	for _, r := range name {
		if !(r == ' ' || r == '\'' || r == '-' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return "", "Plain letters for a name."
		}
	}
	low := strings.ToLower(name)
	for _, bad := range outOfTime {
		if strings.Contains(low, bad) {
			return "", "That isn't a word anyone here would know."
		}
	}
	return name, ""
}

// ---------------------------------------------------------------------------
// Creations: inventions and fighting techniques, through one record

type creation interface {
	au() *Authorship
	kindKey() string
	canLearn(w *World, a *Actor) bool
	what(w *World) string
}

func (t *Invented) au() *Authorship { return &t.Authorship }
func (t *Invented) kindKey() string { return "technique" }
func (t *Invented) canLearn(w *World, a *Actor) bool {
	return w.styleLevel(a, t.Style) >= 30
}
func (t *Invented) what(w *World) string {
	return fmt.Sprintf("a %s of the %s style: %s", techKindName(t.Kind), styleByKey(t.Style).Name, techKindWhat(t.Kind))
}

func (v *Invention) au() *Authorship { return &v.Authorship }
func (v *Invention) kindKey() string { return v.Kind }

// canLearn: whether someone could take it up.
func (v *Invention) canLearn(w *World, a *Actor) bool {
	if a == nil || a.Removed {
		return false
	}
	if a.P != nil && a.NPC == nil {
		switch v.Kind {
		case "weave":
			return a.P.Aff == Affinity(v.Aff-1) && masteryLevel(a.P.Mastery) >= 1 && a.P.Gift < 3
		case "song", "game", "dance":
			return true
		}
		k := invKindOf(v.Kind)
		return a.P.Skill(k.Skill) >= k.Level*0.5
	}
	n := a.NPC
	if n == nil || n.Dead || a.Kind != KNPC {
		return a == w.Caravan && a != nil
	}
	young := isChild(a) || w.AgeOf(a) < 14
	switch v.Kind {
	case "song", "game", "dance":
		return true
	case "weave":
		return false // no one in the valley but you has the gift for it
	case "tool":
		return n.Role == RoleSmith
	}
	return !young
}

// what: one line on what it is.
func (v *Invention) what(w *World) string {
	switch v.Kind {
	case "bake", "dish", "drink", "remedy":
		s := fmt.Sprintf("%s of %s", v.noun(), ingredientList(v.In))
		if v.Kind == "remedy" && v.Ill > 0 {
			s += ", for " + illDef(v.Ill-1).Name
		}
		return s
	case "garment":
		return fmt.Sprintf("a %s cut, %s", strings.ToLower(itemBaseName(v.Base)), dyeName(v.C1))
	case "furniture":
		return fmt.Sprintf("a %s, %s", strings.ToLower(strings.TrimSuffix(itemBaseName(v.Base), " kit")), finishName(v.C1))
	case "tool":
		return fmt.Sprintf("a %s with a %s: %s", strings.ToLower(itemBaseName(v.Base)), toolModName(v.Mod), toolModWhat(v.Mod))
	case "plan":
		if d := prefabByKey(v.Plan); d != nil {
			return fmt.Sprintf("a %s, %s", strings.ToLower(d.Name), planModName(v.Mod))
		}
	case "weave":
		return fmt.Sprintf("%s of %s magic: %s", weaveModName(v.Mod), AffNames[v.Aff-1], weaveModWhat(v.Mod))
	case "song":
		if v.Song != nil {
			return v.Song.describe()
		}
	case "game":
		if v.Game != nil {
			return v.Game.describe()
		}
	case "dance":
		if b := danceByKey(v.Dance); b != nil {
			return fmt.Sprintf("a dance for %s, after the %s: %s", occasionName(v.Occasion), b.Name, danceMoveWhat(v.Mod))
		}
	}
	return invKindOf(v.Kind).Noun
}

func (v *Invention) noun() string { return invKindOf(v.Kind).Noun }

func itemBaseName(id ItemID) string {
	if itemOK(id) {
		return Items[id].Name
	}
	return "thing"
}

func ingredientList(in map[ItemID]int) string {
	var l []string
	for _, id := range sortedIDs(in) {
		l = append(l, strings.ToLower(itemBaseName(id)))
	}
	if len(l) > 1 {
		return strings.Join(l[:len(l)-1], ", ") + " and " + l[len(l)-1]
	}
	return strings.Join(l, "")
}

func dyeName(c uint32) string {
	for _, d := range dyes {
		if d.C == c {
			return d.Name
		}
	}
	return "dyed"
}
func finishName(c uint32) string {
	for _, d := range finishes {
		if d.C == c {
			return d.Name
		}
	}
	return "finished"
}
func toolModName(k string) string {
	for _, m := range toolMods {
		if m.Key == k {
			return m.Name
		}
	}
	return k
}
func toolModWhat(k string) string {
	for _, m := range toolMods {
		if m.Key == k {
			return m.What
		}
	}
	return ""
}
func weaveModName(k string) string {
	for _, m := range weaveMods {
		if m.Key == k {
			return m.Name
		}
	}
	return k
}
func weaveModWhat(k string) string {
	for _, m := range weaveMods {
		if m.Key == k {
			return m.What
		}
	}
	return ""
}
func planModName(k string) string {
	for _, m := range planMods {
		if m.Key == k {
			return m.Name
		}
	}
	return k
}

// creations: everything made, finished.
func (w *World) creations() []creation {
	var l []creation
	for _, v := range w.Inventions {
		if v.Done {
			l = append(l, v)
		}
	}
	for _, t := range w.Techniques {
		l = append(l, t)
	}
	return l
}

func (w *World) creationNamed(name string) creation {
	for _, c := range w.creations() {
		if strings.EqualFold(c.au().Name, name) {
			return c
		}
	}
	return nil
}

func (w *World) inventionByID(id int) *Invention {
	for _, v := range w.Inventions {
		if v.ID == id {
			return v
		}
	}
	return nil
}

// inventionForItem: the invention an item slot belongs to.
func (w *World) inventionForItem(id ItemID) *Invention {
	if id < InvSlot0 {
		return nil
	}
	for _, v := range w.Inventions {
		if v.Slot == id && v.Done {
			return v
		}
	}
	return nil
}

// baseItem: what an invented item is, at bottom (an invented axe is an
// axe to everything that asks).
func baseItem(id ItemID) ItemID {
	if b, ok := slotBase[id]; ok {
		return b
	}
	return id
}

func hasIt(c creation, a *Actor) bool { return a != nil && hasInt(c.au().Known, a.ID) }

// learnt: someone has it now, and it's written down how.
func (w *World) learnt(au *Authorship, a *Actor, how string) bool {
	if a == nil || hasInt(au.Known, a.ID) || a.Removed || a.NPC != nil && a.NPC.Dead || a.P != nil && a.P.Dead && a.NPC == nil {
		return false // the dead learn nothing
	}
	au.Known = append(au.Known, a.ID)
	// how it spread is written down once a person, and the first two
	// hundred in full; after that, only counted
	seen := false
	for _, l := range au.Learned {
		seen = seen || l.ID == a.ID
	}
	switch {
	case seen:
	case len(au.Learned) < 200:
		au.Learned = append(au.Learned, Learnt{ID: a.ID, Who: a.Name, Day: w.dayIndex(), How: how})
	default:
		au.LearnedMore++
	}
	au.Lost = false
	if a == w.Player {
		w.notePlace(au, w.homeName())
	}
	return true
}

func (w *World) homeName() string {
	if w.Realm != nil {
		if h := w.Realm.Home(); h != nil {
			return h.Name
		}
	}
	return "Thistledown"
}

// notePlace: it's known in a settlement now.
func (w *World) notePlace(au *Authorship, place string) bool {
	if place == "" || hasStr(au.Places, place) {
		return false
	}
	au.Places = append(au.Places, place)
	au.PlaceDay = append(au.PlaceDay, w.dayIndex())
	return true
}

// ---------------------------------------------------------------------------
// The item slots: the things inventions make

var slotBase = map[ItemID]ItemID{}
var slotRecipes = map[ItemID]*Recipe{}

// toolVariants: the tools of people's own that count as the tool they're
// built from wherever a tool is asked for.
var toolVariants = map[ItemID][]ItemID{}
var basePrefabs = -1
var baseDances = -1

func danceKey(v *Invention) string { return fmt.Sprintf("inv:%d", v.ID) }

// registerDance: a dance of someone's own, danced like any other.
func (w *World) registerDance(v *Invention) {
	b := danceByKey(v.Dance)
	if b == nil || danceByKey(danceKey(v)) != nil {
		return
	}
	danceStyles = append(danceStyles, danceStyle{Key: danceKey(v), Name: v.Name, An: b.An, Occasion: v.Occasion, Desc: v.what(w)})
}

// syncDance: the dance's record and who can dance it go together.
func (w *World) syncDance(v *Invention) {
	if v.Kind != "dance" || !v.Done {
		return
	}
	k := danceKey(v)
	for _, id := range v.Known {
		if a := w.actorByID(id); a != nil {
			if d := w.dancesOf(a); d != nil && !knows(d, k) {
				d[k] = 0.3
			}
		}
	}
	for _, a := range w.Actors {
		if a.NPC == nil && a != w.Player || hasIt(v, a) || a.Removed || a.NPC != nil && a.NPC.Dead {
			continue
		}
		if d := w.dancesOf(a); d != nil && knows(d, k) {
			w.learnt(&v.Authorship, a, "dancing it with others")
		}
	}
}

// resetInventionGlobals: a new world starts with no one's inventions.
func resetInventionGlobals() {
	for i := 0; i < InvSlots; i++ {
		Items[InvSlot0+ItemID(i)] = nil
	}
	slotBase = map[ItemID]ItemID{}
	slotRecipes = map[ItemID]*Recipe{}
	toolVariants = map[ItemID][]ItemID{}
	for id := range recipeTool {
		if id >= InvSlot0 {
			delete(recipeTool, id)
		}
	}
	var kits []ItemID
	for _, k := range furnitureKits {
		if k < InvSlot0 {
			kits = append(kits, k)
		}
	}
	furnitureKits = kits
	if basePrefabs < 0 {
		basePrefabs = len(prefabs)
	}
	prefabs = prefabs[:basePrefabs]
	if baseDances < 0 {
		baseDances = len(danceStyles)
	}
	danceStyles = danceStyles[:baseDances]
	for k := range sfx {
		if strings.HasPrefix(k, "song:") {
			delete(sfx, k)
		}
	}
}

// applyInventions: after a load, every invention's things exist again.
func (w *World) applyInventions() {
	resetInventionGlobals()
	for _, v := range w.Inventions {
		if v.Done {
			w.applyInvention(v)
		}
		w.nextInv = max(w.nextInv, v.ID)
	}
}

// freeSlot: an item slot nobody's invention holds (one whose invention is
// lost and was never made can be reused).
func (w *World) freeSlot() ItemID {
	used := map[ItemID]bool{}
	for _, v := range w.Inventions {
		if v.Slot != 0 && (v.Made || !v.Lost || v.Written) {
			used[v.Slot] = true
		}
	}
	for i := 0; i < InvSlots; i++ {
		id := InvSlot0 + ItemID(i)
		if !used[id] {
			for _, v := range w.Inventions {
				if v.Slot == id {
					v.Slot = 0 // a lost, never-made one gives its place up
				}
			}
			return id
		}
	}
	return 0
}

// needsSlot: the kinds that make an item.
func needsSlot(kind string) bool {
	switch kind {
	case "bake", "dish", "drink", "remedy", "garment", "furniture", "tool":
		return true
	}
	return false
}

// applyInvention: what an invention makes becomes real: its item, its
// recipe at the station, its plan in build mode.
func (w *World) applyInvention(v *Invention) {
	switch v.Kind {
	case "plan":
		w.registerPlan(v)
		return
	case "dance":
		w.registerDance(v)
		return
	}
	if !needsSlot(v.Kind) || v.Slot == 0 || !itemOK(v.Base) {
		return
	}
	base := Items[v.Base]
	d := *base
	d.Name = v.Name
	d.Custom = true
	d.Price = max(1, v.Price)
	switch v.Kind {
	case "bake", "dish", "drink", "remedy":
		d.Food, d.Drink, d.Heal, d.Mana = v.Food, v.Drink, v.Heal, 0
		d.Desc = capFirst(v.what(w)) + ", as " + v.ByName + " worked it out."
		if v.Kind == "remedy" {
			d.Desc = capFirst(v.what(w)) + ". Eases an illness, that one most of all."
		}
	case "garment":
		bl := base.Look
		c1, c2 := v.C1, v.C2
		d.Look = func(l *Look) {
			before := *l
			if bl != nil {
				bl(l)
			}
			recolourLook(l, &before, c1, c2)
		}
		d.Desc = capFirst(v.what(w)) + ". Made as " + v.ByName + " designed it."
		if c1 != 0 {
			d.Icon = tintImg(base.Icon, c1, 0.55)
		}
	case "furniture":
		d.Name = v.Name + " kit"
		d.Desc = capFirst(v.what(w)) + ", to " + v.ByName + "'s design. Set it down in a home of your own."
		if v.C1 != 0 {
			d.Icon = tintImg(base.Icon, v.C1, 0.5)
		}
		furnitureKits = append(furnitureKits, v.Slot)
	case "tool":
		if base.Weapon != nil {
			wp := *base.Weapon
			switch v.Mod {
			case "light":
				wp.Speed *= 1.12
				wp.Dmg *= 0.9
			case "heavy":
				wp.Dmg *= 1.15
				wp.Speed *= 0.9
				wp.Knock *= 1.1
			case "long":
				wp.Reach *= 1.15
				wp.Speed *= 0.95
			case "balanced":
				wp.Speed *= 1.06
				wp.Dmg *= 1.04
			}
			d.Weapon = &wp
		}
		d.Desc = capFirst(v.what(w)) + "."
		if !hasItem(toolVariants[v.Base], v.Slot) {
			toolVariants[v.Base] = append(toolVariants[v.Base], v.Slot)
		}
	}
	if d.Icon == nil {
		d.Icon = base.Icon
	}
	Items[v.Slot] = &d
	slotBase[v.Slot] = v.Base
	slotRecipes[v.Slot] = &Recipe{Out: v.Slot, N: max(1, v.N), Station: v.Station, In: v.In, Strikes: 2}
	delete(recipeTool, v.Slot)
	if t, ok := recipeTool[v.Base]; ok && v.Kind == "garment" {
		recipeTool[v.Slot] = t // sewn with a needle like the garment it's cut from
	}
}

// recolourLook: the colours the garment itself sets, dyed.
func recolourLook(l, before *Look, c1, c2 uint32) {
	if c1 == 0 {
		return
	}
	if l.C1 != before.C1 {
		l.C1 = c1
	}
	if l.CapeC != before.CapeC || l.Cape && !before.Cape {
		l.CapeC = c1
	}
	if l.HatC != before.HatC || l.Hat != before.Hat {
		l.HatC = c1
	}
	if l.Boots != before.Boots {
		l.Boots = c1
	}
	if l.Top != before.Top && l.C1 == before.C1 {
		l.C1 = c1
	}
	if c2 != 0 && l.C2 != before.C2 {
		l.C2 = c2
	} else if c2 != 0 && l.Top != before.Top {
		l.C2 = c2
	}
}

// tintImg: an icon washed towards a colour.
func tintImg(src *Img, c uint32, t float64) *Img {
	if src == nil {
		return nil
	}
	m := src.Clone()
	for y := 0; y < m.H; y++ {
		for x := 0; x < m.W; x++ {
			p := m.At(x, y)
			if e.Alpha(p) > 0 && p&0xffffff > 0x101010 {
				m.Set(x, y, e.Mix(p, e.Hex(c)|p&0xff000000, t))
			}
		}
	}
	return m
}

// tintArt: a placed piece's art, finished.
func tintArt(a *Art, c uint32) *Art {
	if a == nil || c == 0 {
		return a
	}
	out := &Art{OX: a.OX, OY: a.OY, Native: a.Native, Plant: a.Plant}
	for _, f := range a.Frames {
		out.Frames = append(out.Frames, tintImg(f, c, 0.45))
	}
	return out
}

// registerPlan: a building plan in build mode.
func (w *World) registerPlan(v *Invention) {
	base := prefabByKey(v.Plan)
	if base == nil || base.Inv != 0 {
		return
	}
	d := *base
	d.Key = fmt.Sprintf("inv:%d", v.ID)
	d.Name = v.Name
	d.Inv = v.ID
	d.Needs = map[ItemID]int{}
	grow := 1.0
	switch v.Mod {
	case "wide":
		d.W++
		grow = 1 + 1/float64(base.W)
	case "deep":
		d.H++
		grow = 1 + 1/float64(base.H)
	}
	for id, n := range base.Needs {
		d.Needs[id] = int(math.Ceil(float64(n) * grow))
	}
	d.Hours = math.Ceil(base.Hours * grow)
	if v.C1 != 0 {
		d.Style.WallC = v.C1
	}
	if v.C2 != 0 {
		d.Style.RoofC = v.C2
	}
	d.Desc = fmt.Sprintf("%s's plan: %s", v.ByName, v.what(w))
	prefabs = append(prefabs, d)
}

// knowsPlan: build mode shows an invented plan to those who know it.
func (w *World) knowsPlan(d *prefabDef) bool {
	if d.Inv == 0 {
		return true
	}
	v := w.inventionByID(d.Inv)
	return v != nil && hasIt(v, w.Player)
}

// mayBuildEntry: build mode lists an invented piece only for someone who
// knows it or has one.
func (w *World) mayBuildEntry(id ItemID) bool {
	if isPrefabEntry(id) {
		return w.knowsPlan(prefabOf(id))
	}
	if v := w.inventionForItem(id); v != nil {
		return hasIt(v, w.Player) || w.Player.Inv.Count(id) > 0
	}
	return true
}

// knowsInventedRecipe: the craft menu shows an invention's recipe to
// those who know it.
func (w *World) knowsInventedRecipe(id ItemID) bool {
	v := w.inventionForItem(id)
	return v != nil && hasIt(v, w.Player)
}

// inventedRecipes: the recipes at a station someone knows.
func (w *World) inventedRecipes(st Station) []Recipe {
	var l []Recipe
	for _, v := range w.Inventions {
		if r := slotRecipes[v.Slot]; r != nil && v.Done && r.Station == st && hasIt(v, w.Player) {
			l = append(l, *r)
		}
	}
	return l
}

// ---------------------------------------------------------------------------
// Working something out

// IdeaSpec: what someone means to make.
type IdeaSpec struct {
	Kind     string
	Name     string
	Base     ItemID
	In       map[ItemID]int
	Ill      int // remedy target, +1
	C1, C2   uint32
	Mod      string
	Plan     string
	Song     *SongDef
	Game     *GameRules
	Station  Station
	Dance    string
	Occasion string
}

// skillFor: how far along someone is in what a kind asks.
func (w *World) skillFor(a *Actor, k *invKind) float64 {
	if a.P == nil {
		return 0
	}
	switch k.Skill {
	case "":
		return 100
	case "arcana":
		return a.P.Arcana
	case "dancing":
		best := 0.0
		for _, l := range w.dancesOf(a) {
			best = math.Max(best, l*100)
		}
		return best
	}
	return a.P.Skill(k.Skill)
}

// mayInvent: "" if someone could work on this kind of thing.
func (w *World) mayInvent(a *Actor, kind string) string {
	k := invKindOf(kind)
	if k == nil {
		return "That isn't something anyone makes."
	}
	if kind == "technique" {
		return w.canInvent(a)
	}
	if a.P != nil && w.skillFor(a, k) < k.Level {
		return fmt.Sprintf("You'd need more %s to work out %s of your own (%.0f; you have %.0f).", k.Skill, k.Noun, k.Level, w.skillFor(a, k))
	}
	switch k.Where {
	case "magic":
		if a.P == nil || a.P.Gift >= 3 || masteryLevel(a.P.Mastery) < 2 {
			return "A weave of your own needs your gift well in hand (mastery 2)."
		}
	case "instrument":
		if a.Inv.Count(ILute) == 0 && a.Inv.Count(IFlute) == 0 {
			return "You'd want a lute or a flute to find a tune on."
		}
	}
	return ""
}

// validate: the spec built only from what's real.
func (w *World) validateSpec(a *Actor, s *IdeaSpec) string {
	k := invKindOf(s.Kind)
	if k == nil || s.Kind == "technique" {
		return "That isn't something to work out here."
	}
	name, why := inventName(s.Name)
	if why != "" {
		return why
	}
	s.Name = name
	if w.creationNamed(name) != nil || w.ideaNamed(name) != nil {
		return "There's already something called that."
	}
	if len(k.Bases) > 0 {
		ok := false
		for _, b := range k.Bases {
			ok = ok || b == s.Base
		}
		if !ok {
			return "Start from something that's made here already."
		}
	}
	switch s.Kind {
	case "bake", "dish", "drink", "remedy":
		n := 0
		for id, c := range s.In {
			if !hasItem(foodStuffs, id) || c < 1 || c > 3 {
				return "That's not something to cook with."
			}
			n++
		}
		if n < 2 || n > 4 {
			return "Two to four things to it."
		}
		switch s.Kind {
		case "bake":
			if s.In[IFlour] == 0 {
				return "A bake needs flour."
			}
		case "drink":
			if s.In[IWater] == 0 && s.In[IMilk] == 0 {
				return "A drink needs water or milk to it."
			}
		case "remedy":
			if s.In[IHerb] == 0 {
				return "A remedy needs silverleaf at the heart of it."
			}
			if s.Ill < 0 || s.Ill > len(illnessDefs) {
				return "That isn't an illness."
			}
		}
		s.Station = k.Station
	case "garment":
		if !validColour(s.C1, true) || !validColour(s.C2, true) {
			return "Dye it with what grows here."
		}
		if r := recipeFor(s.Base); r != nil {
			s.Station = r.Station
		}
	case "furniture":
		if !validFinish(s.C1) {
			return "Finish it with what's to hand."
		}
		s.Station = StBench
	case "tool":
		if !validMod(toolMods, s.Mod) {
			return "A head and a haft: lighter, heavier, longer or balanced."
		}
		if s.Mod == "balanced" && a.P != nil && a.P.Skill("smithing") < 50 {
			return "Balancing a head truly takes a finer hand (smithing 50)."
		}
		s.Station = StAnvil
	case "plan":
		d := prefabByKey(s.Plan)
		if d == nil || d.Inv != 0 || d.Stall {
			return "Draw it from one of the plans builders use."
		}
		if s.Mod != "same" && s.Mod != "wide" && s.Mod != "deep" {
			return "As drawn, a bay wider or a bay deeper."
		}
		if !validColour(s.C1, true) || !validColour(s.C2, true) {
			return "Colour it with limewash, ochre or what grows here."
		}
	case "weave":
		if !validMod(weaveMods, s.Mod) {
			return "A weave is tighter, deeper or quicker."
		}
	case "song":
		if s.Song != nil && len(s.Song.Notes) != s.Song.Len {
			s.Song.compose(s.Name)
		}
		if s.Song == nil || !s.Song.valid() {
			return "That isn't a tune yet."
		}
	case "game":
		if s.Game == nil || !s.Game.valid() {
			return "Those rules wouldn't make a game."
		}
	case "dance":
		b := danceByKey(s.Dance)
		if b == nil || strings.HasPrefix(b.Key, "inv:") && w.creationNamed(b.Name) == nil {
			return "Start from a dance that's danced here."
		}
		if a.P != nil && !knows(w.dancesOf(a), s.Dance) {
			return "You'd have to know the " + b.Name + " yourself first."
		}
		if !validMod(danceMoves, s.Mod) || occasionName(s.Occasion) == s.Occasion {
			return "Quicker, slower, in a line or in pairs; for the Kettle, festivals, weddings or holy days."
		}
	}
	return ""
}

func hasItem(l []ItemID, id ItemID) bool {
	for _, x := range l {
		if x == id {
			return true
		}
	}
	return false
}

func validColour(c uint32, allowNone bool) bool {
	for _, d := range dyes {
		if d.C == c && (c != 0 || allowNone) {
			return true
		}
	}
	return c == 0xe8e0d0 // limewash, for walls
}
func validFinish(c uint32) bool {
	for _, d := range finishes {
		if d.C == c {
			return true
		}
	}
	return false
}
func validMod(l []struct{ Key, Name, What string }, k string) bool {
	for _, m := range l {
		if m.Key == k {
			return true
		}
	}
	return false
}

// atStation: the station someone's working at (for the campfire).
func (w *World) atStation(a *Actor) Station {
	for _, o := range a.Map.Objects {
		if dist(o.X, o.Y, a.X, a.Y) < 2*TS {
			if st, ok := stationOf(o.Kind); ok {
				return st
			}
			if o.Kind == OCampfire || o.Kind == OFireRing {
				return StCampfire
			}
		}
	}
	return -1
}

func (w *World) ideaNamed(name string) *Invention {
	for _, v := range w.Inventions {
		if !v.Done && strings.EqualFold(v.Name, name) {
			return v
		}
	}
	return nil
}

// StartIdea: something new, to be worked at.
func (w *World) StartIdea(a *Actor, s IdeaSpec) (*Invention, string) {
	if why := w.mayInvent(a, s.Kind); why != "" {
		return nil, why
	}
	if why := w.validateSpec(a, &s); why != "" {
		return nil, why
	}
	k := invKindOf(s.Kind)
	w.nextInv++
	v := &Invention{ID: w.nextInv, Kind: s.Kind, Base: s.Base, In: s.In, Station: s.Station, Ill: s.Ill, C1: s.C1, C2: s.C2,
		Mod: s.Mod, Plan: s.Plan, Song: s.Song, Game: s.Game, Dance: s.Dance, Occasion: s.Occasion}
	v.Name, v.By, v.ByName, v.Day = s.Name, a.ID, a.Name, w.dayIndex()
	v.Place = w.placeOf(a)
	if k.Skill != "" {
		v.Needs = fmt.Sprintf("%s %.0f", k.Skill, k.Level*0.5)
	}
	if a.P != nil {
		v.Quality = math.Max(0, math.Min(1, (w.skillFor(a, k)-k.Level)/60))
		if k.Skill == "" {
			v.Quality = math.Min(1, 0.4+a.P.Skill("games")/100)
		}
		if v.Kind == "weave" {
			v.Aff = int(a.P.Aff) + 1
		}
	}
	w.figure(v)
	v.History = append(v.History, fmt.Sprintf("%s: %s first had the idea, at %s.", dateOfDay(w.dayIndex()), firstName(a.Name), v.Place))
	w.Inventions = append(w.Inventions, v)
	return v, ""
}

func (w *World) placeOf(a *Actor) string {
	if b := w.BuildingAt(a.Map, a.X, a.Y); b != nil {
		return b.Name
	}
	if a.Map != w.Over {
		return a.Map.Name
	}
	return w.placeName(a.X, a.Y)
}

// figure: what it comes to, from what went into it.
func (w *World) figure(v *Invention) {
	q := 0.85 + 0.3*v.Quality
	switch v.Kind {
	case "bake", "dish", "drink", "remedy":
		food, heal, drink, price, herbs := 0.0, 0.0, 0.0, 0, 0
		for id, n := range v.In {
			it := Items[id]
			food += it.Food * float64(n)
			heal += it.Heal * float64(n)
			drink += it.Drink * float64(n)
			price += it.Price * n
			if id == IHerb || id == IRamsons {
				herbs += n
			}
		}
		if v.In[IWater] > 0 {
			drink += 25
		}
		switch v.Kind {
		case "bake":
			v.Food = clampf((food*1.2+15)*q, 20, 72)
			v.Heal = clampf(heal*0.6*q, 0, 20)
			v.N = 2
		case "dish":
			v.Food = clampf((food*1.3+8)*q, 15, 80)
			v.Heal = clampf((heal*0.8+food*0.1)*q, 0, 30)
			v.Drink = clampf(drink*0.4+8, 0, 25)
			v.N = 2
		case "drink":
			v.Drink = clampf((30+drink*0.4)*q, 30, 60)
			v.Food = clampf(food*0.4, 0, 15)
			v.Heal = clampf(heal*0.5, 0, 15)
			v.N = 2
		case "remedy":
			v.Heal = clampf((heal*1.5+10)*q, 15, 50)
			v.Food = 0
			v.Ease = clampf((0.2+0.08*float64(herbs))*q, 0.2, 0.45)
			v.N = 1
		}
		v.Price = price + 2 + int(v.Quality*4)
	case "garment", "furniture", "tool":
		if itemOK(v.Base) {
			v.Price = Items[v.Base].Price + 4 + int(v.Quality*6)
		}
		v.In = map[ItemID]int{}
		if r := recipeFor(v.Base); r != nil {
			for id, n := range r.In {
				v.In[id] = n
			}
			v.N = r.N
		} else {
			v.In[IWood] = 2
			v.N = 1
		}
		switch {
		case v.Kind == "garment" && (v.C1 != 0 || v.C2 != 0):
			v.In[IFlowers]++ // the dyestuff
		case v.Kind == "furniture" && v.C1 != 0:
			v.In[IWood]++
		case v.Kind == "tool" && v.Mod == "heavy":
			v.In[IIronIngot]++
		}
	}
}

func clampf(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

// trialNotes: what a session at it is like.
var trialNotes = map[string][]string{
	"bake":      {"came out heavy; more rising next time", "too dry at the edges", "the crust burnt before the middle set", "nearly there: it wants a slower oven"},
	"dish":      {"too thin; it wants longer on the fire", "too salty", "the flavours fought each other", "nearly there: a little more of the herb"},
	"drink":     {"too bitter", "too sweet by half", "thin; it wants steeping longer", "nearly there"},
	"remedy":    {"too strong to keep down", "weak; more of the leaf", "it soured overnight", "nearly there: steep it, don't boil it"},
	"garment":   {"the cut pulled at the shoulder", "the dye came out patchy", "the seams wouldn't lie flat", "nearly there"},
	"furniture": {"it rocked on the floor", "a joint split", "the finish ran", "nearly there: true it up"},
	"tool":      {"the head sat badly on the haft", "it rang wrong on the anvil; quench it again", "too much weight forward", "nearly there"},
	"plan":      {"the rafters didn't meet on paper", "the door came out where the hearth was", "too dear in timber", "nearly there"},
	"weave":     {"the threads slipped", "it held, but cost too much", "it came apart at the end", "nearly there"},
	"song":      {"the tune went nowhere", "the turn in the middle was wrong", "too like an old song", "nearly there: the ending wants to come home"},
	"game":      {"one side always won", "it went on for ever", "too much luck in it", "nearly there"},
	"dance":     {"feet everywhere at the turn", "it didn't fit the tune", "too hard to follow", "nearly there"},
}

// WorkOn: a session at it (two hours). It's done when it's done.
func (w *World) WorkOn(a *Actor, v *Invention) string {
	if v.Done {
		return "It's finished."
	}
	k := invKindOf(v.Kind)
	if why := w.mayInvent(a, v.Kind); why != "" {
		return why
	}
	if k.Where == "station" && v.Station != StHand && w.atStation(a) != v.Station {
		return fmt.Sprintf("You'd need to be at a %s to work on it.", StationNames[v.Station])
	}
	for id, n := range v.In {
		if a.Inv.Count(id) < n {
			return fmt.Sprintf("You'd need %s to hand to try it (%s).", ingredientList(v.In), itemBaseName(id))
		}
	}
	v.Progress += 0.3 + 0.4*v.Quality + 0.1*hash01(fmt.Sprintf("trial:%d:%d", v.ID, len(v.History)))
	if a.P != nil && k.Skill != "" && k.Skill != "arcana" {
		a.P.GrowSkill(k.Skill, 0.6)
	}
	if v.Progress < 1 {
		notes := trialNotes[v.Kind]
		note := notes[min(len(notes)-1, int(v.Progress*float64(len(notes))))]
		v.History = append(v.History, fmt.Sprintf("%s: tried it; %s.", dateOfDay(w.dayIndex()), note))
		return capFirst(note) + ". Another go and you'll have it."
	}
	// done: the first of them made
	for id, n := range v.In {
		a.Inv.Take(id, n)
	}
	w.complete(v, a)
	if v.Slot != 0 {
		a.Inv.Add(v.Slot, max(1, v.N))
		v.Made = true
	}
	return fmt.Sprintf("You've got it: %s. %s", v.Name, capFirst(v.what(w))+".")
}

// complete: it exists, and the world knows of it.
func (w *World) complete(v *Invention, a *Actor) {
	v.Done = true
	v.History = append(v.History, fmt.Sprintf("%s: finished, and named %s.", dateOfDay(w.dayIndex()), v.Name))
	if needsSlot(v.Kind) {
		v.Slot = w.freeSlot()
	}
	w.applyInvention(v)
	v.Known = nil
	w.learnt(&v.Authorship, a, "made it")
	w.syncDance(v)
	w.notePlace(&v.Authorship, w.homeName())
	w.ChronicleKind(HDiscovery, 2, fmt.Sprintf("%s worked out %s: %s.", a.Name, v.Name, v.what(w)), a.ID)
	if a == w.Player {
		w.AddFame(1)
	}
}

// Refine: a later change to something you made (recorded).
func (w *World) Refine(a *Actor, v *Invention, what string) string {
	if v.By != a.ID || !v.Done {
		return "It isn't yours to change."
	}
	k := invKindOf(v.Kind)
	before := v.what(w)
	switch what {
	case "quality":
		q := math.Max(0, math.Min(1, (w.skillFor(a, k)-k.Level)/60))
		if q <= v.Quality+0.05 {
			return "You can't better it yet. More practice first."
		}
		v.Quality = q
		w.figure(v)
	default:
		return ""
	}
	w.applyInvention(v)
	v.Mods = append(v.Mods, fmt.Sprintf("%s: %s bettered it (it was %s).", dateOfDay(w.dayIndex()), firstName(a.Name), before))
	return "You go over it again and it comes out better: " + v.what(w) + "."
}

// ---------------------------------------------------------------------------
// Sharing it

// TeachCreation: showing someone how.
func (w *World) TeachCreation(from, to *Actor, c creation) string {
	au := c.au()
	switch {
	case !hasIt(c, from):
		return "You don't know it yourself."
	case hasIt(c, to):
		return firstName(to.Name) + " knows it already."
	case !c.canLearn(w, to):
		return firstName(to.Name) + " hasn't the grounding to take it up."
	case to.NPC != nil && to.NPC.R(from.ID).Aff < 15:
		return firstName(to.Name) + " isn't interested in learning from you."
	}
	w.learnt(au, to, "taught by "+from.Name)
	if v, ok := c.(*Invention); ok {
		w.syncDance(v)
	}
	if to.NPC != nil {
		to.NPC.Remember(w, MemHelped, from.ID, 0.4, "taught me "+au.Name)
		to.NPC.R(from.ID).Respect = math.Min(100, to.NPC.R(from.ID).Respect+6)
	}
	w.checkSignificant(c)
	return fmt.Sprintf("You show %s %s until they have it.", firstName(to.Name), au.Name)
}

// LearnCreation: asking someone who knows it to show you.
func (w *World) LearnCreation(from, to *Actor, c creation) string {
	au := c.au()
	switch {
	case !hasIt(c, from):
		return "\"I don't know that one.\""
	case hasIt(c, to):
		return "\"You know it already!\""
	case !c.canLearn(w, to):
		return "\"You'd need a bit more grounding first. Come back when you have it.\""
	case from.NPC != nil && from.NPC.R(to.ID).Aff < 20:
		return "\"I don't know you well enough to give that away.\""
	}
	w.learnt(au, to, "taught by "+from.Name)
	if v, ok := c.(*Invention); ok {
		w.syncDance(v)
	}
	w.checkSignificant(c)
	return fmt.Sprintf("%s shows you %s, slowly, twice over. You have it.", firstName(from.Name), au.Name)
}

// WriteCreation: down in your journal, for whoever reads it after.
func (w *World) WriteCreation(a *Actor, c creation) string {
	if t, ok := c.(*Invented); ok {
		return w.WriteTechnique(a, t)
	}
	v := c.(*Invention)
	if w.ownJournal(a) == nil {
		return "You've no journal to write it in."
	}
	text := fmt.Sprintf("%s, %s: %s.", v.Name, v.noun(), v.what(w))
	if len(v.In) > 0 {
		text += " Take " + ingredientCounts(v.In) + "."
	}
	if v.Song != nil {
		text += " The notes: " + v.Song.notation() + "."
	}
	if v.Game != nil {
		text += " The rules: " + v.Game.describe() + "."
	}
	if msg := w.WriteEntry(a, text); strings.HasPrefix(msg, "You've nothing") {
		return msg
	}
	v.Written = true
	return "You write it down, all of it. Whoever has this journal after you will have it too."
}

func ingredientCounts(in map[ItemID]int) string {
	var l []string
	for _, id := range sortedIDs(in) {
		l = append(l, fmt.Sprintf("%d %s", in[id], strings.ToLower(itemBaseName(id))))
	}
	return strings.Join(l, ", ")
}

// learnFromJournal: reading written inventions.
func (w *World) learnFromJournal(a *Actor, j *Journal) []string {
	var got []string
	for _, v := range w.Inventions {
		if !v.Done || !v.Written || hasIt(v, a) || !v.canLearn(w, a) {
			continue
		}
		for _, en := range j.Entries {
			if strings.HasPrefix(en.Text, v.Name+", ") {
				w.learnt(&v.Authorship, a, "from "+j.Author+"'s journal")
				got = append(got, v.Name)
				break
			}
		}
	}
	return got
}

// Demonstrate: showing it to whoever's about.
func (w *World) Demonstrate(a *Actor, c creation) string {
	au := c.au()
	if !hasIt(c, a) {
		return "You'd have to know it first."
	}
	if v, ok := c.(*Invention); ok && v.Slot != 0 {
		if a.Inv.Count(v.Slot) == 0 {
			return fmt.Sprintf("You'd want one to show them: make %s first.", v.Name)
		}
		if v.Kind == "bake" || v.Kind == "dish" || v.Kind == "drink" {
			a.Inv.Take(v.Slot, 1) // passed round to taste
		}
	}
	var learnt, watched []string
	for _, o := range w.Actors {
		if o.NPC == nil || o == a || o.Map != a.Map || dist(o.X, o.Y, a.X, a.Y) > 6*TS || !o.Alive() || o.Sleeping {
			continue
		}
		watched = append(watched, firstName(o.Name))
		if !hasIt(c, o) && c.canLearn(w, o) && o.NPC.R(a.ID).Aff > -20 {
			w.learnt(au, o, "at "+a.Name+"'s demonstration")
			learnt = append(learnt, firstName(o.Name))
		}
		o.NPC.R(a.ID).Respect = math.Min(100, o.NPC.R(a.ID).Respect+2)
	}
	if len(watched) < 2 {
		return "There's hardly anyone here to show. The square on a market morning, or the Kettle of an evening."
	}
	if v, ok := c.(*Invention); ok {
		w.syncDance(v)
	}
	w.checkSignificant(c)
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s showed %s to the village at %s.", a.Name, au.Name, w.placeOf(a)), a.ID)
	if len(learnt) == 0 {
		return fmt.Sprintf("You show them %s. %s watch, and nod, but none of them takes it up.", au.Name, listNames(watched))
	}
	return fmt.Sprintf("You show them %s. %s %s it now.", au.Name, listNames(learnt), map[bool]string{true: "has", false: "have"}[len(learnt) == 1])
}

func listNames(l []string) string {
	if len(l) > 1 {
		return strings.Join(l[:len(l)-1], ", ") + " and " + l[len(l)-1]
	}
	return strings.Join(l, "")
}

// checkSignificant: enough people have it that it's part of the place.
func (w *World) checkSignificant(c creation) {
	au := c.au()
	if au.Significant {
		return
	}
	if len(au.Known) >= 8 || len(au.Places) >= 3 {
		au.Significant = true
		text := fmt.Sprintf("%s has become part of how folk live: %s.", au.Name, c.what(w))
		w.ChronicleKind(HDiscovery, 2, text, au.By)
		w.PostNotice(fmt.Sprintf("Day %d: %s", w.Day(), text))
	}
}

// ---------------------------------------------------------------------------
// The days: knowledge spreads, places make it their own, people invent

func (w *World) inventionsDay() {
	today := w.dayIndex()
	// the dead take it with them; lost if no one anywhere has it
	for _, v := range w.Inventions {
		if !v.Done {
			continue
		}
		var keep []int
		for _, id := range v.Known {
			if a := w.actorByID(id); a != nil && (a.P != nil && !a.P.Dead || a.NPC != nil && !a.NPC.Dead) {
				keep = append(keep, id)
			}
		}
		v.Known = keep
		far := false
		for _, pl := range v.Places {
			far = far || pl != w.homeName()
		}
		if len(keep) == 0 && !far && !v.Lost {
			v.Lost = true
			if v.Written {
				w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s is known to no one living now, but it's written down.", v.Name))
			} else {
				w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s died with the last who knew it.", v.Name))
			}
		}
	}
	// at a parent's side, as an apprentice, beside a workmate
	for _, c := range w.creations() {
		if c.kindKey() == "technique" {
			continue // the masters see to their own (techniques.go)
		}
		au := c.au()
		for _, id := range append([]int(nil), au.Known...) {
			kn := w.actorByID(id)
			if kn == nil || kn.NPC == nil || kn.Removed {
				continue
			}
			for _, x := range w.Actors {
				if x.NPC == nil || x == kn || x.NPC.Dead || x.Removed || hasIt(c, x) || !c.canLearn(w, x) {
					continue
				}
				r := x.NPC.Rel[kn.ID]
				how := ""
				switch {
				case r != nil && (r.Kin == "parent" || r.Kin == "spouse" || r.Kin == "sibling" || r.Kin == "grandparent") && r.Aff > 20:
					how = "at " + kn.Name + "'s side"
				case r != nil && (r.Kin == "mentor" || r.Kin == "master"):
					how = "as " + kn.Name + "'s apprentice"
				case x.NPC.Work != nil && x.NPC.Work == kn.NPC.Work:
					how = "working beside " + kn.Name
				}
				if how != "" && hash01(fmt.Sprintf("share:%s:%d:%d", au.Name, x.ID, today)) < 0.04 {
					w.learnt(au, x, how)
				}
			}
		}
	}
	// books in the Archive: the scholars read them
	for _, v := range w.Inventions {
		if !v.Done || !v.Written || !w.writtenInArchive(v) {
			continue
		}
		for _, x := range w.Actors {
			if x.NPC != nil && x.NPC.Role == RoleScholar && !x.NPC.Dead && !hasIt(v, x) && v.canLearn(w, x) && hash01(fmt.Sprintf("read:%d:%d:%d", v.ID, x.ID, today)) < 0.1 {
				w.learnt(&v.Authorship, x, "from a book in the Archive")
			}
		}
	}
	for _, v := range w.Inventions {
		w.syncDance(v)
	}
	w.npcInventing()
	w.demonstrationsDay()
	if w.WeekDay() == 0 {
		w.tradeSpread()
		w.regionalVariants()
	}
	w.caravanBrings()
	for _, c := range w.creations() {
		w.checkSignificant(c)
	}
	if today%DaysPerYear == 0 {
		w.forgetInventions()
	}
}

// forgetInventions: something no one has known for fifty years, never
// written down, never made and never carried beyond the valley, nor
// branched into anything, is gone from every record.
func (w *World) forgetInventions() {
	home := w.homeName()
	var keep []*Invention
	for _, v := range w.Inventions {
		far := false
		for _, pl := range v.Places {
			far = far || pl != home
		}
		kids := false
		for _, o := range w.Inventions {
			kids = kids || o.Parent == v.Name
		}
		if v.Done && v.Lost && !v.Written && !v.Made && !far && !kids && w.dayIndex()-v.Day > 50*DaysPerYear {
			continue
		}
		keep = append(keep, v)
	}
	w.Inventions = keep
}

// writtenInArchive: an author's journal that's gone to the Archive.
func (w *World) writtenInArchive(v *Invention) bool {
	for _, j := range w.Journals {
		if j.Holder == -1 && j.AuthorID == v.By {
			for _, en := range j.Entries {
				if strings.HasPrefix(en.Text, v.Name+", ") {
					return true
				}
			}
		}
	}
	return false
}

// tradeSpread: down the roads and over the water with the traders. The
// valley's own goes out once a few folk here have it.
func (w *World) tradeSpread() {
	if w.Realm == nil {
		return
	}
	home := w.homeName()
	adj := map[string][]string{}
	for _, s := range w.services() {
		adj[s.From] = append(adj[s.From], s.To)
		adj[s.To] = append(adj[s.To], s.From)
	}
	for _, c := range w.creations() {
		au := c.au()
		if c.kindKey() == "weave" {
			continue // a weave goes nowhere without the gift
		}
		for _, from := range append([]string(nil), au.Places...) {
			if from == home && len(au.Known) < 3 && !au.Significant {
				continue
			}
			for _, to := range adj[from] {
				if hasStr(au.Places, to) {
					continue
				}
				chance := 0.04
				if au.Significant {
					chance *= 2
				}
				if hash01(fmt.Sprintf("trade:%s:%s:%d", au.Name, to, w.dayIndex())) < chance {
					w.notePlace(au, to)
					// every step of the way is kept on the thing itself (its
					// places); the chronicle keeps only what folk would
					// remark on: the significant, its coming to the valley,
					// and its reach growing to five, ten, twenty places
					if n := len(au.Places); au.Significant || to == home || n == 5 || n == 10 || n == 20 {
						w.ChronicleKind(HGeneral, 1, fmt.Sprintf("Traders carried %s from %s to %s; it's known in %d places now.", au.Name, from, to, n))
					}
				}
			}
		}
	}
}

// carryAway: someone moving on takes what they know with them.
func (w *World) carryAway(a *Actor, place string) {
	if w.Realm == nil || w.Realm.S(place) == nil {
		return
	}
	for _, c := range w.creations() {
		if hasIt(c, a) && w.notePlace(c.au(), place) {
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s took %s with them to %s.", a.Name, c.au().Name, place))
		}
	}
}

// regionalVariants: a season after something reaches a place, the place
// may make its own of it.
func (w *World) regionalVariants() {
	if w.Realm == nil || len(w.Inventions)+len(w.Techniques) > 300 {
		return
	}
	home := w.homeName()
	today := w.dayIndex()
	all := w.creations()
	have := map[string]int{}
	for _, c := range all {
		if c.au().Parent != "" {
			have[c.au().Parent+"|"+c.au().Region]++
			have[c.au().Parent]++
		}
	}
	for _, c := range all {
		au := c.au()
		if au.Parent != "" && w.creationNamed(au.Parent) != nil && w.creationNamed(au.Parent).au().Parent != "" {
			continue // versions of versions, once removed at most
		}
		for i, pl := range au.Places {
			if pl == home || i >= len(au.PlaceDay) || today-au.PlaceDay[i] < DaysPerSeason || have[au.Name] >= 3 {
				continue
			}
			s := w.Realm.S(pl)
			if s == nil || s.Kind == "hamlet" || s.Kingdom == au.Region || have[au.Name+"|"+s.Kingdom] > 0 {
				continue // a kingdom makes one version of a thing, in a town of any size
			}
			if hash01(fmt.Sprintf("variant:%s:%s:%d", au.Name, pl, today)) > 0.01 {
				continue
			}
			if w.makeVariant(c, pl) != nil {
				have[au.Name+"|"+s.Kingdom]++
				have[au.Name]++
			}
		}
	}
}

func (w *World) variantOf(parent, place string) creation {
	for _, c := range w.creations() {
		if c.au().Parent == parent && (c.au().Place == place || c.au().Region == place) {
			return c
		}
	}
	return nil
}

func (w *World) realmS(name string) *Settlement {
	if w.Realm == nil {
		return nil
	}
	return w.Realm.S(name)
}

// makeVariant: the place's own version, with its ancestry.
func (w *World) makeVariant(c creation, place string) creation {
	au := c.au()
	// a tradition branches, but not without end (regionalVariants keeps it
	// to a version a kingdom, three of a thing, and versions of versions at
	// most once removed)
	if len(w.Inventions)+len(w.Techniques) > 300 {
		return nil
	}
	name := place + " " + au.Name
	if len(name) > 30 || w.creationNamed(name) != nil {
		name = au.Name + " of " + place
	}
	if w.creationNamed(name) != nil {
		return nil
	}
	h := func(k string) float64 { return hash01(fmt.Sprintf("var:%s:%s:%s", au.Name, place, k)) }
	var out creation
	switch t := c.(type) {
	case *Invented:
		nt := &Invented{Style: t.Style, Kind: t.Kind, Mag: math.Max(0.03, t.Mag+(h("m")-0.5)*0.04)}
		out = nt
		w.Techniques = append(w.Techniques, nt)
	case *Invention:
		nv := *t
		nv.Authorship = Authorship{}
		w.nextInv++
		nv.ID, nv.Slot, nv.Made = w.nextInv, 0, false
		nv.In = map[ItemID]int{}
		for id, n := range t.In {
			nv.In[id] = n
		}
		switch t.Kind {
		case "bake", "dish", "drink", "remedy":
			// one thing swapped for what the place has
			pool := []ItemID{IFish, ISalmon, IEel, IMushroom, IBerries, IHoney, ICheese, IBeans, IPumpkin, ISpice, IHazelnuts, IApple}
			ids := sortedIDs(t.In)
			drop := ids[int(h("o")*float64(len(ids)))%len(ids)]
			if drop != IFlour && drop != IHerb && drop != IWater && drop != IMilk {
				n := nv.In[drop]
				delete(nv.In, drop)
				in := pool[int(h("i")*float64(len(pool)))%len(pool)]
				nv.In[in] += n
			}
		case "garment", "furniture":
			l := dyes
			if t.Kind == "furniture" {
				l = nil
				for _, f := range finishes {
					l = append(l, struct {
						Name string
						C    uint32
					}{f.Name, f.C})
				}
			}
			nv.C1 = l[int(h("c")*float64(len(l)))%len(l)].C
		case "tool":
			nv.Mod = toolMods[int(h("t")*3)%3].Key
		case "plan":
			nv.C2 = dyes[1+int(h("r")*float64(len(dyes)-1))%(len(dyes)-1)].C
		case "song":
			s := *t.Song
			s.Mode = (s.Mode + 1 + int(h("s")*3)) % 4
			s.Tempo = int(h("p")*3) % 3
			s.compose(name)
			nv.Song = &s
		case "dance":
			nv.Mod = danceMoves[int(h("d")*4)%4].Key
			if nv.Mod == t.Mod {
				nv.Mod = danceMoves[(int(h("d")*4)+1)%4].Key
			}
		case "game":
			g := *t.Game
			switch int(h("g") * 3) {
			case 0:
				g.Capture = !g.Capture
			case 1:
				g.Track = []int{12, 20, 30}[int(h("k")*3)%3]
			default:
				g.Again = !g.Again
			}
			if !g.valid() {
				g = *t.Game
				g.Exact = !g.Exact
			}
			nv.Game = &g
		}
		w.figure(&nv)
		out = &nv
		w.Inventions = append(w.Inventions, &nv)
	}
	if out == nil {
		return nil
	}
	na := out.au()
	na.Name, na.ByName, na.Day = name, "the folk of "+place, w.dayIndex()
	na.Place, na.Region, na.Parent = place, place, au.Name
	if s := w.realmS(place); s != nil {
		na.Region = s.Kingdom // the kingdom's own way of it, as first made in this town
	}
	na.Needs = au.Needs
	na.History = []string{fmt.Sprintf("%s: arose in %s, from %s as it came to them.", dateOfDay(w.dayIndex()), place, au.Name)}
	w.notePlace(na, place)
	w.ChronicleKind(HGeneral, 1, fmt.Sprintf("In %s they've made %s their own: %s.", place, au.Name, name))
	return out
}

// lineage: where something came from, back to the first.
func (w *World) lineage(c creation) []string {
	var l []string
	seen := map[string]bool{}
	for p := c.au().Parent; p != "" && !seen[p]; {
		seen[p] = true
		pc := w.creationNamed(p)
		if pc == nil {
			l = append(l, p)
			break
		}
		pa := pc.au()
		l = append(l, fmt.Sprintf("%s (%s, %s)", pa.Name, pa.ByName, dateOfDay(pa.Day)))
		p = pa.Parent
	}
	return l
}

// caravanBrings: what's known in Kingsbridge and beyond comes up the road
// with the caravan, and the caravan master will teach it.
func (w *World) caravanBrings() {
	cv := w.Caravan
	if cv == nil || cv.Removed {
		return
	}
	home := w.homeName()
	for _, c := range w.creations() {
		au := c.au()
		if hasIt(c, cv) || c.kindKey() == "technique" || c.kindKey() == "weave" {
			continue
		}
		far := ""
		for _, pl := range au.Places {
			if pl != home {
				far = pl
				break
			}
		}
		valley := 0
		for _, id := range au.Known {
			if a := w.actorByID(id); a != nil && a != cv {
				valley++
			}
		}
		if far != "" && valley == 0 && hasStr(au.Places, home) {
			w.learnt(au, cv, "from traders in "+far)
		}
	}
	// what's come as far as the valley's road gets here
	for _, c := range w.creations() {
		au := c.au()
		if au.Region != "" && !hasStr(au.Places, home) && w.Realm != nil {
			for _, s := range w.services() {
				if (s.From == home && hasStr(au.Places, s.To) || s.To == home && hasStr(au.Places, s.From)) &&
					hash01(fmt.Sprintf("home:%s:%d", au.Name, w.dayIndex())) < 0.03 {
					w.notePlace(au, home)
				}
			}
		}
	}
}

// ---------------------------------------------------------------------------
// The valley's own inventors

var npcInventKinds = map[Role][]string{
	RoleCook: {"dish", "drink"}, RoleInnkeeper: {"drink"}, RoleBaker: {"bake"}, RoleHerbalist: {"remedy"},
	RoleSmith: {"tool"}, RoleWoodcutter: {"furniture", "plan"}, RoleBard: {"song"}, RoleChild: {"game"},
	RoleScholar: {"game"}, RoleMerchant: {"garment"}, RoleFarmer: {"plan", "dance"},
}

var npcNameBits = map[string][]string{
	"dish": {"Pottage", "Hotpot", "Stew", "Broth"}, "drink": {"Cordial", "Posset", "Tisane", "Cup"},
	"bake": {"Loaf", "Cake", "Bake", "Twist"}, "remedy": {"Draught", "Tonic", "Balm", "Cure"},
	"tool": {"Axe", "Pick", "Hammer"}, "furniture": {"Chair", "Settle", "Stool", "Chest"}, "plan": {"Cot", "Lodge", "Hall"},
	"song": {"Air", "Lament", "Reel", "Ballad"}, "dance": {"Round", "Jig", "Step", "Measure"}, "game": {"Race", "Hounds", "Pegs", "Fox and Geese"}, "garment": {"Coat", "Cloak", "Tunic"},
}

// npcInventing: now and then someone in the valley works something out,
// over a few days, and their notes are kept.
func (w *World) npcInventing() {
	today := w.dayIndex()
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || n.Dead || a.Removed {
			continue
		}
		kinds := npcInventKinds[n.Role]
		if len(kinds) == 0 || hash01(fmt.Sprintf("npcinv:%d:%d", a.ID, today)) > 0.0015 {
			continue
		}
		kind := kinds[int(hash01(fmt.Sprintf("npck:%d:%d", a.ID, today))*float64(len(kinds)))%len(kinds)]
		w.npcInvent(a, kind)
	}
}

func (w *World) npcInvent(a *Actor, kind string) *Invention {
	today := w.dayIndex()
	r := func(k string) float64 { return hash01(fmt.Sprintf("npci:%d:%d:%s", a.ID, today, k)) }
	pick := func(k string, n int) int { return int(r(k)*float64(n)) % n }
	bits := npcNameBits[kind]
	name := firstName(a.Name) + "'s " + bits[pick("n", len(bits))]
	if kind == "game" && pick("g", 2) == 0 {
		name = []string{"Mill Pegs", "Crows and Corn", "The Long Road", "Ferryman", "Shepherd's Count"}[pick("gn", 5)]
	}
	if w.creationNamed(name) != nil || w.ideaNamed(name) != nil {
		return nil
	}
	k := invKindOf(kind)
	s := IdeaSpec{Kind: kind, Name: name}
	if len(k.Bases) > 0 {
		s.Base = k.Bases[pick("b", len(k.Bases))]
	}
	switch kind {
	case "bake", "dish", "drink", "remedy":
		s.In = map[ItemID]int{}
		switch kind {
		case "bake":
			s.In[IFlour] = 1
		case "drink":
			s.In[IWater] = 1
		case "remedy":
			s.In[IHerb] = 2
			s.Ill = 1 + pick("ill", len(illnessDefs))
		}
		for i := 0; len(s.In) < 3 && i < 8; i++ {
			s.In[foodStuffs[pick(fmt.Sprint("f", i), len(foodStuffs))]]++
		}
	case "garment":
		s.C1 = dyes[1+pick("d", len(dyes)-1)].C
	case "furniture":
		s.C1 = finishes[pick("f", len(finishes))].C
	case "tool":
		s.Mod = toolMods[pick("t", 3)].Key
	case "plan":
		var keys []string
		for _, d := range prefabs {
			if d.Inv == 0 && !d.Stall {
				keys = append(keys, d.Key)
			}
		}
		s.Plan, s.Mod = keys[pick("p", len(keys))], planMods[pick("m", 3)].Key
		s.C2 = dyes[pick("r", len(dyes))].C
	case "song":
		s.Song = &SongDef{Mode: pick("mo", 4), Tempo: pick("te", 3), Shape: pick("sh", 4), Len: []int{8, 12, 16}[pick("l", 3)]}
		s.Song.compose(name)
	case "game":
		s.Game = &GameRules{Track: []int{12, 20, 30}[pick("tr", 3)], Pieces: 1 + pick("pc", 3), Throw: pick("th", 3), Capture: pick("ca", 2) == 0,
			Safe: []int{0, 4, 6}[pick("sa", 3)], Again: pick("ag", 2) == 0, Exact: pick("ex", 2) == 0}
	case "dance":
		var known []string
		for k := range w.dancesOf(a) {
			if knows(w.dancesOf(a), k) && !strings.HasPrefix(k, "inv:") {
				known = append(known, k)
			}
		}
		if len(known) == 0 {
			return nil
		}
		sort.Strings(known)
		s.Dance = known[pick("db", len(known))]
		s.Mod, s.Occasion = danceMoves[pick("dm", 4)].Key, danceOccasions[pick("do", 4)].Key
	}
	if w.validateSpec(a, &s) != "" {
		return nil
	}
	w.nextInv++
	v := &Invention{ID: w.nextInv, Kind: kind, Base: s.Base, In: s.In, Station: s.Station, Ill: s.Ill, C1: s.C1, C2: s.C2,
		Mod: s.Mod, Plan: s.Plan, Song: s.Song, Game: s.Game, Dance: s.Dance, Occasion: s.Occasion, Quality: 0.3 + 0.5*r("q")}
	v.Name, v.By, v.ByName, v.Day = name, a.ID, a.Name, today
	if a.NPC.Work != nil {
		v.Place = a.NPC.Work.Name
	} else {
		v.Place = w.placeOf(a)
	}
	if k.Skill != "" {
		v.Needs = fmt.Sprintf("%s %.0f", k.Skill, k.Level*0.5)
	}
	w.figure(v)
	notes := trialNotes[kind]
	for i := 0; i < 2; i++ {
		v.History = append(v.History, fmt.Sprintf("%s: %s tried it; %s.", dateOfDay(today-4+2*i), firstName(a.Name), notes[pick(fmt.Sprint("h", i), len(notes))]))
	}
	w.Inventions = append(w.Inventions, v)
	w.complete(v, a)
	// they'll show the village, a week on
	w.Demos = append(w.Demos, &Demo{Inv: v.ID, By: a.ID, Day: today + 3})
	w.PostNotice(fmt.Sprintf("Day %d: %s will show how %s is made, at the well at noon on day %d. All welcome.", w.Day(), a.Name, v.Name, today+3+1-w.DayOffset))
	return v
}

// Demo: a showing at the well.
type Demo struct {
	Inv  int
	By   int
	Day  int
	Done bool `json:",omitempty"`
}

const demoHour = 12

func (w *World) demoSpot() (float64, float64) { return tileCenter(58, 46) }

// demonstrationsDay: old showings cleared away.
func (w *World) demonstrationsDay() {
	var keep []*Demo
	for _, d := range w.Demos {
		if !d.Done && d.Day >= w.dayIndex()-1 {
			keep = append(keep, d)
		}
	}
	w.Demos = keep
}

// demoTick: at half past noon the showing's done, and whoever watched
// has it.
func (w *World) demoTick() {
	if w.Hour() < demoHour+0.5 || w.Hour() > demoHour+2 {
		return
	}
	for _, d := range w.Demos {
		if d.Done || d.Day != w.dayIndex() {
			continue
		}
		d.Done = true
		v := w.inventionByID(d.Inv)
		by := w.actorByID(d.By)
		if v == nil || by == nil || by.NPC == nil || by.Removed {
			continue
		}
		x, y := w.demoSpot()
		var got []string
		for _, o := range w.Actors {
			if o == by || o.Map != w.Over || dist(o.X, o.Y, x, y) > 7*TS || !o.Alive() {
				continue
			}
			if !hasIt(v, o) && v.canLearn(w, o) && w.learnt(&v.Authorship, o, "at "+by.Name+"'s demonstration") {
				got = append(got, firstName(o.Name))
				if o == w.Player {
					w.Toast(fmt.Sprintf("You watched %s show %s. You have it now.", firstName(by.Name), v.Name), 0xffe0a0)
				}
			}
		}
		if len(got) > 0 {
			w.ChronicleKind(HGeneral, 1, fmt.Sprintf("%s showed %s at the well; %s took it up.", by.Name, v.Name, listNames(got)), by.ID)
		}
		w.checkSignificant(v)
	}
}

// planDemo: the one showing it goes, and folk who're curious.
func (w *World) planDemo(a *Actor) *Activity {
	h := w.Hour()
	if h < demoHour-0.3 || h >= demoHour+0.6 {
		return nil
	}
	for _, d := range w.Demos {
		if d.Done || d.Day != w.dayIndex() {
			continue
		}
		v := w.inventionByID(d.Inv)
		if v == nil {
			continue
		}
		curious := a.ID == d.By
		if !curious {
			r := a.NPC.Rel[d.By]
			curious = r != nil && r.Aff > 25 && !hasIt(v, a) && v.canLearn(w, a) && a.NPC.BlockAt(h) != ActWork
		}
		if !curious {
			continue
		}
		x, y := w.demoSpot()
		end := math.Floor(w.Clock/1440)*1440 + (demoHour+0.6)*60
		label := "watching a demonstration"
		if a.ID == d.By {
			label = "showing how " + v.Name + " is made"
		}
		act := newAct(ActLeisure, label, goTo(w.Over, x+float64(a.ID%7-3)*9, y+float64(a.ID%3)*6), useTick(AnIdle, HNone, 40, nil, nil))
		act.Until = end
		return act
	}
	return nil
}

// ---------------------------------------------------------------------------
// What the inventions do once made

// remedyFor: a remedy eases the illness it was made for most of all.
func (w *World) remedyFor(a *Actor, id ItemID) bool {
	v := w.inventionForItem(id)
	if v == nil || v.Kind != "remedy" || a.P == nil || a.P.Sick == nil {
		return false
	}
	ease := v.Ease
	if v.Ill > 0 && a.P.Sick.Kind == v.Ill-1 {
		ease = math.Min(0.6, ease*1.4)
	}
	w.Treat(a, ease)
	if a.P.Sick == nil {
		w.Toast("The remedy has cleared it up.", 0xa0ffa0)
	} else {
		w.Toast("You feel a little better.", 0xa0ffa0)
	}
	return true
}

// weaveFor: the weave you hold to, if it's for your magic.
func (w *World) weaveFor(a *Actor) *Invention {
	if a.P == nil || a.P.Weave == 0 {
		return nil
	}
	v := w.inventionByID(a.P.Weave)
	if v == nil || !hasIt(v, a) || v.Aff-1 != int(a.P.Aff) {
		return nil
	}
	return v
}

// weaveMods: cost, power and readiness under a weave.
func (w *World) weaveMul(a *Actor) (cost, power, cd float64) {
	cost, power, cd = 1, 1, 1
	v := w.weaveFor(a)
	if v == nil {
		return
	}
	q := 0.5 + 0.5*v.Quality
	switch v.Mod {
	case "tight":
		cost, power = 1-0.2*q, 0.9
	case "deep":
		cost, power = 1.25, 1+0.2*q
	case "quick":
		cd, power = 1-0.3*q, 0.9
	}
	return
}

// cookInvented: the Kettle's cook makes the dishes they know, from the
// pantry, for the counter.
func (w *World) cookInvented(a *Actor, b *Building, stove, pantry *Object) []*Step {
	if pantry == nil {
		return nil
	}
	for _, v := range w.Inventions {
		if !v.Done || v.Slot == 0 || (v.Kind != "dish" && v.Kind != "drink" && v.Kind != "bake") || !hasIt(v, a) || b.Stock[v.Slot] >= 2 {
			continue
		}
		ok := true
		for id, n := range v.In {
			ok = ok && pantry.Items[id] >= n
		}
		if !ok {
			continue
		}
		v := v
		return []*Step{goObj(stove, SpUse), use(AnCook, HNone, 30, func(w *World, a *Actor) bool {
			for id, n := range v.In {
				if pantry.Items[id] < n {
					return true
				}
			}
			for id, n := range v.In {
				pantry.Items[id] -= n
			}
			b.Stock[v.Slot] += max(1, v.N)
			v.Made = true
			a.Say(v.Name+"'s on!", 2.5)
			return true
		})}
	}
	return nil
}

package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Making camp. Past the first tools, your hands can put up the things a
// camp needs: a rough workbench (the step to better tools), a ring of
// stones to keep a fire in, a small tent and a quick shelter of leaves
// against the rain, a spit to roast over the fire, a rack to dry fish and
// meat so they keep, a reed mat to sit on, a sign with your own words on
// it, a cairn to mark the way (it goes on your map), a raft for the
// river, a bark box to keep things at camp, and a cloth bundle to leave a
// cache anywhere and shoulder it again later.

func init() {
	def := func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef {
		d := &ItemDef{Name: name, Cat: cat, Price: price, Desc: desc}
		Items[id] = d
		return d
	}
	def(IWorkbenchKit, "Rough workbench", CatMisc, 20, "Timber lashed into a working bench. Set it up outdoors (use it, or build mode) and work at it as at any workbench: furniture, leather, kits and better tools.")
	def(IFireRingKit, "Stone fire ring", CatMisc, 4, "Set it up outdoors, then light a fire in it with firewood. A ringed fire burns half as long again, and the ring stays when the fire's out.")
	def(ITentKit, "Small tent", CatMisc, 30, "Cloth on poles. Set it up outdoors: standing in it keeps you warm and dry, and a bedroll laid in it makes for a warm, dry night. Take it down again in build mode.")
	def(IRainCoverKit, "Rain shelter", CatMisc, 3, "Leaves or cloth on two poles. Set it up outdoors to keep the rain off you underneath. It falls apart after three days.")
	def(ISpit, "Cooking spit", CatTool, 3, "A forked spit and crossbar. Carried, meat turned on it at a campfire roasts evenly: one more portion of rabbit, venison or boar.")
	def(IDryRackKit, "Drying rack", CatMisc, 6, "Set it up outdoors and hang raw fish or meat on it. Each dry day turns them into dried fish or jerky, which never goes off.")
	def(IReedMat, "Reed mat", CatMisc, 3, "Set it down outdoors and sit on it: a dry place to rest.")
	def(ISignKit, "Wooden sign", CatMisc, 4, "Set it up outdoors and letter it with your own words. Anyone passing can read it.")
	def(ICairnKit, "Trail marker", CatMisc, 2, "A little cairn of stones. Set it up outdoors to mark a place: it appears on your map.")
	def(IRaftKit, "Small raft", CatMisc, 25, "Logs lashed together with a pole. Use it at the water's edge to launch it, then climb aboard and pole it about, slower than a boat.")
	def(IBundle, "Storage bundle", CatTool, 3, "A cloth and a cord. Use it to set it down and pack things into it; pick it up again later and everything comes with it.")
	def(IBarkBox, "Bark box", CatMisc, 3, "A lidded box of bark. Set it down outdoors to keep things in at your camp.")
	def(IDriedFish, "Dried fish", CatFood, 7, "Fish dried on a rack. Chewy and salty, and it never goes off.").Food = 22
	def(IJerky, "Jerky", CatFood, 8, "Strips of meat dried on a rack. It never goes off.").Food = 26
	finishItems(IWorkbenchKit, IFireRingKit, ITentKit, IRainCoverKit, ISpit, IDryRackKit, IReedMat, ISignKit, ICairnKit, IRaftKit, IBundle, IBarkBox, IDriedFish, IJerky)
	outdoorKits = append(outdoorKits, IWorkbenchKit, IFireRingKit, ITentKit, IRainCoverKit, IDryRackKit, IReedMat, ISignKit, ICairnKit, IBarkBox)

	hand := func(out ItemID, n int, in map[ItemID]int, strikes int) {
		Recipes = append(Recipes, Recipe{out, n, StHand, in, strikes})
	}
	hand(IWorkbenchKit, 1, map[ItemID]int{IWood: 3, ICord: 2}, 3)
	hand(IFireRingKit, 1, map[ItemID]int{IStone: 4}, 1)
	hand(ITentKit, 1, map[ItemID]int{ICloth: 3, IStraightBranch: 3, ICord: 2}, 3)
	hand(IRainCoverKit, 1, map[ItemID]int{ILeaves: 6, IStraightBranch: 2, ICord: 1}, 1)
	hand(IRainCoverKit, 1, map[ItemID]int{ICloth: 1, IStraightBranch: 2, ICord: 1}, 1)
	hand(ISpit, 1, map[ItemID]int{IStraightBranch: 3, ICord: 1}, 1)
	hand(IDryRackKit, 1, map[ItemID]int{IStraightBranch: 4, ICord: 2}, 2)
	hand(IReedMat, 1, map[ItemID]int{IReed: 6, ICord: 1}, 2)
	hand(ISignKit, 1, map[ItemID]int{IWood: 1, IStraightBranch: 1}, 2)
	hand(ICairnKit, 1, map[ItemID]int{IStone: 3}, 1)
	hand(IRaftKit, 1, map[ItemID]int{IWood: 6, ICord: 4, IStraightBranch: 1}, 4)
	hand(IBundle, 1, map[ItemID]int{ICloth: 1, ICord: 1}, 1)
	hand(IBarkBox, 1, map[ItemID]int{IBark: 3, ICord: 1}, 2)
	for id, c := range map[ItemID]string{IWorkbenchKit: "Temporary construction", IFireRingKit: "Survival", ITentKit: "Temporary construction",
		IRainCoverKit: "Temporary construction", ISpit: "Food preparation", IDryRackKit: "Food preparation", IReedMat: "Temporary construction",
		ISignKit: "Temporary construction", ICairnKit: "Survival", IRaftKit: "Temporary construction", IBundle: "Containers", IBarkBox: "Containers"} {
		handCat[id] = c
	}
	handTools[IWorkbenchKit] = []ItemID{IStoneHammer, IHammer}
	handTools[ISignKit] = []ItemID{IScraper, IDagger, IOldKnife}
	handTools[IRaftKit] = []ItemID{IStoneAxe, IAxe}
	craftSkillNeed[IWorkbenchKit] = 5
	craftSkillNeed[ITentKit] = 6
	craftSkillNeed[IRaftKit] = 10
}

// makeCampPiece: the object a camp kit becomes (nil if it isn't one).
func (w *World) makeCampPiece(m *Map, id ItemID, tx, ty int) *Object {
	var o *Object
	switch id {
	case IWorkbenchKit:
		o = w.put(m, OWorkbench, tx, ty, 2, 1, nativeArt(15, 20, PaintWorkbench()))
		o.Name = "Workbench"
		o.useBelow()
	case IFireRingKit:
		o = w.put(m, OFireRing, tx, ty, 0, 0, single(paintFireRing(), 14, 10))
		o.Flat = true
	case ITentKit:
		o = w.put(m, OTent, tx, ty, 0, 0, single(paintTent(), 30, 46))
	case IRainCoverKit:
		o = w.put(m, ORainCover, tx, ty, 0, 0, single(paintRainCover(), 24, 34))
	case IDryRackKit:
		o = w.put(m, ODryRack, tx, ty, 1, 1, single(paintDryRack(0), 18, 34))
		o.Items = map[ItemID]int{}
	case IReedMat:
		o = w.put(m, OReedMat, tx, ty, 0, 0, single(paintReedMat(), 16, 8))
		o.Flat = true
		o.addSpot(0, 0, DirDown, SpSit)
	case ISignKit:
		o = w.put(m, OSign, tx, ty, 1, 1, single(PaintSign(), 12, 30))
	case ICairnKit:
		o = w.put(m, OCairn, tx, ty, 1, 1, single(paintCairn(), 9, 19))
	case IBarkBox:
		o = w.put(m, OBarkBox, tx, ty, 1, 1, single(paintBarkBox(), 9, 13))
		o.Items = map[ItemID]int{}
	case IBundle:
		o = w.put(m, OBundle, tx, ty, 0, 0, single(paintBundle(), 8, 12))
		o.Items = map[ItemID]int{}
	default:
		return nil
	}
	o.Name = map[ItemID]string{IWorkbenchKit: "Workbench", IFireRingKit: "Fire ring", ITentKit: "Tent", IRainCoverKit: "Rain shelter", IDryRackKit: "Drying rack",
		IReedMat: "Reed mat", ISignKit: "", ICairnKit: "Trail marker", IBarkBox: "Bark box", IBundle: "Bundle"}[id]
	o.Placed, o.Kit, o.Owner = true, id, w.Player
	return o
}

// campPlaceLine: what you're told as each goes up.
var campPlaceLine = map[ItemID]string{
	IWorkbenchKit: "You set the workbench up. Use it to make things as at any bench.",
	IFireRingKit:  "You set the stones in a ring. Lay firewood in it to light a fire.",
	ITentKit:      "You pitch the tent and peg it down.",
	IRainCoverKit: "You prop up the shelter of leaves. It'll last a few days.",
	IDryRackKit:   "You stand the drying rack up. Hang fish or meat on it.",
	IReedMat:      "You lay the reed mat down.",
	ISignKit:      "You plant the sign.",
	ICairnKit:     "You pile the stones into a cairn. It's on your map now.",
	IBarkBox:      "You set the bark box down.",
	ILeanTo:       "You put up the lean-to.",
}

// campPlaced: what happens as a camp piece goes up.
func (w *World) campPlaced(a *Actor, o *Object) string {
	switch o.Kind {
	case ORainCover:
		o.Stage = w.Day() + 1 // the day it went up (+1)
	case OCairn:
		if a.P != nil {
			addMark(a.P, o.Map.ID, o.TX, o.TY, "Trail marker")
		}
	case OSign:
		return "signtext"
	}
	return ""
}

func addMark(p *PlayerData, mapID string, tx, ty int, note string) {
	for _, mk := range p.Marks {
		if mk.Map == mapID && mk.TX == tx && mk.TY == ty {
			return
		}
	}
	p.Marks = append(p.Marks, MapMark{Map: mapID, TX: tx, TY: ty, Note: note, Col: len(p.Marks) % len(markColors)})
}

// campAction: the prompt for a camp piece.
func (w *World) campAction(a *Actor, o *Object) (string, bool) {
	if o.Kind == OProp && o.Name == "Roll of champions" {
		return "Read the roll of champions", true
	}
	if o.Kind == OProp && o.Name == "Ring stake" && w.tourneyToday() != nil {
		return "Read the bracket chalked on the slate", true
	}
	switch o.Kind {
	case OBed:
		if o.Foul && (o.Owner == a || w.mayUseBed(a, o)) {
			return "Change the fouled bedding", true
		}
		return "", false
	}
	if scrubbable(o) {
		return "Scrub it clean (fouled)", true
	}
	switch o.Kind {
	case OFireRing:
		if w.ringLit(o) {
			return "", true
		}
		return "Light a fire in the ring", true
	case OTent:
		return "Shelter in the tent", true
	case ORainCover:
		return "Shelter under it", true
	case ODryRack:
		if dried := o.Items[IDriedFish] + o.Items[IJerky]; dried > 0 {
			return fmt.Sprintf("Take down the dried food (%d)", dried), true
		}
		if rawOn(o) > 0 {
			return fmt.Sprintf("Drying: %d hanging", rawOn(o)), true
		}
		if rawToHang(a) != INone {
			return "Hang fish or meat to dry", true
		}
		return "Drying rack (empty)", true
	case OReedMat:
		if o.FreeSpot(SpSit, a) >= 0 {
			return "Sit on the mat", true
		}
	case OCairn:
		return "Trail marker", true
	case OBundle:
		if o.Owner == a {
			return "Shoulder the bundle", true
		}
	case OBarkBox:
		return "Open the bark box", true
	case OMuck:
		return "Muck out the heap", true
	case OItem:
		return "Pick up " + strings.ToLower(itemCount(ItemID(o.Var), o.Stage)), true
	case ORemains:
		if o.Covered {
			return "Brush the leaves away", true
		}
		if o.HP == 0 {
			return "Examine " + strings.ToLower(o.Label()[:1]) + o.Label()[1:], true
		}
		return "Search their belongings", true
	}
	return "", false
}

// campUse: using a camp piece. The string is a message or a menu name.
func (w *World) campUse(a *Actor, o *Object) (string, bool) {
	if o.Kind == OProp && o.Name == "Roll of champions" {
		return "champions", true
	}
	if o.Kind == OProp && o.Name == "Ring stake" && w.tourneyToday() != nil {
		t := w.tourneyToday()
		lines := w.bracketLines(t)
		if len(lines) == 0 {
			lines = []string{"Lots haven't been drawn yet. Entered: " + w.entrantNames(t)}
		}
		w.Message(capFirst(t.def().Name), strings.Join(lines, "\n"))
		return "", true
	}
	switch o.Kind {
	case OBed:
		if o.Foul && (o.Owner == a || w.mayUseBed(a, o)) {
			return w.ChangeBedding(a, o), true
		}
		return "", false
	}
	if scrubbable(o) {
		return w.ScrubClean(a, o), true
	}
	switch o.Kind {
	case OFireRing:
		return w.LightRing(a, o), true
	case OTent:
		return "Inside the tent it's dry and still. You warm through.", true
	case ORainCover:
		return "You stand under the leaves. The rain patters off.", true
	case ODryRack:
		return w.UseDryRack(a, o), true
	case OReedMat:
		if i := o.FreeSpot(SpSit, a); i >= 0 {
			w.SitOn(a, o, i)
		}
		return "", true
	case OCairn:
		if a.P != nil {
			addMark(a.P, o.Map.ID, o.TX, o.TY, "Trail marker")
		}
		return "A little cairn. It's on your map.", true
	case OBundle:
		return w.ShoulderBundle(a, o), true
	case OBarkBox:
		return "container", true
	case OMuck:
		return w.MuckOut(a, o), true
	case OItem:
		return w.PickUpItem(a, o), true
	case ORemains:
		if o.Covered {
			return w.UncoverMound(a, o), true // (remains_lost.go)
		}
		if !o.Found && a == w.Player {
			w.foundLost(o, a)
		}
		if o.HP == 0 {
			o.HP = 1
			return w.ExamineRemains(a, o), true
		}
		return "container", true
	}
	return "", false
}

// ---- the fire ring

func (w *World) ringLit(o *Object) bool {
	for _, c := range o.Map.Objects {
		if c.Kind == OCampfire && !c.Hidden && c.TX == o.TX && c.TY == o.TY {
			return true
		}
	}
	return false
}

// LightRing: a fire in the stones.
func (w *World) LightRing(p *Actor, o *Object) string {
	if w.ringLit(o) {
		return "It's already burning."
	}
	if w.Weather.Raining() && w.Weather.Rain > 0.7 {
		if p.Inv.Count(ITinder) == 0 {
			return "It's pouring. The kindling won't catch. (A dry fuel bundle would.)"
		}
		if p.Inv.Count(IFirewood) == 0 {
			return "You've no firewood. Dead sticks lie under the trees."
		}
		p.Inv.Take(ITinder, 1)
	}
	if !p.Inv.Take(IFirewood, 1) {
		return "You've no firewood. Dead sticks lie under the trees."
	}
	f := w.placeCampfire(o.Map, o.TX, o.TY, campfireHours*60*1.5)
	f.Owner = p
	w.Sound("pickup", p)
	return "You lay the sticks in the ring and they catch. Ringed in stone, it'll burn a good while."
}

// ---- tent and shelter

// shelterAt: what's over this spot: a tent, a lean-to or a rain shelter.
func (w *World) shelterAt(m *Map, x, y float64) ObjKind {
	best := ObjKind(0)
	for _, o := range m.Objects {
		if o.Hidden || dist(o.X, o.Y, x, y) >= 1.3*TS {
			continue
		}
		switch o.Kind {
		case OTent:
			return OTent
		case OLeanTo:
			best = OLeanTo
		case ORainCover:
			if best == 0 {
				best = ORainCover
			}
		}
	}
	return best
}

// rainCoversDay: a shelter of leaves falls apart after three days.
func (w *World) rainCoversDay() {
	for _, m := range w.MapList {
		for _, o := range append([]*Object{}, m.Objects...) {
			if o.Kind == ORainCover && o.Stage > 0 && w.Day()+1-o.Stage >= 3 {
				w.RemoveObject(o)
				if w.Player != nil && o.Owner == w.Player {
					w.Say("Your rain shelter has fallen apart")
				}
			}
		}
	}
}

// ---- drying

func rawToHang(a *Actor) ItemID {
	for _, id := range sortedIDs(a.Inv.Items) {
		if perishableMeat(id) && dryProduct(id) != INone {
			return id
		}
	}
	return INone
}

// dryProduct: what something dries into (INone if it doesn't).
func dryProduct(id ItemID) ItemID {
	switch id {
	case IRabbitMeat, IVenison, IBoarMeat:
		return IJerky
	}
	for _, f := range fishItems() {
		if f == id {
			return IDriedFish
		}
	}
	return INone
}

func rawOn(o *Object) int {
	n := 0
	for id, k := range o.Items {
		if dryProduct(id) != INone {
			n += k
		}
	}
	return n
}

const rackHolds = 6

// UseDryRack: take down what's dried, or hang up what's raw.
func (w *World) UseDryRack(a *Actor, o *Object) string {
	if d := o.Items[IDriedFish] + o.Items[IJerky]; d > 0 {
		for _, id := range []ItemID{IDriedFish, IJerky} {
			if n := o.Items[id]; n > 0 {
				a.Inv.Add(id, n)
				delete(o.Items, id)
			}
		}
		o.Art = single(paintDryRack(rawOn(o)), 18, 34)
		return fmt.Sprintf("You take down %d pieces, dry and hard.", d)
	}
	hung := 0
	for rawOn(o) < rackHolds {
		id := rawToHang(a)
		if id == INone {
			break
		}
		a.Inv.Take(id, 1)
		o.Items[id]++
		hung++
	}
	o.Art = single(paintDryRack(rawOn(o)), 18, 34)
	switch {
	case hung > 0:
		return fmt.Sprintf("You hang %d up to dry. A dry day or two will do it.", hung)
	case rawOn(o) >= rackHolds:
		return "The rack's full."
	}
	return "You've no raw fish or meat to hang."
}

// dryRacksDay: a dry day dries what hangs; a wet one, half of it.
func (w *World) dryRacksDay() {
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind != ODryRack || o.Hidden || o.Items == nil {
				continue
			}
			for _, id := range sortedIDs(o.Items) {
				out := dryProduct(id)
				if out == INone {
					continue
				}
				n := o.Items[id]
				if w.Weather.Raining() {
					n = (n + 1) / 2
				}
				o.Items[id] -= n
				if o.Items[id] <= 0 {
					delete(o.Items, id)
				}
				o.Items[out] += n
			}
			o.Art = single(paintDryRack(rawOn(o)+o.Items[IDriedFish]+o.Items[IJerky]), 18, 34)
		}
	}
}

// spitBonus: meat turned on a spit makes one more portion.
func spitBonus(a *Actor, r Recipe) int {
	if r.Station != StCampfire || a.Inv.Count(ISpit) == 0 {
		return 0
	}
	for id := range r.In {
		switch id {
		case IRabbitMeat, IVenison, IBoarMeat:
			return 1
		}
	}
	return 0
}

// ---- the bundle

// SetDownBundle: put the bundle down here, ready to pack.
func (w *World) SetDownBundle(a *Actor) (*Object, string) {
	m := a.Map
	if m == nil || m.Indoor || m.Under {
		return nil, "Set it down outdoors."
	}
	if m.Transient {
		return nil, "Not here: you'll be moving on."
	}
	tx, ty := a.TileXY()
	fx, fy := dirVec(a.Dir)
	nx, ny := tx+int(fx), ty+int(fy)
	if !m.Walkable(nx, ny) || m.At(nx, ny).IsWater() || w.objAtTile(m, nx, ny) != nil || w.objAt(m, nx, ny) {
		return nil, "Face a clear patch of ground."
	}
	if !a.Inv.Take(IBundle, 1) {
		return nil, ""
	}
	o := w.makeCampPiece(m, IBundle, nx, ny)
	o.Owner = a
	return o, "You spread the cloth on the ground. Pack in what you'll leave here."
}

// ShoulderBundle: tie it up and take it, and all that's in it.
func (w *World) ShoulderBundle(a *Actor, o *Object) string {
	n := 0
	for id, k := range o.Items {
		a.Inv.Add(id, k)
		n += k
	}
	w.RemoveObject(o)
	a.Inv.Add(IBundle, 1)
	if n == 0 {
		return "You fold up the empty cloth."
	}
	return fmt.Sprintf("You tie up the bundle and shoulder it: %d things back in your pack.", n)
}

// ---- the raft

// LaunchRaft: push a raft off at the water's edge.
func (w *World) LaunchRaft(a *Actor) string {
	m := a.Map
	if m.Transient {
		return "Not here: the ferry's the way over."
	}
	tx, ty, ok := w.waterAhead(a)
	if !ok || m.At(tx, ty) == TIce {
		return "Stand at the water's edge, facing open water, to launch it."
	}
	if !a.Inv.Take(IRaftKit, 1) {
		return ""
	}
	x, y := tileCenter(tx, ty)
	b := w.SpawnBoat(m, x, y)
	b.Name, b.Boat.Raft = "Raft", true
	b.Dir = a.Dir
	w.Emit(m, PSplash, x, y, 0, 6, 0xc0e0ff)
	return "You push the raft off into the shallows. Climb aboard and pole it about."
}

// ---- the sign

// SignMenu: lettering a sign.
type SignMenu struct {
	Obj  *Object
	text string
}

func (m *SignMenu) Name() string { return "sign" }

func (m *SignMenu) Update(g *Game) bool {
	in := g.In
	for _, r := range in.Text {
		if r >= 32 && r < 127 && len(m.text) < 40 {
			m.text += string(r)
		}
	}
	for i := 0; i < in.Backspace && len(m.text) > 0; i++ {
		m.text = m.text[:len(m.text)-1]
	}
	if in.Pressed(e.AConfirm) {
		in.Consume(e.AConfirm)
		t := strings.TrimSpace(m.text)
		if t == "" {
			t = "(a blank board)"
		}
		m.Obj.Name = t
		g.W.Toast("You carve the letters into the board.", 0xe0d0b0)
		return true
	}
	if in.Pressed(e.ACancel) {
		in.Consume(e.ACancel)
		if m.Obj.Name == "" {
			m.Obj.Name = "(a blank board)"
		}
		return true
	}
	return false
}

func (m *SignMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x60000000)
	panel(fb, 140, 130, 360, 80)
	header(fb, 156, 136, "Letter the sign")
	t := m.text
	if int(g.Time*2)%2 == 0 {
		t += "_"
	}
	fb.FillRect(156, 162, 328, 14, uiParch2)
	fb.RectLine(156, 162, 328, 14, uiInk2)
	fb.Text(160, 166, t, uiInk, 1)
	fb.Text(156, 186, "Type the words, then Enter. Esc leaves it blank.", uiInk2, 1)
}

// ---- warmth and sleep

// campShelterWarmth: how much a camp shelter over you warms you.
func (w *World) campShelterWarmth(a *Actor) float64 {
	if a.Map == nil || a.Map.Indoor {
		return 0
	}
	switch w.shelterAt(a.Map, a.X, a.Y) {
	case OTent:
		return 4
	case OLeanTo:
		return 2.5
	case ORainCover:
		if w.Weather.Raining() {
			return 1.5 // dry, at least
		}
	}
	return 0
}

// ---- art

func paintFireRing() *Img {
	m := e.NewImage(28, 16)
	m.FillEllipse(4, 4, 20, 9, e.Hex(0x3a2a22))
	for i := 0; i < 10; i++ {
		ang := float64(i) / 10 * 2 * math.Pi
		x := 14 + int(11*math.Cos(ang))
		y := 8 + int(5*math.Sin(ang))
		m.FillEllipse(x-2, y-2, 5, 4, e.Hex(0x8a8a82))
		m.Set(x-1, y-1, e.Hex(0xb0b0a8))
	}
	m.Outline(cOutline)
	return m
}

func paintTent() *Img {
	m := e.NewImage(60, 48)
	cloth, clothD := e.Hex(0xb8a070), e.Hex(0x8a7448)
	for y := 0; y < 40; y++ {
		half := y * 26 / 40
		m.HLine(30-half, 30+half, 6+y, cloth)
		m.HLine(30-half, 30-half+2, 6+y, clothD)
	}
	// the door flap, open
	for y := 16; y < 46; y++ {
		half := (y - 16) * 9 / 30
		m.HLine(30-half, 30+half, y, e.Hex(0x2a2418))
	}
	m.Line(30, 2, 30, 46, e.Hex(0x5a3c22)) // the pole
	m.Line(30, 6, 3, 46, clothD)
	m.Line(30, 6, 57, 46, clothD)
	m.Outline(cOutline)
	return m
}

func paintRainCover() *Img {
	m := e.NewImage(48, 36)
	pole := e.Hex(0x7a5634)
	m.FillRect(4, 10, 2, 26, pole)
	m.FillRect(42, 10, 2, 26, pole)
	for x := 2; x < 46; x++ {
		y := 8 + int(2*math.Sin(float64(x)/5))
		m.VLine(x, y, y+4, e.Hex(0x4a8a3a))
		if x%4 == 0 {
			m.Set(x, y+4, e.Hex(0x2a5a22))
		}
	}
	m.Outline(cOutline)
	return m
}

func paintDryRack(n int) *Img {
	m := e.NewImage(36, 36)
	pole := e.Hex(0x7a5634)
	m.Line(4, 35, 10, 4, pole)
	m.Line(32, 35, 26, 4, pole)
	m.HLine(6, 30, 6, pole)
	m.HLine(6, 30, 7, e.Hex(0x5a3c22))
	for i := 0; i < min(n, 6); i++ {
		x := 8 + i*4
		m.VLine(x, 8, 10, e.Hex(0xc8b878))
		m.FillEllipse(x-1, 10, 3, 9, e.Hex(0x9a7a5a))
	}
	m.Outline(cOutline)
	return m
}

func paintReedMat() *Img {
	m := e.NewImage(32, 14)
	m.FillEllipse(0, 1, 32, 12, e.Hex(0xb8a058))
	for x := 3; x < 30; x += 3 {
		m.VLine(x, 2, 11, e.Hex(0x8a7a3a))
	}
	m.Outline(cOutline)
	return m
}

func paintCairn() *Img {
	m := e.NewImage(18, 20)
	for i, p := range [][3]int{{2, 13, 14}, {4, 8, 10}, {6, 4, 6}} {
		m.FillEllipse(p[0], p[1], p[2], 7-i, e.Hex(0x8a8a82))
		m.FillEllipse(p[0]+2, p[1], p[2]-5, 2, e.Hex(0xb0b0a8))
	}
	m.Outline(cOutline)
	return m
}

func paintBarkBox() *Img {
	m := e.NewImage(18, 14)
	m.FillRect(1, 3, 16, 10, e.Hex(0x6a4a32))
	m.FillRect(0, 1, 18, 3, e.Hex(0x8a6a48))
	for x := 3; x < 17; x += 4 {
		m.VLine(x, 4, 12, e.Hex(0x4a3020))
	}
	m.Outline(cOutline)
	return m
}

func paintBundle() *Img {
	m := e.NewImage(16, 13)
	m.FillEllipse(0, 2, 16, 11, e.Hex(0xa08868))
	m.Line(3, 3, 12, 11, e.Hex(0xc8b878))
	m.Line(12, 3, 3, 11, e.Hex(0xc8b878))
	m.Outline(cOutline)
	return m
}

func paintCampIcon(m *Img, id ItemID) bool {
	wood := e.Hex(0x8a6038)
	switch id {
	case IWorkbenchKit:
		m.FillRect(1, 5, 14, 3, wood)
		m.VLine(2, 8, 14, wood)
		m.VLine(13, 8, 14, wood)
		m.HLine(2, 13, 11, e.Hex(0xc8b878))
	case IFireRingKit:
		for i := 0; i < 8; i++ {
			ang := float64(i) / 8 * 2 * math.Pi
			m.FillEllipse(7+int(5*math.Cos(ang)), 7+int(4*math.Sin(ang)), 3, 3, e.Hex(0x8a8a82))
		}
	case ITentKit:
		for y := 0; y < 12; y++ {
			m.HLine(8-y*7/12, 8+y*7/12, 2+y, e.Hex(0xb8a070))
		}
		m.VLine(8, 6, 13, e.Hex(0x2a2418))
	case IRainCoverKit:
		m.VLine(2, 5, 14, wood)
		m.VLine(13, 5, 14, wood)
		m.FillRect(1, 3, 14, 3, e.Hex(0x4a8a3a))
	case ISpit:
		m.Line(2, 14, 4, 4, wood)
		m.Line(13, 14, 11, 4, wood)
		m.HLine(1, 14, 5, e.Hex(0x5a3c22))
	case IDryRackKit:
		m.Line(2, 14, 4, 2, wood)
		m.Line(13, 14, 11, 2, wood)
		m.HLine(3, 12, 3, wood)
		m.FillEllipse(6, 4, 3, 6, e.Hex(0x9a7a5a))
	case IReedMat:
		m.FillRect(1, 5, 14, 7, e.Hex(0xb8a058))
		for x := 2; x < 15; x += 2 {
			m.VLine(x, 5, 11, e.Hex(0x8a7a3a))
		}
	case ISignKit:
		m.FillRect(2, 3, 12, 6, wood)
		m.VLine(8, 9, 14, e.Hex(0x5a3c22))
		m.HLine(4, 11, 5, e.Hex(0x3a2a1a))
	case ICairnKit:
		m.FillEllipse(2, 10, 12, 5, e.Hex(0x8a8a82))
		m.FillEllipse(4, 6, 8, 4, e.Hex(0x9a9a92))
		m.FillEllipse(6, 2, 4, 4, e.Hex(0xa8a8a0))
	case IRaftKit:
		for y := 4; y < 13; y += 3 {
			m.FillRect(1, y, 14, 2, wood)
		}
		m.VLine(4, 3, 13, e.Hex(0xc8b878))
		m.VLine(11, 3, 13, e.Hex(0xc8b878))
	case IBundle:
		m.FillEllipse(2, 4, 12, 10, e.Hex(0xa08868))
		m.Line(4, 4, 11, 12, e.Hex(0xc8b878))
	case IBarkBox:
		m.FillRect(2, 5, 12, 9, e.Hex(0x6a4a32))
		m.FillRect(1, 3, 14, 3, e.Hex(0x8a6a48))
	case IDriedFish:
		m.FillEllipse(1, 6, 13, 5, e.Hex(0x9a7a5a))
		m.Line(12, 8, 15, 5, e.Hex(0x7a5a3a))
		m.Line(12, 8, 15, 11, e.Hex(0x7a5a3a))
	case IBroom:
		m.Line(3, 1, 10, 9, wood)
		for i := 0; i < 5; i++ {
			m.Line(9, 8+i/2, 7+i*2, 15, e.Hex(0xd8c070))
		}
		m.HLine(8, 11, 9, e.Hex(0xc8b878))
	case IJerky:
		for i := 0; i < 3; i++ {
			m.Line(3+i*3, 13, 6+i*3, 2, e.Hex(0x7a3a2a))
			m.Line(4+i*3, 13, 7+i*3, 2, e.Hex(0x5a2a1a))
		}
	default:
		return false
	}
	return true
}

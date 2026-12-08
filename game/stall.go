package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Your own stall. The common stall on the east side of the square is let
// by the day to anyone with something to sell: five gold to the Wardens
// for the upkeep of the square. Lay out what you've grown, caught, cooked
// or made, set your prices, and mind the counter. Villagers out and about
// wander over, look your goods over and buy what they like and can
// afford, paying from their own purses. Cheap sells fast; dear sells
// slowly but earns more; a clean face, decent clothes and a good call of
// your wares bring more people over. Nobody buys what they can't stand,
// the farmer doesn't buy carrots, and the baker will happily take your
// flour. Buy from you three times and someone becomes a regular. Unsold
// goods wait under the counter until you pack them up.

const (
	stallFee    = 5
	commonStall = "Common stall"
)

// PlayerStall is everything about your stall that outlasts the day.
type PlayerStall struct {
	Day     int            `json:",omitempty"` // the day it's let to you (+1)
	Goods   map[ItemID]int `json:",omitempty"` // laid out on the counter
	Price   int            `json:",omitempty"` // index into stallPrices
	Sold    int            `json:",omitempty"` // all time
	Takings int            `json:",omitempty"` // all time, in gold
	Regular map[int]int    `json:",omitempty"` // villager ID -> purchases
	Last    map[int]int    `json:",omitempty"` // villager ID -> day they last bought (+1)
	Held    int            `json:",omitempty"` // takings your minder is holding for you
	Minder  int            `json:",omitempty"` // who's minding it for you today (ID)

	hawk    float64  // calling your wares until this clock time
	quiet   bool     // minding through a skip: report at the end
	session []string // sales while minding through a skip
}

type stallPrice struct {
	name string
	f    float64 // of the item's value
	pull float64 // how readily people buy
}

var stallPrices = []stallPrice{{"Fair", 0.9, 1}, {"Cheap", 0.7, 1.7}, {"Dear", 1.2, 0.5}}

func (pd *PlayerData) stall() *PlayerStall {
	if pd.Stall == nil {
		pd.Stall = &PlayerStall{}
	}
	s := pd.Stall
	if s.Goods == nil {
		s.Goods = map[ItemID]int{}
	}
	if s.Regular == nil {
		s.Regular = map[int]int{}
	}
	if s.Last == nil {
		s.Last = map[int]int{}
	}
	if s.Price < 0 || s.Price >= len(stallPrices) {
		s.Price = 0
	}
	return s
}

// goods on the counter, in a steady order.
func (s *PlayerStall) goods() []ItemID {
	var ids []ItemID
	for id, n := range s.Goods {
		if n > 0 && itemOK(id) {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return Items[ids[i]].Name < Items[ids[j]].Name })
	return ids
}

func (s *PlayerStall) count() int {
	n := 0
	for _, id := range s.goods() {
		n += s.Goods[id]
	}
	return n
}

// commonStallObj is the stall you sell from: a market stall you built
// yourself if you have one, otherwise the one that's let by the day.
func (w *World) commonStallObj() *Object {
	if w.Over == nil {
		return nil
	}
	for _, o := range w.Over.Objects {
		if w.ownStall(o) {
			return o
		}
	}
	for _, o := range w.Over.Objects {
		if o.Kind == OStall && o.Name == commonStall {
			return o
		}
	}
	return nil
}

// ensureCommonStall puts the stall on the square if it isn't there (it's
// added after the world is made, so object and villager IDs from older
// saves don't move).
func (w *World) ensureCommonStall() {
	if w.Over == nil || w.Over.Name != "Thistledown" {
		return
	}
	o := w.commonStallObj()
	if o == nil {
		m := w.Over
		tx, ty := -1, -1
		for _, c := range [][2]int{{66, 45}, {65, 45}, {66, 44}, {52, 45}, {53, 44}} {
			if w.stallFits(m, c[0], c[1]) {
				tx, ty = c[0], c[1]
				break
			}
		}
		if tx < 0 {
			return
		}
		o = w.put(m, OStall, tx, ty, 2, 1, &Art{OX: 38, OY: 64})
		o.Name = commonStall
		o.AnimRate = 0.7
		o.addSpot(0, -40, DirDown, SpKeeper).addSpot(-10, 14, DirUp, SpCustomer).addSpot(14, 14, DirUp, SpCustomer)
		o.Var = -1
	}
	w.refreshStallArt()
}

// stallFits: the counter, the space behind it and in front are clear.
func (w *World) stallFits(m *Map, tx, ty int) bool {
	for y := ty - 1; y <= ty+1; y++ {
		for x := tx; x <= tx+1; x++ {
			if !m.In(x, y) || m.Block[y*m.W+x] > 0 || m.BldAt(x, y) >= 0 {
				return false
			}
		}
	}
	for _, o := range m.Objects {
		if o.TX >= tx-1 && o.TX <= tx+2 && o.TY >= ty-1 && o.TY <= ty+1 {
			return false
		}
	}
	return true
}

// refreshStallArt paints whatever's on the counter.
func (w *World) refreshStallArt() {
	o := w.commonStallObj()
	if o == nil || o.Art == nil {
		return
	}
	var goods []ItemID
	if p := w.Player; p != nil && p.P != nil && p.P.Stall != nil {
		goods = p.P.Stall.goods()
	}
	o.Art.Frames = []*Img{PaintPlayerStall(goods, 0), PaintPlayerStall(goods, 1)}
}

// PaintPlayerStall: the common stall's plum awning over a bare counter,
// with up to five of the things you've laid out on it.
func PaintPlayerStall(goods []ItemID, frame int) *Img {
	m := paintStallN(0x7a5aa0, -1, frame) // at the game's own scale (furniture2.go)
	for i, id := range goods {
		if i >= 5 {
			break
		}
		if ic := Items[id].Icon; ic != nil {
			m.Draw(halfImg(ic, false), 2+i*6, 11+(i%2))
		}
	}
	return m
}

// commonStallLabel: what the stall offers you.
func (w *World) commonStallLabel() string {
	switch {
	case w.youMind():
		return "Your stall"
	case w.minderAtStall() != nil:
		return "Your stall (" + firstName(w.minderAtStall().Name) + " minding)"
	case w.stallLet():
		return "Your stall (step behind)"
	case w.Player.P.Stall != nil && w.Player.P.Stall.count() > 0:
		return "Your goods (under the counter)"
	}
	return fmt.Sprintf("Rent the stall (%dg a day)", stallFee)
}

func (w *World) stallLet() bool {
	p := w.Player
	if o := w.commonStallObj(); o != nil && w.ownStall(o) {
		return true // your own stall: no rent to pay
	}
	return p != nil && p.P != nil && p.P.Stall != nil && p.P.Stall.Day == w.today1()
}

// ownStall: a market stall the player built.
func (w *World) ownStall(o *Object) bool {
	return o != nil && o.Kind == OStall && o.raised && !o.Hidden && w.Player != nil && o.Owner == w.Player
}

// stallPriceOf: what you ask for one at the stall today.
func (w *World) stallPriceOf(id ItemID, level int) int {
	it := Items[id]
	if it == nil {
		return 0
	}
	return max(1, int(math.Round(float64(it.Price)*w.realmPriceFactor(id)*stallPrices[level].f)))
}

// canStall: what can go on the counter, and why not.
func (w *World) canStall(p *Actor, id ItemID) string {
	it := Items[id]
	if it == nil || p.Inv.Count(id) <= 0 {
		return "You haven't any."
	}
	if it.Cat == CatQuest || it.Price <= 0 {
		return "That's not for sale."
	}
	if it.Slot != SlotNone && p.P.Equip[it.Slot] == id && p.Inv.Count(id) <= 1 {
		return "You're wearing it."
	}
	return ""
}

// RentStall: five gold for today.
func (w *World) RentStall(p *Actor) string {
	s := p.P.stall()
	if s.Day == w.today1() {
		return "The stall's yours until the lamps are lit."
	}
	if h := w.Hour(); h >= 19 {
		return "The market's done for the day. Come back in the morning."
	}
	if p.Coins < stallFee && !w.Admin.On(CheatInfGold) {
		return fmt.Sprintf("It's %d gold for the day, and you've only %d.", stallFee, p.Coins)
	}
	if !w.Admin.On(CheatInfGold) {
		p.Coins -= stallFee
	}
	s.Day = w.today1()
	w.Sound("coin", nil)
	return fmt.Sprintf("You drop %d gold in the Wardens' box. The stall's yours for the day.", stallFee)
}

// SetOut moves n of something from your pack onto the counter.
func (w *World) SetOut(p *Actor, id ItemID, n int) string {
	if why := w.canStall(p, id); why != "" {
		return why
	}
	s := p.P.stall()
	n = min(n, p.Inv.Count(id))
	if it := Items[id]; it.Slot != SlotNone && p.P.Equip[it.Slot] == id {
		n = min(n, p.Inv.Count(id)-1)
	}
	if n <= 0 {
		return ""
	}
	p.Inv.Take(id, n)
	s.Goods[id] += n
	w.refreshStallArt()
	return ""
}

// TakeBack moves n of something from the counter to your pack.
func (w *World) TakeBack(p *Actor, id ItemID, n int) {
	s := p.P.stall()
	n = min(n, s.Goods[id])
	if n <= 0 {
		return
	}
	s.Goods[id] -= n
	if s.Goods[id] <= 0 {
		delete(s.Goods, id)
	}
	p.Inv.Add(id, n)
	w.refreshStallArt()
}

// PackUp: everything back in your pack.
func (w *World) PackUpStall(p *Actor) string {
	s := p.P.stall()
	n := 0
	for _, id := range s.goods() {
		n += s.Goods[id]
		w.TakeBack(p, id, s.Goods[id])
	}
	if n == 0 {
		return "There's nothing on the counter."
	}
	return fmt.Sprintf("You pack up %d unsold %s.", n, plural(n, "thing", "things"))
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// mindingStall: you're behind the counter of the stall you've let today.
func (w *World) mindingStall() bool {
	return w.youMind() || w.minderAtStall() != nil
}

// youMind: you're behind the counter yourself.
func (w *World) youMind() bool {
	p := w.Player
	if !w.stallLet() || p.Sleeping || p.KO || p.Riding != nil {
		return false
	}
	o := w.commonStallObj()
	if o == nil || p.Map != o.Map {
		return false
	}
	sx, sy := o.SpotPos(0)
	return dist(p.X, p.Y, sx, sy) <= 22
}

// StepBehind puts you behind the counter, facing the square.
func (w *World) StepBehind(p *Actor) {
	o := w.commonStallObj()
	if o == nil {
		return
	}
	sx, sy := o.SpotPos(0)
	w.Teleport(p, o.Map, sx, sy)
	p.Dir = DirDown
}

// CallWares: cry your goods for a while; people look over.
func (w *World) CallWares(p *Actor) string {
	s := p.P.stall()
	if !w.youMind() {
		return "Get behind the counter first."
	}
	ids := s.goods()
	if len(ids) == 0 {
		return "You've nothing out to cry."
	}
	if p.St < 8 {
		return "You're too out of breath to shout."
	}
	p.St -= 8
	name := strings.ToLower(Items[ids[w.amb().Intn(len(ids))]].Name)
	line := pickAmb(w, "Fresh "+name+"! Who'll have some?", name+", good and cheap! Step up!", "Come and see! "+strings.ToUpper(name[:1])+name[1:]+" and more!", "Best "+name+" in the valley, right here!")
	if stallPrices[s.Price].name == "Dear" {
		line = pickAmb(w, "Finest "+name+" this side of the river!", "Quality "+name+"! You get what you pay for!")
	}
	p.Say(line, 3)
	s.hawk = w.Clock + 20
	for _, a := range w.Actors {
		if a.NPC != nil && a.Map == p.Map && !a.Sleeping && dist(a.X, a.Y, p.X, p.Y) < 8*TS && a.BubbleT <= 0 && w.amb().Chance(0.25) {
			a.FaceToward(p.X, p.Y)
		}
	}
	return ""
}

// stallRate: the chance a minute that someone comes over.
func (w *World) stallRate(s *PlayerStall) float64 {
	h := w.Hour()
	var f float64
	switch {
	case h < 7 || h >= 20:
		return 0
	case h < 8:
		f = 0.6
	case h < 12:
		f = 1.2
	case h < 14:
		f = 1.3 // the lunchtime crowd
	case h < 17:
		f = 0.9
	case h < 19:
		f = 1.2 // on the way home from work
	default:
		f = 0.5
	}
	f *= stallPrices[s.Price].pull
	if w.Weather.Raining() {
		f *= 0.55
	}
	if w.IsRestDay() {
		f *= 1.25
	}
	if w.Festival {
		f *= 1.8
	}
	if w.marketDay() {
		f *= 1.6
	}
	p := w.Player
	f *= 0.5 + 0.5*p.P.hygieneCharm()
	f *= w.attire(p).charm
	f *= 0.8 + 0.08*float64(min(len(s.goods()), 6))
	if s.hawk > w.Clock {
		f *= 1.8
	}
	return 0.05 * f
}

// stallLabel marks a villager on their way to your stall.
const stallLabel = "buying at your stall"

// stallTick runs once a game minute.
func (w *World) stallTick() {
	if !w.mindingStall() {
		return
	}
	s := w.Player.P.Stall
	if len(s.goods()) == 0 {
		return
	}
	o := w.commonStallObj()
	coming := 0
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == stallLabel && !a.NPC.Act.Done {
			coming++
		}
	}
	if coming >= 2 || !w.amb().Chance(w.stallRate(s)) {
		return
	}
	buyer := w.stallBuyer(s, o)
	if buyer == nil {
		return
	}
	w.SetActivity(buyer, w.planStallVisit(buyer, o))
}

// freeToShop: out and about with nothing pressing (or at work, but
// their trade could use something on your counter: an errand).
func (w *World) freeToShop(a *Actor) bool {
	n := a.NPC
	if n == nil || a.Kind != KNPC || !a.Alive() || a.Sleeping || n.Dead || n.Companion || a.Talking != nil || a.Map != w.Over || n.Injured || n.Sick.bedridden() {
		return false
	}
	if n.Act == nil {
		return true
	}
	if !n.Act.Interruptible {
		return false
	}
	switch n.Act.Kind {
	case ActIdle, ActLeisure, ActSocial, ActStroll, ActWander, ActRelax, ActShop, ActPlay, ActTavern, ActGoHome, ActWork:
		return true
	}
	return false
}

// onErrand: at work, so only after supplies for their trade.
func onErrand(a *Actor) bool {
	return a.NPC.Act != nil && a.NPC.Act.Kind == ActWork
}

// stallBuyer: who wanders over, nearer and friendlier folk likelier.
func (w *World) stallBuyer(s *PlayerStall, o *Object) *Actor {
	p := w.Player
	today := w.today1()
	var folk []*Actor
	var wt []float64
	total := 0.0
	for _, a := range w.Actors {
		if !w.freeToShop(a) || s.Last[a.ID] == today || a.NPC.Act != nil && a.NPC.Act.Label == stallLabel {
			continue
		}
		d := dist(a.X, a.Y, o.X, o.Y)
		if d > 45*TS || w.stallWant(a, s) == INone {
			continue
		}
		r := a.NPC.R(p.ID)
		if r.Aff < -40 {
			continue // they'd sooner go without
		}
		x := (1 + math.Max(-0.5, r.Aff/100)) / (1 + d/(12*TS))
		if s.Regular[a.ID] >= 3 {
			x *= 1.6
		}
		if onErrand(a) {
			x *= 0.6
		}
		folk = append(folk, a)
		wt = append(wt, x)
		total += x
	}
	if total <= 0 {
		return nil
	}
	r := w.amb().Float() * total
	for i, x := range wt {
		if r < x {
			return folk[i]
		}
		r -= x
	}
	return folk[len(folk)-1]
}

// roleMakes: what a villager has no need to buy.
var roleMakes = map[Role][]ItemID{
	RoleFarmer:     {ICarrot, ICabbage, IWheat, IMilk},
	RoleFisher:     {IFish},
	RoleHerbalist:  {IHerb, IFlowers, IPotion},
	RoleWoodcutter: {IFirewood, IWood},
	RoleBaker:      {IBread, IFlour, IPie},
	RoleCook:       {IStew},
	RoleInnkeeper:  {IAle, IStew},
	RoleSmith:      {IIronIngot, ISword, IAxe, IPickaxe, IHammer, IDagger},
}

// roleWants: what their trade is always glad of.
var roleWants = map[Role][]ItemID{
	RoleSmith:      {IIronOre, ICopperOre, IWood, IStone},
	RoleBaker:      {IWheat, IFlour, IApple, IHoney, IMilk},
	RoleCook:       {IFish, ICarrot, ICabbage, IHerb, IHoney, IApple},
	RoleInnkeeper:  {IFish, ICarrot, ICabbage, IHoney, IWheat},
	RoleHerbalist:  {IFlowers, IHoney},
	RoleWarden:     {IBandage, IPotion, ITorch, IBread},
	RoleScholar:    {IBook},
	RoleBard:       {ILute, IAle},
	RoleFarmer:     {ISeeds, IRope},
	RoleWoodcutter: {IBread, IRope},
	RoleFisher:     {IRope, IBread},
}

func hasID(ids []ItemID, id ItemID) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}

// stallWeight: how much this villager fancies one of these.
func (w *World) stallWeight(a *Actor, s *PlayerStall, id ItemID) float64 {
	n := a.NPC
	it := Items[id]
	if hasID(n.Dislikes, id) || hasID(roleMakes[n.Role], id) {
		return 0
	}
	if onErrand(a) && !hasID(roleWants[n.Role], id) {
		return 0
	}
	if a.Coins < w.stallPriceOf(id, s.Price) {
		return 0
	}
	x := 1.0
	switch it.Cat {
	case CatFood:
		if w.Hour() < 14 {
			x *= 1.5
		}
	case CatWeapon:
		x *= 0.15
		if n.Role == RoleWarden {
			x = 1.2
		}
	case CatTool:
		x *= 0.4
	case CatMaterial:
		x *= 0.5
	}
	if isChild(a) {
		if it.Cat != CatFood {
			return 0
		}
		x *= 1.2
	}
	if hasID(roleWants[n.Role], id) {
		x *= 2.5
	}
	if hasID(n.Likes, id) {
		x *= 4
	}
	return x
}

// stallWant: what they'd pick off the counter, if anything.
func (w *World) stallWant(a *Actor, s *PlayerStall) ItemID {
	ids := s.goods()
	var wt []float64
	total := 0.0
	for _, id := range ids {
		x := w.stallWeight(a, s, id)
		wt = append(wt, x)
		total += x
	}
	if total <= 0 {
		return INone
	}
	r := w.amb().Float() * total
	for i, x := range wt {
		if r < x {
			return ids[i]
		}
		r -= x
	}
	return INone
}

// planStallVisit: stroll over, look the goods over, buy.
func (w *World) planStallVisit(a *Actor, o *Object) *Activity {
	spot := 1
	if o.Spots[1].Res != nil && o.Spots[1].Res != a {
		spot = 2
	}
	act := newAct(ActShop, stallLabel, goObjSpot(o, spot), useTick(AnIdle, HNone, 2, func(w *World, a *Actor, dm float64) {
		a.FaceToward(o.X, o.Y-40)
	}, func(w *World, a *Actor) bool {
		w.stallSale(a)
		return true
	}))
	act.Until = w.Clock + 45
	return act
}

// stallSale: they're at the counter.
func (w *World) stallSale(a *Actor) {
	p := w.Player
	s := p.P.stall()
	if !w.mindingStall() {
		a.Say(pickAmb(w, "Nobody minding it? Oh well.", "Hello? ...Never mind."), 2.5)
		return
	}
	id := w.stallWant(a, s)
	if id == INone {
		a.Say(pickAmb(w, "Nothing for me today, thanks.", "Just looking.", "Hm. Maybe another day."), 2.5)
		return
	}
	price := w.stallPriceOf(id, s.Price)
	n := a.NPC
	k := 1
	if hasID(n.Likes, id) && s.Goods[id] >= 2 && a.Coins >= 2*price && !isChild(a) {
		k = 2 // can't resist
	}
	a.Coins -= k * price
	a.Inv.Add(id, k)
	s.Goods[id] -= k
	if s.Goods[id] <= 0 {
		delete(s.Goods, id)
	}
	price *= k
	if m := w.minderAtStall(); m != nil && !w.youMind() {
		// your minder takes the money, keeps their fifth, and holds the rest
		cut := price / 5
		m.Coins += cut
		s.Held += price - cut
	} else {
		p.Coins += price
	}
	s.Sold += k
	s.Takings += price
	s.Last[a.ID] = w.today1()
	s.Regular[a.ID]++
	r := n.R(p.ID)
	r.Fam = math.Min(100, r.Fam+1)
	name := strings.ToLower(Items[id].Name)
	line := pickAmb(w, "I'll take "+aOrAn(name)+", please.", "One "+name+". Here you are.", "That "+name+" looks good. I'll have it.")
	switch {
	case s.Regular[a.ID] >= 3:
		line = pickAmb(w, "My usual, please!", "Morning! Same as ever.", "You know what I'm after.")
	case k == 2:
		line = pickAmb(w, "Oh, "+name+"! I'll take two.", "Two of those, please. Don't tell anyone.")
		r.Aff = math.Min(100, r.Aff+1.5)
	case hasID(n.Likes, id):
		line = pickAmb(w, "Oh, "+name+"! I can't walk past that.", "Is that "+name+"? Wrap it up!")
		r.Aff = math.Min(100, r.Aff+1)
	case stallPrices[s.Price].name == "Cheap":
		line = pickAmb(w, "At that price? Go on!", "That's a bargain, that is.")
		r.Aff = math.Min(100, r.Aff+0.5)
	case stallPrices[s.Price].name == "Dear":
		line = pickAmb(w, "Steep. ...Go on, then.", "You know how to charge, I'll give you that.")
	}
	a.Say(line, 3)
	if s.Regular[a.ID] == 3 {
		n.Remember(w, MemHelped, p.ID, 0.3, "buys from your stall")
	}
	w.Sound("coin", nil)
	w.refreshStallArt()
	what := aOrAn(name)
	if k > 1 {
		what = itemCount(id, k)
	}
	sale := fmt.Sprintf("%s bought %s for %d gold.", firstName(a.Name), what, price)
	if s.quiet {
		s.session = append(s.session, sale)
	} else {
		w.Toast(sale, 0xf0e0a0)
	}
	if s.count() == 0 {
		msg := "Sold out!"
		if s.quiet {
			s.session = append(s.session, msg)
		} else {
			w.Toast(msg, 0xffe0a0)
		}
	}
}

// MindFor: stand behind the counter while the time passes.
func (g *Game) MindFor(minutes float64) string {
	w := g.W
	p := w.Player
	s := p.P.stall()
	if !w.stallLet() {
		return "Rent the stall first."
	}
	if len(s.goods()) == 0 {
		return "Lay something out first."
	}
	if w.Hour() >= 20 {
		return "The square's empty. Nobody's buying at this hour."
	}
	w.StepBehind(p)
	s.quiet, s.session = true, nil
	gold := p.Coins
	g.SkipTime(w.Clock+minutes, "You mind the stall...", func() {
		s.quiet = false
		msg := "Nobody bought anything."
		if len(s.session) > 0 {
			msg = strings.Join(s.session, " ")
		}
		if d := p.Coins - gold; d > 0 {
			msg += fmt.Sprintf(" You took %d gold.", d)
		}
		s.session = nil
		g.UI.Say(nil, "", msg)
	})
	return ""
}

// ---------------------------------------------------------------------------
// The stall menu

type StallMenu struct {
	l      list
	laying bool // choosing what to lay out
	col    int  // 0 your pack, 1 the counter
	pack   list
	shelf  list
	packID []ItemID
	shelfI []ItemID
	msg    string
}

func (m *StallMenu) Name() string { return "stall" }

func (m *StallMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	s := p.P.stall()
	in := g.In
	if m.laying {
		return m.updateLaying(g, s)
	}
	if msg := w.collectTakings(p); msg != "" {
		m.msg = msg
	}
	let := w.stallLet()
	var items []string
	var acts []func() bool
	add := func(label string, off bool, f func() bool) {
		items = append(items, label)
		acts = append(acts, f)
		m.l.off = append(m.l.off, off)
	}
	m.l.off = nil
	if !let {
		add(fmt.Sprintf("Rent it for today (%d gold)", stallFee), w.Hour() >= 19, func() bool {
			m.msg = w.RentStall(p)
			return false
		})
	}
	add("Lay out goods", false, func() bool {
		m.laying, m.col = true, 0
		return false
	})
	add("Prices: "+stallPrices[s.Price].name+"  (change)", false, func() bool {
		s.Price = (s.Price + 1) % len(stallPrices)
		m.msg = map[string]string{"Fair": "A fair price: steady trade.", "Cheap": "Cheap: it'll fly off the counter, for less.", "Dear": "Dear: fewer buyers, more for each."}[stallPrices[s.Price].name]
		return false
	})
	if let {
		add("Mind the stall for an hour", len(s.goods()) == 0, func() bool {
			if msg := g.MindFor(60); msg != "" {
				m.msg = msg
				return false
			}
			return true
		})
		if h := w.Hour(); h < 17 {
			add("Mind it until six o'clock", len(s.goods()) == 0, func() bool {
				day := math.Floor(w.Clock / 1440)
				if msg := g.MindFor(day*1440 + 18*60 - w.Clock); msg != "" {
					m.msg = msg
					return false
				}
				return true
			})
		}
		add("Stand behind the counter", w.youMind(), func() bool {
			w.StepBehind(p)
			return true
		})
		add("Leave a child to mind it (they keep a fifth)", w.minderAtStall() != nil || len(s.goods()) == 0 || w.Hour() >= 17, func() bool {
			m.msg = w.LeaveMinder(p)
			return false
		})
		add("Call out your wares", !w.youMind() || len(s.goods()) == 0, func() bool {
			if msg := w.CallWares(p); msg != "" {
				m.msg = msg
				return false
			}
			return true
		})
	}
	add("Pack everything up", s.count() == 0, func() bool {
		m.msg = w.PackUpStall(p)
		return false
	})
	add("Done", false, func() bool { return true })
	m.l.items = items
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-150, 128, 168, 14
	if m.l.sel >= len(items) {
		m.l.sel = len(items) - 1
	}
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if c >= 0 {
		in.Consume(e.AInteract)
		return acts[c]()
	}
	return false
}

func (m *StallMenu) updateLaying(g *Game, s *PlayerStall) bool {
	w := g.W
	p := w.Player
	in := g.In
	m.packID = nil
	for _, id := range p.Inv.Sorted(-1) {
		if w.canStall(p, id) == "" {
			m.packID = append(m.packID, id)
		}
	}
	m.shelfI = s.goods()
	m.pack.items, m.shelf.items = nil, nil
	for _, id := range m.packID {
		m.pack.items = append(m.pack.items, fmt.Sprintf("%s x%d", Items[id].Name, p.Inv.Count(id)))
	}
	for _, id := range m.shelfI {
		m.shelf.items = append(m.shelf.items, fmt.Sprintf("%s x%d  %dg", Items[id].Name, s.Goods[id], w.stallPriceOf(id, s.Price)))
	}
	m.pack.x, m.pack.y, m.pack.w, m.pack.rowH, m.pack.max = ScreenW/2-150, 142, 146, 13, 9
	m.shelf.x, m.shelf.y, m.shelf.w, m.shelf.rowH, m.shelf.max = ScreenW/2+12, 142, 146, 13, 9
	if in.Pressed(e.ALeft) || in.Pressed(e.ARight) {
		m.col = 1 - m.col
		w.Sound("ui", nil)
	}
	all := in.Held(e.ARun)
	cur := &m.pack
	if m.col == 1 {
		cur = &m.shelf
	}
	if cur.sel >= len(cur.items) {
		cur.sel = max(0, len(cur.items)-1)
	}
	c := cur.update(g)
	if c == -2 {
		m.laying = false
		m.msg = ""
		return false
	}
	if c >= 0 {
		n := 1
		if m.col == 0 {
			id := m.packID[c]
			if all {
				n = p.Inv.Count(id)
			}
			m.msg = w.SetOut(p, id, n)
		} else {
			id := m.shelfI[c]
			if all {
				n = s.Goods[id]
			}
			w.TakeBack(p, id, n)
		}
	}
	return false
}

func (m *StallMenu) Draw(g *Game, fb *Img) {
	w := g.W
	p := w.Player
	s := p.P.stall()
	x0, y0, W, H := ScreenW/2-162, 80, 324, 232
	panel(fb, x0, y0, W, H)
	fb.Text(x0+12, y0+10, "The common stall", uiSel, 1)
	status := fmt.Sprintf("%d gold a day, paid to the Wardens.", stallFee)
	if w.stallLet() {
		status = "Yours for today."
		if w.youMind() {
			status = "Yours for today. You're behind the counter."
		} else if mi := w.minderAtStall(); mi != nil {
			status = "Yours for today. " + firstName(mi.Name) + " is minding it."
		}
	}
	fb.Text(x0+12, y0+24, status, uiInk2, 1)
	if m.laying {
		col := func(x int, title string, l *list, on bool) {
			c := uiInk2
			if on {
				c = uiSel
			}
			fb.Text(x, y0+42, title, c, 1)
			if len(l.items) == 0 {
				fb.Text(x+5, l.y, "(nothing)", uiInk2, 1)
			}
			if !on {
				sel := l.sel
				l.sel = -1
				l.draw(fb, uiInk2)
				l.sel = sel
				return
			}
			l.draw(fb, uiInk)
		}
		col(m.pack.x, "Your pack", &m.pack, m.col == 0)
		col(m.shelf.x, "On the counter ("+stallPrices[s.Price].name+")", &m.shelf, m.col == 1)
		fb.Text(x0+12, y0+H-30, "E: move one   Shift+E: move all   Left/Right: switch", uiInk2, 1)
		if m.msg != "" {
			fb.Text(x0+12, y0+H-16, m.msg, uiSel, 1)
		} else {
			fb.Text(x0+12, y0+H-16, "Esc: back", uiInk2, 1)
		}
		return
	}
	m.l.draw(fb, uiInk)
	rx := x0 + 192
	fb.Text(rx, y0+44, "On the counter", uiSel, 1)
	y := y0 + 58
	ids := s.goods()
	if len(ids) == 0 {
		fb.Text(rx, y, "Nothing yet.", uiInk2, 1)
	}
	for i, id := range ids {
		if i >= 7 {
			fb.Text(rx, y, fmt.Sprintf("and %d more...", len(ids)-7), uiInk2, 1)
			break
		}
		if ic := Items[id].Icon; ic != nil {
			fb.Draw(ic, rx, y-4)
		}
		fb.Text(rx+18, y, fmt.Sprintf("x%d  %dg", s.Goods[id], w.stallPriceOf(id, s.Price)), uiInk, 1)
		y += 15
	}
	fb.Text(rx, y0+H-44, fmt.Sprintf("Sold in all: %d", s.Sold), uiInk2, 1)
	fb.Text(rx, y0+H-32, fmt.Sprintf("Takings: %d gold", s.Takings), uiInk2, 1)
	if m.msg != "" {
		fb.Text(x0+12, y0+H-16, m.msg, uiSel, 1)
	}
}

// ---------------------------------------------------------------------------
// A minder. A village child will mind your stall while you're off about
// your day (they keep a fifth of what they take), crying your wares in
// their own fashion, and hand over the rest when you come back to the
// stall. They pack up at six.

const minderLabel = "minding your stall"

// minderAtStall: your minder, behind the counter right now.
func (w *World) minderAtStall() *Actor {
	p := w.Player
	if p == nil || p.P == nil || p.P.Stall == nil || p.P.Stall.Minder == 0 || !w.stallLet() {
		return nil
	}
	m := w.actorByID(p.P.Stall.Minder)
	o := w.commonStallObj()
	if m == nil || o == nil || m.NPC == nil || m.NPC.Act == nil || m.NPC.Act.Label != minderLabel || m.Map != o.Map {
		return nil
	}
	sx, sy := o.SpotPos(0)
	if dist(m.X, m.Y, sx, sy) > 22 {
		return nil
	}
	return m
}

// minderFor: a child with time on their hands who'd do it.
func (w *World) minderFor(p *Actor) *Actor {
	o := w.commonStallObj()
	var best *Actor
	bd := 40.0 * TS
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || !isChild(a) || !a.Alive() || a.Sleeping || n.Dead || a.Map != w.Over || n.R(p.ID).Aff < 0 {
			continue
		}
		if n.Act != nil && (n.Act.Kind != ActPlay && n.Act.Kind != ActLeisure && n.Act.Kind != ActWander && n.Act.Kind != ActIdle || !n.Act.Interruptible) {
			continue
		}
		if d := dist(a.X, a.Y, o.X, o.Y); d < bd {
			best, bd = a, d
		}
	}
	return best
}

// LeaveMinder: ask a child to mind it till six.
func (w *World) LeaveMinder(p *Actor) string {
	s := p.P.stall()
	if !w.stallLet() {
		return "Rent the stall first."
	}
	if len(s.goods()) == 0 {
		return "Lay something out first, or there's nothing to mind."
	}
	if h := w.Hour(); h >= 17 {
		return "It's nearly six. Nobody'll start minding it now."
	}
	if m := w.minderAtStall(); m != nil {
		return firstName(m.Name) + " is already minding it."
	}
	kid := w.minderFor(p)
	if kid == nil {
		return "None of the children are free to mind it just now."
	}
	o := w.commonStallObj()
	day := math.Floor(w.Clock / 1440)
	act := newAct(ActShop, minderLabel, goObjSpot(o, 0), useTick(AnIdle, HNone, day*1440+18*60-w.Clock, func(w *World, a *Actor, dm float64) {
		a.Dir = DirDown
		if a.BubbleT <= 0 && w.amb().Chance(dm*0.04) {
			a.Say(pickAmb(w, "Lovely goods! Buy something! Please?", "Mum says these are the best in the valley!", "Get your things here! I'm minding it!", "Everything's for sale! Probably!"), 3)
		}
	}, func(w *World, a *Actor) bool {
		a.Say("Six o'clock! I'm packing up.", 3)
		return true
	}))
	act.Interruptible = false
	act.Until = day*1440 + 18*60 + 10
	s.Minder = kid.ID
	w.SetActivity(kid, act)
	return firstName(kid.Name) + " will mind it till six, for a fifth of what's sold. Come back for the takings."
}

// collectTakings: your minder hands over what they're holding.
func (w *World) collectTakings(p *Actor) string {
	s := p.P.stall()
	if s.Held <= 0 {
		return ""
	}
	who := "your minder"
	if m := w.actorByID(s.Minder); m != nil {
		who = firstName(m.Name)
	}
	n := s.Held
	p.Coins += n
	s.Held = 0
	w.Sound("coin", nil)
	return fmt.Sprintf("%s hands over the takings: %d gold.", capFirst(who), n)
}

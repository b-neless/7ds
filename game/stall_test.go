package game

import (
	"testing"
)

func stallGame(t *testing.T) (*Game, *World, *Actor, *Object) {
	t.Helper()
	g := newTestGame(t)
	w := g.W
	w.ensureCommonStall()
	o := w.commonStallObj()
	if o == nil {
		t.Fatal("there's no common stall on the square")
	}
	return g, w, w.Player, o
}

// The stall stands on open cobbles with room behind and in front, once.
func TestCommonStallOnTheSquare(t *testing.T) {
	_, w, _, o := stallGame(t)
	w.ensureCommonStall()
	n := 0
	for _, x := range w.Over.Objects {
		if x.Kind == OStall && x.Name == commonStall {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d common stalls", n)
	}
	for i := range o.Spots {
		x, y := o.SpotPos(i)
		tx, ty := int(x)/TS, int(y)/TS
		if w.Over.Block[ty*w.Over.W+tx] > 0 {
			t.Fatalf("spot %d is blocked", i)
		}
	}
	if o.Art == nil || len(o.Art.Frames) != 2 {
		t.Fatal("the stall has no art")
	}
}

func TestRentAndLayOut(t *testing.T) {
	_, w, p, _ := stallGame(t)
	w.Clock = 9 * 60
	p.Coins = 20
	p.Inv.Take(IApple, p.Inv.Count(IApple))
	p.Inv.Add(IApple, 5)
	p.Inv.Add(IShard, 1)
	if msg := w.RentStall(p); !w.stallLet() || p.Coins != 20-stallFee {
		t.Fatalf("renting: %q, coins %d", msg, p.Coins)
	}
	if w.RentStall(p); p.Coins != 20-stallFee {
		t.Fatal("paid twice for the same day")
	}
	w.SetOut(p, IApple, 3)
	s := p.P.Stall
	if s.Goods[IApple] != 3 || p.Inv.Count(IApple) != 2 {
		t.Fatalf("laying out: counter %d, pack %d", s.Goods[IApple], p.Inv.Count(IApple))
	}
	if w.canStall(p, IShard) == "" {
		t.Fatal("a quest item could go on the counter")
	}
	p.Inv.Add(IWardenCloak, 1)
	w.Equip(p, IWardenCloak)
	if w.canStall(p, IWardenCloak) == "" {
		t.Fatal("you could sell the cloak off your back")
	}
	w.TakeBack(p, IApple, 1)
	if s.Goods[IApple] != 2 || p.Inv.Count(IApple) != 3 {
		t.Fatal("taking back didn't work")
	}
	w.PackUpStall(p)
	if s.count() != 0 || p.Inv.Count(IApple) != 5 {
		t.Fatal("packing up lost goods")
	}
	// a new day: the stall's no longer yours
	w.Clock += 1440
	if w.stallLet() {
		t.Fatal("the stall stayed let overnight")
	}
}

// Behind the counter on a market morning, villagers come over and buy
// with their own coin; walk away and nobody does.
func TestStallCustomersBuy(t *testing.T) {
	_, w, p, o := stallGame(t)
	for w.IsRestDay() || w.Weather.Raining() {
		w.Clock += 1440
		w.Weather = NewWeather()
	}
	w.Clock = float64(w.Day()-1)*1440 + 9*60
	p.Coins = 50
	for _, id := range []ItemID{IApple, IPie, IFish, IHoney, IFlowers, ICarrot} {
		p.Inv.Add(id, 4)
	}
	w.RentStall(p)
	for _, id := range []ItemID{IApple, IPie, IFish, IHoney, IFlowers, ICarrot} {
		w.SetOut(p, id, 4)
	}
	// away from the stall: nothing sells
	runMinutes(w, 60)
	if p.P.Stall.Sold != 0 {
		t.Fatal("goods sold with nobody minding the stall")
	}
	before := map[*Actor]int{}
	for _, a := range w.Actors {
		if a.NPC != nil {
			before[a] = a.Coins
		}
	}
	coins := p.Coins
	w.StepBehind(p)
	saw := false
	for i := 0; i < 4*60*60; i++ {
		w.Step(tick)
		w.StepBehind(p)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Act != nil && a.NPC.Act.Label == stallLabel {
				if dist(a.X, a.Y, o.X, o.Y) < 2*TS {
					saw = true
				}
			}
		}
	}
	s := p.P.Stall
	if s.Sold == 0 {
		t.Fatal("nobody bought anything all morning")
	}
	if !saw {
		t.Fatal("no customer ever came to the counter")
	}
	if p.Coins-coins != s.Takings {
		t.Fatalf("took %d but the purse grew by %d", s.Takings, p.Coins-coins)
	}
	bought := 0
	for id := range s.Last {
		a := w.actorByID(id)
		if a == nil {
			t.Fatal("a buyer vanished")
		}
		if a.Coins >= before[a]+20 {
			t.Fatalf("%s got richer buying from you", a.Name)
		}
		bought++
	}
	if bought == 0 {
		t.Fatal("no buyer recorded")
	}
	t.Logf("sold %d for %d gold to %d people", s.Sold, s.Takings, bought)
}

// People buy what they like, never what they can't stand or make
// themselves; children only buy food.
func TestStallTastes(t *testing.T) {
	_, w, p, _ := stallGame(t)
	s := p.P.stall()
	for _, id := range []ItemID{IApple, IFish, ISword, IBread} {
		s.Goods[id] = 3
	}
	fisher := w.ByName["Tamsin Reed"]
	var kid *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && fisher == nil && a.NPC.Role == RoleFisher {
			fisher = a
		}
		if a.NPC != nil && isChild(a) && kid == nil {
			kid = a
		}
	}
	if fisher != nil {
		fisher.Coins = 100
		if w.stallWeight(fisher, s, IFish) != 0 {
			t.Fatal("the fisher would buy fish")
		}
	}
	if kid != nil {
		kid.Coins = 100
		if w.stallWeight(kid, s, ISword) != 0 {
			t.Fatal("a child would buy a sword")
		}
	}
	var fan *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && len(a.NPC.Likes) > 0 && len(a.NPC.Dislikes) > 0 && !isChild(a) {
			fan = a
			break
		}
	}
	if fan == nil {
		t.Skip("nobody with likes and dislikes")
	}
	fan.Coins = 500
	like, hate := fan.NPC.Likes[0], fan.NPC.Dislikes[0]
	s.Goods[like], s.Goods[hate] = 2, 2
	if w.stallWeight(fan, s, hate) != 0 {
		t.Fatalf("%s would buy %s, which they hate", fan.Name, Items[hate].Name)
	}
	if w.stallWeight(fan, s, like) <= 1 && !hasID(roleMakes[fan.NPC.Role], like) {
		t.Fatalf("%s isn't keen on %s, which they love", fan.Name, Items[like].Name)
	}
	fan.Coins = 0
	if w.stallWant(fan, s) != INone {
		t.Fatal("someone with no money bought something")
	}
}

// Goods on the counter and the takings survive a save, and the stall is
// there after loading, painted with what's on it.
func TestStallSaved(t *testing.T) {
	g, w, p, _ := stallGame(t)
	s := p.P.stall()
	s.Goods[IApple] = 4
	s.Sold, s.Takings = 7, 40
	s.Regular[12] = 3
	s.Price = 2
	w.refreshStallArt()
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	w = g.W
	s = w.Player.P.Stall
	if s == nil || s.Goods[IApple] != 4 || s.Sold != 7 || s.Takings != 40 || s.Regular[12] != 3 || s.Price != 2 {
		t.Fatalf("the stall wasn't saved: %+v", s)
	}
	o := w.commonStallObj()
	if o == nil || o.Art == nil || len(o.Art.Frames) != 2 {
		t.Fatal("no stall after loading")
	}
	bare := PaintPlayerStall(nil, 0)
	if o.Art.Frames[0].Pix == nil || sameImg(bare, o.Art.Frames[0]) {
		t.Fatal("the counter doesn't show the goods")
	}
}

func sameImg(a, b *Img) bool {
	if a.W != b.W || a.H != b.H {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

// Minding the stall through the afternoon runs the world and reports.
func TestMindTheStall(t *testing.T) {
	g, w, p, _ := stallGame(t)
	for w.IsRestDay() || w.Weather.Raining() {
		w.Clock += 1440
		w.Weather = NewWeather()
	}
	w.Clock = float64(w.Day()-1)*1440 + 10*60
	p.Coins = 20
	p.Inv.Add(IApple, 10)
	p.Inv.Add(IPie, 10)
	if msg := g.MindFor(60); msg == "" {
		t.Fatal("minded a stall that wasn't rented")
	}
	w.RentStall(p)
	if msg := g.MindFor(60); msg == "" {
		t.Fatal("minded an empty stall")
	}
	w.SetOut(p, IApple, 10)
	w.SetOut(p, IPie, 10)
	if msg := g.MindFor(180); msg != "" {
		t.Fatal(msg)
	}
	if !w.mindingStall() || g.skipTo == 0 {
		t.Fatal("not behind the counter")
	}
	for i := 0; i < 20000 && g.skipTo > 0; i++ {
		g.Update()
	}
	if g.skipTo > 0 {
		t.Fatal("the time never passed")
	}
	s := p.P.Stall
	if s.Sold == 0 {
		t.Fatal("three hours at the stall and nothing sold")
	}
	if s.quiet || len(s.session) != 0 {
		t.Fatal("the report wasn't given")
	}
}

// Leave a child minding the stall and go about your day: they sell for
// you, keep a fifth, and hand over the rest when you come back.
func TestStallMinder(t *testing.T) {
	g, w, p, o := stallGame(t)
	for w.IsRestDay() || w.Weather.Raining() {
		w.Clock += 1440
		w.Weather = NewWeather()
	}
	w.Clock = float64(w.Day()-1)*1440 + 12*60
	runMinutes(w, 60) // lessons are over and the children are out
	p.Coins = 50
	for _, id := range []ItemID{IApple, IPie, IFish, IHoney, IFlowers, ICarrot} {
		p.Inv.Add(id, 4)
	}
	w.RentStall(p)
	for _, id := range []ItemID{IApple, IPie, IFish, IHoney, IFlowers, ICarrot} {
		w.SetOut(p, id, 4)
	}
	msg := w.LeaveMinder(p)
	s := p.P.Stall
	kid := w.actorByID(s.Minder)
	if kid == nil {
		t.Fatalf("no minder: %q", msg)
	}
	kidCoins := kid.Coins
	// you go off somewhere
	far, fy := tileCenter(20, 20)
	w.Teleport(p, w.Over, far, fy)
	coins := p.Coins
	arrived := false
	for i := 0; i < 4*60*60; i++ {
		w.Step(tick)
		if w.minderAtStall() == kid {
			arrived = true
		}
	}
	if !arrived {
		t.Fatal("the minder never got behind the counter")
	}
	if s.Sold == 0 {
		t.Fatal("nothing sold with the minder there")
	}
	if p.Coins != coins {
		t.Fatal("takings reached your purse while you were away")
	}
	if s.Held <= 0 || kid.Coins <= kidCoins {
		t.Fatalf("held %d, minder's cut %d", s.Held, kid.Coins-kidCoins)
	}
	held := s.Held
	w.Teleport(p, o.Map, o.X, o.Y+30)
	m := &StallMenu{}
	g.UI.open(m)
	m.Update(g)
	if p.Coins != coins+held || s.Held != 0 {
		t.Fatal("the takings weren't handed over")
	}
}

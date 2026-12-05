package game

import (
	"strings"
	"testing"
)

func TestLookingAfterYourself(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	pd := p.P
	w.Clock = 12 * 60
	marta, hettie := w.ByName["Marta Hollis"], w.ByName["Hettie Crumb"]
	marta.Sleeping, hettie.Sleeping = false, false
	bakery := w.BuildingByKind(BBakery)

	// the unwashed pay more, charm less and are smelt coming
	pd.Needs.Hygiene = 60
	clean := w.PlayerPrice(bakery, hettie, IBread, true)
	cleanSneak := 0.0
	pd.Sneaking = true
	cleanSneak = w.sneakFactor(hettie, p)
	pd.Needs.Hygiene = 5
	if w.PlayerPrice(bakery, hettie, IBread, true) <= clean {
		t.Fatal("filth doesn't cost you at the counter")
	}
	if w.sneakFactor(hettie, p) <= cleanSneak {
		t.Fatal("nobody smells a filthy sneak")
	}
	pd.Sneaking = false
	r := hettie.NPC.R(p.ID)
	before := r.Aff
	var said string
	for _, o := range g.talkOptions(hettie) {
		if o.label == "Chat" {
			said = o.fn()
		}
	}
	if w.smellRemark(hettie) == "" || said == "" {
		t.Fatal("nobody remarks on the smell")
	}
	if gain := r.Aff - before; gain <= 0 || gain >= 1.5 {
		t.Fatalf("a filthy chat warmed her by %.2f", gain)
	}
	if _, _, _, ok := pd.dingy(); !ok {
		t.Fatal("the player doesn't look grubby")
	}

	// a dip in the river washes you
	p.Swimming = true
	w.updatePlayerNeeds(p, 30)
	p.Swimming = false
	if pd.Needs.Hygiene < 20 {
		t.Fatalf("swimming didn't wash you (%.0f)", pd.Needs.Hygiene)
	}

	// a hot bath at the Kettle
	pd.Needs.Hygiene = 5
	p.Coins = 20
	var bath, barber bool
	for _, o := range g.talkOptions(marta) {
		bath = bath || strings.HasPrefix(o.label, "A hot bath")
		barber = barber || strings.HasPrefix(o.label, "A trim and a shave")
	}
	if !bath || !barber {
		t.Fatal("Marta doesn't offer a bath and a trim")
	}
	if msg := g.TakeBath(marta); !strings.HasSuffix(msg, "#close") || p.Coins != 16 {
		t.Fatalf("bath: %q, %d coins", msg, p.Coins)
	}
	w.Clock = g.skipTo
	g.skipDone()
	g.skipTo = 0
	if pd.Needs.Hygiene != 100 || pd.hygieneLevel() != 3 {
		t.Fatal("the bath didn't clean you")
	}

	// the barber's chair
	hair := pd.Look.Hair
	lm := &LookMenu{Barber: true, Keeper: marta}
	lm.init(g)
	lm.fields[0].set(&lm.look, (hair+1)%NumHair)
	if lm.price() != barberPrice {
		t.Fatal("a cut should cost something")
	}
	lm.apply(g)
	if pd.Look.Hair == hair || p.Coins != 16-barberPrice || p.Sheet.Look.Hair != pd.Look.Hair {
		t.Fatalf("the haircut didn't take (hair %d, coins %d)", pd.Look.Hair, p.Coins)
	}
	r.Fam = 40
	if s := w.newLookRemark(hettie); s == "" {
		t.Fatal("Hettie doesn't notice the new hair")
	}
	if s := w.newLookRemark(hettie); s != "" {
		t.Fatal("she remarks on it twice")
	}

	// the wardrobe in your room, free of charge
	var wd *Object
	for _, o := range w.Maps["kettle_up"].Objects {
		if o.Kind == OWardrobe {
			wd = o
		}
	}
	if wd == nil || w.objectAction(p, wd) != "Change your clothes" || w.UseObject(p, wd) != "wardrobe" {
		t.Fatal("the wardrobe in your room doesn't let you change")
	}
	coins := p.Coins
	lm = &LookMenu{}
	lm.init(g)
	lm.fields[1].set(&lm.look, (lm.fields[1].get(&lm.look)+1)%lm.fields[1].n)
	lm.apply(g)
	if p.Coins != coins || pd.Look.C1 == lm.start.C1 || pd.LookWhat != "clothes" {
		t.Fatal("changing clothes didn't work or cost money")
	}
	for _, top := range wardrobeTops {
		if top == TopArmor || top == TopJerkin {
			t.Fatal("armour isn't clothing")
		}
	}
	// a wardrobe of your own
	if o := w.makeFurniture(w.Over, IWardrobeKit, 3, 3, DirDown); o.Kind != OWardrobe || !isKit(o.Kit) {
		t.Fatal("the wardrobe kit doesn't build a wardrobe")
	}
}

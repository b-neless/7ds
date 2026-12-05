package game

import (
	"strings"
	"testing"
)

// A fleece spins into yarn by hand; a loom at home weaves yarn into cloth
// and blankets; cloth is sewn by hand into a tunic, cloak or hood, but
// only with a needle; woollens keep you warmer than leather; a blanket in
// the bag eases a cold night out.
func TestWoolToClothes(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	find := func(out ItemID, st Station) Recipe {
		for _, r := range Recipes {
			if r.Out == out && r.Station == st {
				return r
			}
		}
		t.Fatalf("no %s recipe at the %s", Items[out].Name, StationNames[st])
		return Recipe{}
	}
	make := func(r Recipe) {
		t.Helper()
		if !r.TakeMaterials(p) {
			t.Fatalf("couldn't make %s", Items[r.Out].Name)
		}
		w.FinishCraft(p, r, r.Strikes)
	}
	p.Inv.Add(IFleece, 3)
	for i := 0; i < 3; i++ {
		make(find(IYarn, StHand))
	}
	if p.Inv.Count(IYarn) < 6 {
		t.Fatalf("three fleeces spun %d yarn", p.Inv.Count(IYarn))
	}
	// the loom at home
	cottage := w.buildingNamed("Vacant Cottage")
	p.Coins = cottagePrice
	w.BuyCottage(w.ByName["Oswin Pell"])
	loom := placeAtHome(t, w, p, cottage, ILoomKit)
	if st, ok := stationOf(loom.Kind); !ok || st != StLoom || !strings.HasPrefix(w.objectAction(p, loom), "Work at the loom") {
		t.Fatal("the loom isn't a place to weave")
	}
	make(find(ICloth, StLoom))
	make(find(ICloth, StLoom))
	if p.Inv.Count(ICloth) < 2 {
		t.Fatal("no cloth woven")
	}
	// sewing needs a needle
	p.Inv.Take(INeedle, p.Inv.Count(INeedle))
	tunic := find(IWoolTunic, StHand)
	if tunic.canMake(p) {
		t.Fatal("sewed a tunic without a needle")
	}
	p.Inv.Add(IFang, 1)
	make(find(INeedle, StHand))
	if !tunic.canMake(p) {
		t.Fatal("a needle and cloth and still can't sew")
	}
	make(tunic)
	if p.Inv.Count(IWoolTunic) == 0 || p.Inv.Count(INeedle) == 0 {
		t.Fatal("no tunic, or the needle was used up")
	}
	// warmer than leather
	p.P.Equip[SlotBody] = ILeatherJerkin
	leather := p.P.insulation()
	w.Equip(p, IWoolTunic)
	if p.P.insulation() <= leather {
		t.Fatal("wool's no warmer than leather")
	}
	// a blanket on a winter night out
	w.Clock += float64(3*DaysPerSeason) * 1440
	o := w.placeBedroll(p.Map, p.X, p.Y)
	p.Inv.Take(IWoolBlanket, p.Inv.Count(IWoolBlanket))
	p.P.Needs.Warmth = 100
	w.wakeOnBedroll(p, o, true)
	bare := p.P.Needs.Warmth
	p.Inv.Add(IWoolBlanket, 1)
	p.P.Needs.Warmth = 100
	w.wakeOnBedroll(p, o, true)
	if p.P.Needs.Warmth <= bare {
		t.Fatalf("a blanket made no difference: %.0f vs %.0f", p.P.Needs.Warmth, bare)
	}
}

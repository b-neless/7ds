package game

import (
	"strings"
	"testing"
)

func TestDressedTheirPart(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	w.Clock = 12 * 60
	oswin, bea, tobin := w.ByName["Oswin Pell"], w.ByName["Bea Ironvale"], w.ByName["Tobin Reed"]
	for _, a := range []*Actor{oswin, bea, tobin} {
		a.Sleeping = false
		a.NPC.R(p.ID).Fam = 0
	}
	store := w.BuildingByKind(BStore)
	plain := w.PlayerPrice(store, oswin, IApple, true)
	// a silver ring: charm, a higher quote, and a remark
	p.Inv.Add(ISilverRing, 1)
	w.Equip(p, ISilverRing)
	if w.attire(p).charm <= 1 || w.attire(p).price <= 1 {
		t.Fatal("no charm or dearer quotes from a silver ring")
	}
	if w.PlayerPrice(store, oswin, IApple, true) < plain {
		t.Fatal("fine jewellery got a cheaper price")
	}
	if s := w.attireRemark(oswin); !strings.Contains(s, "fine") {
		t.Fatalf("Oswin says %q", s)
	}
	if s := w.attireRemark(oswin); s != "" {
		t.Fatal("remarked twice in a day")
	}
	w.Equip(p, ISilverRing)
	// full iron in a quiet village
	p.Inv.Add(IPlateArmour, 1)
	p.Inv.Add(IIronHelm, 1)
	w.Equip(p, IPlateArmour)
	w.Equip(p, IIronHelm)
	if w.attire(p).charm >= 1 {
		t.Fatal("armour in the village charms strangers")
	}
	if s := w.attireRemark(bea); !strings.Contains(s, "dragon") {
		t.Fatalf("Bea says %q", s)
	}
	// a Warden's cloak earns respect
	w.Equip(p, IPlateArmour)
	w.Equip(p, IIronHelm)
	p.Inv.Add(IWardenCloak, 1)
	w.Equip(p, IWardenCloak)
	resp := tobin.NPC.R(p.ID).Respect
	w.attireRemark(tobin)
	if tobin.NPC.R(p.ID).Respect <= resp {
		t.Fatal("no respect for the Warden's cloak")
	}
}

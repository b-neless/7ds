package game

import "testing"

// A shield in the off hand really blocks: a guarded blow behind wood lets
// less through and costs less wind than the bare guard, iron better still,
// and the Lantern Guard holds best behind one. A shield-bearing Warden
// turns some blows on it unasked.
func TestShieldsBlock(t *testing.T) {
	w := newTestWorld(t)
	p := w.Player
	p.P.Equip[SlotOff] = INone
	bare, bst, _ := w.styleBlock(p)
	p.P.Equip[SlotOff] = IWoodShield
	wood, wst, _ := w.styleBlock(p)
	p.P.Equip[SlotOff] = IIronShield
	iron, ist, _ := w.styleBlock(p)
	if !(iron < wood && wood < bare) || !(ist < wst && wst < bst) {
		t.Fatalf("shields don't block: bare %.2f/%.0f wood %.2f/%.0f iron %.2f/%.0f", bare, bst, wood, wst, iron, ist)
	}
	// the Lantern Guard behind a shield
	pr := w.ensurePractice(p)
	pr.Level["lantern"], pr.Ceil["lantern"] = 60, 60
	p.P.Weapon = ISword
	p.Inv.Add(ISword, 1)
	if s := w.activeStyle(p); s != nil && s.Key == "lantern" {
		if l, _, _ := w.styleBlock(p); l >= iron {
			t.Fatalf("the Lantern Guard holds no better behind a shield: %.3f vs %.3f", l, iron)
		}
	}
	// a Warden with a shield turns blows on it now and then
	var warden *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && a.HP > 0 {
			warden = a
			break
		}
	}
	if warden == nil {
		t.Skip("no Warden in this valley")
	}
	w.gearOf(warden)[SlotOff] = IIronShield
	turned := 0
	for i := 0; i < 400; i++ {
		if d, ok := w.npcShieldTurn(warden, 10); ok {
			turned++
			if d >= 10 {
				t.Fatal("a blow on the shield did full harm")
			}
		}
	}
	if turned < 50 || turned > 160 {
		t.Fatalf("a shield-bearer turned %d of 400 blows", turned)
	}
	w.gearOf(warden)[SlotOff] = INone
	if _, ok := w.npcShieldTurn(warden, 10); ok {
		t.Fatal("a blow turned on a shield that isn't there")
	}
}

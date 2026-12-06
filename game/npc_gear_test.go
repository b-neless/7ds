package game

import (
	"testing"
)

// LIFE §31–32: what a villager wears is real: it protects them, it lies
// with them when they die, and taking it moves the one item.
func TestVillagersGearIsReal(t *testing.T) {
	w := newTestWorld(t)
	var warden *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleWarden && a.Kind == KNPC {
			warden = a
			break
		}
	}
	if warden == nil {
		t.Skip("no warden")
	}
	gear := w.gearOf(warden)
	if warden.NPC.Weapon != ISpear || len(gear) == 0 {
		t.Fatalf("a warden with no gear: %v, weapon %v", gear, warden.NPC.Weapon)
	}
	// it protects them
	plain := villager(w)
	plain.NPC.Worn = map[EquipSlot]ItemID{}
	warden.NPC.Worn = map[EquipSlot]ItemID{SlotBody: IChainShirt, SlotHead: IIronHelm}
	if w.damageAfterArmour(warden, 10) >= w.damageAfterArmour(plain, 10) {
		t.Fatal("mail and a helm stop nothing")
	}
	// it lies with them, and is taken one by one
	w.KillActor(warden, "a fall", nil)
	var body *Object
	for _, o := range warden.Map.Objects {
		if o.Kind == ORemains && o.Var == warden.ID {
			body = o
		}
	}
	if body == nil || body.Items[IChainShirt] != 1 || body.Items[ISpear] != 1 || body.Items[IIronHelm] != 1 {
		t.Fatalf("not on the body: %v", body.Items)
	}
	if len(warden.NPC.Worn) != 0 || warden.NPC.Weapon != INone {
		t.Fatal("the gear is on the body and still on them: copied")
	}
}

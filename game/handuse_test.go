package game

import (
	"strings"
	"testing"
)

// What the hand-made things do: each one does something in play.
func TestHandMadeThingsWork(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	tx, ty := w.openMeadow(60, 40, 6, 6)
	px, py := tileCenter(tx+2, ty+2)
	w.Teleport(p, w.Over, px, py)

	// a straw mat lies out like a bedroll and comes back; leaves are used up
	p.Inv.Add(IStrawMat, 1)
	if msg := w.UnrollBedding(p, IStrawMat); !strings.Contains(msg, "straw mat") || p.P.Bedroll == nil {
		t.Fatalf("straw mat: %q", msg)
	}
	o := w.bedrollObj()
	if o == nil || ItemID(o.Var) != IStrawMat {
		t.Fatal("no mat on the ground")
	}
	w.RollUp(p, o)
	if p.Inv.Count(IStrawMat) != 1 {
		t.Fatal("the mat wasn't rolled up again")
	}
	p.Inv.Add(ILeafBed, 1)
	w.UnrollBedding(p, ILeafBed)
	o = w.bedrollObj()
	w.wakeOnBedroll(p, o, true)
	if msg := w.UseObject(p, o); !strings.Contains(msg, "crushed flat") || p.P.Bedroll != nil {
		t.Fatalf("leaf bedding lasted beyond a night: %q", msg)
	}

	// a splint eases a hurt leg
	p.P.Injury.Leg = 20
	if msg := w.Splint(p); msg == "" || p.P.Injury.Leg >= 20 {
		t.Fatal("a splint did nothing for a hurt leg")
	}

	// a walking stick eases running
	if stickEase(p) != 1 {
		t.Fatal("eased without a stick")
	}
	p.Inv.Add(IWalkStick, 1)
	if stickEase(p) >= 1 {
		t.Fatal("a stick eased nothing")
	}

	// a large basket carries more of what you pick
	p.Inv.Add(ILargeBasket, 1)
	if basketBonus(p) != 2 {
		t.Fatal("the large basket holds no more than a small one")
	}

	// leaf wrapping saves fish from going off
	p.Inv.Add(ILeafWrap, 2)
	if n := leafSave(p, IFish, 3); n != 1 || p.Inv.Count(ILeafWrap) != 0 {
		t.Fatalf("leaf wraps saved %d of 3 (wraps left %d)", 3-n, p.Inv.Count(ILeafWrap))
	}

	// a stone pick takes stone from a boulder but not ore
	p.Inv.Add(IStonePick, 1)
	p.P.Weapon = IStonePick
	var rock, ore *Object
	for _, x := range w.Over.Objects {
		if x.Kind == ORock && !x.Hidden && rock == nil {
			rock = x
		}
		if x.Kind == OOre && !x.Hidden && ore == nil {
			ore = x
		}
	}
	if rock != nil {
		stone := p.Inv.Count(IStone)
		for i := 0; i < 100 && !rock.Hidden; i++ {
			w.hitObject(p, rock, Items[IStonePick].Weapon, false)
		}
		if p.Inv.Count(IStone) <= stone {
			t.Fatal("the stone pick broke no stone")
		}
	}
	if ore != nil {
		hp := ore.HP
		w.hitObject(p, ore, Items[IStonePick].Weapon, false)
		if ore.HP != hp {
			t.Fatal("a stone pick bit into ore")
		}
	}

	// a shovel digs worms like a spade
	p.Inv.Add(IWoodShovel, 1)
	if !hasDigger(p) {
		t.Fatal("a shovel isn't a digger")
	}

	// a feed bundle feeds a horse, a brush bonds her faster
	if horseFood(&Inventory{Items: map[ItemID]int{IFeedBundle: 1}}) != IFeedBundle {
		t.Fatal("a horse won't eat a feed bundle")
	}

	// a game of catch cheers someone up and they like you for it
	var kid *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role == RoleChild && !a.Removed {
			kid = a
			break
		}
	}
	if kid != nil {
		kid.NPC.Needs[NFun] = 10
		kid.NPC.Act = nil
		aff := kid.NPC.R(p.ID).Aff
		if msg := w.PlayCatch(kid); kid.NPC.Needs[NFun] < 100 || kid.NPC.R(p.ID).Aff <= aff {
			t.Fatalf("catch did nothing: %q", msg)
		}
		if msg := w.PlayCatch(kid); !strings.Contains(msg, "Tomorrow") {
			t.Fatal("catch all day long")
		}
		// a toy is a child's delight
		p.Inv.Add(IWoodToy, 1)
		aff = kid.NPC.R(p.ID).Aff
		w.GiveGift(kid, IWoodToy)
		if kid.NPC.R(p.ID).Aff < aff+8 {
			t.Fatal("a child wasn't delighted by a toy")
		}
	}

	// a friendship bracelet means much to a friend, little to a stranger
	var friend, stranger *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Role != RoleChild && a.Kind == KNPC && !a.Removed {
			if friend == nil {
				friend = a
			} else if stranger == nil {
				stranger = a
				break
			}
		}
	}
	friend.NPC.Rel[p.ID] = &Rel{Aff: 40, Fam: 50}
	stranger.NPC.Rel[p.ID] = &Rel{Aff: 0, Fam: 5}
	p.Inv.Add(IBracelet, 2)
	w.GiveGift(friend, IBracelet)
	w.GiveGift(stranger, IBracelet)
	if friend.NPC.Rel[p.ID].Aff-40 <= stranger.NPC.Rel[p.ID].Aff*2 || friend.NPC.RecallAbout(p.ID, MemGift) == nil {
		t.Fatalf("a bracelet meant as much to a stranger (%.1f) as a friend (%.1f)", stranger.NPC.Rel[p.ID].Aff, friend.NPC.Rel[p.ID].Aff-40)
	}

	// a flute plays on the stage
	p.Inv.Add(IFlute, 1)
	for _, x := range w.MapList {
		for _, st := range x.Objects {
			if st.Kind == OStage && w.stageFree(st) {
				if l := w.stageAction(p, st); l == "" {
					t.Fatal("the flute won't play on the stage")
				}
			}
		}
	}

	// in a downpour, a dry bundle gets a fire going
	w.SetWeather(WRain)
	w.Weather.Rain = 1
	p.Inv.Add(IFirewood, 2)
	p.Dir = DirRight
	if msg := w.BuildCampfire(p); !strings.Contains(msg, "won't catch") {
		t.Fatalf("a fire caught in a downpour without tinder: %q", msg)
	}
	p.Inv.Add(ITinder, 1)
	if msg := w.BuildCampfire(p); strings.Contains(msg, "won't catch") || p.Inv.Count(ITinder) != 0 {
		t.Fatalf("tinder didn't get a fire going: %q", msg)
	}

	// the craft menu: shelves, batches and time
	p.Inv.Items = map[ItemID]int{IPlantFibre: 9}
	m := &CraftMenu{St: StHand}
	g.UI.open(m)
	m.Update(g)
	if len(m.cats) < 8 {
		t.Fatalf("only %d shelves by hand", len(m.cats))
	}
	var cord Recipe
	for _, r := range Recipes {
		if r.Station == StHand && r.Out == ICord && r.In[IPlantFibre] == 3 {
			cord = r
		}
	}
	if cord.batches(p) != 3 {
		t.Fatalf("nine fibre makes %d batches of cord", cord.batches(p))
	}
	m.rec, m.batch, m.hits = cord, 3, cord.Strikes
	for i := 0; i < 3; i++ {
		cord.TakeMaterials(p)
	}
	clock := w.Clock
	m.finish(g)
	if p.Inv.Count(ICord) < 3 || g.skipTo <= clock {
		t.Fatalf("three batches made %d cord, time to %.0f from %.0f", p.Inv.Count(ICord), g.skipTo, clock)
	}
}

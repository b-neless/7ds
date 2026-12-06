package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The barrows. Beneath the burnt Dominion watchtower are its vaults: cut
// stone chambers and corridors, different in every world, where Hollowed
// beasts den and the garrison's things still lie. Dig sites there and at
// the ruins turn up the Dominion's leavings; Mira will take finds for the
// Archive and teach you what they mean.

var artifactTable = []struct {
	id     ItemID
	weight int
}{{IDominionCoin, 30}, {IPotsherd, 25}, {IOldBones, 15}, {IBurntScroll, 12}, {IWatchBadge, 10}, {ISealRing, 6}, {IDominionMask, 2}}

func isArtifact(id ItemID) bool {
	for _, a := range artifactTable {
		if a.id == id && id != IOldBones {
			return true
		}
	}
	return false
}

// genBarrows carves the vaults under the ruin and links them up.
func (w *World) genBarrows(over *Map, sd uint32) *Map {
	var ruin *Object
	for _, o := range over.Objects {
		if o.Kind == ORuin {
			ruin = o
		}
	}
	if ruin == nil {
		return nil
	}
	mw, mh := 44, 34
	m := NewMap("barrows", "The Watchtower Vaults", mw, mh, TRock)
	m.Under = true
	m.Seed = sd
	w.AddMap(m)
	r := e.NewRand(uint64(sd))
	type room struct{ x, y, w, h int }
	var rooms []room
	for t := 0; t < 200 && len(rooms) < 8; t++ {
		rw, rh := 5+r.Intn(6), 4+r.Intn(4)
		rx, ry := 2+r.Intn(mw-rw-4), 2+r.Intn(mh-rh-4)
		ok := true
		for _, o := range rooms {
			if rx < o.x+o.w+2 && rx+rw+2 > o.x && ry < o.y+o.h+2 && ry+rh+2 > o.y {
				ok = false
			}
		}
		if ok {
			rooms = append(rooms, room{rx, ry, rw, rh})
		}
	}
	if len(rooms) < 3 {
		return nil
	}
	for _, rm := range rooms {
		m.Fill(rm.x, rm.y, rm.w, rm.h, TCobble)
	}
	corridor := func(x0, y0, x1, y1 int) {
		x, y := x0, y0
		for x != x1 {
			m.Fill(x, y, 2, 2, TCobble)
			if x < x1 {
				x++
			} else {
				x--
			}
		}
		for y != y1 {
			m.Fill(x, y, 2, 2, TCobble)
			if y < y1 {
				y++
			} else {
				y--
			}
		}
	}
	for i := 1; i < len(rooms); i++ {
		a, b := rooms[i-1], rooms[i]
		corridor(a.x+a.w/2, a.y+a.h/2, b.x+b.w/2, b.y+b.h/2)
	}
	// stairs up from the first room
	first := rooms[0]
	sx, sy := first.x+1, first.y
	m.Set(sx, sy, TCobble)
	st := w.put(m, OStairs, sx, sy, 0, 0, single(PaintStairsUp(), 17, 54))
	st.SortDY = -30
	// the way down: a dark stair beside the ruin
	ex, ey := ruin.TX-2, ruin.TY
	if !over.Walkable(ex, ey) || w.objAtTile(over, ex, ey) != nil && w.objAtTile(over, ex, ey).Kind == ORubble {
		ex, ey = ruin.TX+1, ruin.TY+2
	}
	// clear brush from around the steps so they can be seen and reached
	for _, o := range append([]*Object(nil), over.Objects...) {
		if (o.Kind == OTree || o.Kind == OBush || o.Kind == ORock || o.Kind == OStump || o.Kind == OFlowers || o.Kind == OGrass) && o.TX >= ex-2 && o.TX <= ex+2 && o.TY >= ey-1 && o.TY <= ey+3 {
			w.RemoveObject(o)
		}
	}
	down := w.put(over, OStairs, ex, ey, 0, 0, single(paintStairsDown(), 12, 20))
	down.Name = "Steps into the dark"
	over.Portals = append(over.Portals, &Portal{From: over, TX: ex, TY: ey, To: m, ToX: sx, ToY: sy + 1, Dir: DirDown, Name: "The Watchtower Vaults"})
	m.Portals = append(m.Portals, &Portal{From: m, TX: sx, TY: sy, To: over, ToX: ex, ToY: ey + 1, Dir: DirDown, Name: "The ridge"})
	// torches, rubble, dig sites, chests
	for _, rm := range rooms {
		t := w.put(m, OCandle, rm.x, rm.y, 0, 0, single(paintWallTorch(), 6, 28))
		t.Light, t.LightC, t.Lit, t.Name = 110, 0xffa040, true, "Torch"
		for i := 0; i < 2; i++ {
			x, y := rm.x+1+r.Intn(max(1, rm.w-2)), rm.y+1+r.Intn(max(1, rm.h-2))
			if w.objAtTile(m, x, y) == nil && !(x == sx && y <= sy+1) {
				d := w.put(m, ODig, x, y, 0, 0, single(PaintDigSite(), 9, 10))
				d.Name = "Disturbed earth"
				d.Flat = true
			}
		}
	}
	last := rooms[len(rooms)-1]
	vault := w.container(m, OChest, last.x+last.w/2, last.y+1, PaintChest(), map[ItemID]int{IDominionCoin: 6, ISealRing: 1, IPotion: 2, IDominionMask: 1})
	vault.Name = "Dominion strongbox"
	mid := rooms[len(rooms)/2]
	cache := w.container(m, OChest, mid.x+1, mid.y+1, PaintChest(), map[ItemID]int{IDominionCoin: 3, IBurntScroll: 1, IBandage: 2})
	cache.Name = "Garrison chest"
	m.vaultRooms = len(rooms)
	m.guardX, m.guardY = tileCenter(last.x+last.w/2, last.y+last.h/2)
	m.denX, m.denY = tileCenter(mid.x+mid.w/2, mid.y+mid.h/2)
	// dig sites by the ruin above, too
	for i, d := range [][2]int{{ruin.TX - 2, ruin.TY + 2}, {ruin.TX + 4, ruin.TY + 2}} {
		if over.Walkable(d[0], d[1]) && w.objAtTile(over, d[0], d[1]) == nil {
			o := w.put(over, ODig, d[0], d[1], 0, 0, single(PaintDigSite(), 9, 10))
			o.Name = "Ash-dark soil"
			o.Flat = true
			_ = i
		}
	}
	return m
}

// populateBarrows: Hollowed beasts den in the vaults, and something guards the deepest room.
func (w *World) populateBarrows() {
	m := w.Maps["barrows"]
	if m == nil {
		return
	}
	for _, a := range w.Actors {
		if a.Mon != nil && a.Map == m && !a.Removed {
			return // still inhabited
		}
	}
	if w.Player != nil && w.Player.Map == m {
		return
	}
	for i := 0; i < 3; i++ {
		w.SpawnWolf(m, m.denX+w.Rng.FRange(-30, 30), m.denY+w.Rng.FRange(-20, 20), true, false, false)
	}
	g := w.SpawnWolf(m, m.guardX, m.guardY, true, true, false)
	g.Name = "Vault-warden"
	g.MaxHP, g.HP = 320, 320
	g.Mon.Dmg = 18
}

// dig: what a dig site gives up.
func (w *World) dig(a *Actor, o *Object) string {
	wp := a.P.Weapon
	if wp != IPickaxe && wp != IAxe && wp != IStonePick && !hasDigger(a) {
		return "The earth here has been turned before. You'd need a pick or a shovel to dig."
	}
	if o.Stage > 0 {
		return "You've dug here already. Nothing more."
	}
	o.Stage = 1
	o.Items = map[ItemID]int{} // remembered as dug
	a.PlayAnim(AnWork, HPick, 1.2)
	tot := 0
	for _, t := range artifactTable {
		tot += t.weight
	}
	roll := w.Rng.Intn(tot)
	var got ItemID
	for _, t := range artifactTable {
		if roll < t.weight {
			got = t.id
			break
		}
		roll -= t.weight
	}
	a.Inv.Add(got, 1)
	w.Float(a.Map, a.X, a.Y-40, "+"+Items[got].Name, 0xe0d0a0)
	a.P.Codex["find:"+Items[got].Name] = true
	more := w.treasureFromBarrow(a)
	if got == IOldBones {
		return "Only old bones. Whoever they were, they've been here a long time." + more
	}
	return "You dig carefully... " + Items[got].Name + ". " + Items[got].Desc + more
}

// DonateFinds gives artifacts to the Archive.
func (w *World) DonateFinds(scholar *Actor) string {
	p := w.Player
	n := 0
	learned := 0
	for _, t := range artifactTable {
		if !isArtifact(t.id) {
			continue
		}
		c := p.Inv.Count(t.id)
		if c == 0 {
			continue
		}
		p.Inv.Take(t.id, c)
		n += c
		p.P.Donated += c
		for i := 0; i < c; i++ {
			if h := w.LoreFor(p); h != nil {
				p.P.LearnLore(h)
				learned++
			}
		}
	}
	if n == 0 {
		return "Bring me anything you find in the ruins. Coins, sherds, seals: everything tells a story."
	}
	r := scholar.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+float64(n)*2)
	r.Respect = math.Min(100, r.Respect+float64(n)*2)
	w.AddFame(float64(n) * 0.5)
	w.Grow(p, "arcana", 0.3*float64(n), 0)
	msg := fmt.Sprintf("%d finds for the collection! Look at this...", n)
	if learned > 0 {
		msg += fmt.Sprintf(" (She tells you what they mean: %d entries added to your chronicle.)", learned)
	}
	if p.P.Donated >= 20 && !p.P.Codex["curator"] {
		p.P.Codex["curator"] = true
		w.ChronicleKind(HPlayer, 2, p.Name+" has given the Archive of Thistledown a collection of Dominion finds.", p.ID)
		msg += " The Archive's Dominion room will bear your name."
	}
	return msg
}

func PaintDigSite() *Img {
	m := e.NewImage(18, 12)
	m.FillEllipse(1, 2, 16, 9, e.Hex(0x5a4030))
	m.FillEllipse(4, 4, 9, 5, e.Hex(0x3a2a20))
	m.Set(3, 3, e.Hex(0x8a7050))
	m.Set(14, 7, e.Hex(0x8a7050))
	return m
}

func paintStairsDown() *Img {
	m := e.NewImage(24, 22)
	m.FillRect(2, 4, 20, 16, e.Hex(0x4a4640))
	for i := 0; i < 4; i++ {
		m.FillRect(4+i, 6+i*3, 16-i*2, 2, e.Shade(e.Hex(0x6a645a), 1-float64(i)*0.15))
	}
	m.FillRect(8, 16, 8, 4, e.Hex(0x0a080a))
	chibiOutline(m)
	return m
}

// artifact defs
func initArtifacts(d func(id ItemID, name string, cat ItemCat, price int, desc string) *ItemDef) {
	d(IDominionCoin, "Dominion coin", CatMisc, 15, "A blackened silver coin with a crowned tower. The Dominion's mint.")
	d(IPotsherd, "Painted potsherd", CatMisc, 5, "A broken piece of a jar, still showing a blue wave pattern.")
	d(IOldBones, "Old bones", CatMisc, 0, "Someone's. Best put them back.")
	d(IBurntScroll, "Burnt scroll", CatMisc, 20, "Half a garrison order, the ink brown with age. The Archive could read it.")
	d(IWatchBadge, "Watchtower badge", CatMisc, 25, "A bronze badge with the tower's sigil, worn by its garrison.")
	d(ISealRing, "Magistrate's seal ring", CatMisc, 60, "A heavy gold ring with a magistrate's seal. Someone important served here.")
	d(IDominionMask, "Dominion death-mask", CatMisc, 150, "A thin gold mask with closed eyes. The Dominion buried its officers in these.")
}

func paintArtifactIcon(id ItemID, m *Img) bool {
	switch id {
	case IDominionCoin:
		m.FillCircle(8, 8, 5, e.Hex(0x5a5a62))
		m.FillCircle(8, 8, 4, e.Hex(0x9a9aa8))
		m.FillRect(7, 5, 2, 6, e.Hex(0x5a5a62))
	case IPotsherd:
		m.FillRect(4, 5, 9, 7, e.Hex(0xc87a4a))
		m.FillRect(5, 7, 7, 1, e.Hex(0x3a6ab0))
	case IOldBones:
		m.FillRect(3, 7, 10, 2, e.Hex(0xe8e0c8))
		m.FillCircle(3, 8, 2, e.Hex(0xe8e0c8))
		m.FillCircle(13, 8, 2, e.Hex(0xe8e0c8))
	case IBurntScroll:
		m.FillRect(4, 3, 8, 10, e.Hex(0xd8c8a0))
		m.FillRect(9, 3, 3, 10, e.Hex(0x3a2a20))
	case IWatchBadge:
		m.FillCircle(8, 8, 5, e.Hex(0xb07a3a))
		m.FillRect(7, 5, 2, 6, e.Hex(0x6a4a2a))
	case ISealRing:
		m.FillCircle(8, 9, 4, e.Hex(0xe0b040))
		m.FillCircle(8, 9, 2, 0)
		m.FillRect(6, 3, 4, 3, e.Hex(0xc08a20))
	case IDominionMask:
		m.FillEllipse(3, 2, 10, 12, e.Hex(0xe8c050))
		m.FillRect(5, 6, 2, 1, e.Hex(0x6a4a10))
		m.FillRect(9, 6, 2, 1, e.Hex(0x6a4a10))
	default:
		return false
	}
	return true
}

var _ = strings.TrimSpace

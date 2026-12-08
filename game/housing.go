package game

import (
	"fmt"
	"strings"
)

// Homes. Buy the Vacant Cottage from Oswin, inherit a house by marriage, or
// share your spouse's. Furniture is made at a workbench as a kit; use the
// kit inside a home of yours to set it down in front of you. Your chairs,
// tables, beds, chests, rugs, lamps and shelves work like anyone else's,
// and you can pick up and rearrange the light ones with G.

const cottagePrice = 300

var furnitureKits = []ItemID{IChairKit, ITableKit, IBedKit, IChestKit, IRugKit, ILampKit, IShelfKit, IBookcaseKit, IStoolKit, IPlantKit}

func isKit(id ItemID) bool {
	for _, k := range furnitureKits {
		if k == id {
			return true
		}
	}
	return false
}

// ownedHome: the building the player is standing in, if it's theirs.
func (w *World) ownedHome(a *Actor) *Building {
	b := w.BuildingAt(a.Map, a.X, a.Y)
	if b == nil {
		return nil
	}
	if b.Owner == a || w.homeOfSpouse(a) == b {
		return b
	}
	return nil
}

// BuyCottage: Oswin sells the deed to the empty house.
func (w *World) BuyCottage(seller *Actor) string {
	p := w.Player
	b := w.buildingNamed("Vacant Cottage")
	if b == nil || b.Owner != nil {
		return "There's no house for sale just now."
	}
	if why := w.ageCan(p, "property"); why != "" {
		return why
	}
	if p.Coins < cottagePrice && !w.Admin.On(CheatInfGold) {
		return fmt.Sprintf("The deed's %d gold. Come back when you have it; I'll not haggle on property.", cottagePrice)
	}
	if !w.Admin.On(CheatInfGold) {
		p.Coins -= cottagePrice
	}
	seller.Coins += cottagePrice
	b.Owner = p
	b.Locked = false
	b.Title = firstName(p.Name) + "'s Cottage"
	w.ChronicleKind(HPlayer, 2, p.Name+" bought the Vacant Cottage and made it a home.", p.ID)
	w.ensureMailbox()
	p.P.TaxSeason = w.Year()*4 + w.Season() // the hearth tax starts next season
	w.AddFame(2)
	msg := "Sold! Here's the key. It's bare, mind: you'll want a bed. The workbench by the smithy will see you right."
	if bye := w.leftHome(); bye != "" {
		w.Message("Leaving home", bye) // family_time.go
	}
	return msg
}

// PlaceKit sets a furniture kit down in front of the player.
func (w *World) PlaceKit(a *Actor, id ItemID) string {
	b := w.ownedHome(a)
	if b == nil {
		return "Furniture goes in a home of your own."
	}
	fx, fy := dirVec(a.Dir)
	tx, ty := a.TileXY()
	nx, ny := tx+int(fx), ty+int(fy)
	m := a.Map
	if m.BldAt(nx, ny) != b.ID || !m.Walkable(nx, ny) || w.objAtTile(m, nx, ny) != nil || ny >= b.Y+b.H-1 {
		return "There's no room there. Face an empty bit of floor."
	}
	if id == IBedKit && (!m.Walkable(nx, ny+1) || w.objAtTile(m, nx, ny+1) != nil || m.BldAt(nx, ny+1) != b.ID || ny+1 >= b.Y+b.H-1) {
		return "A bed needs two tiles of floor, the second towards you."
	}
	if !a.Inv.Take(id, 1) {
		return ""
	}
	o := w.makeFurniture(m, id, nx, ny, a.Dir)
	o.Owner = a
	o.PlacedDir = a.Dir
	w.Sound("pickup", a)
	return "You set down the " + strings.TrimSuffix(Items[id].Name, " kit") + "."
}

// makeFurniture builds the object a kit becomes.
func (w *World) makeFurniture(m *Map, id ItemID, tx, ty, dir int) *Object {
	if v := w.inventionForItem(id); v != nil && v.Kind == "furniture" {
		// someone's own design: the piece it's built from, finished and named
		o := w.makeFurniture(m, v.Base, tx, ty, dir)
		o.Kit, o.Name = id, v.Name
		o.Art = tintArt(o.Art, v.C1)
		return o
	}
	var o *Object
	switch id {
	case IChairKit:
		d := DirDown
		if dir == DirDown {
			d = DirUp
		} else if dir == DirLeft {
			d = DirRight
		} else if dir == DirRight {
			d = DirLeft
		}
		o = w.chair(m, tx, ty, d, nil)
	case ITableKit:
		o = w.table(m, tx, ty, 1, true)
	case IBedKit:
		o = w.bed(m, tx, ty, false, 0x7a5aa8)
	case ICradleKit:
		o = w.cradleObject(m, tx, ty) // cradle.go
	case IChestKit:
		o = w.container(m, OChest, tx, ty, PaintChest(), map[ItemID]int{})
	case IRugKit:
		o = w.put(m, ORug, tx, ty, 0, 0, rugArt(0xa83c3c, 40, 24))
		o.Flat = true
	case ILampKit:
		o = w.put(m, OCandle, tx, ty, 0, 0, single(PaintCandle(), 6, 29))
		o.Light, o.LightC, o.Lit = 70, 0xffc070, true
	case IShelfKit:
		o = w.put(m, OShelf, tx, ty, 1, 1, single(PaintShelf(0, uint32(tx*31+ty)), 17, 57))
		o.useBelow()
	case IBookcaseKit:
		o = w.put(m, OBookshelf, tx, ty, 1, 1, single(PaintBookshelf(uint32(tx*7+ty)), 17, 61))
		o.useBelow()
	case IStoolKit:
		o = w.put(m, OStool, tx, ty, 0, 0, single(PaintStool(), 9, 22))
		o.addSpot(0, 0, DirDown, SpSit)
	case IWardrobeKit:
		o = w.put(m, OWardrobe, tx, ty, 1, 1, single(PaintWardrobe(), 17, 59))
		o.useBelow()
	case ICrockKit:
		o = w.put(m, OCrock, tx, ty, 1, 1, vesselArt(OCrock, false))
		o.useBelow()
	case IBrewBarrelKit:
		o = w.put(m, OBrewBarrel, tx, ty, 1, 1, vesselArt(OBrewBarrel, false))
		o.useBelow()
	case IWashstandKit:
		o = w.put(m, OWashstand, tx, ty, 1, 1, nativeArt(6, 17, paintWashstandN()))
		o.useBelow()
	case IBathtubKit:
		o = w.put(m, OBathtub, tx, ty, 1, 1, nativeArt(12, 12, paintBathtubN()))
		o.useBelow()
	case IFishTubKit:
		o = w.put(m, OFishTub, tx, ty, 1, 1, fishTubArt(0))
		o.useBelow()
	case IBenchKit:
		o = w.put(m, OBench, tx, ty, 1, 1, single(PaintBench(true), 25, 26))
		o.addSpot(-12, -2, DirDown, SpSit).addSpot(12, -2, DirDown, SpSit)
	case IDeskKit:
		o = w.put(m, ODesk, tx, ty, 1, 1, single(PaintDesk(), 26, 38))
		o.useBelow()
	case ICrateKit:
		o = w.container(m, OCrate, tx, ty, PaintCrate(), map[ItemID]int{})
	case ILoomKit:
		o = w.put(m, OLoom, tx, ty, 1, 1, single(PaintLoom(), 17, 49))
		o.useBelow()
	case IStoveKit:
		o = w.put(m, OStove, tx, ty, 1, 1, single(PaintStove(0), 18, 46))
		o.Light, o.LightC, o.Steam = 45, 0xff8a30, true
		o.useBelow()
	default:
		o = w.put(m, OPlant, tx, ty, 0, 0, nativeArt(5, 13, paintPlantN()))
	}
	o.Placed = true
	o.Kit = id
	return o
}

// packUp turns a piece of your furniture back into a kit.
func (w *World) PackUp(a *Actor, o *Object) string {
	if !o.Placed || o.Owner != a {
		return ""
	}
	for _, s := range o.Spots {
		if s.Res != nil {
			return "Someone's using it."
		}
	}
	if (o.Kind == OCrock || o.Kind == OBrewBarrel) && o.Stage > 0 {
		return "Let it finish first."
	}
	if isCage(o) {
		if msg := w.cageTakeDown(a, o); msg != "" {
			return msg
		}
	}
	for id, n := range o.Items {
		a.Inv.Add(id, n)
	}
	a.Inv.Add(o.Kit, 1)
	w.RemoveObject(o)
	return "You pack it up."
}

// FurnitureSave records a placed piece.
type FurnitureSave struct {
	Kit    ItemID
	Map    string
	TX, TY int
	Dir    int
	Items  map[ItemID]int `json:",omitempty"`
	Stage  int            `json:",omitempty"` // days left in a crock or barrel; a gate open; a trough's water; a trap's catch
	HP     float64        `json:",omitempty"` // a fence's soundness
	Foul   bool           `json:",omitempty"` // a barrel not yet scrubbed out
	Text   string         `json:",omitempty"` // a sign's words
	Owner  int            `json:",omitempty"` // a villager's own piece (a family's cradle), not yours
}

func (w *World) saveFurniture() []FurnitureSave {
	var out []FurnitureSave
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			// only what's made again from its kit: fish traps, snares and
			// hives are saved with the traps, ponds with their ponds
			if o.Placed && !o.Hidden && (isKit(o.Kit) || isOutdoorKit(o.Kit) || o.Kit == ILiveTrap || o.Kit == IBundle) {
				fs := FurnitureSave{Kit: o.Kit, Map: m.ID, TX: o.TX, TY: o.TY, Dir: o.PlacedDir, Items: o.Items, Stage: o.Stage, HP: o.HP, Foul: o.Foul}
				if o.Owner != nil && o.Owner != w.Player {
					fs.Owner = o.Owner.ID
				}
				if o.Kind == OSign {
					fs.Text = o.Name
				}
				out = append(out, fs)
			}
		}
	}
	return out
}

func (w *World) loadFurniture(fs []FurnitureSave, owner *Actor) {
	for _, f := range fs {
		m := w.Maps[f.Map]
		if m == nil {
			continue
		}
		var o *Object
		switch {
		case isOutdoorKit(f.Kit) || f.Kit == IBundle:
			o = w.makePenPiece(m, f.Kit, f.TX, f.TY)
			if o == nil {
				continue
			}
		case f.Kit == ILiveTrap:
			o = w.put(m, OLiveTrap, f.TX, f.TY, 0, 0, boxTrapArt(f.Stage != 0))
			o.Placed, o.Kit = true, ILiveTrap
		case isKit(f.Kit):
			o = w.makeFurniture(m, f.Kit, f.TX, f.TY, f.Dir)
		default:
			continue // not furniture (an older save's fish trap): saved elsewhere
		}
		o.Owner = owner
		if f.Owner != 0 {
			if v := w.actorByID(f.Owner); v != nil {
				o.Owner = v // the family's own
			}
		}
		o.PlacedDir = f.Dir
		if f.Items != nil {
			o.Items = f.Items
		}
		o.Stage = f.Stage
		o.Foul = f.Foul
		if o.Kind == OSign {
			o.Name = f.Text
		}
		if o.Kind == ODryRack {
			o.Art = dryRackArt(len(o.Items))
		}
		if f.HP > 0 {
			o.HP = f.HP
		}
		if (o.Kind == OCrock || o.Kind == OBrewBarrel) && len(o.Items) > 0 {
			o.Art = vesselArt(o.Kind, true)
		}
		if o.Kind == OGate && o.Stage == 1 {
			w.setBlock(o, -1) // left open
		}
		if o.Kind == OFence && o.MaxHP > 0 {
			w.restorePieceArt(o)
		}
		w.refreshPenPiece(o)
	}
}

// Display is what a building is called on maps and signs.
func (b *Building) Display() string {
	if b.Title != "" {
		return b.Title
	}
	return b.Name
}

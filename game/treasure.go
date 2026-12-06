package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Treasure maps. Now and then a barrow gives up an old map with it, and
// the caravan master sometimes has one to sell. Read it (use it from the
// hotbar) and its cross goes on your map, roughly, with a note of where it
// seems to be. Somewhere near there a patch of earth has been turned and
// grassed over; find it, and dig it with a pick or an axe in hand.

// TreasureHunt is the map you're following.
type TreasureHunt struct {
	TX, TY int
	Clue   string
}

const treasureMapPrice = 40

func init() {
	Items[ITreasureMap] = &ItemDef{Name: "Old map", Cat: CatQuest, Price: 30, Desc: "A creased map with a cross on it. Read it to see where it points."}
	finishItems(ITreasureMap)
}

func paintTreasureIcon(m *Img, id ItemID) bool {
	if id != ITreasureMap {
		return false
	}
	m.FillRect(2, 3, 12, 10, e.Hex(0xe8d8a8))
	m.FillRect(2, 3, 12, 1, e.Hex(0xc8b888))
	m.Line(4, 10, 8, 6, e.Hex(0x8a7a5a))
	m.Line(9, 5, 12, 8, e.Hex(0xc83a3a))
	m.Line(12, 5, 9, 8, e.Hex(0xc83a3a))
	return true
}

var treasureArt *Art

// PaintTurnedEarth: a patch dug and grassed over, easy to miss.
func PaintTurnedEarth() *Img {
	m := e.NewImage(20, 10)
	m.FillEllipse(1, 1, 18, 8, e.Hex(0x6a5a3a))
	m.FillEllipse(3, 2, 14, 5, e.Hex(0x8a7448))
	for _, p := range [][2]int{{4, 3}, {9, 2}, {14, 4}, {7, 6}} {
		m.Set(p[0], p[1], e.Hex(0x4a9a3a))
	}
	return m
}

// treasureSpot: somewhere quiet, well out of the village.
func (w *World) treasureSpot() (int, int, bool) {
	m := w.Over
	r := w.amb()
	for tries := 0; tries < 400; tries++ {
		tx, ty := 4+r.Intn(m.W-8), 4+r.Intn(m.H-8)
		if math.Hypot(float64(tx)-60, float64(ty)-45.5) < 26 {
			continue
		}
		if m.At(tx, ty) != TGrass || !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || w.objAt(m, tx, ty) {
			continue
		}
		return tx, ty, true
	}
	return 0, 0, false
}

// treasureClue: where the cross seems to be, in words.
func (w *World) treasureClue(tx, ty int) string {
	m := w.Over
	dx, dy := float64(tx)-60, float64(ty)-45.5
	dir := ""
	if dy < -math.Abs(dx)*0.4 {
		dir = "north"
	} else if dy > math.Abs(dx)*0.4 {
		dir = "south"
	}
	if dx > math.Abs(dy)*0.4 {
		dir += "east"
	} else if dx < -math.Abs(dy)*0.4 {
		dir += "west"
	}
	far := "a good walk"
	if math.Hypot(dx, dy) > 45 {
		far = "a long way"
	}
	water, trees := false, 0
	for y := ty - 4; y <= ty+4; y++ {
		for x := tx - 4; x <= tx+4; x++ {
			if m.In(x, y) && m.At(x, y).IsWater() {
				water = true
			}
		}
	}
	for _, o := range m.Objects {
		if o.Kind == OTree && iabs(o.TX-tx) <= 3 && iabs(o.TY-ty) <= 3 {
			trees++
		}
	}
	where := "in open ground"
	switch {
	case water:
		where = "near water"
	case trees >= 5:
		where = "among the trees"
	case trees >= 2:
		where = "at the edge of a wood"
	}
	return fmt.Sprintf("%s %s of the village, %s", capFirst(far), dir, where)
}

// ReadTreasureMap: the cross goes on your map.
func (w *World) ReadTreasureMap(p *Actor) string {
	pd := p.P
	if pd.Treasure != nil {
		return "You're already following one map. " + pd.Treasure.Clue + "."
	}
	tx, ty, ok := w.treasureSpot()
	if !ok {
		return "The map's too faded to read."
	}
	p.Inv.Take(ITreasureMap, 1)
	pd.Treasure = &TreasureHunt{TX: tx, TY: ty, Clue: w.treasureClue(tx, ty)}
	w.placeTreasure(tx, ty)
	// the cross is only roughly drawn
	mx := tx + w.amb().Intn(7) - 3
	my := ty + w.amb().Intn(7) - 3
	if i := pd.AddMark(w.Over.ID, mx, my, "X marks the spot (roughly)"); i >= 0 {
		pd.FollowMark(i)
	}
	return "You smooth the map out. " + pd.Treasure.Clue + ". You mark the cross on your own map."
}

func (w *World) placeTreasure(tx, ty int) {
	if treasureArt == nil {
		treasureArt = single(PaintTurnedEarth(), 10, 8)
	}
	o := w.put(w.Over, OTreasure, tx, ty, 0, 0, treasureArt)
	o.Flat = true
}

// DigTreasure: what's under the turned earth.
func (w *World) DigTreasure(a *Actor, o *Object) string {
	pd := a.P
	if pd.Treasure == nil || pd.Treasure.TX != o.TX || pd.Treasure.TY != o.TY {
		return ""
	}
	wp := pd.Weapon
	if wp != IPickaxe && wp != IAxe {
		return "Someone's dug here and filled it in. You'll want a pick or an axe in hand."
	}
	a.PlayAnim(AnWork, HPick, 1.2)
	w.RemoveObject(o)
	clue := pd.Treasure.Clue
	pd.Treasure = nil
	if i := pd.MarkNear(w.Over.ID, o.TX, o.TY, 5); i >= 0 {
		pd.RemoveMark(i)
	}
	coins := 40 + w.amb().Intn(81)
	a.Coins += coins
	var got ItemID
	switch r := w.amb().Float(); {
	case r < 0.05:
		got = IRelicShard
	case r < 0.08:
		got = IBloomSteel
	case r < 0.3:
		got = ISilverRing
	case r < 0.5:
		got = ICrystal
	case r < 0.7:
		got = IRing
	default:
		got = IBook
	}
	a.Inv.Add(got, 1)
	w.AddFame(1)
	w.ChronicleKind(HPlayer, 1, a.Name+" dug up a buried strongbox, "+strings.ToLower(clue)+".", a.ID)
	w.Sound("coin", a)
	w.Emit(a.Map, PStar, o.X, o.Y-10, 10, 16, 0xffe060)
	return fmt.Sprintf("Your pick strikes wood: an old strongbox! %d gold, and %s.", coins, aOrAn(strings.ToLower(Items[got].Name)))
}

// treasureFromBarrow: digging a barrow sometimes turns up a map too.
func (w *World) treasureFromBarrow(a *Actor) string {
	if a.P.Treasure != nil || a.Inv.Count(ITreasureMap) > 0 || !w.amb().Chance(0.12) {
		return ""
	}
	a.Inv.Add(ITreasureMap, 1)
	return " Folded beneath it: an old map with a cross on it."
}

// BuyTreasureMap: the caravan master has one to sell.
func (w *World) BuyTreasureMap(seller *Actor) string {
	p := w.Player
	if p.Coins < treasureMapPrice {
		return fmt.Sprintf("%d gold for the map. No? Suit yourself.", treasureMapPrice)
	}
	p.Coins -= treasureMapPrice
	seller.Coins += treasureMapPrice
	p.Inv.Add(ITreasureMap, 1)
	w.markPost("mapsold", w.today1())
	return "Got it off a gravedigger in Kingsbridge. Says there's a strongbox at the cross. If there's not, you never bought it from me."
}

// caravanHasMap: one map per visit, and not while you're following one.
func (w *World) caravanHasMap() bool {
	p := w.Player
	sold := w.postOnce("mapsold")
	return p.P.Treasure == nil && p.Inv.Count(ITreasureMap) == 0 && (sold == 0 || sold < w.today1()-2)
}

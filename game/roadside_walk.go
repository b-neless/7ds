package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Stretching your legs on the road (LIFE §84). When the coach or the
// caravan stops for the night at a road's stop, you can get down and
// walk about it. What stands there is what the road's traffic has built
// (a campsite by a spring, a well with a trough, a guide post at the
// crossroads, an inn, stables, a roadside market), and each does its
// job: the spring and the well for water, the guide post for the way and
// the days still to go, the inn for supper, the stables where the team
// is rested, the market for food at the nearer town's prices. The coach
// stands in the road, and climbing back aboard takes you back to the
// journey.

// roadsideStop: the stop the journey's at tonight (as travelDay has it).
func (w *World) roadsideStop(j *Journey) string {
	if len(j.Stops) == 0 {
		return ""
	}
	return j.Stops[(j.Day+len(j.Stops)-1)%len(j.Stops)]
}

// WalkRoadside: down from the coach at the stop.
func (w *World) WalkRoadside() string {
	p := w.Player
	j := p.P.Journey
	if j == nil || len(j.Stops) == 0 {
		return "There's nothing here but the road."
	}
	if s := w.service(j.Passage); s != nil && (s.Kind == "ship" || s.Kind == "sending") {
		return "Not from here."
	}
	var m *Map
	if w.serviceKind(j) == "ferry" {
		m = w.buildLanding(j)
	} else {
		m = w.buildRoadside(j)
	}
	x, y := m.townSpawn[0], m.townSpawn[1]
	if p.P.Walking == "road" && p.P.WalkX > 0 && m.Walkable(int(p.P.WalkX/TS), int(p.P.WalkY/TS)) {
		x, y = p.P.WalkX, p.P.WalkY
	}
	p.P.Walking = "road"
	p.P.WalkX, p.P.WalkY = 0, 0
	w.Teleport(p, m, x, y)
	p.Invisible = 0
	w.townFolk = nil
	if w.serviceKind(j) == "ferry" {
		return fmt.Sprintf("You wait at the landing below %s for the ferry over to %s.", j.From, j.To)
	}
	return fmt.Sprintf("You climb down at the stop on the road from %s to %s: %s.", j.From, j.To, w.roadsideStop(j))
}

// buildRoadside lays out the stop: the road, and what's been built by it.
func (w *World) buildRoadside(j *Journey) *Map {
	w.dropTownMap()
	W, H := 44, 26
	m := NewMap(townMapID, "The road to "+j.To, W, H, TGrass)
	m.Transient = true
	m.Town = "road"
	m.facAt = make([]int16, W*H)
	for i := range m.facAt {
		m.facAt[i] = -1
	}
	w.AddMap(m)
	r := w.townRng(&Settlement{Name: j.From + ">" + j.To})
	m.Seed = uint32(r.Intn(1 << 30))
	tl := &townLay{w: w, m: m, s: &Settlement{Name: "road", Kind: "hamlet"}, r: r, mainY: 12, paved: TDirt}
	roadY := 12
	m.Fill(0, roadY, W, 3, TDirt)
	// tonight's stop, and the stables with the inn they belong to
	stop := w.roadsideStop(j)
	stables := false
	for _, b := range j.Stops {
		stables = stables || strings.Contains(b, "stables")
	}
	has := func(s string) bool {
		return strings.Contains(stop, s) || s == "stables" && strings.Contains(stop, "inn") && stables
	}
	// the coach, waiting in the road
	c := w.put(m, OProp, 20, roadY+1, 2, 1, single(PaintCart(), 34, 44))
	c.Name, c.Town = "Your "+serviceKinds[w.serviceKind(j)], "road:aboard"
	if has("inn") {
		st := tl.style(BTavern, SignMug)
		st.Facade, st.Lanterns = 3, true
		w.facade(m, "The roadside inn", BTavern, 6, roadY-8, 10, 8, []int{5}, []int{1, 8}, st)
		sg := w.put(m, OProp, 11, roadY, 0, 0, single(PaintSign(), 12, 30))
		sg.Name, sg.Town = "The roadside inn", "road:inn"
		if has("stables") {
			sst := tl.style(BFarmhouse, 0)
			sst.Roof = 1
			w.facade(m, "Stables", BFarmhouse, 18, roadY-7, 8, 7, []int{4}, []int{1, 6}, sst)
			sg := w.put(m, OProp, 22, roadY, 0, 0, single(PaintSign(), 12, 30))
			sg.Name, sg.Town = "The stables", "road:stables"
		}
	}
	if has("well") {
		o := w.put(m, OProp, 30, roadY+4, 2, 1, single(PaintWell(), 26, 60))
		o.Name, o.Town = "Well", "road:water"
		tr := w.put(m, OProp, 33, roadY+4, 1, 1, single(PaintTrough(true, false), 13, 13))
		tr.Name = "Trough"
	}
	if has("guide post") {
		m.Fill(28, 0, 3, roadY, TDirt) // the crossroads
		gp := w.put(m, OProp, 31, roadY-1, 0, 0, single(PaintSign(), 12, 30))
		gp.Name, gp.Town = "Guide post", "road:guide"
	}
	if has("campsite") {
		m.Fill(4, roadY+5, 8, 5, TDirt)
		fr := w.put(m, OProp, 7, roadY+7, 0, 0, single(paintFireRing(), 14, 10))
		fr.Name, fr.Flat = "Fire ring", true
		for y := roadY + 6; y <= roadY+8; y++ {
			m.Set(12, y, TWater) // the spring
		}
		sp := w.put(m, OProp, 13, roadY+7, 0, 0, single(PaintStake(), 3, 14))
		sp.Name, sp.Town = "The spring", "road:water"
	}
	if has("shelter") {
		sh := w.put(m, OProp, 36, roadY+5, 2, 1, nativeArt(18, 31, PaintShelter(2, false)))
		sh.Name, sh.Town = "Rest shelter", "road:shelter"
	}
	if has("market") {
		cols := []uint32{0xd0a040, 0x4a8a4a, 0xb83c3c}
		for i := 0; i < 3; i++ {
			o := w.put(m, OProp, 34+i*3, roadY-2, 2, 1, &Art{Frames: []*Img{PaintStall(cols[i], i, 0), PaintStall(cols[i], i, 1)}, OX: 38, OY: 64})
			o.Name, o.Town, o.AnimRate = "Roadside stall", "road:market", 0.7
		}
	}
	tl.scenery(22, 1, H-1)
	m.townSpawn = [2]float64{float64(22*TS + TS/2), float64((roadY+2)*TS + TS/2)}
	BakeGround(m)
	return m
}

// serviceKind: what you're travelling by.
func (w *World) serviceKind(j *Journey) string {
	if s := w.service(j.Passage); s != nil {
		return s.Kind
	}
	return "coach"
}

// roadAction: what you can do at a place by the road.
func (w *World) roadAction(a *Actor, o *Object) string {
	j := a.P.Journey
	if j == nil || a != w.Player {
		return ""
	}
	switch o.Town {
	case "road:aboard":
		return "Climb back aboard"
	case "road:inn":
		return "Supper at the roadside inn (2 coins)"
	case "road:stables":
		return "Look in at the stables"
	case "road:water":
		return "Drink from the " + strings.ToLower(o.Name)
	case "road:guide":
		return "Read the guide post"
	case "road:market":
		return "Buy food for the road (2 coins)"
	case "road:shelter":
		return "Rest a while in the shelter"
	case "road:bell":
		return "Ring the ferry bell"
	}
	return ""
}

// UseRoad: doing it.
func (w *World) UseRoad(a *Actor, o *Object) string {
	p := a.P
	j := p.Journey
	if j == nil {
		return ""
	}
	switch o.Town {
	case "road:aboard":
		w.leaveStreets()
		return ""
	case "road:inn":
		if a.Coins < 2 {
			return "Supper's two coins. You haven't got them."
		}
		a.Coins -= 2
		p.Needs.Hunger = math.Min(100, p.Needs.Hunger+45)
		p.Needs.Thirst = 100
		return "A bowl of stew and a heel of bread by the inn's fire, among drovers and carters."
	case "road:stables":
		team := "the coach's team"
		if w.serviceKind(j) == "caravan" {
			team = "the caravan's mules"
		}
		return fmt.Sprintf("The ostler's rubbing down %s for the morning; fresh horses wait in the end stalls for the coaches the other way.", team)
	case "road:water":
		p.Needs.Thirst = 100
		if msg := w.FillFlasks(a, true); msg != "" {
			w.Toast(msg, 0xa0d0ff)
		}
		p.Needs.Hygiene = math.Min(100, p.Needs.Hygiene+20)
		return "Cold, clean water. You fill up for the road."
	case "road:guide":
		left := max(0, j.Days+j.Delay-j.Day)
		home := ""
		if h := w.Realm.Home(); h != nil && j.To != h.Name && j.From != h.Name {
			home = fmt.Sprintf(" An older arm, half its letters gone, points the long way to %s.", h.Name)
		}
		return fmt.Sprintf("Arms pointing to %s and %s. By the drivers' reckoning, %d more day%s to %s.%s", j.From, j.To, left, map[bool]string{true: "", false: "s"}[left == 1], j.To, home)
	case "road:shelter":
		p.Needs.Energy = math.Min(100, p.Needs.Energy+30)
		w.takeTime(60)
		return "You sit an hour under the shelter's roof, out of the sun and the rain, and watch the road."
	case "road:bell":
		s := w.service(j.Passage)
		if s == nil {
			return ""
		}
		return fmt.Sprintf("The bell clangs over the water. %s puts his head out of the hut: \"The ferry goes at %d o'clock, and not before!\"", firstName(s.Operator), int(s.Hour))
	case "road:market":
		if a.Coins < 2 {
			return "Two coins a loaf. You haven't got them."
		}
		a.Coins -= 2
		a.Inv.Add(IBread, 1)
		return "A loaf from the stall, still warm from someone's oven."
	}
	return ""
}

// buildLanding: a ferry's landing: the shore, the jetty out over the
// water, the ferry moored at its end, the ferryman's hut and his bell.
func (w *World) buildLanding(j *Journey) *Map {
	w.dropTownMap()
	W, H := 40, 26
	m := NewMap(townMapID, "The ferry landing below "+j.From, W, H, TGrass)
	m.Transient = true
	m.Town = "road"
	m.facAt = make([]int16, W*H)
	for i := range m.facAt {
		m.facAt[i] = -1
	}
	w.AddMap(m)
	r := w.townRng(&Settlement{Name: "ferry:" + j.From + ">" + j.To})
	m.Seed = uint32(r.Intn(1 << 30))
	tl := &townLay{w: w, m: m, s: &Settlement{Name: "landing", Kind: "hamlet"}, r: r, mainY: 10, paved: TDirt}
	// the river across the south, the near bank, and the track down
	for y := 15; y < H; y++ {
		for x := 0; x < W; x++ {
			if y >= 18 {
				m.Set(x, y, TDeep)
			} else {
				m.Set(x, y, TWater)
			}
		}
	}
	m.Fill(0, 13, W, 2, TSand)
	m.Fill(18, 0, 3, 13, TDirt)
	// the jetty, out over the water
	for y := 13; y < 20; y++ {
		m.Set(19, y, TBridge)
		m.Set(20, y, TBridge)
	}
	ferry := w.put(m, OProp, 21, 19, 0, 0, single(raftImg(), 15, 8))
	ferry.Name, ferry.Town = "The ferry", "road:aboard"
	st := tl.style(BCabin, 0)
	st.Wall, st.Roof = 2, 1
	w.facade(m, "The ferryman's hut", BCabin, 24, 6, 7, 6, []int{3}, []int{1, 5}, st)
	bell := w.put(m, OProp, 22, 12, 0, 0, single(paintBellPost(), 13, 50))
	bell.Name, bell.Town = "Ferry bell", "road:bell"
	tl.scenery(10, 1, 12)
	m.townSpawn = [2]float64{float64(19*TS + TS/2), float64(11*TS + TS/2)}
	BakeGround(m)
	return m
}

// paintBellPost: a bell hung from a post's arm, to call the ferryman.
func paintBellPost() *Img {
	img := e.NewImage(30, 52)
	post := e.Hex(0x6a4a2e)
	img.FillRect(11, 6, 5, 46, post)
	img.FillRect(11, 4, 18, 4, post)
	img.Draw(PaintBell(), 10, 8)
	img.Outline(cOutline)
	return img
}

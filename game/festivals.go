package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Seasonal festivals. On the fifth day of each season the village keeps a
// festival from nine bells until evening: the square is dressed for it,
// everyone who can comes, and there is a contest the player may enter (or
// not; someone wins it either way, and the village remembers who).

var FestivalNames = [4]string{"the Blossom Fair", "the Midsummer Games", "the Harvest Supper", "Longnight"}

var contestNames = [4]string{"flower-crown contest", "footrace", "supper contest", ""}

const festivalDay = 5

// FestivalToday is the season whose festival it is today, or -1.
func (w *World) FestivalToday() int {
	if w.SeasonDay() == festivalDay {
		return w.Season()
	}
	return -1
}

// FestivalName is what the gathering in the square is called right now.
func (w *World) FestivalName() string {
	if f := w.FestivalToday(); f >= 0 {
		return FestivalNames[f]
	}
	return "the Restday festival"
}

// festivalHours: big festivals run all day; Restday has its evening dance.
func (w *World) festivalHours() bool {
	h := w.Hour()
	if f := w.FestivalToday(); f >= 0 {
		end := 21.0
		if f == 1 {
			end = midsummerEnd // the fire, after the Games
		}
		return h >= 9 && h < end && (!w.Weather.Raining() || f == 3)
	}
	return w.IsRestDay() && h >= 17 && h < 22 && !w.Weather.Raining()
}

func (w *World) festJudge() *Actor {
	if a := w.ByName["Nanette Fairweather"]; a != nil && a.NPC != nil && !a.NPC.Dead && !a.Removed {
		return a
	}
	// someone else steps up: the oldest villager there is
	var best *Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.Map == w.Over && a.NPC.Role != RoleChild && (best == nil || a.NPC.Born < best.NPC.Born) {
			best = a
		}
	}
	return best
}

// rival is the best of the villagers in today's contest: who, and their score.
func (w *World) rival() (*Actor, float64) {
	f := w.FestivalToday()
	if f < 0 || f == 3 {
		return nil, 0
	}
	r := e.NewRand(w.Seed ^ uint64(w.dayIndex()+7)*2654435761)
	var pool []*Actor
	for _, a := range w.Actors {
		if a.NPC != nil && !a.NPC.Dead && !a.Removed && a.Map == w.Over && a.NPC.Role != RoleChild && a != w.festJudge() {
			pool = append(pool, a)
		}
	}
	if len(pool) == 0 {
		return nil, 0
	}
	best := pool[r.Intn(len(pool))]
	if f == 2 {
		if h := w.ByName["Hettie Crumb"]; h != nil && !h.Removed && h.NPC != nil && !h.NPC.Dead {
			best = h // the baker always enters
		}
	}
	return best, r.FRange(0.85, 0.95)
}

// raceRoute: from the judge's table to the chapel door and back.
func (w *World) raceRoute() (sx, sy, cx, cy float64) {
	sx, sy = tileCenter(60, 45)
	if ch := w.BuildingByKind(BChapel); ch != nil {
		x, y := ch.Outside()
		cx, cy = tileCenter(x, y+1)
	} else {
		cx, cy = tileCenter(80, 30)
	}
	return
}

// Race is the footrace in progress.
type Footrace struct {
	T        float64
	Turned   bool
	Best     float64
	Rival    string
	Finished bool
}

func (w *World) contestEntered() bool { return w.Player.P.FestEntered == w.dayIndex() }

// EnterContest: the player's entry, judged on the spot (or, for the race, run).
func (w *World) EnterContest(judge *Actor) string {
	p := w.Player
	f := w.FestivalToday()
	if f < 0 || !w.Festival {
		return "There's no contest today."
	}
	if f == 3 {
		return "No contests at Longnight. Just lanterns, and gifts, and keeping each other warm."
	}
	if w.contestEntered() {
		return "You've had your turn this year! Let someone else have a go."
	}
	if w.FestJudged == w.dayIndex() {
		return "The " + contestNames[f] + " is decided for this year."
	}
	riv, k := w.rival()
	rname := "nobody"
	if riv != nil {
		rname = riv.Name
	}
	switch f {
	case 0: // flowers
		n := min(8, p.Inv.Count(IFlowers))
		if n == 0 {
			return "A flower crown wants flowers, dear. Bring some from the meadows."
		}
		p.Inv.Take(IFlowers, n)
		p.P.FestEntered = w.dayIndex()
		mine := float64(n)*10 + w.Rng.FRange(0, 6)
		theirs := 30 + 40*k
		return w.contestResult(mine > theirs, rname, fmt.Sprintf("Your crown of %d blooms", n))
	case 2: // a dish
		best, bv := INone, 0.0
		for id, c := range p.Inv.Items {
			it := Items[id]
			if c > 0 && it != nil && it.Cat == CatFood && (float64(it.Price) > bv || float64(it.Price) == bv && bv > 0 && id < best) {
				best, bv = id, float64(it.Price)
			}
		}
		if best == INone {
			return "Bring a dish for the table and we'll judge it with the rest."
		}
		p.Inv.Take(best, 1)
		p.P.FestEntered = w.dayIndex()
		mine := bv*2 + p.P.Skill("cooking")*0.6 + w.Rng.FRange(0, 8)
		theirs := 20 + 40*k
		return w.contestResult(mine > theirs, rname, "Your "+Items[best].Name)
	case 1: // the race
		if p.Riding != nil {
			return "On foot, if you please!"
		}
		sx, sy, cx, cy := w.raceRoute()
		if dist(p.X, p.Y, sx, sy) > 4*TS {
			return "Come to the table at the start line first."
		}
		d := 2 * dist(sx, sy, cx, cy)
		walk := d / p.Speed
		w.Race = &Footrace{Best: walk * k, Rival: rname}
		p.P.FestEntered = w.dayIndex()
		w.Toast("Go! To the chapel door and back!", 0xffe060)
		return fmt.Sprintf("Ready... %s ran it in %.1f seconds. Off you go!", firstName(rname), w.Race.Best)
	}
	return ""
}

func (w *World) contestResult(won bool, rival, what string) string {
	p := w.Player
	f := w.FestivalToday()
	w.FestJudged = w.dayIndex()
	if won {
		// the prize is what's in the judge's hat, up to forty
		prize := 40
		if j := w.festJudge(); j != nil {
			prize = min(40, j.Coins)
			j.Coins -= prize
		}
		p.Coins += prize
		w.AddFame(3)
		p.P.FestWins++
		w.festNews(p, fmt.Sprintf("%s won the %s at %s.", p.Name, contestNames[f], FestivalNames[f]))
		return fmt.Sprintf("%s takes the prize! %d gold, and the whole square cheering.", what, prize)
	}
	if r := w.ByName[rival]; r != nil {
		w.festNews(r, fmt.Sprintf("%s won the %s at %s.", rival, contestNames[f], FestivalNames[f]))
	}
	return fmt.Sprintf("%s is very fine, but %s wins it this year. There's always next year.", what, rival)
}

// festNews: the chronicle and the square remember who won.
func (w *World) festNews(who *Actor, text string) *Event {
	ev := w.NewEvent(EvFestival, who, nil, "square", 0.45, false)
	ev.Text = text
	for _, a := range w.Actors {
		if a.NPC != nil && !a.Removed && a.Map == w.Over && (w.Player == nil || dist(a.X, a.Y, w.Player.X, w.Player.Y) < 20*TS) {
			a.NPC.Knows[ev.ID] = true
		}
	}
	kind := HGeneral
	if who == w.Player && who != nil {
		kind = HPlayer
	}
	w.ChronicleKind(kind, 1, text, who.ID)
	return ev
}

// updateRace times the runner.
func (w *World) updateRace(dt float64) {
	r := w.Race
	if r == nil || r.Finished {
		return
	}
	p := w.Player
	r.T += dt
	sx, sy, cx, cy := w.raceRoute()
	if !r.Turned && p.Map == w.Over && dist(p.X, p.Y, cx, cy) < 2*TS {
		r.Turned = true
		w.Toast("Turn! Back to the square!", 0xffe060)
	}
	if r.Turned && p.Map == w.Over && dist(p.X, p.Y, sx, sy) < 2.5*TS {
		r.Finished = true
		won := r.T < r.Best
		msg := w.contestResult(won, r.Rival, fmt.Sprintf("%.1f seconds!", r.T))
		w.pendingMsgs = append(w.pendingMsgs, [2]string{"Footrace", msg})
		w.Race = nil
		return
	}
	if r.T > r.Best*3 || p.Riding != nil || p.KO || !w.Festival {
		w.Race = nil
		w.Toast("You drop out of the race.", 0xc8c0b0)
	}
}

// festivalEnds: if nobody beat them, the villagers' best wins.
func (w *World) festivalEnds() {
	f := w.FestivalToday()
	if f < 0 || f == 3 || w.FestJudged == w.dayIndex() {
		return
	}
	w.FestJudged = w.dayIndex()
	if riv, _ := w.rival(); riv != nil {
		w.festNews(riv, fmt.Sprintf("%s won the %s at %s.", riv.Name, contestNames[f], FestivalNames[f]))
	}
}

// dressSquare puts up (or takes down) the festival's decorations.
func (w *World) dressSquare(on bool) {
	for _, o := range w.festObjs {
		w.RemoveObject(o)
	}
	w.festObjs = nil
	f := w.FestivalToday()
	if !on || f < 0 {
		return
	}
	m := w.Over
	add := func(o *Object) {
		if o != nil {
			w.festObjs = append(w.festObjs, o)
		}
	}
	free := func(x, y int) bool { return m.Walkable(x, y) && w.objAtTile(m, x, y) == nil }
	cols := [4]uint32{0xf0a0c8, 0x50a0e0, 0xe08030, 0xe0e8ff}
	for _, p := range [][2]int{{54, 41}, {66, 41}, {54, 49}, {66, 49}} {
		if free(p[0], p[1]) {
			c := cols[f]
			o := w.put(m, OBanner, p[0], p[1], 0, 0, &Art{Frames: []*Img{PaintBanner(c, 0), PaintBanner(c, 1), PaintBanner(c, 2), PaintBanner(c, 3)}, OX: 5, OY: 66})
			o.AnimRate = 5
			o.Name = "Festival banner"
			add(o)
		}
	}
	switch f {
	case 0, 2:
		for x := 57; x <= 63; x += 3 {
			if free(x, 43) && free(x+1, 43) {
				img := PaintTable(2*TS-4, false)
				t := w.put(m, OTable, x, 43, 2, 1, single(img, img.W/2, 38))
				t.Name = "Festival table"
				add(t)
			}
		}
	case 3:
		fx, fy, ok := 60, 45, false
		for r := 0; r < 4 && !ok; r++ {
			for dy := -r; dy <= r && !ok; dy++ {
				for dx := -r; dx <= r && !ok; dx++ {
					if free(60+dx, 45+dy) && free(61+dx, 45+dy) && free(59+dx, 45+dy) {
						fx, fy, ok = 60+dx, 45+dy, true
					}
				}
			}
		}
		if ok {
			fire := w.put(m, OCampfire, fx, fy, 1, 1, &Art{Frames: []*Img{PaintBonfire(0), PaintBonfire(1), PaintBonfire(2), PaintBonfire(3)}, OX: 22, OY: 50})
			fire.AnimRate = 8
			fire.Light, fire.LightC, fire.Lit = 160, 0xffa040, true
			fire.Name = "Longnight bonfire"
			add(fire)
		}
		w.hangLanterns(add)
	}
	if f == 1 {
		_, _, cx, cy := w.raceRoute()
		tx, ty := int(cx)/TS+1, int(cy)/TS
		if free(tx, ty) {
			o := w.put(m, OBanner, tx, ty, 0, 0, &Art{Frames: []*Img{PaintBanner(0xffd040, 0), PaintBanner(0xffd040, 1), PaintBanner(0xffd040, 2), PaintBanner(0xffd040, 3)}, OX: 5, OY: 66})
			o.AnimRate = 5
			o.Name = "Turning post"
			add(o)
		}
	}
}

// longnightGifts: friends nearby press a small gift on you, once each.
func (w *World) longnightGifts() {
	if w.FestivalToday() != 3 || !w.Festival || w.Player == nil || w.Player.P == nil {
		return
	}
	p := w.Player
	day := w.dayIndex()
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Removed || n.Dead || a.Map != p.Map || n.GiftDay == day || a.Sleeping || a.KO {
			continue
		}
		if dist(a.X, a.Y, p.X, p.Y) > 3*TS || n.R(p.ID).Aff < 35 {
			continue
		}
		n.GiftDay = day
		gift := IBread
		if len(n.Likes) > 0 {
			gift = n.Likes[0]
		}
		if gift == IAle && a.Sheet != nil && a.Sheet.Look.Child {
			gift = IApple
		}
		p.Inv.Add(gift, 1)
		a.FaceToward(p.X, p.Y)
		a.Say(pickStr(w, "For Longnight! Keep warm.", "A little something. Happy Longnight.", "Here. It's Longnight, isn't it?"), 4)
		w.Toast(firstName(a.Name)+" gives you "+Items[gift].Name+".", 0xe0e8ff)
		w.Emit(a.Map, PHeart, a.X, a.Y-30, 0, 2, 0)
	}
}

// festivalMorning: the day's business before the square fills.
func (w *World) festivalMorning() {
	f := w.FestivalToday()
	if f < 0 {
		if w.SeasonDay() == festivalDay-1 {
			nxt := w.Season()
			what := map[int]string{0: "Bring flowers for the crown contest!", 1: "Footrace at the start line by the square, and the Midsummer fire at dusk!", 2: "Bring your best dish for the supper contest!", 3: "Lanterns, a bonfire, and gifts for friends."}[nxt]
			w.PostNotice(fmt.Sprintf("Tomorrow: %s, in the square from nine bells. %s", FestivalNames[nxt], what))
		}
		return
	}
	ev := w.NewEvent(EvFestival, nil, nil, "square", 0.4, false)
	ev.Text = "It's " + FestivalNames[f] + " today."
	for _, a := range w.Actors {
		if a.NPC != nil {
			a.NPC.Knows[ev.ID] = true
		}
	}
	// the prize purse: everyone who can spare a couple of pennies puts
	// them in the judge's hat in the morning
	if j := w.festJudge(); f != 3 && j != nil {
		for _, a := range w.Actors {
			n := a.NPC
			if n == nil || a == j || a.Removed || n.Dead || n.Away != "" || isChild(a) || a.Coins < 6 {
				continue
			}
			give := 2 + int(2*n.Tr.Generous)
			a.Coins -= give
			j.Coins += give
		}
	}
	if f == 3 {
		// friends exchange gifts among themselves
		for _, a := range w.Actors {
			if a.NPC == nil || a.Removed || a.NPC.Dead {
				continue
			}
			for id, r := range a.NPC.Rel {
				if r.Aff > 30 && (w.Player == nil || id != w.Player.ID) {
					r.Aff = math.Min(100, r.Aff+3)
				}
			}
		}
	}
}

func (g *Game) drawRace(fb *Img) {
	r := g.W.Race
	if r == nil {
		return
	}
	s := fmt.Sprintf("%.1f s   (to beat: %.1f)", r.T, r.Best)
	if !r.Turned {
		s += "   to the chapel door"
	} else {
		s += "   back to the square!"
	}
	tw := e.TextWidth(s) + 12
	darkPanel(fb, ScreenW/2-tw/2, 24, tw, 14)
	fb.TextCentered(ScreenW/2, 27, s, e.Hex(0xffe060), 1)
}

// PaintBonfire: the Longnight fire, a stacked pyre with tall flames.
func PaintBonfire(frame int) *Img {
	m := e.NewImage(44, 56)
	// stones
	for i := 0; i < 9; i++ {
		a := float64(i) / 9 * math.Pi * 2
		m.FillCircle(22+int(math.Cos(a)*16), 48+int(math.Sin(a)*5), 3, e.Hex(0x8a847a))
	}
	// leaning logs
	for i := 0; i < 5; i++ {
		x := 10 + i*6
		m.ThickLine(x, 50, 22, 22, 3, e.Shade(e.Hex(0x6a4428), 0.8+0.1*float64(i%2)))
	}
	// flames
	ph := float64(frame) * 1.7
	for i := 0; i < 7; i++ {
		fx := 14 + i*3
		h := 16 + int(8*math.Abs(math.Sin(ph+float64(i)*1.3)))
		m.FillEllipse(fx-3, 44-h, 7, h, e.Hex(0xe05020))
		m.FillEllipse(fx-2, 46-h*3/4, 5, h*3/4, e.Hex(0xf0a030))
		m.FillEllipse(fx-1, 48-h/2, 3, h/2, e.Hex(0xfff0a0))
	}
	chibiOutline(m)
	return m
}

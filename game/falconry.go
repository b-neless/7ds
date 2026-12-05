package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Falconry. The caravan master can bring you a young hawk from the
// Kingsbridge mews if you've a falconer's glove to take her on (made at
// the bench from a deer hide): a kestrel, cheap and gentle, a learner's
// bird that hunts mice in the meadows and brings you nothing but
// practice; or a goshawk, the cook's hawk, dear, nervous and hard to
// train, that takes rabbits.
//
// She has to be made. First manning: carry her on your fist through the
// day, among people, until she sits quiet (it takes days). Then the lure,
// a day at a time: she learns to come to it on a line, then free. Once
// she comes back when you call, she's flying free, and once she's come
// back to you on a few days she's entered, and will hunt.
//
// Use the glove (it sits on your hotbar like any tool) for what she
// needs next: carry her, swing the lure, feed her, cast her off or call
// her down, or put her in her mews (a yard piece) to rest. Flying free
// she circles over you; a hunting bird stoops at a rabbit near you, and
// if she takes it she sits on the kill until you call her in and trade
// her a scrap for it. She must be fed every day, meat (rabbit, venison,
// boar, fish), but a full hawk won't hunt and is slow to come back; an
// unfed one goes weak, and left hungry long enough she flies off to
// fend for herself. Cast off before she's trained to come back, she may
// simply go.

type HawkData struct {
	Name     string
	Kind     int // 0 kestrel, 1 goshawk
	Manned   float64
	Stage    int // 0 wild, 1 manned, 2 to the lure on a line, 3 free, 4 entered
	LureDays int
	Recalls  int // days she came back to you flying free
	FedDay   int // dayIndex+1 of her last meal
	FedToday int
	LastLure int // dayIndex+1
	LastCall int // dayIndex+1 of the last good recall
	Kills    int
	Where    int // 0 on your fist, 1 in the mews, 2 flying, 3 sat in a tree, 4 on a kill
	Gone     string
}

type Hawk struct {
	kind     int
	alt, ang float64
	target   *Actor
	cool     float64
	tries    int
	tx, ty   float64
}

var hawkKinds = []struct {
	Noun, Desc string
	Price      int
	Ease       float64 // how readily she's made
	Hunts      float64 // her chance on a rabbit
	Col, Dark  uint32
}{
	{"kestrel", "a small falcon that hovers over the meadows for mice", 25, 1.6, 0, 0xb06a3a, 0x5a3a2a},
	{"goshawk", "a big grey hawk of the woods, fierce and quick", 70, 0.7, 0.55, 0x7a7a80, 0x3a3a44},
}

const (
	hawkFist = iota
	hawkMews
	hawkFlying
	hawkTreed
	hawkOnKill
)

func init() {
	Items[IGauntlet] = &ItemDef{Name: "Falconer's glove", Cat: CatTool, Price: 12, Desc: "A long leather gauntlet for a hawk to sit on. Use it for what your hawk needs next."}
	Items[IMewsKit] = &ItemDef{Name: "Hawk mews", Cat: CatMaterial, Price: 14, Desc: "A small shed with a perch, for your hawk to rest in. Put it up in build mode."}
	finishItems(IGauntlet, IMewsKit)
	outdoorKits = append(outdoorKits, IMewsKit)
	Recipes = append(Recipes,
		Recipe{IGauntlet, 1, StBench, map[ItemID]int{IDeerHide: 1}, 2},
		Recipe{IMewsKit, 1, StBench, map[ItemID]int{IWood: 4}, 2},
	)
}

// hawkActor: your hawk, as she is in the world.
func (w *World) hawkActor() *Actor {
	for _, a := range w.Actors {
		if a.Hawk != nil && !a.Removed {
			return a
		}
	}
	return nil
}

// spawnHawk: the bird for the player's hawk.
func (w *World) spawnHawk() *Actor {
	p := w.Player
	if p == nil || p.P == nil {
		return nil
	}
	hd := p.P.Hawk
	if hd == nil || hd.Gone != "" {
		return nil
	}
	if a := w.hawkActor(); a != nil {
		return a
	}
	a := &Actor{ID: w.NewID(), Name: hd.Name, Kind: KWild, Map: p.Map, X: p.X, Y: p.Y, Inv: NewInv(), Size: 2}
	a.MaxHP, a.HP = 10, 10
	a.Hawk = &Hawk{alt: 16, kind: hd.Kind}
	if hd.Where == hawkFlying || hd.Where == hawkTreed || hd.Where == hawkOnKill {
		hd.Where = hawkFist
	}
	w.Actors = append(w.Actors, a)
	return a
}

// BuyHawk: from the caravan master.
func (w *World) BuyHawk(kind int) string {
	p := w.Player
	hk := hawkKinds[kind]
	switch {
	case p.P.Hawk != nil && p.P.Hawk.Gone == "":
		return "You've a hawk already. One's enough for anyone."
	case p.Inv.Count(IGauntlet) == 0:
		return "Not without a glove for her to sit on. Get yourself a falconer's glove first."
	case p.Coins < hk.Price:
		return fmt.Sprintf("A young %s is %d coins.", hk.Noun, hk.Price)
	}
	p.Coins -= hk.Price
	names := []string{"Swift", "Kestle", "Grey Mab", "Talia", "Sorrel", "Flint", "Wren", "Gyre"}
	p.P.Hawk = &HawkData{Name: names[w.amb().Intn(len(names))], Kind: kind, FedDay: w.today1()}
	w.spawnHawk()
	return fmt.Sprintf("He brings out a hooded young %s on his fist and passes her to yours: %s. She bates (throws herself off the glove, hanging by her jesses) and you lift her back. She'll want manning.", hk.Noun, p.P.Hawk.Name)
}

// HawkOptions: what the glove offers now.
func (w *World) HawkOptions() []string {
	hd := w.Player.P.Hawk
	if hd == nil || hd.Gone != "" {
		return nil
	}
	switch hd.Where {
	case hawkFlying, hawkTreed, hawkOnKill:
		return []string{"Call her down"}
	case hawkMews:
		return []string{"Take her from the mews"}
	}
	out := []string{"Feed her"}
	if hd.Stage >= 1 {
		out = append(out, "Swing the lure")
	}
	out = append(out, "Cast her off")
	if w.nearMews() != nil {
		out = append(out, "Put her in the mews")
	}
	return out
}

// HawkDo: one of those.
func (w *World) HawkDo(choice string) string {
	p := w.Player
	hd := p.P.Hawk
	a := w.spawnHawk()
	if hd == nil || a == nil {
		return ""
	}
	hk := hawkKinds[hd.Kind]
	today := w.today1()
	skill := p.P.Skill("falconry")
	switch choice {
	case "Feed her":
		for _, id := range []ItemID{IRabbitMeat, IVenison, IBoarMeat, IFish, IPerch, IRoach} {
			if p.Inv.Take(id, 1) {
				if hd.FedDay != today {
					hd.FedToday = 0
				}
				hd.FedDay = today
				hd.FedToday++
				hd.Manned = math.Min(1, hd.Manned+0.05*hk.Ease)
				p.P.GrowSkill("falconry", 0.5)
				return fmt.Sprintf("She takes the %s from your fingers and tears at it.", lower(Items[id].Name))
			}
		}
		return "You've no meat for her. Rabbit, venison, boar or fish."
	case "Swing the lure":
		if hd.LastLure == today {
			return "Once a day is enough, or she'll sicken of it."
		}
		if hd.FedToday > 0 && hd.FedDay == today {
			return "She's fed. A full hawk won't look at the lure."
		}
		hd.LastLure = today
		hd.LureDays++
		p.P.GrowSkill("falconry", 1.5)
		need2, need3 := int(math.Ceil(2/hk.Ease)), int(math.Ceil(4/hk.Ease))
		switch {
		case hd.Stage == 1 && hd.LureDays >= need2:
			hd.Stage = 2
			return "She comes to the lure the length of the line, and takes it. Tomorrow, further."
		case hd.Stage == 2 && hd.LureDays >= need3:
			hd.Stage = 3
			return "She comes to the lure from across the field, line or no line. She's ready to fly free."
		}
		return "You swing the lure and she watches it, and comes, eventually. Another day."
	case "Cast her off":
		if hd.Stage < 3 {
			if hash01(fmt.Sprint(w.Clock, hd.Name, "castoff")) < 0.5 {
				hd.Gone = "flew off the first time she was cast loose untrained"
				a.Removed = true
				return "She's off your fist and away over the trees. She wasn't ready to come back. She's gone."
			}
			return "She flies off your fist, circles, and drops back to it, uncertain. She isn't trained to come back yet."
		}
		hd.Where = hawkFlying
		a.Hawk.alt, a.Hawk.ang, a.Hawk.tries = 260, 0, 0
		return "You cast her off. She climbs, and wheels above you."
	case "Call her down":
		chance := []float64{0, 0, 0, 0.6, 0.85}[hd.Stage] + skill/400
		if hd.FedDay == today && hd.FedToday > 0 {
			chance -= 0.3 // full, and in no hurry
		} else if hd.FedDay < today-1 {
			chance += 0.1 // sharp-set
		}
		if hash01(fmt.Sprint(w.Clock, hd.Name, "recall", a.Hawk.tries)) < chance {
			if hd.Where == hawkOnKill {
				p.Inv.Add(IRabbitMeat, 1)
				hd.Kills++
				w.Toast("You trade her a scrap for the rabbit.", 0xe0d0a0)
			}
			hd.Where = hawkFist
			a.Hawk.alt = 16
			if hd.LastCall != today {
				hd.LastCall = today
				hd.Recalls++
				if hd.Stage == 3 && hd.Recalls >= 3 {
					hd.Stage = 4
					w.Toast(hd.Name+" is entered: she'll hunt for you now.", 0xd0e0a0)
				}
			}
			p.P.GrowSkill("falconry", 1)
			return "She comes down to your fist out of the sky."
		}
		a.Hawk.tries++
		if hd.Where == hawkFlying {
			hd.Where = hawkTreed
		}
		if a.Hawk.tries >= 4 && hd.FedDay == today && hash01(fmt.Sprint(hd.Name, w.Clock, "leave")) < 0.2 {
			hd.Gone = "wouldn't come down, full and contrary, and flew off"
			a.Removed = true
			return "She sits in the tree and looks at you, and then she's gone over the hill. Full fed, she had no reason to come."
		}
		return "She sits up in a tree and ignores you. Give her a little while."
	case "Put her in the mews":
		if o := w.nearMews(); o != nil {
			hd.Where = hawkMews
			a.Map, a.X, a.Y = o.Map, o.X, o.Y-4
			return "You put her on her perch in the mews."
		}
	case "Take her from the mews":
		hd.Where = hawkFist
		return "She steps up onto your glove."
	}
	return ""
}

// nearMews: your mews, within a few steps.
func (w *World) nearMews() *Object {
	p := w.Player
	for _, o := range p.Map.Objects {
		if o.Kind == OMews && !o.Hidden && dist(o.X, o.Y, p.X, p.Y) < 3*TS {
			return o
		}
	}
	return nil
}

// updateHawk: on your fist, over your head, after a rabbit.
func (w *World) updateHawk(dt float64) {
	a := w.hawkActor()
	p := w.Player
	if a == nil || p == nil || p.P == nil || p.P.Hawk == nil {
		return
	}
	hd := p.P.Hawk
	h := a.Hawk
	a.AnimT += dt
	switch hd.Where {
	case hawkFist:
		a.Map, a.X, a.Y = p.Map, p.X+6, p.Y+1
		h.alt = 16 // on the fist, at the hand
	case hawkMews:
	case hawkFlying:
		h.cool = math.Max(0, h.cool-dt)
		if h.target != nil {
			t := h.target
			if t.Removed || t.Map != a.Map {
				h.target = nil
				break
			}
			d := dist(a.X, a.Y, t.X, t.Y)
			sp := 260.0
			if d < sp*dt {
				h.target = nil
				h.cool = 6
				if hash01(fmt.Sprint(w.Clock, hd.Name, t.ID)) < hawkKinds[hd.Kind].Hunts+p.P.Skill("falconry")/500 {
					t.Removed = true
					w.ecoDied(t, a)
					a.X, a.Y, h.alt = t.X, t.Y, 0
					hd.Where = hawkOnKill
					w.Toast(hd.Name+" has taken a rabbit! Call her in.", 0xe0d0a0)
				}
				break
			}
			a.X += (t.X - a.X) / d * sp * dt
			a.Y += (t.Y - a.Y) / d * sp * dt
			h.alt = math.Max(0, h.alt-dt*260)
			break
		}
		h.ang += dt * 1.1
		a.Map = p.Map
		a.X, a.Y = p.X+math.Cos(h.ang)*3*TS, p.Y+math.Sin(h.ang)*2*TS
		h.alt += (260 - h.alt) * math.Min(1, dt*2)
		if hd.Stage >= 4 && h.cool <= 0 && !(hd.FedDay == w.today1() && hd.FedToday > 0) {
			for _, t := range w.Actors {
				if t.Wild != nil && t.Wild.Kind == WildRabbit && !t.Removed && t.Map == a.Map && dist(t.X, t.Y, p.X, p.Y) < 9*TS {
					h.target = t
					break
				}
			}
		}
	case hawkTreed, hawkOnKill:
		if hd.Where == hawkTreed {
			h.alt = 110
		}
	}
}

// hawkDay: fed or not.
func (w *World) hawkDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Hawk == nil || p.P.Hawk.Gone != "" {
		return
	}
	hd := p.P.Hawk
	today := w.today1()
	if hd.FedDay < today-3 {
		hd.Gone = "flew off hungry to fend for herself"
		if a := w.hawkActor(); a != nil {
			a.Removed = true
		}
		w.Toast(hd.Name+" wasn't fed for days. She's flown off to fend for herself.", 0xff9a7a)
		return
	}
	if hd.FedDay < today-1 {
		w.Toast(hd.Name+" is hungry: feed her today.", 0xffc080)
	}
}

// hawkFrame: the bird, perched or on the wing.
func hawkFrame(a *Actor) *Img {
	kind := a.Hawk.kind
	flying := a.Hawk.alt > 40
	f := 0
	if flying {
		f = 1 + int(a.AnimT*6)%2
	}
	key := fmt.Sprintf("%d/%d", kind, f)
	if img, ok := hawkImgs[key]; ok {
		return img
	}
	hk := hawkKinds[kind]
	col, dark := e.Hex(hk.Col), e.Hex(hk.Dark)
	m := e.NewImage(16, 12)
	if f == 0 {
		m.FillEllipse(5, 2, 6, 9, col) // perched, upright
		m.FillEllipse(6, 1, 4, 4, dark)
		m.Set(7, 2, e.Hex(0xf0e060))
		m.Set(9, 3, e.Hex(0xe0c040))
		m.FillRect(6, 10, 4, 2, dark)
	} else {
		m.FillEllipse(5, 4, 6, 4, col)
		up := f == 1
		for i := 0; i < 5; i++ {
			yy := 5 - i/2
			if !up {
				yy = 5 + i/2
			}
			m.Set(4-i, yy, dark)
			m.Set(11+i, yy, dark)
			m.Set(4-i, yy+1, col)
			m.Set(11+i, yy+1, col)
		}
		m.FillEllipse(7, 3, 3, 3, dark)
	}
	m.Outline(cOutline)
	hawkImgs[key] = m
	return m
}

var hawkImgs = map[string]*Img{}

func paintFalconryIcon(m *Img, id ItemID) bool {
	switch id {
	case IGauntlet:
		m.FillRect(4, 3, 7, 11, e.Hex(0x9a6a3a))
		m.FillRect(3, 11, 9, 3, e.Hex(0x7a4a2a))
		m.FillRect(11, 5, 2, 4, e.Hex(0x9a6a3a))
	case IMewsKit:
		m.FillRect(3, 6, 10, 8, e.Hex(0x8a6a44))
		for i := 0; i < 6; i++ {
			m.HLine(8-i-1, 8+i, 1+i, e.Hex(0x6a5a4a))
		}
		m.FillRect(6, 9, 4, 5, e.Hex(0x2a1a10))
	default:
		return false
	}
	return true
}

// PaintMews: a little shed with an open front and a perch.
func PaintMews() *Img {
	m := e.NewImage(34, 40)
	plank := e.Hex(0x8a6a44)
	m.FillRect(2, 12, 30, 27, plank)
	m.FillRect(6, 17, 22, 18, e.Hex(0x2a1e14))
	m.HLine(8, 25, 26, e.Hex(0x7a5634)) // the perch
	for i := 0; i < 12; i++ {
		m.HLine(16-i-1, 17+i, i, e.Hex(0x6a5a4a))
	}
	m.Outline(cOutline)
	return m
}

// HawkMenu: what the glove offers.
type HawkMenu struct {
	l   list
	msg string
}

func (m *HawkMenu) Name() string { return "hawk" }

func (m *HawkMenu) Update(g *Game) bool {
	w := g.W
	opts := w.HawkOptions()
	m.l.items = append(append([]string{}, opts...), "Done")
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-90, 150, 200, 16
	c := m.l.update(g)
	switch {
	case c == -2 || c == len(opts):
		return true
	case c >= 0:
		m.msg = w.HawkDo(opts[c])
		if m.msg != "" {
			w.Toast(m.msg, 0xe0d0a0)
		}
		return true
	}
	return false
}

func (m *HawkMenu) Draw(g *Game, fb *Img) {
	hd := g.W.Player.P.Hawk
	panel(fb, ScreenW/2-106, 116, 230, 40+16*len(m.l.items))
	title := "Your hawk"
	if hd != nil {
		title = fmt.Sprintf("%s, your %s: %s", hd.Name, hawkKinds[hd.Kind].Noun, []string{"wild", "manned", "on the line", "flying free", "entered"}[hd.Stage])
	}
	fb.Text(ScreenW/2-96, 126, title, uiInk, 1)
	m.l.draw(fb, uiInk)
}

// hawkMinute: an hour on your fist among people mans her a little.
func (w *World) hawkMinute() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Hawk == nil || p.P.Hawk.Gone != "" {
		return
	}
	hd := p.P.Hawk
	if hd.Where != hawkFist || p.Sleeping {
		return
	}
	hd.Manned = math.Min(1, hd.Manned+0.0012*hawkKinds[hd.Kind].Ease)
	if hd.Stage == 0 && hd.Manned >= 0.5 {
		hd.Stage = 1
		w.Toast(hd.Name+" sits quiet on your fist now. She's manned: start her on the lure.", 0xd0e0a0)
	}
}

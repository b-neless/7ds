package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The end of a life. You age like everyone else, and in the end you die of
// it. The world doesn't stop: you can carry on as your eldest grown child,
// who inherits your house, gold, savings, horse and belongings (and their own
// life, spouse and friends), or begin a new life as a newcomer in the same
// world, where your old self is a grave and a line in the chronicle.

// playerAging: the player's own mortality, checked daily.
func (w *World) playerAging() bool {
	p := w.Player
	if p == nil || p.P == nil || p.P.Dead || w.Admin.On(CheatNoAging) || w.Admin.On(CheatGod) {
		return false
	}
	ratio := p.P.Age / lifespan(p.P.Race)
	if ratio > 0.82 && w.Rng.Chance((ratio-0.82)*0.012) {
		w.PlayerDies("old age")
		return true
	}
	return false
}

// PlayerDies records the death; the game shows the succession screen.
func (w *World) PlayerDies(cause string) {
	p := w.Player
	if p.P.Dead {
		return
	}
	p.P.Dead = true
	p.P.DeathCause = cause
	defer w.recordLegacy() // what the life leaves (generations.go)
	w.ChronicleKind(HDeath, 4, fmt.Sprintf("%s: %s, aged %d.", p.Name, strings.ToLower(deathPhrase(cause)[:1])+deathPhrase(cause)[1:], int(p.P.Age)), p.ID)
	ev := w.NewEvent(EvDeath, nil, p, w.placeName(p.X, p.Y), 0.9, false)
	for _, a := range w.Actors {
		if a.NPC == nil || a.NPC.Dead {
			continue
		}
		r := a.NPC.Rel[p.ID]
		if r != nil && (r.Aff > 30 || r.Family) || a.NPC.Spouse == p.ID {
			a.NPC.Knows[ev.ID] = true
			a.NPC.Remember(w, MemGrief, p.ID, 1, "lost "+firstName(p.Name))
			a.NPC.Emo.Sad = math.Min(1, a.NPC.Emo.Sad+0.8)
		}
		if a.NPC.Spouse == p.ID {
			a.NPC.Spouse = 0
			a.NPC.R(p.ID).Romance = RomFormer
		}
	}
	// a stone in the chapel yard
	m := w.Over
	for i := 0; i < 40; i++ {
		x, y := 76+i%6, 7+i/6
		if m.Walkable(x, y) && m.BldAt(x, y) < 0 && m.At(x, y) == TPlateau {
			g := w.put(m, OGrave, x, y, 1, 1, single(PaintGrave(uint32(p.ID)), 9, 21))
			g.Name = p.Name
			p.P.GraveTX, p.P.GraveTY = x, y
			break
		}
	}
}

// heirs: grown children who are alive.
func (w *World) heirs() []*Actor {
	p := w.Player
	var out []*Actor
	for _, id := range p.P.Children {
		c := w.actorByID(id)
		if c == nil || c.NPC == nil || c.NPC.Dead || c.Removed {
			continue
		}
		if w.AgeOf(c) >= adultAge(raceOf(c)) {
			out = append(out, c)
		}
	}
	return out
}

// NewLifeHere: the old player is gone; a newcomer arrives in the same world.
func (g *Game) NewLifeHere(name string, pd *PlayerData) {
	w := g.W
	old := w.Player
	if !w.estateSettled {
		w.settleEstate(old, nil) // the estate to the family, or the village
		w.rememberAncestor()
	}
	w.estateSettled = false
	for i, a := range w.Actors {
		if a == old {
			w.Actors = append(w.Actors[:i], w.Actors[i+1:]...)
			break
		}
	}
	p := w.NewPlayer(name, pd)
	kettle := w.buildingNamed("The Gilded Kettle")
	if kettle != nil {
		x, y := kettle.Center()
		w.Teleport(p, kettle.Map, x, y)
	}
	w.StarterKit(p)
	w.applyRaceAttitudes()
	g.UI.reset()
	w.ChronicleKind(HPlayer, 2, name+" arrived in Thistledown to begin a new life.", p.ID)
	w.Toast("A new life begins in an old world.", 0xffe0a0)
}

// DeathMenu offers what comes next.
type DeathMenu struct {
	l     list
	heirs []*Actor
	t     float64
	done  bool
	later bool // the years have passed already
	msg   string
	years int // years to come back after
	gone  int // and gone by so far
}

func (m *DeathMenu) Name() string { return "death" }

func (m *DeathMenu) Update(g *Game) bool {
	w := g.W
	m.t += 1.0 / 60
	if m.heirs == nil {
		m.heirs = w.heirs()
	}
	if m.done {
		g.Cam.init = false
		return true
	}
	if m.years > 0 {
		// the years going by, a few a frame
		for k := 0; k < 2 && m.gone < m.years; k++ {
			w.passYear()
			m.gone++
		}
		if m.gone >= m.years {
			w.yearsPassed()
			if lg := w.lastLegacy(); lg != nil {
				m.msg = w.lateNews(lg, m.years)
			}
			m.years, m.later = 0, true
		}
		return false
	}
	if m.later {
		m.heirs = nil // no one of yours is grown and waiting now
	}
	var items []string
	var acts []func()
	add := func(s string, f func()) {
		items = append(items, s)
		acts = append(acts, f)
	}
	for _, h := range m.heirs {
		h := h
		add(fmt.Sprintf("Continue as %s (%s, %d)", h.Name, RaceNames[raceOf(h)], int(w.AgeOf(h))), func() {
			w.ContinueAs(h)
			m.done = true
		})
	}
	add("Someone else: family, a friend, anyone in the valley...", func() { m.pickLife(g) })
	add("Be born into the valley (the first years pass)", func() {
		msg, kid := w.BeBorn()
		if kid == nil {
			m.msg = "No household in the valley is starting a family."
			return
		}
		w.Toast(msg, 0xffe0a0)
		m.done = true
	})
	add("Begin a new life as a newcomer", func() {
		if m.later {
			w.estateSettled = true
		}
		cm := NewCreateMenu(g)
		cm.newLife = true
		g.UI.reset()
		g.State = StCreate
		g.UI.open(cm)
	})
	if !m.later {
		add("Come back when the years have gone by...", func() { m.pickYears(g) })
	}
	add("Return to the title screen", func() {
		g.UI.reset()
		g.State = StTitle
	})
	m.l.items = items
	m.l.off = make([]bool, len(items))
	m.l.x, m.l.y, m.l.w, m.l.rowH = 150, 170, 340, 16
	if m.t < 1.5 {
		return false
	}
	if c := m.l.update(g); c >= 0 && c < len(acts) {
		acts[c]()
	}
	return false
}

// pickLife: whom to become, by how they stand to you.
func (m *DeathMenu) pickLife(g *Game) {
	w := g.W
	cats := w.lifeChoices()
	pm := &PickMenu{Title: "Go on as..."}
	for _, c := range cats {
		c := c
		pm.Items = append(pm.Items, fmt.Sprintf("%s (%d)", c.Label, len(c.Who)))
		pm.Acts = append(pm.Acts, func(g *Game) string {
			people := &PickMenu{Title: c.Label}
			for _, a := range c.Who {
				a := a
				what := strings.ToLower(RoleTitles[a.NPC.Role])
				people.Items = append(people.Items, fmt.Sprintf("%s, %d, %s", a.Name, int(w.AgeOf(a)), what))
				people.Acts = append(people.Acts, func(g *Game) string {
					var msg string
					if m.later {
						msg = w.TakeUpLife(a, c.How)
					} else {
						msg = w.BecomeSomeone(a, c.How)
					}
					m.done = true
					return msg
				})
			}
			g.UI.open(people)
			return ""
		})
	}
	g.UI.open(pm)
}

// pickYears: how long before you come back.
func (m *DeathMenu) pickYears(g *Game) {
	w := g.W
	pm := &PickMenu{Title: "Come back after..."}
	for _, y := range []struct {
		n    int
		what string
	}{{30, "a generation (30 years)"}, {100, "a century"}, {300, "three centuries"}, {1000, "a thousand years"}} {
		y := y
		pm.Items = append(pm.Items, capFirst(y.what))
		pm.Acts = append(pm.Acts, func(g *Game) string {
			w.beginReturn()
			m.years, m.gone = y.n, 0
			return "The years go by..."
		})
	}
	g.UI.open(pm)
}

func (m *DeathMenu) Draw(g *Game, fb *Img) {
	w := g.W
	p := w.Player
	a := uint8(e.Clamp(m.t*200, 0, 255))
	fb.BlendRect(0, 0, ScreenW, ScreenH, e.WithAlpha(0x000000, a))
	if m.t < 0.8 {
		return
	}
	fb.FillRect(0, 0, ScreenW, ScreenH, e.Hex(0x060408))
	fb.TextCentered(ScreenW/2, 70, p.Name, e.Hex(0xe8dcc0), 2)
	fb.TextCentered(ScreenW/2, 96, fmt.Sprintf("%s, aged %d.", deathPhrase(p.P.DeathCause), int(p.P.Age)), e.Hex(0xb8a890), 1)
	fb.TextCentered(ScreenW/2, 118, "The world goes on.", e.Hex(0x8a7a6a), 1)
	if m.years > 0 {
		fb.TextCentered(ScreenW/2, 160, fmt.Sprintf("The years go by: %d of %d. It is %d AE.", m.gone, m.years, w.Year()), e.Hex(0xe8dcc0), 1)
		return
	}
	if len(m.heirs) == 0 && !m.later {
		fb.TextCentered(ScreenW/2, 140, "No grown child to carry on.", e.Hex(0x8a7a6a), 1)
	}
	m.l.draw(fb, e.Hex(0xe8dcc0))
	for i, l := range e.Wrap(m.msg, 520) {
		if i < 4 {
			fb.TextCentered(ScreenW/2, 290+i*10, l, e.Hex(0xb8a890), 1)
		}
	}
}

// Ancestor: a player life that has ended, remembered by its grave.
type Ancestor struct {
	Name   string
	Died   string
	TX, TY int
	Worn   bool `json:",omitempty"` // the name's worn off the stone
}

func (w *World) rememberAncestor() {
	p := w.Player
	w.Ancestors = append(w.Ancestors, Ancestor{Name: p.Name, Died: p.P.DeathCause, TX: p.P.GraveTX, TY: p.P.GraveTY})
}

func (w *World) restoreAncestorGraves() {
	for _, an := range w.Ancestors {
		if an.TX == 0 && an.TY == 0 {
			continue
		}
		if o := w.objAtTile(w.Over, an.TX, an.TY); o != nil && o.Kind == OGrave {
			continue
		}
		g := w.put(w.Over, OGrave, an.TX, an.TY, 1, 1, single(PaintGrave(uint32(len(an.Name)*7)), 9, 21))
		g.Name = an.Name
		if an.Worn {
			g.Name = "A weathered stone"
		}
	}
}

func deathPhrase(cause string) string {
	for _, pre := range []string{"of ", "in ", "by ", "at "} {
		if strings.HasPrefix(cause, pre) {
			return "Died " + cause
		}
	}
	if cause == "old age" {
		return "Died of old age"
	}
	return "Died: " + cause
}

// Beginnings: how a life in the valley starts. Only the traveller arrives
// with a letter for the Wardens; nobody is obliged to follow any story.
var StartNames = []string{"Traveller with a letter", "Orphan of the chapel", "Minor noble", "Returning soldier"}
var StartBlurb = []string{
	"You arrive with a letter of introduction for the Wardens and a rented room above the Gilded Kettle.",
	"Brother Aldo raised you at the Chapel of the Dawn. You own almost nothing, and the chapel folk love you.",
	"A younger child of a Kingsbridge house, with gold, a horse and fine clothes. People bow, and talk behind your back.",
	"Back from the border wars with a sword, a mail shirt and scars. The Wardens respect you; the Captain knows your name.",
}

// applyStart shapes the first day of a life.
func (g *Game) applyStart(w *World, p *Actor) string {
	pd := p.P
	switch pd.Start {
	case 1: // orphan
		pd.Age = 17
		p.Coins = 5
		ch := w.BuildingByKind(BChapel)
		if ch != nil {
			x, y := ch.Center()
			w.Teleport(p, ch.Map, x, y+20)
		}
		for _, n := range []string{"Brother Aldo", "Nanette Fairweather"} {
			if a := w.ByName[n]; a != nil {
				r := a.NPC.R(p.ID)
				r.Aff, r.Fam, r.Trust, r.Kin = 65, 90, 60, "ward"
			}
		}
		return "You wake on the chapel cot, as you have every morning you can remember. Brother Aldo is already lighting the candles."
	case 2: // noble
		p.Coins = 400
		pd.RentDays = 10
		pd.Look.C1, pd.Look.C2, pd.Look.Top = 0x5a2a6a, 0xd9a23a, TopCoat
		w.RefreshLook(p)
		h := w.SpawnHorse(w.Over, 0, 0, w.Rng.Intn(len(horseCoats)), horseNames[w.Rng.Intn(len(horseNames))], p.ID)
		if k := w.buildingNamed("The Gilded Kettle"); k != nil {
			kx, _ := k.Center()
			h.X, h.Y = kx+40, float64((k.Y+k.H+2)*TS)
			h.Horse.HomeX, h.Horse.HomeY = h.X, h.Y
		}
		for _, a := range w.Actors {
			if a.NPC != nil {
				r := a.NPC.R(p.ID)
				r.Respect += 15
				r.Aff -= 4
			}
		}
		return "You wake in the best room at the Kettle. Your horse is stabled outside, and your purse is heavy."
	case 3: // soldier
		pd.Age = 30
		pd.Injury.Scars = 2
		pd.Resolve += 6
		pd.Vigor += 4
		p.Inv.Add(ISword, 1)
		p.Inv.Add(IChainShirt, 1)
		pd.Weapon = ISword
		w.Equip(p, IChainShirt)
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.Role == RoleWarden {
				r := a.NPC.R(p.ID)
				r.Respect += 20
				r.Aff += 10
				if a.Name == "Captain Rhea Stonehart" {
					r.Fam = 40
				}
			}
		}
		w.StartMainQuest()
		return "You're back in the valley after three years on the border. The Captain asked to see you at the Warden Post."
	case StartChild, StartYouth, StartBorn:
		if msg := w.bornInto(p, childAge(pd.Race, pd.Start)); msg != "" {
			return msg // the Wardens' business waits till you're grown
		}
	case StartVillager:
		if msg := w.becomeVillager(p); msg != "" {
			w.StartMainQuest()
			return msg
		}
	}
	w.StartMainQuest()
	return ""
}

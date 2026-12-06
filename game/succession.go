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
	if p == nil || p.P == nil || w.Admin.On(CheatNoAging) || w.Admin.On(CheatGod) {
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

// ContinueAs makes the heir the player.
func (w *World) ContinueAs(heir *Actor) {
	w.rememberAncestor()
	old := w.Player
	op := old.P
	n := heir.NPC
	pd := NewPlayerData()
	pd.Race = raceOf(heir)
	pd.Look = heir.Sheet.Look
	pd.Look.Child = false
	pd.Age = w.AgeOf(heir)
	pd.Aff = Affinity(max(0, n.Magic.Affinity))
	pd.Background = op.Background
	pd.Arcana = 10 + n.Magic.Potential*30
	pd.Vigor, pd.Resolve = 14, 12
	// what a family passes on
	pd.Bank = op.Bank
	pd.Lore = op.Lore
	pd.Codex = op.Codex
	pd.ReadTitles = op.ReadTitles
	pd.Fame = map[string]float64{}
	for k, v := range op.Fame {
		pd.Fame[k] = v * 0.5
	}
	pd.Skills = map[string]float64{}
	for k, v := range op.Skills {
		pd.Skills[k] = v * 0.5
	}
	pd.Spouse = n.Spouse
	pd.Children = append([]int(nil), n.Children...)
	pd.Hotbar = op.Hotbar
	pd.Journals = op.Journals // the books pass with the belongings
	pd.Equip = op.Equip
	pd.Weapon = op.Weapon
	// the heir steps into the player's shoes, keeping their own identity
	oldID, oldName := old.ID, old.Name
	inv := old.Inv
	coins := old.Coins + heir.Coins
	for id, c := range heir.Inv.Items {
		inv.Add(id, c)
	}
	// houses: the family's, and the heir's own
	for _, b := range w.Buildings {
		if b.Owner == old || b.Owner == heir {
			b.Owner = old // the Actor object stays the player; it takes the heir's ID below
			if b.Title != "" && strings.HasPrefix(b.Title, firstName(oldName)) {
				b.Title = firstName(heir.Name) + "'s Cottage"
			}
		}
	}
	for _, a := range w.Actors {
		if a.Horse != nil && a.Horse.Owner == oldID {
			a.Horse.Owner = heir.ID
		}
		if a.Pet != nil && a.Pet.Owner == oldID {
			a.Pet.Owner = heir.ID // the family's animals stay with the family
		}
	}
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Owner == heir {
				o.Owner = old
			}
		}
	}
	// the heir's spouse is now the player's
	if sp := w.actorByID(n.Spouse); sp != nil && sp.NPC != nil {
		sp.NPC.Spouse = heir.ID
	}
	// remove the heir as an NPC; the player actor becomes them
	for i, a := range w.Actors {
		if a == heir {
			w.Actors = append(w.Actors[:i], w.Actors[i+1:]...)
			break
		}
	}
	if heir.NPC.Home != nil {
		for i, r := range heir.NPC.Home.Residents {
			if r == heir {
				heir.NPC.Home.Residents = append(heir.NPC.Home.Residents[:i], heir.NPC.Home.Residents[i+1:]...)
				break
			}
		}
	}
	delete(w.ByName, heir.Name)
	if w.Pol != nil {
		// land passes to the heir; offices don't (the moot chooses again)
		for _, pl := range w.Pol.Plots {
			if pl.Owner == oldID {
				pl.Owner = heir.ID
			}
		}
		if w.Pol.Leave[oldID] {
			w.Pol.Leave[heir.ID] = true
		}
		if w.Pol.Elder == oldID && len(w.Pol.Council) > 0 {
			w.Pol.Elder, w.Pol.Council = w.Pol.Council[0], w.Pol.Council[1:]
		}
		w.Pol.Council = removeInt(w.Pol.Council, oldID)
		w.Pol.Standing = false
	}
	old.ID = heir.ID
	old.Name = heir.Name
	old.P = pd
	old.Coins = coins
	old.Inv = inv
	old.Map, old.X, old.Y = heir.Map, heir.X, heir.Y
	old.Riding = nil
	old.HP, old.KO = old.MaxHP, false
	old.Sheet = NewSheet(pd.Look)
	old.Big = raceBig(pd.Race)
	w.RefreshLook(old)
	pd.Codex["heir"] = true
	pd.Deeds = op.Deeds
	w.ChronicleKind(HPlayer, 3, fmt.Sprintf("%s, child of %s, took up the family's life.", heir.Name, oldName), heir.ID)
	w.Toast("You are "+heir.Name+" now. Your parent's home and savings are yours.", 0xffe0a0)
}

// NewLifeHere: the old player is gone; a newcomer arrives in the same world.
func (g *Game) NewLifeHere(name string, pd *PlayerData) {
	w := g.W
	w.rememberAncestor()
	old := w.Player
	w.heldJournals(old)
	w.journalsToArchive(old)
	for _, b := range w.Buildings {
		if b.Owner == old {
			b.Owner = nil
			b.Title = ""
		}
	}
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
}

func (m *DeathMenu) Name() string { return "death" }

func (m *DeathMenu) Update(g *Game) bool {
	w := g.W
	m.t += 1.0 / 60
	if m.heirs == nil {
		m.heirs = w.heirs()
	}
	var items []string
	for _, h := range m.heirs {
		items = append(items, fmt.Sprintf("Continue as %s (%s, %d)", h.Name, RaceNames[raceOf(h)], int(w.AgeOf(h))))
	}
	items = append(items, "Begin a new life in this world", "Return to the title screen")
	m.l.items = items
	m.l.x, m.l.y, m.l.w, m.l.rowH = 170, 170, 300, 16
	if m.t < 1.5 {
		return false
	}
	c := m.l.update(g)
	switch {
	case c >= 0 && c < len(m.heirs):
		w.ContinueAs(m.heirs[c])
		g.Cam.init = false
		return true
	case c == len(m.heirs):
		cm := NewCreateMenu(g)
		cm.newLife = true
		g.UI.reset()
		g.State = StCreate
		g.UI.open(cm)
		return false
	case c == len(m.heirs)+1:
		g.UI.reset()
		g.State = StTitle
		return false
	}
	return false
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
	if len(m.heirs) == 0 {
		fb.TextCentered(ScreenW/2, 140, "No grown child to carry on.", e.Hex(0x8a7a6a), 1)
	}
	m.l.draw(fb, e.Hex(0xe8dcc0))
}

// Ancestor: a player life that has ended, remembered by its grave.
type Ancestor struct {
	Name   string
	Died   string
	TX, TY int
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

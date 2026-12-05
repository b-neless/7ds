package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The pigeon post. A homing pigeon flies only one way: home. So the
// Wardens keep a loft at their post with a few birds whose home is
// Kingsbridge, brought up by the caravan; let one go with a letter tied
// to its leg and it's in Kingsbridge by morning, where a courier takes
// the letter on along the roads to whichever town your friend moved to
// (as many days as the road is long). Their answer comes back the same
// way: by courier to Kingsbridge, then on a Thistledown bird kept there,
// which flies home to the loft here. Each time the caravan comes it
// swaps them: the Kingsbridge birds that flew home come back up, and the
// Thistledown birds go down. No birds in the loft, no letter until the
// caravan's been.
//
// Each bird has a name and a home. The Wardens feed the ones here from
// the loft's grain bin, which the caravan tops up and you can too (bird
// seed or wheat); with the bin empty the birds go hungry and weak, and a
// weak bird is likelier to be lost on the way, as is any bird let go
// into a storm. A lost bird is lost: the loft has one fewer, and the
// letter never comes.
//
// You can write this way to anyone who's moved away from the valley.

const pigeonPostage = 3

type Pigeon struct {
	Name   string
	Home   string // "Thistledown" or "Kingsbridge"
	At     string // where it is now ("" in flight)
	Weak   float64
	Lost   bool
	Arrive int // dayIndex it arrives home, when flying
	Msg    *PigeonMsg
}

type PigeonMsg struct {
	To, From int // actor IDs (the player is From on the way out)
	Kind     LetterKind
	Leg      int // 0 by bird to Kingsbridge, 1 by courier out, 2 by courier back, 3 waiting for a bird, 4 by bird home
	Due      int // dayIndex the leg ends
	Reply    string
}

var pigeonNames = []string{"Clover", "Sleet", "Pippin", "Ash", "Bramble", "Dusk", "Quill", "Fennel", "Tansy", "Corrie", "Hob", "Wisp"}

// initPigeons: three birds of each loft, in the other's keeping.
func (w *World) initPigeons() {
	if len(w.Pigeons) > 0 {
		return
	}
	for i := 0; i < 6; i++ {
		home, at := "Kingsbridge", "Thistledown"
		if i >= 3 {
			home, at = "Thistledown", "Kingsbridge"
		}
		w.Pigeons = append(w.Pigeons, &Pigeon{Name: pigeonNames[i], Home: home, At: at})
	}
	w.LoftGrain = 12
}

// loftHere: birds in the Thistledown loft that would fly to Kingsbridge.
func (w *World) loftReady() []*Pigeon {
	var out []*Pigeon
	for _, p := range w.Pigeons {
		if !p.Lost && p.At == "Thistledown" && p.Home == "Kingsbridge" && p.Msg == nil {
			out = append(out, p)
		}
	}
	return out
}

// awayFriends: people who've moved away, whom you could write to.
func (w *World) awayFriends() []*Actor {
	var out []*Actor
	p := w.Player
	for _, a := range w.Actors {
		if a.NPC != nil && a.NPC.Away != "" && !a.NPC.Dead && a.NPC.R(p.ID).Fam >= 10 {
			out = append(out, a)
		}
	}
	return out
}

// SendByPigeon: a letter to someone far away, off on a bird's leg.
func (w *World) SendByPigeon(to *Actor, k LetterKind) string {
	p := w.Player
	if to.NPC == nil || to.NPC.Away == "" {
		return ""
	}
	if p.Coins < pigeonPostage {
		return fmt.Sprintf("The Wardens want %d coins for the bird and the courier.", pigeonPostage)
	}
	for _, b := range w.Pigeons {
		if b.Msg != nil && b.Msg.To == to.ID || b.Msg != nil && b.Msg.From == to.ID {
			return "You've a letter to " + firstName(to.Name) + " on its way already."
		}
	}
	for _, m := range w.PigeonMail {
		if m.To == to.ID || m.From == to.ID {
			return "You've a letter to " + firstName(to.Name) + " on its way already."
		}
	}
	ready := w.loftReady()
	if len(ready) == 0 {
		return "There's no Kingsbridge bird in the loft. The caravan brings them up."
	}
	// the strongest goes
	b := ready[0]
	for _, c := range ready {
		if c.Weak < b.Weak {
			b = c
		}
	}
	p.Coins -= pigeonPostage
	b.At = ""
	b.Arrive = w.dayIndex() + 1
	b.Msg = &PigeonMsg{To: to.ID, From: p.ID, Kind: k, Leg: 0}
	return fmt.Sprintf("You tie the letter to %s's leg and let her go. She circles once and is off south towards Kingsbridge; from there a courier takes it to %s.", b.Name, to.NPC.Away)
}

// courierDays: from Kingsbridge to a town by road.
func (w *World) courierDays(place string) int {
	r := w.Realm
	if r == nil {
		return 3
	}
	kb, to := r.S("Kingsbridge"), r.S(place)
	if kb == nil || to == nil {
		return 3
	}
	d := math.Hypot(float64(kb.X-to.X), float64(kb.Y-to.Y))
	return max(1, int(math.Ceil(d/6)))
}

// pigeonsDay: birds arrive (or don't), couriers ride, the loft is fed.
func (w *World) pigeonsDay() {
	today := w.dayIndex()
	storm := w.Weather.Kind == WStorm
	// the birds here are fed from the bin
	for _, b := range w.Pigeons {
		if b.Lost || b.At != "Thistledown" {
			continue
		}
		if w.LoftGrain > 0 {
			w.LoftGrain--
			b.Weak = math.Max(0, b.Weak-0.15)
		} else {
			b.Weak = math.Min(1, b.Weak+0.2)
		}
	}
	// flights
	for _, b := range w.Pigeons {
		if b.Lost || b.At != "" || b.Arrive > today {
			continue
		}
		risk := 0.03 + b.Weak*0.25
		if storm {
			risk += 0.25
		}
		if hash01(fmt.Sprint(w.Seed, b.Name, today, "flight")) < risk {
			b.Lost = true
			if b.Msg != nil && b.Msg.Leg == 4 {
				// an answer lost on the way home: nobody knows
			}
			b.Msg = nil
			continue
		}
		b.At = b.Home
		if m := b.Msg; m != nil {
			b.Msg = nil
			switch m.Leg {
			case 0: // at Kingsbridge: on by courier
				to := w.actorByID(m.To)
				place := "Kingsbridge"
				if to != nil && to.NPC != nil && to.NPC.Away != "" {
					place = to.NPC.Away
				}
				m.Leg, m.Due = 1, today+w.courierDays(place)
				w.PigeonMail = append(w.PigeonMail, m)
			case 4: // home: in the post
				if from := w.actorByID(m.From); from != nil {
					w.sendLetter(w.mailFrom(from, "A letter by pigeon", m.Reply+" (It came by the pigeon post, from "+from.NPC.Away+".)"))
				}
			}
		}
	}
	// couriers on the roads
	keep := w.PigeonMail[:0]
	for _, m := range w.PigeonMail {
		switch {
		case m.Leg == 1 && today >= m.Due:
			// read, and answered
			to := w.actorByID(m.To)
			if to == nil || to.NPC == nil || to.NPC.Dead {
				continue
			}
			m.Reply = w.farReply(to, m.Kind)
			m.Leg, m.From, m.To = 2, to.ID, w.Player.ID
			m.Due = today + w.courierDays(to.NPC.Away)
		case m.Leg == 2 && today >= m.Due:
			m.Leg = 3
			fallthrough
		case m.Leg == 3:
			// a Thistledown bird at Kingsbridge takes it home
			var bird *Pigeon
			for _, b := range w.Pigeons {
				if !b.Lost && b.At == "Kingsbridge" && b.Home == "Thistledown" && b.Msg == nil {
					bird = b
					break
				}
			}
			if bird == nil {
				break // waits for a bird
			}
			m.Leg = 4
			bird.At, bird.Arrive, bird.Msg = "", today+1, m
			continue
		}
		if m.Leg < 4 {
			keep = append(keep, m)
		}
	}
	w.PigeonMail = keep
}

// farReply: a friend far away reads your letter, and answers.
func (w *World) farReply(a *Actor, k LetterKind) string {
	n := a.NPC
	r := n.R(w.Player.ID)
	switch k {
	case LApology:
		if g := grievance(n, w.Player.ID); g != nil {
			g.Str *= 0.5
			r.Aff = math.Min(100, r.Aff+5)
			return "Your letter found me here in " + n.Away + ". I've had time to think, being so far off. I forgive you. Mostly."
		}
		return "An apology, all the way to " + n.Away + "? For what? You've done nothing to me."
	case LLove:
		if r.Attract > 40 {
			r.Attract = math.Min(100, r.Attract+5)
			return "I read it three times. " + n.Away + " is a long way from you. I think of the valley more than I should."
		}
		return "Your letter was kind. But I'm in " + n.Away + " now, and my life's here."
	}
	r.Aff = math.Min(100, r.Aff+3)
	r.Fam = math.Min(100, r.Fam+2)
	return pickAmb(w, "A letter from the valley! "+n.Away+" is busier than I'd ever imagined, and I miss the quiet. Write again.",
		"How good to hear from home. "+n.Away+" suits me, mostly. Give my love to the Kettle.",
		"Your letter came by courier this morning. I'm well. Settled. Tell me all the news next time.")
}

// caravanSwapsBirds: the caravan brings the Kingsbridge birds up and takes
// the Thistledown ones down, and grain for the loft.
func (w *World) caravanSwapsBirds() {
	for _, b := range w.Pigeons {
		if b.Lost || b.Msg != nil {
			continue
		}
		switch {
		case b.Home == "Kingsbridge" && b.At == "Kingsbridge":
			b.At = "Thistledown"
		case b.Home == "Thistledown" && b.At == "Thistledown":
			b.At = "Kingsbridge"
		}
	}
	w.LoftGrain = min(30, w.LoftGrain+10)
	// the Kingsbridge loft breeds a bird now and then to make up losses
	alive := 0
	for _, b := range w.Pigeons {
		if !b.Lost {
			alive++
		}
	}
	if alive < 6 {
		name := pigeonNames[len(w.Pigeons)%len(pigeonNames)]
		w.Pigeons = append(w.Pigeons, &Pigeon{Name: name, Home: "Kingsbridge", At: "Thistledown"})
	}
}

// loftLine: the loft as it is.
func (w *World) loftLine() string {
	here := w.loftReady()
	var names []string
	for _, b := range here {
		nm := b.Name
		if b.Weak > 0.5 {
			nm += " (weak)"
		}
		names = append(names, nm)
	}
	s := "No Kingsbridge birds in the loft just now."
	if len(names) > 0 {
		s = "Kingsbridge birds in the loft: " + strings.Join(names, ", ") + "."
	}
	return s + fmt.Sprintf(" Grain in the bin: %d days.", w.LoftGrain)
}

// FeedLoft: grain for the bin from your bag.
func (w *World) FeedLoft(a *Actor) string {
	for _, id := range []ItemID{IBirdSeed, IWheat} {
		if n := a.Inv.Count(id); n > 0 {
			a.Inv.Take(id, n)
			w.LoftGrain = min(40, w.LoftGrain+n*2)
			return fmt.Sprintf("You tip %s into the loft's bin. The birds crowd to it.", itemCount(id, n))
		}
	}
	return ""
}

// PaintLoft: a raised dovecote on a post.
func PaintLoft() *Img {
	m := e.NewImage(30, 56)
	wood, dark := e.Hex(0xb89a6a), e.Hex(0x6a5034)
	m.FillRect(13, 26, 4, 30, dark)
	m.FillRect(3, 10, 24, 18, wood)
	for i := 0; i < 11; i++ {
		m.HLine(15-i-1, 15+i, i, e.Hex(0x8a5a3a))
	}
	for _, x := range []int{6, 13, 20} {
		m.FillRect(x, 14, 4, 5, e.Hex(0x2a1a10))
		m.FillRect(x-1, 19, 6, 1, dark)
	}
	m.FillRect(3, 27, 24, 2, dark)
	m.FillEllipse(8, 5, 5, 4, e.Hex(0xb8b8c8)) // a bird on the roof
	m.Set(12, 6, e.Hex(0x4a4a5a))
	m.Outline(cOutline)
	return m
}

// placeLoft: by the Warden post.
func (w *World) placeLoft() {
	m := w.Over
	if m == nil || len(w.ObjectsOf(m, OLoft)) > 0 {
		return
	}
	b := w.BuildingByKind(BWarden)
	if b == nil {
		return
	}
	for _, c := range [][2]int{{b.X + b.W + 1, b.Y + b.H - 2}, {b.X - 2, b.Y + b.H - 2}, {b.X + b.W + 1, b.Y + 2}, {b.X - 2, b.Y + 2}} {
		x, y := c[0], c[1]
		if m.In(x, y) && m.Walkable(x, y) && m.BldAt(x, y) < 0 && w.objAtTile(m, x, y) == nil && m.At(x, y) != TCobble && m.At(x, y) != TDirt {
			o := w.put(m, OLoft, x, y, 1, 1, single(PaintLoft(), 15, 55))
			o.Name = "Pigeon loft"
			o.useBelow()
			return
		}
	}
}

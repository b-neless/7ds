package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Newborn (LIFE §60). Begin at your birth in one of the valley's real
// households. A baby can't wander the valley, so the first years go by as
// a handful of remembered moments, and you choose how each went: what you
// reached for, your first word, a fright and who came, a favourite place.
// Each one shapes the child you'll be when play begins at about four: the
// pastimes you've a head start in (which grow into what you want from
// life), how close you are to each parent, the animal you love, who in
// the village you already know. All of it gentle and ordinary.

type earlyChoice struct {
	Label string
	Do    func(w *World, p *Actor) string
}

type earlyMoment struct {
	Age     string
	Prompt  string
	Choices []earlyChoice
}

// parentOf: one of your two parents (0 or 1), if they're there.
func (w *World) parentOf(p *Actor, i int) *Actor {
	if p.P.Parents[i] == 0 {
		return nil
	}
	return w.actorByID(p.P.Parents[i])
}

func (w *World) closer(p *Actor, i int, by float64) string {
	par := w.parentOf(p, i)
	if par == nil || par.NPC == nil {
		return ""
	}
	r := par.NPC.R(p.ID)
	r.Aff = math.Min(100, r.Aff+by)
	return firstName(par.Name)
}

func (w *World) earlyMoments(p *Actor) []earlyMoment {
	mum, dad := "your mother", "your father"
	if a := w.parentOf(p, 0); a != nil {
		mum = firstName(a.Name)
	}
	if b := w.parentOf(p, 1); b != nil {
		dad = firstName(b.Name)
	}
	hobby := func(k string, v float64) {
		if p.P.Hobbies == nil {
			p.P.Hobbies = map[string]float64{}
		}
		p.P.Hobbies[k] += v
	}
	return []earlyMoment{
		{"Your first year", "Carried about the house in the crook of an arm, what did you reach for?", []earlyChoice{
			{"The bright buttons on " + mum + "'s coat", func(w *World, p *Actor) string {
				hobby("crafting", 1.5)
				return "Buttons, then spoons, then anything with a catch to it. You wanted to know how things went together."
			}},
			{"The cat's tail as it went by", func(w *World, p *Actor) string {
				p.P.FavAnimal = "cats"
				hobby("play", 1)
				return "The cat let you, mostly. You've loved cats ever since."
			}},
			{"The sound of the fiddle from the Kettle", func(w *World, p *Actor) string {
				hobby("music", 1.5)
				return "You'd stop crying the moment a tune came through the window."
			}},
		}},
		{"Your second year", "Your first word, the one everyone still tells you about:", []earlyChoice{
			{"\"" + mum + "!\"", func(w *World, p *Actor) string {
				w.closer(p, 0, 12)
				return mum + " cried a little and told the whole street."
			}},
			{"\"" + dad + "!\"", func(w *World, p *Actor) string {
				w.closer(p, 1, 12)
				return dad + " has never let anyone forget it."
			}},
			{"\"Duck!\", pointing at the river", func(w *World, p *Actor) string {
				p.P.FavAnimal = "ducks"
				hobby("fishing", 1)
				return "The river was the best thing in the world, and the ducks the best thing on it."
			}},
		}},
		{"Your third year", "A fright: you wandered off at the market and couldn't find anyone. Who found you?", []earlyChoice{
			{"A Warden on her rounds, who carried you home", func(w *World, p *Actor) string {
				for _, a := range w.Actors {
					if a.NPC != nil && a.NPC.Role == RoleWarden && !a.NPC.Dead {
						r := a.NPC.R(p.ID)
						r.Fam = math.Max(r.Fam, 25)
						r.Aff = math.Max(r.Aff, 25)
						hobby("fighting", 1)
						return firstName(a.Name) + " of the Wardens carried you home on her shoulders. You've wanted a spear ever since."
					}
				}
				hobby("fighting", 1)
				return "A Warden carried you home on her shoulders. You've wanted a spear ever since."
			}},
			{"Both parents at once, running", func(w *World, p *Actor) string {
				w.closer(p, 0, 6)
				w.closer(p, 1, 6)
				return "They both got there at once and held on to you for a long time."
			}},
			{"An old neighbour, who sat you down with a picture book", func(w *World, p *Actor) string {
				hobby("books", 1.5)
				var old *Actor
				for _, a := range w.Actors {
					if a.NPC != nil && !a.NPC.Dead && a.NPC.Age >= 60 && !isChild(a) && (old == nil || a.ID < old.ID) {
						old = a
					}
				}
				if old != nil {
					r := old.NPC.R(p.ID)
					r.Fam, r.Aff = math.Max(r.Fam, 30), math.Max(r.Aff, 30)
					return firstName(old.Name) + " sat you down with a picture book till your mother came. You still go round for stories."
				}
				return "An old neighbour sat you down with a picture book till your mother came."
			}},
		}},
		{"Your fourth year", "Where did you most like to be?", []earlyChoice{
			{"On the river bank with a stick for a rod", func(w *World, p *Actor) string {
				hobby("fishing", 1.5)
				return "Hours on the bank with a stick and a string, and never a fish. You didn't mind."
			}},
			{"In the garden, digging", func(w *World, p *Actor) string {
				hobby("garden", 1.5)
				return "Mud to the elbows, every day, and once a carrot of your own."
			}},
			{"Under the kitchen table, watching the dancing at feast days", func(w *World, p *Actor) string {
				hobby("dancing", 1.5)
				return "You knew every step of the reels before you could do any of them."
			}},
		}},
	}
}

// EarlyYearsMenu: the first years, a moment at a time.
type EarlyYearsMenu struct {
	i    int
	l    list
	said []string
}

func (m *EarlyYearsMenu) Name() string { return "earlyyears" }

func (m *EarlyYearsMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	ms := w.earlyMoments(p)
	if m.i >= len(ms) {
		return true
	}
	mo := ms[m.i]
	m.l.items = m.l.items[:0]
	for _, c := range mo.Choices {
		m.l.items = append(m.l.items, c.Label)
	}
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 150, 180, 340, 16, 4
	c := m.l.update(g)
	if c >= 0 && c < len(mo.Choices) {
		m.said = append(m.said, mo.Age+": "+mo.Choices[c].Do(w, p))
		m.i++
		m.l.sel = 0
		if m.i >= len(ms) {
			w.finishEarlyYears(m.said)
			return true
		}
	}
	return false
}

func (m *EarlyYearsMenu) Draw(g *Game, fb *Img) {
	w := g.W
	ms := w.earlyMoments(w.Player)
	if m.i >= len(ms) {
		return
	}
	mo := ms[m.i]
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x90000000)
	panel(fb, 130, 80, 380, 220)
	header(fb, 146, 88, mo.Age)
	y := 116
	for _, ll := range wrapTo(mo.Prompt, 350) {
		fb.Text(146, y, ll, uiInk, 1)
		y += 10
	}
	m.l.draw(fb, uiInk)
}

func wrapTo(s string, wpx int) []string { return e.Wrap(s, wpx) }

// finishEarlyYears: the years are behind you; play begins.
func (w *World) finishEarlyYears(said []string) {
	p := w.Player
	p.P.EarlyDone = true
	p.P.EarlyYears = said
	w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s's first years in the valley.", p.Name), p.ID)
	w.Message("Your first years", strings.Join(said, "\n"))
}

// earlyYearsDue: a newborn start whose first years haven't been told yet.
func (w *World) earlyYearsDue() bool {
	p := w.Player
	return p != nil && p.P != nil && p.P.Start == StartBorn && !p.P.EarlyDone && p.P.Parents[0] != 0
}

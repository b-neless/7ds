package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Songs and board games of people's own: a song is notes the game plays,
// and a board game is rules the game plays out, move by move.

// SongDef: a tune, as composed.
type SongDef struct {
	Mode  int   // 0 bright, 1 dark, 2 old, 3 lilting
	Tempo int   // 0 slow, 1 steady, 2 lively
	Shape int   // 0 rising, 1 falling, 2 arched, 3 wandering
	Len   int   // 8, 12 or 16 notes
	Notes []int // scale steps from the home note
}

var songModes = []string{"bright", "dark", "old", "lilting"}
var songTempos = []string{"slow", "steady", "lively"}
var songShapes = []string{"rising", "falling", "arched", "wandering"}

// the scales: major, natural minor, dorian, mixolydian (in semitones)
var modeSteps = [][]int{{0, 2, 4, 5, 7, 9, 11}, {0, 2, 3, 5, 7, 8, 10}, {0, 2, 3, 5, 7, 9, 10}, {0, 2, 4, 5, 7, 9, 10}}

func (s *SongDef) valid() bool {
	return s.Mode >= 0 && s.Mode < 4 && s.Tempo >= 0 && s.Tempo < 3 && s.Shape >= 0 && s.Shape < 4 && (s.Len == 8 || s.Len == 12 || s.Len == 16) && len(s.Notes) == s.Len
}

// compose: the notes, from its shape and a turn of the composer's own.
func (s *SongDef) compose(name string) {
	s.Notes = make([]int, s.Len)
	for i := range s.Notes {
		t := float64(i) / float64(s.Len-1)
		var c float64
		switch s.Shape {
		case 0:
			c = t * 7
		case 1:
			c = (1 - t) * 7
		case 2:
			c = math.Sin(t*math.Pi) * 7
		default:
			c = 3.5 + 3*math.Sin(t*math.Pi*3)
		}
		c += (hash01(fmt.Sprintf("note:%s:%d", name, i)) - 0.5) * 4
		s.Notes[i] = int(math.Round(c))
	}
	s.Notes[s.Len-1] = 0 // it comes home
	if s.Shape == 0 {
		s.Notes[s.Len-1] = 7
	}
}

func (s *SongDef) describe() string {
	return fmt.Sprintf("a %s, %s tune of %d notes, %s", songTempos[s.Tempo], songModes[s.Mode], s.Len, songShapes[s.Shape])
}

var noteNames = []string{"C", "D", "E", "F", "G", "A", "B"}

// notation: written out, for a journal.
func (s *SongDef) notation() string {
	var l []string
	for _, n := range s.Notes {
		oct := 0
		for n < 0 {
			n += 7
			oct--
		}
		for n >= 7 {
			n -= 7
			oct++
		}
		nm := noteNames[n]
		if oct > 0 {
			nm += "'"
		} else if oct < 0 {
			nm = strings.ToLower(nm)
		}
		l = append(l, nm)
	}
	return strings.Join(l, " ") + " (" + songModes[s.Mode] + ")"
}

// midi: a scale step as a note.
func (s *SongDef) midi(step int) int {
	sc := modeSteps[s.Mode]
	oct := 0
	for step < 0 {
		step += 7
		oct--
	}
	for step >= 7 {
		step -= 7
		oct++
	}
	return 62 + 12*oct + sc[step]
}

// renderSong: the tune, played on a plucked string.
func renderSong(s *SongDef) *e.Sound {
	dur := []float64{0.55, 0.38, 0.26}[s.Tempo]
	var parts []*e.Sound
	var offs []float64
	for i, n := range s.Notes {
		f := 440 * math.Pow(2, float64(s.midi(n)-69)/12)
		d := dur
		if i == len(s.Notes)-1 {
			d *= 2
		}
		parts = append(parts, e.Tone(e.Triangle, f, f, d*1.4, 0.005, 0.22))
		offs = append(offs, float64(i)*dur)
	}
	return e.MixSounds(parts, offs)
}

// songSound: the sound effect name a song plays under.
func songSound(v *Invention) string { return fmt.Sprintf("song:%d", v.ID) }

// ensureSongSound: put the tune where the mixer can find it.
func ensureSongSound(v *Invention) {
	if sfx == nil || v.Song == nil {
		return
	}
	if k := songSound(v); len(sfx[k]) == 0 {
		sfx[k] = []*e.Sound{renderSong(v.Song)}
	}
}

// PlaySong: playing your song where people can hear.
func (w *World) PlaySong(a *Actor, v *Invention) string {
	if v.Song == nil || !hasIt(v, a) {
		return ""
	}
	if a.Inv.Count(ILute) == 0 && a.Inv.Count(IFlute) == 0 {
		return "You'd want a lute or a flute."
	}
	ensureSongSound(v)
	w.Sound(songSound(v), a)
	a.PlayAnim(AnPlay, HNone, 3)
	var along []string
	for _, o := range w.Actors {
		if o.NPC != nil && o != a && o.Map == a.Map && dist(o.X, o.Y, a.X, a.Y) < 6*TS && o.Alive() && !o.Sleeping {
			o.NPC.Needs[NFun] = math.Min(100, o.NPC.Needs[NFun]+4+6*v.Quality)
			if hasIt(v, o) {
				along = append(along, firstName(o.Name))
				o.NPC.R(a.ID).Aff = math.Min(100, o.NPC.R(a.ID).Aff+1)
			} else if hash01(fmt.Sprintf("hear:%d:%d:%d", v.ID, o.ID, w.dayIndex())) < 0.25 && v.canLearn(w, o) {
				w.learnt(&v.Authorship, o, "hearing "+a.Name+" play it")
			}
		}
	}
	w.checkSignificant(v)
	if a.P != nil {
		a.P.GrowSkill("music", 0.4)
	}
	if len(along) > 0 {
		return fmt.Sprintf("You play %s. %s sing%s along.", v.Name, listNames(along), map[bool]string{true: "s", false: ""}[len(along) == 1])
	}
	return fmt.Sprintf("You play %s: %s.", v.Name, v.Song.describe())
}

// ---------------------------------------------------------------------------
// Board games

// GameRules: a race game, as someone laid it out.
type GameRules struct {
	Track   int  // squares to home: 12, 20 or 30
	Pieces  int  // 1 to 3 each
	Throw   int  // 0 one die, 1 two dice, 2 four sticks
	Capture bool // landing on a rival sends it back to the start
	Safe    int  // every so many squares is safe (0: none)
	Again   bool // the top throw throws again
	Exact   bool // home only on the exact throw
}

var throwNames = []string{"one die", "two dice", "four casting sticks"}

func (g *GameRules) valid() bool {
	return (g.Track == 12 || g.Track == 20 || g.Track == 30) && g.Pieces >= 1 && g.Pieces <= 3 && g.Throw >= 0 && g.Throw <= 2 &&
		(g.Safe == 0 || g.Safe == 4 || g.Safe == 6) && !(g.Track == 12 && g.Throw == 1 && g.Exact)
}

func (g *GameRules) describe() string {
	s := fmt.Sprintf("a race of %d squares, %d piece%s a side, thrown with %s", g.Track, g.Pieces, map[bool]string{true: "", false: "s"}[g.Pieces == 1], throwNames[g.Throw])
	var r []string
	if g.Capture {
		r = append(r, "land on a rival to send it home")
	}
	if g.Safe > 0 {
		r = append(r, fmt.Sprintf("every %dth square is safe", g.Safe))
	}
	if g.Again {
		r = append(r, "the top throw goes again")
	}
	if g.Exact {
		r = append(r, "home only on the exact count")
	}
	if len(r) > 0 {
		s += "; " + strings.Join(r, ", ")
	}
	return s
}

func (g *GameRules) throw(rng *e.Rand) (int, bool) {
	switch g.Throw {
	case 1:
		a, b := 1+rng.Intn(6), 1+rng.Intn(6)
		return a + b, a+b == 12
	case 2:
		n := 0
		for i := 0; i < 4; i++ {
			if rng.Chance(0.5) {
				n++
			}
		}
		if n == 0 {
			return 5, true
		}
		return n, false
	}
	d := 1 + rng.Intn(6)
	return d, d == 6
}

// BoardResult: how a game went.
type BoardResult struct {
	Winner   int // 0 or 1
	Turns    int
	Captures [2]int
}

// playBoard: the game played out by its rules. Skill (0..1) is how often
// each side picks the best move rather than any move.
func playBoard(g *GameRules, skill [2]float64, seed uint64) BoardResult {
	rng := e.NewRand(seed)
	pos := [2][]int{make([]int, g.Pieces), make([]int, g.Pieces)}
	var res BoardResult
	safe := func(sq int) bool { return sq == 0 || g.Safe > 0 && sq%g.Safe == 0 }
	home := func(s int) bool {
		for _, p := range pos[s] {
			if p < g.Track {
				return false
			}
		}
		return true
	}
	side := 0
	for res.Turns = 1; res.Turns < 600; res.Turns++ {
		n, top := g.throw(rng)
		type move struct{ piece, to int }
		var moves []move
		for i, p := range pos[side] {
			if p >= g.Track {
				continue
			}
			to := p + n
			if to > g.Track {
				if g.Exact {
					continue
				}
				to = g.Track
			}
			own := false
			for j, q := range pos[side] {
				own = own || j != i && q == to && to < g.Track && to > 0
			}
			if !own {
				moves = append(moves, move{i, to})
			}
		}
		if len(moves) > 0 {
			best := moves[rng.Intn(len(moves))]
			if rng.Float() < skill[side] {
				bs := -1.0
				for _, m := range moves {
					s := float64(m.to) / float64(g.Track)
					if m.to == g.Track {
						s += 3
					}
					for _, q := range pos[1-side] {
						if g.Capture && q == m.to && !safe(m.to) && m.to < g.Track {
							s += 2 + float64(q)/float64(g.Track)
						}
					}
					if safe(m.to) {
						s += 0.5
					}
					if s > bs {
						bs, best = s, m
					}
				}
			}
			pos[side][best.piece] = best.to
			if g.Capture && !safe(best.to) && best.to < g.Track {
				for j, q := range pos[1-side] {
					if q == best.to {
						pos[1-side][j] = 0
						res.Captures[side]++
					}
				}
			}
			if home(side) {
				res.Winner = side
				return res
			}
		}
		if !(g.Again && top) {
			side = 1 - side
		}
	}
	// a game that won't end: whoever's further on
	sum := func(s int) int {
		t := 0
		for _, p := range pos[s] {
			t += p
		}
		return t
	}
	if sum(1) > sum(0) {
		res.Winner = 1
	}
	return res
}

// PlayBoardGame: a game of it with someone. If they don't know it, you
// teach them as you go.
func (w *World) PlayBoardGame(npc *Actor, v *Invention) string {
	p := w.Player
	if v.Game == nil || !hasIt(v, p) && !hasIt(v, npc) {
		return ""
	}
	taught := ""
	switch {
	case !hasIt(v, p):
		w.learnt(&v.Authorship, p, "playing it with "+npc.Name)
		taught = fmt.Sprintf("%s teaches you as you go. ", firstName(npc.Name))
	case !hasIt(v, npc):
		if !v.canLearn(w, npc) || npc.NPC.R(p.ID).Aff < 0 {
			return "\"Not now.\""
		}
		w.learnt(&v.Authorship, npc, "playing it with "+p.Name)
		taught = fmt.Sprintf("You teach %s as you go. ", firstName(npc.Name))
	}
	sk := [2]float64{math.Min(0.95, 0.3+p.P.Skill("games")/100), 0.35 + 0.3*hash01(fmt.Sprintf("npcgame:%d", npc.ID))}
	res := playBoard(v.Game, sk, uint64(w.Clock)*31+uint64(npc.ID)*7+uint64(v.ID))
	p.P.GrowSkill("games", 0.8)
	w.Clock += 30
	n := npc.NPC
	n.Needs[NFun] = math.Min(100, n.Needs[NFun]+15)
	r := n.R(p.ID)
	r.Aff = math.Min(100, r.Aff+2)
	r.Fam = math.Min(100, r.Fam+3)
	w.checkSignificant(v)
	caps := ""
	if res.Captures[0]+res.Captures[1] > 0 {
		caps = fmt.Sprintf(" (%d pieces sent home)", res.Captures[0]+res.Captures[1])
	}
	if res.Winner == 0 {
		return taught + fmt.Sprintf("You play %s with %s, %d throws%s, and you win. \"Again tomorrow,\" %s says.", v.Name, firstName(npc.Name), res.Turns, caps, n.prn())
	}
	return taught + fmt.Sprintf("You play %s with %s, %d throws%s, and %s wins. \"You'll have me next time.\"", v.Name, firstName(npc.Name), res.Turns, caps, firstName(npc.Name))
}

// songFor: a song of someone's own that a player of tunes knows, now and
// then (half the time they'll play an old one).
func (w *World) songFor(a *Actor) *Invention {
	var l []*Invention
	for _, v := range w.Inventions {
		if v.Done && v.Song != nil && hasIt(v, a) {
			l = append(l, v)
		}
	}
	if len(l) == 0 || w.amb().Chance(0.5) {
		return nil
	}
	return l[w.amb().Intn(len(l))]
}

// bestSong: the best song of people's own you know, for the stage.
func (w *World) bestSong(a *Actor) *Invention {
	var best *Invention
	for _, v := range w.Inventions {
		if v.Done && v.Song != nil && hasIt(v, a) && (best == nil || v.Quality > best.Quality) {
			best = v
		}
	}
	return best
}

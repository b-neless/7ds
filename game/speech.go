package game

import (
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// Speaking aloud. Press Enter (or /) and type: what you say is said out
// loud where you stand, and only those who can hear it hear it. How far it
// carries depends on how you say it (Tab: whisper, say, call out, shout;
// a line in capitals or ending "!!" is a shout), on walls and doors, on
// the noise about (a full tavern, rain, a storm) and on the hearer's own
// ears; the sleeping only wake to a shout. Name someone ("Marta, how are
// you?", or her trade: "Innkeeper, ...") and they answer if they heard;
// ask a group ("Does anyone know where Gil is?") and the one best able to
// answer does, and only one; say something to nobody in particular and
// whoever you're facing answers. Half-heard, people ask you to say it
// again. Shouting in the village turns heads, and at night wakes people
// who won't thank you; call out in the deep woods and nothing answers.
// Villagers remember who you were just talking about: "Where's Gil?" then
// "What does he do?" is about Gil.

const (
	VWhisper = iota
	VSay
	VCall
	VShout
)

var volNames = []string{"whisper", "say", "call out", "shout"}
var volTiles = []float64{2.2, 7, 16, 30}

// hearer: someone who heard, and how clearly (0..1).
type hearer struct {
	a       *Actor
	clarity float64
	dist    float64
}

// noiseAt: how much the din cuts how far speech carries here.
func (w *World) noiseAt(m *Map) float64 {
	f := 1.0
	if m.Indoor {
		n := 0
		for _, a := range w.Actors {
			if a.Map == m && a.NPC != nil && !a.Removed && !a.Sleeping {
				n++
			}
		}
		if n > 6 {
			f *= 0.7 // a crowded room
		}
		if t := w.BuildingByKind(BTavern); t != nil && t.Map == m {
			for _, a := range w.Actors {
				if a.NPC != nil && a.NPC.Role == RoleBard && a.Map == m && a.NPC.Act != nil && a.NPC.Act.Label == "performing" {
					f *= 0.75 // music
					break
				}
			}
		}
		return f
	}
	switch {
	case w.Weather.Kind == WStorm:
		f *= 0.6
	case w.Weather.Raining():
		f *= 0.8
	}
	return f
}

// hearersOf: who hears a line spoken at this volume.
func (w *World) hearersOf(sp *Actor, vol int) []hearer {
	var out []hearer
	if sp.Map == nil {
		return nil
	}
	base := volTiles[vol] * TS * w.noiseAt(sp.Map)
	for _, a := range w.Actors {
		if a == sp || a.NPC == nil || a.Removed || a.NPC.Dead {
			continue
		}
		r := base
		if w.AgeOf(a) > 70 {
			r *= 0.75 // old ears
		}
		if a.Map != sp.Map {
			continue // another floor, another place: out of earshot
		}
		d := dist(a.X, a.Y, sp.X, sp.Y)
		if !w.LineOfSight(sp.Map, sp.X, sp.Y, a.X, a.Y) {
			r *= 0.4 // through a wall
		}
		if a.Sleeping && (vol < VShout || d > r*0.5) {
			continue
		}
		if d <= r {
			out = append(out, hearer{a, 1 - d/r, d})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].dist < out[j].dist })
	return out
}

// titlesOf: what someone may be called by their trade or standing.
func titlesOf(a *Actor) []string {
	switch a.NPC.Role {
	case RoleSmith:
		return []string{"smith", "blacksmith"}
	case RoleInnkeeper:
		return []string{"innkeeper", "landlady", "landlord"}
	case RoleBaker:
		return []string{"baker"}
	case RolePriest:
		return []string{"brother", "priest", "father"}
	case RoleWarden:
		return []string{"warden"}
	case RoleMerchant:
		return []string{"shopkeeper", "merchant"}
	case RoleFarmer:
		return []string{"farmer"}
	case RoleFisher:
		return []string{"fisherman", "fisher"}
	case RoleHerbalist:
		return []string{"herbalist"}
	case RoleScholar:
		return []string{"scholar"}
	case RoleBard:
		return []string{"bard", "minstrel"}
	case RoleCook:
		return []string{"cook"}
	case RoleWoodcutter:
		return []string{"woodcutter"}
	case RoleElder:
		return []string{"elder"}
	}
	return nil
}

// callsFor: the words that, said at the start or end of a line, address
// this person: first and full name, surname, nickname, trade, and what
// you'd call your own spouse.
func (w *World) callsFor(a *Actor) []string {
	full := strings.ToLower(a.Name)
	out := []string{full}
	if t := tokens(full); len(t) > 0 {
		out = append(out, t[0])
	}
	if a.NPC.Surname != "" {
		out = append(out, strings.ToLower(a.NPC.Surname))
	}
	if a.Name == "Nanette Fairweather" {
		out = append(out, "nan", "old nan")
	}
	out = append(out, titlesOf(a)...)
	if p := w.Player; p != nil && a.NPC.Spouse == p.ID {
		out = append(out, "love", "my love", "dear", "darling", "husband", "wife")
	}
	return out
}

var groupWords = []string{"anyone", "anybody", "everyone", "everybody", "somebody", "someone", "all of you", "you all", "folks", "people"}

// addressee: who a line is spoken to: someone called by name at its start
// or end; or a group; or nobody in particular.
func (w *World) addressee(text string, hs []hearer) (*Actor, bool) {
	u := newUtter(text)
	ws := u.words
	if len(ws) == 0 {
		return nil, false
	}
	head := strings.Join(ws[:min(3, len(ws))], " ")
	tail := strings.Join(ws[max(0, len(ws)-2):], " ")
	var best *Actor
	bl := 0
	for _, h := range hs {
		for _, c := range w.callsFor(h.a) {
			cw := strings.Fields(c)
			n := len(cw)
			at := func(s string) bool {
				return s == c || strings.HasPrefix(s, c+" ") || strings.HasSuffix(s, " "+c) || strings.HasPrefix(s, "hey "+c)
			}
			if (at(head) || at(tail)) && n >= bl {
				best, bl = h.a, n
			}
		}
	}
	if best != nil {
		return best, false
	}
	return nil, u.any(groupWords...)
}

// relevance: how well someone could answer a group's question.
func (w *World) relevance(a *Actor, text string) float64 {
	u := newUtter(text)
	in, who := w.Understand(u, a)
	s := 0.0
	switch in {
	case IWherePerson:
		if who != nil && w.knowsWhere(a, who) {
			s += 2
		}
	case IWherePlace:
		s += 1
	case ITrade:
		if w.ShopOf(a) != nil || a.NPC.Work != nil && len(a.NPC.Work.Stock) > 0 {
			s += 2
		}
	}
	n := a.NPC
	s += n.Tr.Social*0.6 + n.R(w.Player.ID).Aff/100
	if n.Role == RoleChild {
		s -= 0.5
	}
	if a.NPC.Act != nil && a.NPC.Act.Kind == ActWork && a.NPC.Work != nil && len(a.NPC.Work.Waiting) > 0 {
		s -= 1 // busy serving
	}
	return s
}

// knowsWhere: whether someone could say where someone else is (they can
// see them, or they live or work together).
func (w *World) knowsWhere(a, who *Actor) bool {
	if who.Map == a.Map && dist(a.X, a.Y, who.X, who.Y) < 14*TS {
		return true
	}
	return a.NPC.Home != nil && a.NPC.Home == who.NPC.Home || a.NPC.Work != nil && a.NPC.Work == who.NPC.Work || a.NPC.R(who.ID).Fam > 30
}

// SpeakAloud: the player says a line. It returns who answered (if anyone)
// and the lines to show, as "Name: words".
func (w *World) SpeakAloud(p *Actor, text string, vol int) (*Actor, []string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil, nil
	}
	if strings.HasSuffix(text, "!!") || (len(text) > 3 && strings.ToUpper(text) == text && strings.ToLower(text) != text) {
		vol = max(vol, VShout)
	}
	log := []string{"You (" + volNames[vol] + "): " + text}
	if vol == VWhisper {
		p.Say("("+text+")", 3)
	} else {
		p.Say(text, 3.5)
	}
	hs := w.hearersOf(p, vol)
	if len(hs) == 0 {
		if vol >= VCall && p.Map == w.Over {
			log = append(log, "No answer comes back but the wind in the trees.")
		}
		return nil, log
	}
	// a shout turns heads, and at night wakes people who won't thank you
	if vol == VShout {
		night := w.Hour() >= 22 || w.Hour() < 6
		for _, h := range hs {
			if h.a.Sleeping && night {
				h.a.NPC.R(p.ID).Aff -= 2
				if h.a.BubbleT <= 0 {
					h.a.Say(pickStr(w, "Keep it down out there!", "Some of us are trying to sleep!"), 3)
				}
				continue
			}
			h.a.FaceToward(p.X, p.Y)
		}
	}
	to, group := w.addressee(text, hs)
	var resp *hearer
	switch {
	case to != nil:
		for i := range hs {
			if hs[i].a == to {
				resp = &hs[i]
			}
		}
	case group && vol != VWhisper:
		best := -99.0
		for i := range hs {
			if hs[i].a.Sleeping {
				continue
			}
			if s := w.relevance(hs[i].a, text) + hs[i].clarity; s > best {
				best, resp = s, &hs[i]
			}
		}
	default:
		// nobody in particular: whoever you're facing, nearest
		fx, fy := dirVec(p.Dir)
		for i := range hs {
			h := &hs[i]
			if h.a.Sleeping {
				continue
			}
			dx, dy := h.a.X-p.X, h.a.Y-p.Y
			if dx*fx+dy*fy > 0 || h.dist < 1.5*TS {
				resp = h
				break
			}
		}
		if resp == nil && len(hs) == 1 && !hs[0].a.Sleeping {
			resp = &hs[0]
		}
	}
	if resp == nil {
		if to == nil && !group {
			log = append(log, "Nobody seems to think you were talking to them.")
		}
		return nil, log
	}
	a := resp.a
	a.FaceToward(p.X, p.Y)
	if a.Sleeping {
		return nil, log
	}
	// half heard: say again
	if resp.clarity < 0.18 || (resp.clarity < 0.35 && w.amb().Chance(0.5)) {
		r := pickStr(w, "Eh? Didn't catch that.", "What's that? Speak up!", "Sorry, what was that?")
		a.Say(r, 3)
		return a, append(log, firstName(a.Name)+": "+r)
	}
	reply, act := w.Converse(a, text)
	w.speechAct = act
	if reply == "" {
		return a, log
	}
	if vol == VWhisper {
		a.Say("("+reply+")", 4) // they whisper back
	} else {
		a.Say(reply, 4)
	}
	return a, append(log, firstName(a.Name)+": "+reply+w.senseClaim(a))
}

// ---- the bar at the bottom of the screen

type SayBar struct {
	line   []rune
	vol    int
	log    []string
	opened bool
}

func (m *SayBar) Name() string { return "say" }

func (m *SayBar) Update(g *Game) bool {
	in := g.In
	w := g.W
	if !m.opened {
		m.opened = true
		m.vol = VSay
		in.Text = in.Text[:0] // the key that opened it
		in.Backspace = 0
		return false
	}
	for _, r := range in.Text {
		switch {
		case r == '\t':
			m.vol = (m.vol + 1) % len(volNames)
		case r == '\n' || r == '\r':
			text := string(m.line)
			m.line = m.line[:0]
			if strings.TrimSpace(text) == "" {
				in.Text = in.Text[:0]
				return true
			}
			who, lines := w.SpeakAloud(w.Player, text, m.vol)
			m.log = append(m.log, lines...)
			act := w.speechAct
			w.speechAct = ""
			if who != nil && act == "#give" {
				in.Text = in.Text[:0]
				g.UI.close(m)
				g.UI.open(&GiveMenu{NPC: who})
				return false
			}
			if who != nil && act == "#shop" {
				if b := w.ShopOf(who); b != nil {
					in.Text = in.Text[:0]
					g.UI.close(m)
					g.UI.open(&ShopMenu{B: b, Keeper: who})
					return false
				}
			}
			if len(m.log) > 6 {
				m.log = m.log[len(m.log)-6:]
			}
		case r >= 32 && len(m.line) < 90:
			m.line = append(m.line, r)
		}
	}
	in.Text = in.Text[:0]
	for ; in.Backspace > 0; in.Backspace-- {
		if len(m.line) > 0 {
			m.line = m.line[:len(m.line)-1]
		}
	}
	if in.Pressed(e.AMenu) {
		in.Consume(e.AMenu)
		return true
	}
	return false
}

func (m *SayBar) Draw(g *Game, fb *Img) {
	y := ScreenH - 62
	for i, l := range m.log {
		ly := y - 11*(len(m.log)-i)
		fb.BlendRect(8, ly-2, e.TextWidth(l)+8, 11, 0x90000000)
		fb.Text(12, ly, l, cWhite, 1)
	}
	fb.BlendRect(8, y, ScreenW-16, 14, 0xc0101018)
	fb.RectLine(8, y, ScreenW-16, 14, e.Hex(0xb8964e))
	lbl := "[" + volNames[m.vol] + "]"
	fb.Text(12, y+3, lbl, e.Hex(0xf0d080), 1)
	cur := string(m.line)
	if int(g.Time*2)%2 == 0 {
		cur += "_"
	}
	fb.Text(16+e.TextWidth(lbl), y+3, cur, cWhite, 1)
	help := "Enter: say · Tab: louder · Esc: done"
	fb.Text(ScreenW-14-e.TextWidth(help), y+3, help, e.Hex(0x8a8478), 1)
}

// sayKeyed: Enter or / during play opens the bar.
func sayKeyed(in *e.Input) bool {
	for _, r := range in.Text {
		if r == '\n' || r == '/' {
			return true
		}
	}
	return false
}

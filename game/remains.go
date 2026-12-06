package game

import (
	"fmt"
	"math"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The dead and what they leave. When someone dies, they lie where they
// fell, under a cloak, with what they actually had on them: their purse,
// whatever was in their pack, and one thing of their own that meant
// something to them. Nothing is invented for them. Examine them and you
// see what anyone would see: who they were, if you knew them (or what
// they were wearing, if you didn't), what they carried openly and how they
// seem to have died, never their private business. Search them and you
// can take what's there, but it isn't yours: it belongs to their family.
// Their kin can take it back; anyone else seen at it is robbing the dead,
// and the family and the Wardens treat it so. Bring their things back to
// their family and it means a great deal, their keepsake most of all. The
// funeral lays them to rest, and what's still with them goes to their
// family, or to the chapel to keep for any kin if they had none. Food
// left with them spoils. A stranger with nobody to bury them is laid to
// rest by the Wardens after a few days.

func init() {
	Items[IKeepsake] = &ItemDef{Name: "Keepsake", Cat: CatQuest, Price: 0, Desc: "Something a person kept close. It means little to anyone else; to their family, a great deal. Give it to them."}
	Items[IGoldCoin] = &ItemDef{Name: "Coins", Cat: CatQuest, Price: 1, Desc: "A dead person's purse. It belongs to their heirs: keeping it is theft, returning it is remembered kindly."}
	finishItems(IKeepsake, IGoldCoin)
}

// keepsakeOf: the one personal thing someone had about them.
func (w *World) keepsakeOf(id int) string {
	opts := []string{"a carved wooden locket", "a worn silver ring", "a pressed flower in a little book", "a child's first tooth in a twist of cloth", "a lucky stone with a hole through it", "a letter folded very small", "a brass button from an old coat", "a lock of hair tied with thread"}
	return opts[int(hash01(fmt.Sprintf("keep%d.%d", w.Seed, id))*float64(len(opts)))%len(opts)]
}

// heirOf: who someone's things go to.
func (w *World) heirOf(dead *Actor) *Actor {
	n := dead.NPC
	if n == nil {
		return nil
	}
	cands := []int{n.Spouse}
	cands = append(cands, n.Children...)
	cands = append(cands, n.Parents[0], n.Parents[1])
	for _, id := range cands {
		if id == 0 {
			continue
		}
		if h := w.actorByID(id); h != nil && (h == w.Player || h.NPC != nil && !h.NPC.Dead && !h.Removed) {
			return h
		}
	}
	return nil
}

// kinOf: whether someone is close family of the dead.
func (w *World) kinOf(dead *Actor, a *Actor) bool {
	n := dead.NPC
	if n == nil || a == nil {
		return false
	}
	if n.Spouse == a.ID || n.Parents[0] == a.ID || n.Parents[1] == a.ID || hasInt(n.Children, a.ID) {
		return true
	}
	if r := n.Rel[a.ID]; r != nil && r.Family {
		return true
	}
	return false
}

// leaveRemains: they lie where they fell, with what they had.
func (w *World) leaveRemains(t *Actor) *Object {
	if t.NPC == nil || t.Map == nil || t.Kind != KNPC {
		return nil
	}
	m := t.Map
	o := &Object{Kind: ORemains, Map: m, X: t.X, Y: t.Y + 4, TX: int(t.X) / TS, TY: int(t.Y) / TS, Bld: -1}
	o.Art = single(paintRemains(t), 16, 8)
	o.Flat = true
	o.Name = "The body of " + t.Name
	o.Var = t.ID
	o.Items = map[ItemID]int{}
	for id, k := range t.Inv.Items {
		if k > 0 {
			o.Items[id] = k
		}
	}
	t.Inv.Items = map[ItemID]int{}
	for id, k := range w.stripGear(t) {
		o.Items[id] += k // what they wore and carried lies with them (npc_gear.go)
	}
	if t.Coins > 0 {
		o.Items[IGoldCoin] = t.Coins
		t.Coins = 0
	}
	if !isChild(t) || w.AgeOf(t) >= 10 {
		o.Items[IKeepsake]++
	}
	o.Stage = w.dayIndex() + 1 // the day they died (+1)
	o.Owner = w.heirOf(t)
	w.diaryToRemains(t, o)
	return w.AddObject(o)
}

// deadOf: whose remains these are.
func (w *World) deadOf(o *Object) *Actor { return w.actorByID(o.Var) }

// ExamineRemains: what you can see.
func (w *World) ExamineRemains(p *Actor, o *Object) string {
	d := w.deadOf(o)
	if d == nil || d.NPC == nil {
		return "Someone lies here under a cloak."
	}
	n := d.NPC
	var bits []string
	known := false
	if p.P != nil {
		for _, a := range w.Actors {
			if a.NPC != nil && a.NPC.R(p.ID) != nil && a == d && a.NPC.R(p.ID).Fam >= 5 {
				known = true
			}
		}
	}
	if known {
		bits = append(bits, "It's "+d.Name+".")
	} else {
		who := "someone"
		if d.Sheet != nil {
			who = pickByLook(d, "a man", "a woman", "a person")
		}
		bits = append(bits, fmt.Sprintf("It's %s you don't know, in %s.", who, clothesWords(d)))
	}
	var arms []string
	for id := range o.Items {
		if Items[id] != nil && Items[id].Weapon != nil {
			arms = append(arms, lower(Items[id].Name))
		}
	}
	if len(arms) > 0 {
		bits = append(bits, "Beside them: "+joinAnd(arms)+".")
	}
	switch c := strings.ToLower(n.DeathCause); {
	case strings.Contains(c, "wolf") || strings.Contains(c, "beast"):
		bits = append(bits, "Something with teeth did this.")
	case strings.Contains(c, "kill") || strings.Contains(c, "fight") || strings.Contains(c, "slain") || strings.Contains(c, "struck"):
		bits = append(bits, "They died by violence.")
	case strings.Contains(c, "fever") || strings.Contains(c, "plague") || strings.Contains(c, "sick") || strings.Contains(c, "flux"):
		bits = append(bits, "They look to have been ill a while.")
	default:
		bits = append(bits, "There's no mark on them.")
	}
	if h := o.Owner; h != nil && known {
		if h == p {
			bits = append(bits, "What they had is yours to take, as their family.")
		} else {
			bits = append(bits, "What they had should go to "+firstName(h.Name)+".")
		}
	}
	return strings.Join(bits, " ")
}

func clothesWords(a *Actor) string {
	if a.Sheet == nil {
		return "plain clothes"
	}
	l := a.Sheet.Look
	col := colourWord(l.C1)
	switch l.Top {
	case TopCoat:
		return "a " + col + " coat"
	case TopJerkin:
		return "a " + col + " jerkin"
	case TopArmor:
		return "armour"
	}
	return "a " + col + " tunic"
}

// colourWord: a plain name for a colour.
func colourWord(c uint32) string {
	r, g, b := float64(c>>16&255), float64(c>>8&255), float64(c&255)
	switch {
	case r > 180 && g > 180 && b > 180:
		return "pale"
	case r < 70 && g < 70 && b < 70:
		return "dark"
	case r > g && r > b && r-math.Max(g, b) > 40:
		return "red"
	case g > r && g > b:
		return "green"
	case b > r && b > g:
		return "blue"
	case r > 140 && g > 110 && b < 90:
		return "brown"
	}
	return "grey"
}

// tookFromDead: taking something from a body. Kin may; anyone else is
// robbing the dead, if seen, and the family remember it.
func (w *World) tookFromDead(a *Actor, o *Object, id ItemID) {
	d := w.deadOf(o)
	if a.P == nil || d == nil {
		return
	}
	if a.P.FromDead == nil {
		a.P.FromDead = map[int]map[ItemID]int{}
	}
	if a.P.FromDead[d.ID] == nil {
		a.P.FromDead[d.ID] = map[ItemID]int{}
	}
	if w.issuedKit(d, id) {
		w.tookKit(a, d, id) // the Wardens', not the family's (issued_kit.go)
		return
	}
	a.P.FromDead[d.ID][id]++
	if w.kinOf(d, a) || o.Owner == a {
		return // recovering family things
	}
	for _, b := range w.Actors {
		if b.NPC == nil || b.Sleeping || b.Map != a.Map || dist(b.X, b.Y, a.X, a.Y) > 9*TS || !w.LineOfSight(b.Map, b.X, b.Y-14, a.X, a.Y-14) {
			continue
		}
		r := b.NPC.R(a.ID)
		if w.kinOf(d, b) {
			r.Aff = math.Max(-100, r.Aff-15)
			b.NPC.Emo.Anger = math.Min(1, b.NPC.Emo.Anger+0.6)
			b.NPC.Emo.Sad = math.Min(1, b.NPC.Emo.Sad+0.3)
			b.NPC.Remember(w, MemTheft, a.ID, 0.8, "took "+firstName(d.Name)+"'s things off their body")
			b.Say(pickAmb(w, "Those are "+firstName(d.Name)+"'s! Put them back!", "How could you? Before they're even buried!"), 3.5)
		}
	}
}

// returnedFromDead: giving a dead person's thing to their family.
func (w *World) returnedFromDead(npc *Actor, id ItemID) (string, bool) {
	p := w.Player
	if p.P == nil || p.P.FromDead == nil {
		return "", false
	}
	for deadID, items := range p.P.FromDead {
		if items[id] <= 0 {
			continue
		}
		d := w.actorByID(deadID)
		if d == nil || !w.kinOf(d, npc) {
			continue
		}
		items[id]--
		r := npc.NPC.R(p.ID)
		fn := firstName(d.Name)
		npc.Inv.Add(id, 1)
		if id == IKeepsake {
			r.Aff = math.Min(100, r.Aff+25)
			r.Trust = math.Min(100, r.Trust+15)
			npc.NPC.Remember(w, MemHelped, p.ID, 1, "brought back "+fn+"'s "+w.keepsakeOf(deadID))
			npc.NPC.Low = math.Max(0, npc.NPC.Low-0.1)
			return fmt.Sprintf("That's %s... %s's. I thought it was lost. *holds it a long while* Thank you.", w.keepsakeOf(deadID), fn), true
		}
		r.Aff = math.Min(100, r.Aff+8)
		r.Trust = math.Min(100, r.Trust+5)
		npc.NPC.Remember(w, MemHelped, p.ID, 0.6, "brought back "+fn+"'s things")
		return fmt.Sprintf("That was %s's. You brought it back to us. Thank you.", fn), true
	}
	return "", false
}

// remainsDay: food left with them spoils; the funeral lays them to rest
// and their things go to their family (or the chapel, for any kin); a
// stranger is buried by the Wardens after a few days.
func (w *World) remainsDay() {
	w.lostDay()
	today := w.dayIndex()
	for _, m := range w.MapList {
		for _, o := range append([]*Object{}, m.Objects...) {
			if o.Kind != ORemains || o.Hidden {
				continue
			}
			for id, k := range o.Items {
				if perishRate(id) > 0 {
					delete(o.Items, id)
					o.Items[ISpoiled] += k
				}
			}
			d := w.deadOf(o)
			pending := false
			for _, c := range w.Ceremonies {
				if c.Kind == "funeral" && c.isWho(o.Var) {
					pending = true
				}
			}
			died := o.Stage - 1
			wait := 4 // a stranger, for the Wardens to see to
			if o.Owner != nil || d != nil && w.heirOf(d) != nil {
				wait = 2 // family see to it
			}
			if pending || today-died < wait {
				continue
			}
			if !o.Found && w.remoteSpot(o) {
				continue // nobody knows where they lie (remains_lost.go)
			}
			w.layToRest(o, d)
		}
	}
}

// layToRest: the body is buried and their things go where they should.
func (w *World) layToRest(o *Object, d *Actor) {
	delete(o.Items, ISpoiled)
	w.kitBackToPost(o, d) // a Warden's issue goes back to the armoury (issued_kit.go)
	heir := o.Owner
	name := "someone"
	if d != nil {
		name = d.Name
	}
	switch {
	case heir == w.Player && heir != nil:
		for id, k := range o.Items {
			if id == IGoldCoin {
				heir.Coins += k
			} else {
				heir.Inv.Add(id, k)
			}
		}
		w.Toast(name+"'s things have come to you.", 0xd0c8b8)
	case heir != nil && heir.NPC != nil && !heir.Removed:
		for id, k := range o.Items {
			if id == IGoldCoin {
				heir.Coins += k
			} else {
				heir.Inv.Add(id, k)
			}
		}
	default:
		if len(o.Items) > 0 {
			w.keepAtChapel(name, o.Items) // (auction.go)
			w.ChronicleKind(HGeneral, 1, "The belongings of "+name+" are kept at the chapel for any kin who come.")
		}
	}
	w.RemoveObject(o)
}

// RemainsSave: a body not yet laid to rest.
type RemainsSave struct {
	Map                     string
	X, Y                    float64
	Dead                    int
	Items                   map[ItemID]int `json:",omitempty"`
	Died                    int
	Heir                    int  `json:",omitempty"`
	Found, Missing, Covered bool `json:",omitempty"` // (remains_lost.go)
}

func (w *World) saveRemains() []RemainsSave {
	var out []RemainsSave
	for _, m := range w.MapList {
		for _, o := range m.Objects {
			if o.Kind == ORemains && !o.Hidden {
				rs := RemainsSave{Map: m.ID, X: o.X, Y: o.Y, Dead: o.Var, Items: o.Items, Died: o.Stage, Found: o.Found, Missing: o.Missing, Covered: o.Covered}
				if o.Owner != nil {
					rs.Heir = o.Owner.ID
				}
				out = append(out, rs)
			}
		}
	}
	return out
}

func (w *World) loadRemains(rs []RemainsSave) {
	for _, r := range rs {
		m := w.Maps[r.Map]
		d := w.actorByID(r.Dead)
		if m == nil || d == nil {
			continue
		}
		o := &Object{Kind: ORemains, Map: m, X: r.X, Y: r.Y, TX: int(r.X) / TS, TY: int(r.Y) / TS, Bld: -1}
		o.Art = single(paintRemains(d), 16, 8)
		o.Flat = true
		o.Name = "The body of " + d.Name
		o.Var, o.Items, o.Stage = r.Dead, r.Items, r.Died
		if o.Items == nil {
			o.Items = map[ItemID]int{}
		}
		if r.Heir != 0 {
			o.Owner = w.actorByID(r.Heir)
		}
		o.Found, o.Missing, o.Covered = r.Found, r.Missing, r.Covered
		if o.Covered {
			w.coverRemains(o)
		}
		w.AddObject(o)
	}
}

// paintRemains: a still form under a cloak, boots showing. Nothing more.
func paintRemains(a *Actor) *Img {
	m := e.NewImage(32, 14)
	cloak := e.Hex(0x5a4a3a)
	if a.Sheet != nil && a.Sheet.Look.C2 != 0 {
		cloak = e.Mix(e.Hex(a.Sheet.Look.C2), e.Hex(0x4a4038), 0.5)
	}
	m.FillEllipse(2, 3, 26, 9, cloak)
	m.FillEllipse(4, 4, 8, 4, e.Mix(cloak, e.Hex(0xffffff), 0.12))
	m.FillRect(27, 6, 3, 3, e.Hex(0x3a2a1e)) // boots
	m.FillRect(27, 9, 3, 2, e.Hex(0x3a2a1e))
	m.Outline(cOutline)
	return m
}

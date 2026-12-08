package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Remembering what you don't like (LIFE §155). Tell a friend you can't
// stand dancing, dice, fishing, the Kettle's crowd, music or a food, and
// they remember it. Good friends ask you to things now and then, the
// things they enjoy themselves (a jig at the Kettle, dice, fishing off the
// bank, a walk by the river, supper at theirs): they never ask you to what
// they know you dislike, and they never bring you a food you've said you
// hate. If you don't come it's a pity, not a broken promise.

// dislikeWords: what you might say you don't like, and what it means.
var dislikeWords = []struct {
	Key   string
	Words []string
}{
	{"dancing", []string{"dancing", "dance", "dances", "jig", "reel"}},
	{"dice", []string{"dice", "gambling", "betting"}},
	{"fishing", []string{"fishing", "fish"}},
	{"the Kettle", []string{"the kettle", "taverns", "tavern", "drinking", "ale", "crowds", "crowded"}},
	{"music", []string{"music", "singing", "songs", "the lute"}},
	{"walking", []string{"walking", "walks", "long walks"}},
}

// TellDislike: telling someone what you don't care for.
func (w *World) TellDislike(npc *Actor, u *utter) string {
	n := npc.NPC
	said := " " + strings.ToLower(u.raw) + " "
	for _, d := range dislikeWords {
		for _, wd := range d.Words {
			if strings.Contains(said, " "+wd+" ") || strings.Contains(said, " "+wd+".") || strings.Contains(said, " "+wd+",") {
				if n.KnowsDislike == nil {
					n.KnowsDislike = map[string]bool{}
				}
				n.KnowsDislike[d.Key] = true
				return pickAmb(w, "Not one for "+d.Key+"? I'll remember that.", "Noted. No "+d.Key+" for you, then.", "Fair enough. I'll not ask you to "+d.Key+".")
			}
		}
	}
	// a food
	stop := map[string]bool{"jar": true, "mug": true, "loaf": true, "sack": true, "fresh": true, "river": true, "with": true, "slice": true, "bowl": true}
	best, bs := INone, 0
	for id := ItemID(1); id < NumItems; id++ {
		it := Items[id]
		if it == nil || it.Cat != CatFood {
			continue
		}
		for _, wd := range strings.Fields(strings.ToLower(it.Name)) {
			wd = strings.Trim(wd, "'s,")
			if len(wd) >= 4 && !stop[wd] && strings.Contains(said, " "+wd) && len(wd) > bs {
				best, bs = id, len(wd)
			}
		}
	}
	if best == INone {
		return ""
	}
	if n.KnowsHate == nil {
		n.KnowsHate = map[ItemID]bool{}
	}
	n.KnowsHate[best] = true
	delete(n.KnowsFav, best)
	return "No " + strings.ToLower(Items[best].Name) + " for you, then. I'll remember."
}

// invitation: something a friend might ask you to.
type invitation struct {
	Key   string // what it is, as a dislike would name it
	What  string
	Place string
	Hour  float64
	Spot  func(w *World, a *Actor) (*Map, float64, float64, bool)
	Likes func(w *World, a *Actor) bool // whether they'd enjoy it themselves
}

var invitations = []invitation{
	{"dancing", "a jig at the Kettle", "the Kettle", 19.5, kettleSpot, func(w *World, a *Actor) bool { return len(w.dancesOf(a)) > 0 && a.NPC.Tr.Social > 0.4 }},
	{"dice", "a game of dice at the Kettle", "the Kettle", 20, kettleSpot, func(w *World, a *Actor) bool { return a.NPC.Tr.Social > 0.5 && a.NPC.Tr.Curious > 0.3 }},
	{"fishing", "an evening's fishing off the bank", "the river bank", 18, bankSpot, func(w *World, a *Actor) bool { return a.NPC.Role == RoleFisher || a.NPC.Tr.Curious < 0.5 }},
	{"walking", "a walk by the river", "the bridge", 18.5, bridgeSpot, func(w *World, a *Actor) bool { return true }},
	{"", "supper at theirs", "their house", 18.5, homeSpot, func(w *World, a *Actor) bool { return a.NPC.Home != nil && a.NPC.Tr.Generous > 0.4 }},
}

func kettleSpot(w *World, a *Actor) (*Map, float64, float64, bool) {
	b := w.BuildingByKind(BTavern)
	if b == nil {
		return nil, 0, 0, false
	}
	x, y := b.Center()
	return b.Map, x, y, true
}

func homeSpot(w *World, a *Actor) (*Map, float64, float64, bool) {
	h := a.NPC.Home
	if h == nil {
		return nil, 0, 0, false
	}
	x, y := h.Center()
	return h.Map, x, y, true
}

func bankSpot(w *World, a *Actor) (*Map, float64, float64, bool) {
	if banks := w.paddleBanks(); len(banks) > 0 {
		x, y := tileCenter(banks[len(banks)/2].bx, banks[len(banks)/2].by)
		return w.Over, x, y, true
	}
	return nil, 0, 0, false
}

func bridgeSpot(w *World, a *Actor) (*Map, float64, float64, bool) {
	m := w.Over
	for ty := 0; ty < m.H; ty++ {
		for tx := 0; tx < m.W; tx++ {
			if m.At(tx, ty) == TBridge {
				x, y := tileCenter(tx, ty)
				return m, x, y, true
			}
		}
	}
	return bankSpot(w, a)
}

// inviteFor: what this friend would ask you to, minding what they know
// you don't like; nil if nothing.
func (w *World) inviteFor(a *Actor) *invitation {
	n := a.NPC
	var opts []*invitation
	for i := range invitations {
		iv := &invitations[i]
		if iv.Key != "" && n.KnowsDislike[iv.Key] {
			continue // they know better than to ask
		}
		if iv.Place == "the Kettle" && n.KnowsDislike["the Kettle"] {
			continue
		}
		if !iv.Likes(w, a) {
			continue
		}
		opts = append(opts, iv)
	}
	if iv := w.animalInvite(a); iv != nil {
		opts = append(opts, iv, iv) // what they know you love, more often than not
	}
	if len(opts) == 0 {
		return nil
	}
	return opts[int(hash01(fmt.Sprintf("inv:%d:%d", a.ID, w.dayIndex()))*float64(len(opts)))%len(opts)]
}

// invitationsDay: now and then a good friend asks you to something this
// evening. They come; whether you do is up to you.
func (w *World) invitationsDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Dead || w.postOnce("invite") > w.today1()-3 || !w.amb().Chance(0.35) {
		return
	}
	var friends []*Actor
	for _, a := range w.Actors {
		n := a.NPC
		if n == nil || a.Kind != KNPC || a.Removed || n.Dead || n.Away != "" || n.Region != "" || isChild(a) || n.Companion {
			continue
		}
		if r := n.Rel[p.ID]; r != nil && r.Aff >= 55 && w.meetingWith(a.ID) == nil {
			friends = append(friends, a)
		}
	}
	if len(friends) == 0 {
		return
	}
	sort.Slice(friends, func(i, j int) bool { return friends[i].ID < friends[j].ID })
	a := friends[w.amb().Intn(len(friends))]
	if w.Invite(a) != "" {
		w.markPost("invite", w.today1())
	}
}

// Invite: a friend asks you to something this evening, as a meeting.
func (w *World) Invite(a *Actor) string {
	iv := w.inviteFor(a)
	if iv == nil {
		return ""
	}
	m, x, y, ok := iv.Spot(w, a)
	if !ok {
		return ""
	}
	place := iv.Place
	if place == "their house" {
		place = firstName(a.Name) + "'s"
	}
	w.Meetings = append(w.Meetings, &Meeting{Who: a.ID, Map: m.ID, X: x, Y: y, Place: place, Day: w.dayIndex(), Hour: iv.Hour, Invite: true, What: iv.What})
	msg := fmt.Sprintf("%s asks you to %s, %s, at %s.", a.Name, iv.What, w.whenWords(w.dayIndex(), iv.Hour), place)
	w.Toast(msg, 0xf0e0b0)
	return msg
}

// hatedFood: whether a friend knows you can't stand it.
func (n *NPC) hatedFood(id ItemID) bool { return n.KnowsHate[id] }

// invitationMissed: you didn't come; a pity, no more.
func (w *World) invitationMissed(a *Actor) {
	r := a.NPC.R(w.Player.ID)
	r.Aff = math.Max(-100, r.Aff-1)
}

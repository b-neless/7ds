package game

import (
	"fmt"
	"math"
	"strings"
)

// Fame abroad (LIFE §50). A champion's name travels: win in the valley and
// before long a letter comes from a town with a fighting ground of its
// own, its tourney's organiser asking you to come and fight there on such
// a day, for such a purse. Getting there is up to you (the passages are
// real). Be in that town on the day and you can fight: as the town isn't
// walked, the bouts are told in words, decided by your strength and gear
// against theirs, round by round. Win it and the purse is paid, the title
// is yours, the realm hears of it, and the town knows your face from then
// on; people you've fought in front of know you when you come back. Only
// friendly and knightly grounds invite outsiders; the cruel pits never.

// AbroadInvite: an invitation to fight at a town's tourney.
type AbroadInvite struct {
	Town, Kind, Ground, From string
	Day                      int // dayIndex of the event
	Purse                    int
	Done                     bool   `json:",omitempty"`
	Result                   string `json:",omitempty"`
}

// championed: what you've won, as the titles say.
func championed(p *Actor) int {
	n := 0
	for _, h := range p.P.Honours {
		if strings.HasPrefix(h, "Champion of") {
			n++
		}
	}
	return n
}

// openInvite: an invitation you haven't yet fought or missed.
func (w *World) openInvite() *AbroadInvite {
	for _, iv := range w.Player.P.Invites {
		if !iv.Done && iv.Day >= w.dayIndex() {
			return iv
		}
	}
	return nil
}

// inviteHosts: towns that might ask you: a ground of their own, a custom
// of fighting for sport that isn't cruel, no war, and a passage from
// Kingsbridge to get there by.
func (w *World) inviteHosts() []*Settlement {
	r := w.Realm
	if r == nil {
		return nil
	}
	w.arenasSet()
	var out []*Settlement
	for _, s := range r.Settlements {
		if s.Home || s.Abandoned || s.Arena == "" || s.Plague > 0 {
			continue
		}
		k := r.K(s.Kingdom)
		if k == nil || k.Fallen || k.Arena != ArenaFriendly && k.Arena != ArenaKnightly || r.InWar(k.Name) != nil {
			continue
		}
		reach := s.Name == "Kingsbridge"
		for _, sv := range w.servicesFrom("Kingsbridge") {
			reach = reach || sv.To == s.Name
		}
		if reach {
			out = append(out, s)
		}
	}
	return out
}

// inviteAbroad: a letter from a town's organiser. Returns the invitation,
// or nil if there's nowhere to ask you.
func (w *World) inviteAbroad() *AbroadInvite {
	p := w.Player
	if p == nil || p.P == nil || w.openInvite() != nil {
		return nil
	}
	hosts := w.inviteHosts()
	if len(hosts) == 0 {
		return nil
	}
	s := hosts[int(hash01(fmt.Sprintf("invhost%d", w.dayIndex()))*float64(len(hosts)))%len(hosts)]
	k := w.Realm.K(s.Kingdom)
	kind := "sword tournament"
	if k.Arena == ArenaFriendly && hash01("invk"+s.Name) < 0.4 {
		kind = "wrestling"
	}
	org := givenNames[int(hash01("invo:"+s.Name)*float64(len(givenNames)))%len(givenNames)] + " " + surnames[int(hash01("invos:"+s.Name)*float64(len(surnames)))%len(surnames)]
	iv := &AbroadInvite{Town: s.Name, Kind: kind, Ground: s.Arena, From: org,
		Day:   w.dayIndex() + 14 + int(hash01("invd"+s.Name)*10),
		Purse: 30 + 10*min(3, championed(p)) + int(hash01("invp"+s.Name)*20)}
	p.P.Invites = append(p.P.Invites, iv)
	w.sendLetter(Mail{From: org, Sign: firstName(org), Subject: "An invitation to fight at " + s.Name, Day: w.dayIndex() + 1,
		Body: fmt.Sprintf("Word of your wins has reached us at %s. Our %s at the %s is on %s, and the purse is %d. We'd be honoured if you'd come and fight. Find your own way here; the passages from Kingsbridge serve us. Ask for me at the ground on the day.", s.Name, kind, strings.TrimPrefix(s.Arena, "the "), w.whenDay(iv.Day), iv.Purse)})
	return iv
}

// abroadInvitesDay: now and then a champion's name brings a letter.
func (w *World) abroadInvitesDay() {
	p := w.Player
	if p == nil || p.P == nil || p.P.Dead || championed(p) == 0 || w.openInvite() != nil {
		return
	}
	if hash01(fmt.Sprintf("invday%d", w.dayIndex())) < 0.03 {
		w.inviteAbroad()
	}
	// invitations missed
	for _, iv := range p.P.Invites {
		if !iv.Done && iv.Day < w.dayIndex() {
			iv.Done, iv.Result = true, "missed"
		}
	}
}

// abroadFoe: who you meet in a round: a travelling fighter you know, if
// one's in town, or one of the town's own.
func (w *World) abroadFoe(iv *AbroadInvite, round int) (string, float64) {
	for _, id := range w.Fighters {
		a := w.actorByID(id)
		if a != nil && a.NPC != nil && !a.NPC.Dead && a.NPC.Retired == "" && a.NPC.Away == iv.Town && round == 2 {
			return a.Name, w.boutPower(a)
		}
	}
	h := hash01(fmt.Sprintf("foe:%s:%d:%d", iv.Town, iv.Day, round))
	name := givenNames[int(h*float64(len(givenNames)))%len(givenNames)] + " " + surnames[int(hash01(fmt.Sprintf("foes:%s:%d:%d", iv.Town, iv.Day, round))*float64(len(surnames)))%len(surnames)] + " of " + iv.Town
	return name, 0.8 + 0.5*float64(round) + 0.9*h
}

// FightAbroad: the tourney at the town, told round by round.
func (w *World) FightAbroad(iv *AbroadInvite) string {
	p := w.Player
	if iv.Done {
		return "You've had your day at " + iv.Town + "."
	}
	if p.P.Away != iv.Town || w.dayIndex() != iv.Day {
		return fmt.Sprintf("The %s at %s is %s.", iv.Kind, iv.Town, w.whenDay(iv.Day))
	}
	iv.Done = true
	rounds := []string{"the first round", "the semi-final", "the final"}
	var parts []string
	pp := w.boutPower(p) * wearFactor(p) * (0.6 + 0.4*p.HP/math.Max(1, p.MaxHP))
	for r, rn := range rounds {
		foe, fp := w.abroadFoe(iv, r)
		win := hash01(fmt.Sprintf("abroadbout:%s:%d:%d", iv.Town, iv.Day, r)) < pp/(pp+fp)
		if !win {
			p.HP = math.Max(1, p.HP-p.MaxHP*0.2)
			parts = append(parts, fmt.Sprintf("In %s you meet %s, and lose: put down twice and out of it.", rn, foe))
			iv.Result = "lost in " + rn
			w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s fought in the %s at %s and went out in %s.", p.Name, iv.Kind, iv.Town, rn), p.ID)
			return strings.Join(parts, " ") + " The crowd clap you off all the same."
		}
		parts = append(parts, fmt.Sprintf("In %s you meet %s, and win.", rn, foe))
	}
	iv.Result = "champion"
	p.Coins += iv.Purse
	title := fmt.Sprintf("Champion of the %s at %s, %d", iv.Kind, iv.Town, w.Year())
	p.P.Honours = append(p.P.Honours, title)
	if p.P.KnownIn == nil {
		p.P.KnownIn = map[string]bool{}
	}
	p.P.KnownIn[iv.Town] = true
	w.AddFame(6)
	text := fmt.Sprintf("%s of Thistledown won the %s at %s.", p.Name, iv.Kind, iv.Town)
	w.realmNews(w.Day(), w.Realm.S(iv.Town), 0.35, HGeneral, text)
	w.ChronicleKind(HPlayer, 2, text, p.ID)
	return strings.Join(parts, " ") + fmt.Sprintf(" The purse is yours: %d coins, and %s shakes your hand in front of the whole ground.", iv.Purse, iv.From)
}

// recognised: the town knows you: you've fought there, or your name's
// gone before you in your own kingdom.
func (w *World) recognised(town string) string {
	p := w.Player
	if p.P.KnownIn[town] {
		return fmt.Sprintf(" At the gate someone points: \"That's the one who won here!\" Heads turn all down the street.")
	}
	s := w.Realm.S(town)
	home := w.Realm.Home()
	if s != nil && home != nil && s.Kingdom == home.Kingdom && championed(p) >= 2 {
		return " A carter at the gate squints at you: \"Aren't you the champion from Thistledown?\""
	}
	return ""
}

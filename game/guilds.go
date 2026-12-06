package game

import (
	"fmt"
	"math"
	"strings"
)

// Guilds and adventuring parties. They live in the realm simulation; from
// the valley you reach them by letter, carried by the caravan. A guild asks
// for dues each season and gives its members something real in return; a
// party sends word when it rides out, and you can ride with them.

type Membership struct {
	Name   string
	Kind   string
	Seat   string
	Since  int // day joined
	Paid   int // seasons of dues paid
	Season int // the last season (year*4+season) dues were taken
}

type Letter struct {
	To     string
	Party  bool
	Sent   int
	Arrive int
}

var guildDues = map[string]int{"merchants": 40, "mages": 30, "masons": 20, "healers": 20, "thieves": 25, "adventurers": 15}

var guildBenefit = map[string]string{
	"merchants":   "better prices in every shop",
	"mages":       "faster growth in arcana and mastery",
	"masons":      "faster growth in every craft",
	"healers":     "medicine and bandages at a healer's price",
	"thieves":     "shorter sentences and a cheaper night warden",
	"adventurers": "more renown for your deeds, and work with any party",
}

var guildRanks = []string{"Initiate", "Member", "Journeyman", "Master"}

func (m *Membership) RankName() string { return guildRanks[m.Rank()] }
func (m *Membership) Rank() int        { return min(3, m.Paid/2) }

// guildPerk is how strong a guild's benefit is for you (0 if not a member of that kind).
func (w *World) guildPerk(kind string) float64 {
	p := w.Player
	if p == nil || p.P == nil || p.P.Guild == nil || p.P.Guild.Kind != kind {
		return 0
	}
	return 1 + 0.25*float64(p.P.Guild.Rank())
}

func (w *World) newsMentions(name string) bool {
	if w.Realm == nil {
		return false
	}
	name = strings.ToLower(name)
	for _, n := range w.Realm.News {
		if n.Delivered && strings.Contains(strings.ToLower(n.Text), name) {
			return true
		}
	}
	return false
}

// KnownGuilds: those Thistledown has heard of.
func (w *World) KnownGuilds() []*Guild {
	if w.Realm == nil {
		return nil
	}
	var out []*Guild
	for _, g := range w.Realm.Guilds {
		if g.Gone {
			continue
		}
		s := w.Realm.S(g.Seat)
		if (s != nil && s.Known && g.Founded <= StartYear) || w.newsMentions(g.Name) {
			out = append(out, g)
		}
	}
	return out
}

func (w *World) KnownParties() []*Party {
	if w.Realm == nil {
		return nil
	}
	var out []*Party
	for _, p := range w.Realm.Parties {
		if !p.Gone && w.newsMentions(p.Name) {
			out = append(out, p)
		}
	}
	return out
}

func (w *World) guildNamed(n string) *Guild {
	if w.Realm == nil {
		return nil
	}
	for _, g := range w.Realm.Guilds {
		if g.Name == n {
			return g
		}
	}
	return nil
}

func (w *World) partyNamed(n string) *Party {
	if w.Realm == nil {
		return nil
	}
	for _, p := range w.Realm.Parties {
		if p.Name == n {
			return p
		}
	}
	return nil
}

// letterDays: how long the caravan takes to carry a letter there.
func (w *World) letterDays(place string) int {
	r := w.Realm
	home, s := (*Settlement)(nil), r.S(place)
	for _, x := range r.Settlements {
		if x.Home {
			home = x
		}
	}
	if home == nil || s == nil {
		return 4
	}
	d := math.Hypot(float64(home.X-s.X), float64(home.Y-s.Y))
	return int(e_clamp(2+d/12, 2, 10))
}

// partyPower is what you'd bring to a party.
func (w *World) partyPower() float64 {
	p := w.Player
	f := 0.0
	for _, v := range p.P.Fame {
		f += v
	}
	return w.ValorOf(p)/3 + f*0.5
}

// guildBar: whether they'd have you, and if not, why.
func (w *World) guildBar(kind string) (bool, string) {
	p := w.Player
	pd := p.P
	fame := 0.0
	for _, v := range pd.Fame {
		fame += v
	}
	switch kind {
	case "merchants":
		if p.Coins+pd.Bank < 200 {
			return false, "The company admits only those of some means. (Have 200 gold between purse and bank.)"
		}
	case "mages":
		if pd.Arcana < 2 && pd.Mastery < 1 {
			return false, "The society writes that it admits only those who have begun to study. (Grow your arcana.)"
		}
	case "masons":
		if pd.Skill("smithing")+pd.Skill("woodcraft")+pd.Skill("smelting") < 8 {
			return false, "The guild wants to see a craftsman's hands first. (Practise smithing or woodcraft.)"
		}
	case "healers":
		if pd.Skill("cooking") < 5 && !pd.ReadTitles["Herbs of the Wend"] {
			return false, "The order asks that you know your herbs. (Read Herbs of the Wend, or cook.)"
		}
	case "thieves":
		if w.Crime.Offences < 1 {
			return false, "Nobody answers. Perhaps they only write to people with a reputation."
		}
	case "adventurers":
		if fame < 5 && w.ValorOf(p) < 110 {
			return false, "The guild has never heard of you. (Make a name for yourself first.)"
		}
	}
	return true, ""
}

// WriteLetter sends an application by the caravan.
func (w *World) WriteLetter(to string, party bool) string {
	p := w.Player
	pd := p.P
	for _, l := range pd.Letters {
		if l.To == to {
			return "You're still waiting for an answer from them."
		}
	}
	if !party && pd.Guild != nil {
		return "You'd have to leave " + pd.Guild.Name + " first."
	}
	if party && pd.Party != "" {
		return "You already ride with " + pd.Party + "."
	}
	if p.Coins < 2 {
		return "Postage is 2 gold."
	}
	place := ""
	if party {
		pt := w.partyNamed(to)
		if pt == nil || pt.Gone {
			return "No one knows where they are now."
		}
		place = pt.Home
	} else {
		g := w.guildNamed(to)
		if g == nil || g.Gone {
			return "That guild is no more."
		}
		place = g.Seat
	}
	p.Coins -= 2
	day := w.dayIndex()
	pd.Letters = append(pd.Letters, Letter{To: to, Party: party, Sent: day, Arrive: day + 2*w.letterDays(place)})
	return fmt.Sprintf("You write to %s and give the letter to the caravan, with 2 gold for the carriage. An answer could take %d days.", to, 2*w.letterDays(place))
}

// guildsDay answers letters, takes dues and keeps memberships honest.
func (w *World) guildsDay() {
	p := w.Player
	if p == nil || p.P == nil || w.Realm == nil {
		return
	}
	pd := p.P
	day := w.dayIndex()
	keep := pd.Letters[:0]
	for _, l := range pd.Letters {
		if l.Arrive > day {
			keep = append(keep, l)
			continue
		}
		w.answerLetter(l)
	}
	pd.Letters = keep
	if m := pd.Guild; m != nil {
		g := w.guildNamed(m.Name)
		if g == nil || g.Gone {
			w.letterNote(m.Name, "The guild has dissolved. Your membership ends with it.", 0xffc080)
			pd.Guild = nil
		} else if season := w.Year()*4 + w.Season(); season != m.Season {
			dues := guildDues[m.Kind]
			switch {
			case p.Coins >= dues:
				p.Coins -= dues
			case pd.Bank >= dues:
				pd.Bank -= dues
			default:
				w.letterNote(m.Name, "You couldn't pay your dues, and your name is struck from the rolls.", 0xff9080)
				pd.Guild = nil
				return
			}
			before := m.Rank()
			m.Season = season
			m.Paid++
			g.Members++
			if m.Rank() > before {
				w.Toast(fmt.Sprintf("%s raises you to %s.", m.Name, m.RankName()), 0xa0e0ff)
				w.ChronicleKind(HPlayer, 1, fmt.Sprintf("%s was made %s of %s.", p.Name, strings.ToLower(m.RankName()), m.Name), p.ID)
			} else {
				w.Toast(fmt.Sprintf("Dues to %s: %d gold.", m.Name, dues), 0xc8c0b0)
			}
		}
	}
	if pd.Party != "" {
		pt := w.partyNamed(pd.Party)
		if pt == nil || pt.Gone {
			why := "is no more"
			if pt != nil {
				switch pt.Fate {
				case "disbanded":
					why = "has disbanded"
				case "lost with all hands":
					why = "was lost with all hands"
				case "retired famous":
					why = "has retired, famous"
				}
			}
			w.letterNote(pd.Party, "The company "+why+". You ride with them no longer.", 0xffc080)
			pd.Party = ""
		} else if pd.PartyMissed >= 3 {
			w.letterNote(pd.Party, "We've found someone who turns up. Your place is given away.", 0xffc080)
			w.leaveParty()
		}
	}
}

func (w *World) answerLetter(l Letter) {
	p := w.Player
	pd := p.P
	if l.Party {
		pt := w.partyNamed(l.To)
		switch {
		case pt == nil || pt.Gone:
			w.Toast("Your letter to "+l.To+" comes back unopened.", 0xc8c0b0)
		case pd.Party != "":
		case w.partyPower() < pt.Power*0.6:
			w.letterNote(pt.Name, "We've no room for someone we've never heard of. Come back with a name.", 0xffc080)
		default:
			pt.Members = append(pt.Members, p.Name)
			pd.Party, pd.PartyMissed = pt.Name, 0
			w.letterNote(pt.Name, "Welcome. We'll send word before we ride.", 0xa0ffa0)
			w.ChronicleKind(HPlayer, 1, p.Name+" joined "+pt.Name+", an adventuring party of "+pt.Home+".", p.ID)
		}
		return
	}
	g := w.guildNamed(l.To)
	if g == nil || g.Gone {
		w.Toast("Your letter to "+l.To+" comes back unopened.", 0xc8c0b0)
		return
	}
	if pd.Guild != nil {
		return
	}
	if w.guildOfferStands(g.Name) {
		// the place they offered the champion (guild_tourneys.go)
		pd.GuildOffer = ""
		pd.Guild = &Membership{Name: g.Name, Kind: g.Kind, Seat: g.Seat, Since: w.dayIndex(), Paid: 1, Season: w.Year()*4 + w.Season()}
		g.Members++
		w.letterNote(g.Name, fmt.Sprintf("As we promised our champion: you are admitted as an Initiate, the first season's dues waived. (%s; dues %d a season after this.)", guildBenefit[g.Kind], guildDues[g.Kind]), 0xa0ffa0)
		w.ChronicleKind(HPlayer, 1, p.Name+" was admitted to "+g.Name+" of "+g.Seat+", a place won at a contest.", p.ID)
		return
	}
	if ok, why := w.guildBar(g.Kind); !ok {
		w.letterNote(g.Name, why, 0xffc080)
		return
	}
	dues := guildDues[g.Kind]
	switch {
	case p.Coins >= dues:
		p.Coins -= dues
	case pd.Bank >= dues:
		pd.Bank -= dues
	default:
		w.letterNote(g.Name, fmt.Sprintf("We'd have you, but the first season's dues are %d gold and you can't pay them.", dues), 0xffc080)
		return
	}
	pd.Guild = &Membership{Name: g.Name, Kind: g.Kind, Seat: g.Seat, Since: w.dayIndex(), Paid: 1, Season: w.Year()*4 + w.Season()}
	g.Members++
	w.letterNote(g.Name, fmt.Sprintf("You are admitted as an Initiate. (%s; dues %d a season.)", guildBenefit[g.Kind], dues), 0xa0ffa0)
	w.ChronicleKind(HPlayer, 1, p.Name+" was admitted to "+g.Name+" of "+g.Seat+".", p.ID)
}

func (w *World) LeaveGuild() string {
	pd := w.Player.P
	if pd.Guild == nil {
		return ""
	}
	n := pd.Guild.Name
	pd.Guild = nil
	if g := w.guildNamed(n); g != nil {
		g.Members = max(0, g.Members-1)
	}
	return "You write to " + n + " to resign."
}

func (w *World) leaveParty() {
	pd := w.Player.P
	if pt := w.partyNamed(pd.Party); pt != nil {
		for i, m := range pt.Members {
			if m == w.Player.Name {
				pt.Members = append(pt.Members[:i], pt.Members[i+1:]...)
				break
			}
		}
	}
	pd.Party, pd.PartyMissed = "", 0
}

// othersIn: a party's members other than you.
func (w *World) othersIn(pt *Party) []string {
	var out []string
	for _, m := range pt.Members {
		if w.Player == nil || m != w.Player.Name {
			out = append(out, m)
		}
	}
	return out
}

// RideOut: you go with a party on its current job. You're away for days;
// the valley goes on without you. Returns what happened, after the days pass.
func (w *World) RideOut(pt *Party) (string, int) {
	p := w.Player
	days := max(2, pt.Days)
	job := pt.Job
	mine := w.partyPower()
	chance := (pt.Power + mine) / (pt.Power + mine + pt.Diff)
	day := w.dayIndex() + days
	var out string
	home := w.Realm.S(pt.Home)
	if w.Rng.Chance(chance) {
		gain := pt.Diff * w.Rng.FRange(0.5, 1)
		pt.Fame += gain
		pt.Power += w.Rng.FRange(1, 4)
		share := int(pt.Diff*2) + 10 + w.Rng.Intn(20)
		p.Coins += share
		w.AddFame(gain * 0.3)
		w.Grow(p, "vigor", 1.5, 0)
		w.Grow(p, "resolve", 1, 0)
		loot := pickR(w.Rng, partyLoot[pt.JobKind%len(partyLoot)])
		w.realmNews(day, home, math.Min(0.8, 0.3+pt.Fame/200), HDiscovery, fmt.Sprintf("%s returned to %s %s, having set out to %s. %s of Thistledown rode with them.", pt.Name, pt.Home, loot, job, p.Name))
		w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s rode with %s to %s, and came back %s.", p.Name, pt.Name, job, loot), p.ID)
		out = fmt.Sprintf("%d days on the road with %s. You set out to %s and came back %s. Your share: %d gold.", days, pt.Name, job, loot, share)
		if w.Rng.Chance(0.25) {
			w.woundPlayer(p, nil, p.MaxHP*0.5, false)
			out += " Not without a scar or two."
		}
	} else {
		others := w.othersIn(pt)
		lost := 0
		if len(others) > 0 {
			lost = 1 + w.Rng.Intn(max(1, len(others)-1))
		}
		dead := others[:min(lost, len(others))]
		keep := []string{}
		for _, m := range pt.Members {
			gone := false
			for _, d := range dead {
				if d == m {
					gone = true
				}
			}
			if !gone {
				keep = append(keep, m)
			}
		}
		pt.Members = keep
		pt.Power *= 0.7
		for i := 0; i < 3; i++ {
			w.woundPlayer(p, nil, p.MaxHP*0.9, false)
		}
		p.HP = math.Max(1, p.MaxHP*0.3)
		if len(dead) > 0 {
			w.realmNews(day, home, 0.5, HDeath, fmt.Sprintf("%s came back from trying to %s without %s. %s of Thistledown was with them.", pt.Name, job, joinAnd(dead), p.Name))
			out = fmt.Sprintf("%d days, and it went badly. You tried to %s; %s didn't come home. You barely did.", days, job, joinAnd(dead))
		} else {
			out = fmt.Sprintf("%d days, and it went badly. You tried to %s and were beaten back, bloodied.", days, job)
		}
		w.ChronicleKind(HPlayer, 2, fmt.Sprintf("%s rode with %s to %s, and it went badly.", p.Name, pt.Name, job), p.ID)
	}
	w.giveJob(pt, w.Rng)
	pt.Days += days // the next job starts once you're all back
	p.P.PartyMissed = 0
	return out, days
}

// GuildMenu: the guilds-and-companies page of the notice board.
type GuildMenu struct {
	l    list
	acts []func(g *Game) string
	msg  string
}

func (m *GuildMenu) Name() string { return "guilds" }

func (m *GuildMenu) build(g *Game) {
	w := g.W
	p := w.Player
	pd := p.P
	m.l.items, m.acts, m.l.off = nil, nil, nil
	add := func(s string, off bool, f func(g *Game) string) {
		m.l.items = append(m.l.items, s)
		m.l.off = append(m.l.off, off)
		m.acts = append(m.acts, f)
	}
	ride := func(pt *Party) func(g *Game) string {
		return func(g *Game) string {
			out, days := w.RideOut(pt)
			g.UI.reset()
			for i := 0; i < days; i++ {
				w.Clock += 1440
				w.newDay()
			}
			pd.Needs.Hunger, pd.Needs.Thirst, pd.Needs.Energy, pd.Needs.Hygiene = 70, 70, 60, 35
			g.SkipTime(w.Clock+60, "You ride out with "+pt.Name+"...", func() {
				g.UI.Say(nil, pt.Name, out)
			})
			return ""
		}
	}
	if pd.Guild != nil {
		gm := pd.Guild
		add(fmt.Sprintf("Your guild: %s (%s), %s", gm.Name, gm.RankName(), guildBenefit[gm.Kind]), true, nil)
		add("  Resign from "+gm.Name, false, func(g *Game) string { return w.LeaveGuild() })
	}
	if pd.Party != "" {
		if pt := w.partyNamed(pd.Party); pt != nil && !pt.Gone {
			add(fmt.Sprintf("Ride with %s: %s (about %d days)", pt.Name, pt.Job, max(2, pt.Days)), false, ride(pt))
			add("  Leave "+pt.Name, false, func(g *Game) string {
				n := pd.Party
				w.leaveParty()
				return "You write to " + n + " that you won't ride with them again."
			})
		}
	}
	if pd.GuildOffer != "" && w.guildOfferStands(pd.GuildOffer) && pd.Guild == nil {
		add(fmt.Sprintf("%s offered you a place for the contest you won: write to them to take it up.", capFirst(pd.GuildOffer)), true, nil)
	}
	for _, gd := range w.KnownGuilds() {
		gd := gd
		member := pd.Guild != nil && pd.Guild.Name == gd.Name
		if member {
			continue
		}
		add(fmt.Sprintf("Write to %s, %s (%s, %d gold a season)", gd.Name, gd.Seat, gd.Kind, guildDues[gd.Kind]), pd.Guild != nil, func(g *Game) string { return w.WriteLetter(gd.Name, false) })
	}
	for _, pt := range w.KnownParties() {
		pt := pt
		if pd.Party == pt.Name {
			continue
		}
		if w.guildPerk("adventurers") > 0 && pt.Days >= 2 {
			add(fmt.Sprintf("Hire on with %s: %s (about %d days)", pt.Name, pt.Job, pt.Days), false, ride(pt))
		}
		add(fmt.Sprintf("Write to %s of %s (%d strong)", pt.Name, pt.Home, len(pt.Members)), pd.Party != "", func(g *Game) string { return w.WriteLetter(pt.Name, true) })
	}
	add("Back", false, func(g *Game) string { return "#back" })
}

func (m *GuildMenu) Update(g *Game) bool {
	m.build(g)
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = 70, 74, 500, 14, 12
	c := m.l.update(g)
	if c == -2 {
		return true
	}
	if c >= 0 && c < len(m.acts) && m.acts[c] != nil {
		r := m.acts[c](g)
		if r == "#back" {
			return true
		}
		if r != "" {
			m.msg = r
		}
	}
	return false
}

func (m *GuildMenu) Draw(g *Game, fb *Img) {
	w := g.W
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x80000000)
	panel(fb, 56, 30, ScreenW-112, ScreenH-60)
	header(fb, 72, 38, "Guilds and companies")
	fb.Text(72, 56, "Letters go with the caravan (2 gold). Guilds take dues each season; parties send word before they ride.", uiInk2, 1)
	m.l.draw(fb, uiInk)
	y := 74 + min(len(m.l.items), 12)*14 + 6
	for _, l := range w.Player.P.Letters {
		left := l.Arrive - w.dayIndex()
		fb.Text(72, y, fmt.Sprintf("Waiting on an answer from %s (%d days or so).", l.To, max(1, left)), uiInk2, 1)
		y += 11
	}
	if m.msg != "" {
		for i, ln := range wrapText(m.msg, ScreenW-150) {
			fb.Text(72, ScreenH-62+i*10, ln, uiSel, 1)
		}
	}
	if len(w.KnownGuilds()) == 0 && len(w.KnownParties()) == 0 {
		fb.Text(72, y, "Nobody in Thistledown has heard of any guilds or companies yet.", uiInk2, 1)
	}
}

// seedParties: when play begins, a few companies are already on the road and
// already talked about in the Kettle.
func (w *World) seedParties(day int) {
	r := w.Realm
	rng := w.realmRand(day + 99991)
	active := 0
	for _, p := range r.Parties {
		if !p.Gone {
			active++
		}
	}
	var towns []*Settlement
	for _, s := range r.Settlements {
		if (s.Kind == "town" || s.Kind == "city") && !s.Abandoned && s.Known {
			towns = append(towns, s)
		}
	}
	if len(towns) == 0 {
		return
	}
	h := &histGen{w: w, r: rng}
	for active < 3 {
		s := towns[rng.Intn(len(towns))]
		p := &Party{Name: "the " + h.pick("Silver", "Iron", "Last", "Wandering", "Ash", "Red", "Lantern", "Thorn") + " " + h.pick("Lanterns", "Company", "Wolves", "Oath", "Blades", "Crows", "Hounds"), Home: s.Name, Power: rng.FRange(20, 60), Fame: rng.FRange(10, 80)}
		if w.partyNamed(p.Name) != nil {
			continue
		}
		for i := 0; i < 3+rng.Intn(3); i++ {
			p.Members = append(p.Members, h.name(1))
		}
		w.giveJob(p, rng)
		r.Parties = append(r.Parties, p)
		nw := &News{Day: day - 10, Arrive: day - 5, Text: fmt.Sprintf("%s of %s are the talk of every tavern on the Kingsbridge road.", strings.ToUpper(p.Name[:1])+p.Name[1:], s.Name), Sal: 0.3, Where: s.Name, Delivered: true}
		r.News = append(r.News, nw)
		active++
	}
}

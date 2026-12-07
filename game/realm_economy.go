package game

import (
	"fmt"
	"math"
	"sort"
	"strings"

	e "github.com/b-neless/7ds/engine"
)

// The realm's trade. Every town has a market with real stocks of goods,
// made from what its land gives: timber from forests, ore from hills and
// mountains (until the seams run out), fish from coasts and lakes, grain
// from the plains, furs from the cold country, salt, wine, spice and dyes
// from the far south, cloth and tools from the towns' own workshops.
// People eat and use them; prices follow what's in store against what's
// wanted.
//
// Merchants in the towns carry goods between them for real: they buy
// where a thing is cheap, pay the drivers and guards for every day on the
// road, and sell where it's dear. Crossing into another kingdom means
// changing coin at the day's rate. A merchant short of capital borrows
// from a city's bank and must pay it back; one who can't is bankrupt. A
// road through a war is a gamble. Where a thing stays dear for long,
// someone sets up to make it; a worked-out mine or a storm-wrecked harbour
// leaves a town poorer until its people turn to other work or move on.
//
// In Thistledown you can put coin into one of Kingsbridge's trade runs
// through Corin Vale, the caravan master: your share of what it really
// makes (or loses) comes back with the caravan.

var tradeGoods = []string{"grain", "timber", "ore", "fish", "cloth", "tools", "salt", "furs", "wine", "spice"}

var goodBase = map[string]float64{"grain": 2, "timber": 3, "ore": 5, "fish": 2, "cloth": 6, "tools": 9, "salt": 4, "furs": 8, "wine": 7, "spice": 14}

// what each kind of country gives
var biomeGoods = map[uint8]map[string]float64{
	RBPlains:   {"grain": 1.4},
	RBSavanna:  {"grain": 0.8, "salt": 0.3},
	RBForest:   {"timber": 1.2, "grain": 0.3},
	RBPine:     {"timber": 1.4, "furs": 0.2},
	RBHills:    {"ore": 0.8, "grain": 0.4},
	RBMountain: {"ore": 1.3},
	RBSnow:     {"furs": 0.8},
	RBTundra:   {"furs": 0.7, "fish": 0.3},
	RBCoast:    {"fish": 1.3, "salt": 0.5},
	RBLake:     {"fish": 1.0},
	RBMarsh:    {"fish": 0.5, "grain": 0.3},
	RBDesert:   {"salt": 0.9, "spice": 0.3},
	RBJungle:   {"spice": 0.8, "timber": 0.6},
	RBAshland:  {"ore": 0.6},
	RBHollow:   {},
}

// Market: a town's stores and prices.
type Market struct {
	Stock  map[string]float64
	Price  map[string]float64
	Dear   map[string]int `json:",omitempty"` // days a good has been dear
	Makers map[string]int `json:",omitempty"` // workshops set up to make a good
}

// Merchant: someone in a town who trades between towns.
type Merchant struct {
	Name, Home string
	Coin       float64
	Debt       float64 `json:",omitempty"`
	Bank       string  `json:",omitempty"`
	Gone       bool    `json:",omitempty"`
	Runs, Lost int     `json:",omitempty"`
}

// TradeRun: goods on the road.
type TradeRun struct {
	ID              int
	Merchant        string
	From, To, Good  string
	Qty, Paid, Cost float64 // bought for, and the road's expenses so far
	Depart, Arrive  int
	Stake           int     `json:",omitempty"` // the player's share
	Return          int     `json:",omitempty"` // what came back to them
	Done            bool    `json:",omitempty"`
	Fate            string  `json:",omitempty"`
	Fx              float64 `json:",omitempty"` // the exchange, if crossing a border
}

// Economy: the realm's trade, kept with the realm.
type Economy struct {
	Markets   map[string]*Market
	Merchants []*Merchant
	Runs      []*TradeRun
	NextRun   int
	Rate      map[string]float64 // each kingdom's coin against the valley's
	Coin      map[string]string  // each kingdom's coin's name
	Reserve   map[string]float64 // what's left in each mining town's seams
	Harbour   map[string]float64 `json:",omitempty"` // harbour condition, where it's been damaged (0..1)
	Seeded    bool
}

var coinNames = []string{"crowns", "marks", "florins", "nobles", "shields", "suns", "talents", "groats"}

// econ: the realm's economy, set up the first time it's needed.
func (w *World) econ() *Economy {
	r := w.Realm
	if r == nil {
		return nil
	}
	if r.Econ == nil {
		r.Econ = &Economy{Markets: map[string]*Market{}, Rate: map[string]float64{}, Coin: map[string]string{}, Reserve: map[string]float64{}, Harbour: map[string]float64{}}
	}
	ec := r.Econ
	if !ec.Seeded {
		ec.Seeded = true
		w.seedEconomy(ec)
	}
	// empty books come back from a save as nothing at all
	if ec.Harbour == nil {
		ec.Harbour = map[string]float64{}
	}
	if ec.Reserve == nil {
		ec.Reserve = map[string]float64{}
	}
	for _, m := range ec.Markets {
		if m.Dear == nil {
			m.Dear = map[string]int{}
		}
		if m.Makers == nil {
			m.Makers = map[string]int{}
		}
	}
	return ec
}

func (w *World) seedEconomy(ec *Economy) {
	r := w.Realm
	for i, k := range r.Kingdoms {
		ec.Coin[k.Name] = coinNames[int(hash01("coin:"+k.Name)*float64(len(coinNames)))%len(coinNames)]
		ec.Rate[k.Name] = 0.8 + 0.4*k.Wealth/100
		if h := r.Home(); h != nil && h.Kingdom == k.Name {
			ec.Rate[k.Name] = 1
		}
		_ = i
	}
	for _, s := range r.Settlements {
		if s.Home || s.Abandoned {
			continue
		}
		m := &Market{Stock: map[string]float64{}, Price: map[string]float64{}, Dear: map[string]int{}, Makers: map[string]int{}}
		for _, g := range tradeGoods {
			m.Stock[g] = w.need(s, g) * 6
			m.Price[g] = goodBase[g]
		}
		if out := biomeGoods[uint8(s.Biome)]; out["ore"] > 0 {
			ec.Reserve[s.Name] = float64(s.Pop) * (3 + 6*hash01("seam:"+s.Name))
		}
		ec.Markets[s.Name] = m
		if s.Kind == "town" || s.Kind == "city" {
			n := 1
			if s.Kind == "city" {
				n = 3
			}
			for i := 0; i < n; i++ {
				nm := givenNames[int(hash01(fmt.Sprintf("mer:%s:%d", s.Name, i))*float64(len(givenNames)))%len(givenNames)] + " " + surnames[int(hash01(fmt.Sprintf("mers:%s:%d", s.Name, i))*float64(len(surnames)))%len(surnames)]
				ec.Merchants = append(ec.Merchants, &Merchant{Name: nm, Home: s.Name, Coin: 150 + 300*hash01("mc:"+nm)})
			}
		}
	}
}

// makes: what a settlement produces of a good in a day.
func (w *World) makes(s *Settlement, g string) float64 {
	ec := w.Realm.Econ
	base := biomeGoods[uint8(s.Biome)][g]
	if (g == "cloth" || g == "tools") && (s.Kind == "town" || s.Kind == "city") {
		base += 0.6
	}
	if g == "wine" && (s.Biome == int(RBPlains) || s.Biome == int(RBHills)) && hash01("vine:"+s.Name) < 0.4 {
		base += 0.4
	}
	if m := ec.Markets[s.Name]; m != nil {
		base += 0.3 * float64(m.Makers[g])
	}
	if g == "ore" {
		if ec.Reserve[s.Name] <= 0 {
			base = 0
		}
	}
	if g == "fish" {
		if hc, ok := ec.Harbour[s.Name]; ok {
			base *= hc
		}
		if s.Biome == int(RBCoast) {
			base *= w.fishFactor(s) // only as good as the shoals (marine.go)
		}
	}
	if g == "grain" {
		// every place has its fields; the cold, dry and burnt lands fewer
		switch uint8(s.Biome) {
		case RBDesert, RBSnow, RBTundra, RBAshland, RBHollow:
			base += 0.3
		default:
			base += 0.65
		}
		base *= w.envGrain(s, w.realmToday) // drought, tired soil (realm_env.go)
	}
	if g == "grain" || g == "fish" {
		return base * float64(s.Pop) / 100 * (0.8 + 0.4*s.Prosper/100)
	}
	return base * float64(s.Pop) / 100 * (0.5 + s.Prosper/100)
}

// need: what a settlement uses of a good in a day.
func (w *World) need(s *Settlement, g string) float64 {
	pop := float64(s.Pop) / 100
	switch g {
	case "grain":
		return 0.8 * pop
	case "fish":
		return 0.3 * pop
	case "timber":
		return 0.3 * pop
	case "cloth", "tools":
		return 0.15 * pop
	case "salt":
		return 0.1 * pop
	case "ore":
		if s.Kind == "town" || s.Kind == "city" {
			return 0.2 * pop
		}
		return 0.02 * pop
	}
	return 0.05 * pop * (0.5 + s.Prosper/100) // the luxuries
}

// econDay: a day of making, using, pricing and trading.
func (w *World) econDay(day int, rng *e.Rand) {
	ec := w.econ()
	if ec == nil {
		return
	}
	r := w.Realm
	for _, s := range r.Settlements {
		m := ec.Markets[s.Name]
		if m == nil || s.Abandoned {
			continue
		}
		short := 0.0
		for _, g := range tradeGoods {
			made := w.makes(s, g)
			if g == "ore" && made > 0 {
				ec.Reserve[s.Name] = math.Max(0, ec.Reserve[s.Name]-made)
				if ec.Reserve[s.Name] <= 0 {
					w.realmNews(day, s, 0.35, HGeneral, fmt.Sprintf("The mines at %s are worked out. The miners are looking for other work.", s.Name))
				}
			}
			use := w.need(s, g)
			m.Stock[g] = math.Max(0, m.Stock[g]+made-use)
			want := use * 6
			p := goodBase[g] * math.Max(0.4, math.Min(4, (want+1)/(m.Stock[g]+1)))
			m.Price[g] += (p - m.Price[g]) * 0.25
			// dear for long: someone sets up to make it, if the land allows
			if (g == "grain" || g == "fish") && m.Stock[g] < use*2 {
				short += 1 // real want, not just dear
			}
			if m.Price[g] > goodBase[g]*2 {
				m.Dear[g]++
			} else {
				m.Dear[g] = 0
			}
			if m.Dear[g] > 12 && w.canMakeHere(s, g) && m.Makers[g] < 3 {
				m.Makers[g]++
				m.Dear[g] = 0
				w.realmNews(day, s, 0.2, HGeneral, fmt.Sprintf("With %s so dear in %s, %s have set up there.", g, s.Name, makerWord(g)))
			}
		}
		// hunger and dear living tell on a town; plenty helps it
		if short > 0 {
			s.Prosper = math.Max(0, s.Prosper-0.05*short)
		} else {
			s.Prosper = math.Min(100, s.Prosper+0.02)
		}
		// a worked-out mining town: people turn to other work, or move on
		if out := biomeGoods[uint8(s.Biome)]; out["ore"] > 0 && ec.Reserve[s.Name] <= 0 && s.Pop > 40 && rng.Chance(0.05) {
			moved := s.Pop / 50
			s.Pop -= moved
			if to := w.nearestThriving(s); to != nil {
				to.Pop += moved
				w.folkMove(s.Name, to.Name, moved) // real families go (world_folk.go)
			} else {
				w.folkMove(s.Name, "", moved)
			}
			if m.Makers["timber"]+m.Makers["tools"] < 2 && rng.Chance(0.2) {
				if out["timber"] > 0 || s.Biome == int(RBHills) {
					m.Makers["timber"]++
				} else {
					m.Makers["tools"]++
				}
			}
		}
	}
	// harbours mend
	for k, v := range ec.Harbour {
		if v += 0.01; v >= 1 {
			delete(ec.Harbour, k)
		} else {
			ec.Harbour[k] = v
		}
	}
	// a storm, now and then, on a coast
	if rng.Chance(0.004) {
		var coast []*Settlement
		for _, s := range r.Settlements {
			if !s.Abandoned && !s.Home && (s.Biome == int(RBCoast)) {
				coast = append(coast, s)
			}
		}
		if len(coast) > 0 {
			s := coast[rng.Intn(len(coast))]
			ec.Harbour[s.Name] = 0.3
			s.Prosper = math.Max(0, s.Prosper-5)
			w.realmNews(day, s, 0.35, HDisaster, fmt.Sprintf("A storm wrecked the harbour at %s. The boats can't put out, and the traders are going round by the road.", s.Name))
		}
	}
	// the coin of each kingdom, by its fortunes
	for _, k := range r.Kingdoms {
		if h := r.Home(); h != nil && h.Kingdom == k.Name {
			continue
		}
		target := 0.8 + 0.4*k.Wealth/100
		if r.InWar(k.Name) != nil {
			target *= 0.9
		}
		ec.Rate[k.Name] += (target - ec.Rate[k.Name]) * 0.05
	}
	w.tradeRunsDay(day, rng)
}

func makerWord(g string) string {
	return map[string]string{"grain": "new farms", "timber": "woodcutters and carpenters", "ore": "miners", "fish": "fishing boats",
		"cloth": "weavers", "tools": "smiths", "salt": "salt-pans", "furs": "trappers", "wine": "vintners", "spice": "spice-growers"}[g]
}

// canMakeHere: whether the land (or the town's workshops) can make it.
func (w *World) canMakeHere(s *Settlement, g string) bool {
	if biomeGoods[uint8(s.Biome)][g] > 0 {
		return true
	}
	return (g == "cloth" || g == "tools") && s.Kind != "hamlet"
}

func (w *World) nearestThriving(s *Settlement) *Settlement {
	var best *Settlement
	bd := 1e9
	for _, o := range w.Realm.Settlements {
		if o == s || o.Abandoned || o.Prosper < 50 {
			continue
		}
		if d := math.Hypot(float64(o.X-s.X), float64(o.Y-s.Y)); d < bd {
			best, bd = o, d
		}
	}
	return best
}

func (r *Realm) roadDays(a, b *Settlement) int {
	d := max(1, int(math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))/5))
	if a.adapted(AdRoad) || b.adapted(AdRoad) {
		d++ // the new road goes the long way round the slope
	}
	if a.Kingdom != b.Kingdom && r.hasPact("road", a.Kingdom, b.Kingdom, r.LastDay) && d > 1 {
		d-- // the road and bridge built together
	}
	return d
}

// tradeRunsDay: runs arrive and sell; idle merchants set out.
func (w *World) tradeRunsDay(day int, rng *e.Rand) {
	ec := w.Realm.Econ
	r := w.Realm
	for _, run := range ec.Runs {
		if run.Done || day < run.Arrive {
			continue
		}
		if roadsShut(r.S(run.From), day) || roadsShut(r.S(run.To), day) {
			run.Arrive = day + 1 // waiting for the road to open (realm_env.go)
			continue
		}
		w.finishRun(run, day, rng)
	}
	// keep the ledger short (today's arrivals stay on it till tomorrow)
	if len(ec.Runs) > 60 {
		var keep []*TradeRun
		for i, run := range ec.Runs {
			if !run.Done || i >= len(ec.Runs)-40 || run.Stake > 0 && run.Return == 0 || run.Arrive >= day {
				keep = append(keep, run)
			}
		}
		ec.Runs = keep
	}
	for _, mer := range ec.Merchants {
		if mer.Gone || w.merchantBusy(mer) || !rng.Chance(0.3) {
			continue
		}
		home := r.S(mer.Home)
		if home == nil || home.Abandoned {
			continue
		}
		best, bg, bp := (*Settlement)(nil), "", 0.0
		for _, to := range r.Settlements {
			mt := ec.Markets[to.Name]
			if mt == nil || to == home || to.Abandoned {
				continue
			}
			days := float64(r.roadDays(home, to))
			if days > 12 {
				continue
			}
			for _, g := range tradeGoods {
				buy := ec.Markets[home.Name].Price[g]
				sell := mt.Price[g]
				margin := (sell-buy)*20 - days*6 // twenty loads, six a day for the road
				if margin > bp && ec.Markets[home.Name].Stock[g] > 25 {
					best, bg, bp = to, g, margin
				}
			}
		}
		if best == nil {
			continue
		}
		w.startRun(mer, home, best, bg, day, 0)
	}
}

func (w *World) merchantBusy(mer *Merchant) bool {
	for _, run := range w.Realm.Econ.Runs {
		if run.Merchant == mer.Name && !run.Done {
			return true
		}
	}
	return false
}

// startRun: buy the load (borrowing if need be) and set out.
func (w *World) startRun(mer *Merchant, from, to *Settlement, g string, day, stake int) *TradeRun {
	ec := w.Realm.Econ
	r := w.Realm
	if roadsShut(from, day) || roadsShut(to, day) {
		return nil // the roads are shut
	}
	m := ec.Markets[from.Name]
	qty := math.Min(20+float64(from.Pop)/100*3, m.Stock[g]*0.5)
	cost := qty * m.Price[g]
	if mer.Coin < cost {
		// a loan from the nearest city with a bank
		bank := w.bankFor(from)
		if bank == "" || mer.Debt > 0 {
			return nil
		}
		need := cost - mer.Coin + 30
		mer.Debt = need * 1.1
		mer.Bank = bank
		mer.Coin += need
	}
	mer.Coin -= cost
	m.Stock[g] -= qty
	ec.NextRun++
	run := &TradeRun{ID: ec.NextRun, Merchant: mer.Name, From: from.Name, To: to.Name, Good: g, Qty: qty, Paid: cost,
		Depart: day, Arrive: day + r.roadDays(from, to), Stake: stake}
	if from.Kingdom != to.Kingdom {
		run.Fx = ec.Rate[to.Kingdom] / math.Max(0.1, ec.Rate[from.Kingdom])
	}
	// winter roads are slow
	if (day/DaysPerSeason)%4 == 3 {
		run.Arrive += r.roadDays(from, to) / 2
	}
	ec.Runs = append(ec.Runs, run)
	return run
}

// bankFor: the city whose bank lends to a town's merchants.
func (w *World) bankFor(s *Settlement) string {
	var best *Settlement
	bd := 1e9
	for _, o := range w.Realm.Settlements {
		if o.Kind != "city" || o.Abandoned || o.Kingdom != s.Kingdom {
			continue
		}
		if d := math.Hypot(float64(o.X-s.X), float64(o.Y-s.Y)); d < bd {
			best, bd = o, d
		}
	}
	if best == nil {
		return ""
	}
	return best.Name
}

// finishRun: the load is sold, the road's paid for, a debt settled.
func (w *World) finishRun(run *TradeRun, day int, rng *e.Rand) {
	ec := w.Realm.Econ
	r := w.Realm
	run.Done = true
	mer := w.merchant(run.Merchant)
	days := float64(run.Arrive - run.Depart)
	run.Cost = days * 6
	from, to := r.S(run.From), r.S(run.To)
	// a road through a war, or bandits
	risk := 0.03
	if from != nil && to != nil && (r.InWar(from.Kingdom) != nil || r.InWar(to.Kingdom) != nil) {
		risk = 0.2
	}
	takings := 0.0
	if rng.Chance(risk) {
		run.Fate = "lost on the road"
		if mer != nil {
			mer.Lost++
		}
		if to != nil {
			w.realmNews(day, to, 0.2, HGeneral, fmt.Sprintf("A load of %s bound for %s was lost on the road.", run.Good, run.To))
		}
	} else if m := ec.Markets[run.To]; m != nil {
		takings = run.Qty * m.Price[run.Good] * r.toll(from, to, day) // a border toll, unless agreed away
		if run.Fx > 0 {
			takings = takings / run.Fx * 0.97 // changed back at the day's rate, less the changer's cut
		}
		m.Stock[run.Good] += run.Qty
		if to != nil {
			to.Prosper = math.Min(100, to.Prosper+0.3) // trade brings life
		}
		run.Fate = "sold"
	}
	profit := takings - run.Paid - run.Cost
	if mer != nil {
		mer.Coin += takings - run.Cost
		mer.Runs++
		if mer.Debt > 0 {
			pay := math.Min(mer.Debt, math.Max(0, mer.Coin-10))
			mer.Coin -= pay
			mer.Debt -= pay
			if mer.Debt > 0 && mer.Coin < 10 && run.Fate != "sold" {
				mer.Gone = true // bankrupt
				w.realmNews(day, r.S(mer.Home), 0.25, HGeneral, fmt.Sprintf("%s, a merchant of %s, is bankrupt; the bank at %s has taken what was left.", mer.Name, mer.Home, mer.Bank))
			}
		}
	}
	// the player's share
	if run.Stake > 0 {
		share := float64(run.Stake) * (1 + profit/math.Max(1, run.Paid))
		run.Return = max(0, int(math.Round(share)))
		w.stakeReturns(run)
	}
}

func (w *World) merchant(name string) *Merchant {
	for _, m := range w.Realm.Econ.Merchants {
		if m.Name == name {
			return m
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// The player's stake in a run

// Invest: coin into a Kingsbridge trade run, through the caravan master.
func (w *World) Invest(amount int) string {
	p := w.Player
	ec := w.econ()
	if ec == nil {
		return "There's no trade to put money into."
	}
	if amount <= 0 || p.Coins < amount {
		return "You haven't that much."
	}
	for _, run := range ec.Runs {
		if run.Stake > 0 && !run.Done {
			return fmt.Sprintf("Your money's already on the road with %s's %s to %s. Wait till it's back.", firstName(run.Merchant), run.Good, run.To)
		}
	}
	home := w.Realm.S("Kingsbridge")
	if home == nil {
		for _, s := range w.Realm.Settlements {
			if s.Kind == "town" || s.Kind == "city" {
				home = s
				break
			}
		}
	}
	var mer *Merchant
	for _, m := range ec.Merchants {
		if m.Home == home.Name && !m.Gone && !w.merchantBusy(m) {
			mer = m
			break
		}
	}
	if mer == nil {
		return "Every merchant in " + home.Name + " has a load on the road. Ask again in a few days."
	}
	best, bg, bp := (*Settlement)(nil), "", -1e9
	for _, to := range w.Realm.Settlements {
		mt := ec.Markets[to.Name]
		if mt == nil || to == home {
			continue
		}
		days := float64(w.Realm.roadDays(home, to))
		for _, g := range tradeGoods {
			margin := (mt.Price[g]-ec.Markets[home.Name].Price[g])*20 - days*6
			if margin > bp && ec.Markets[home.Name].Stock[g] > 25 && days <= 12 {
				best, bg, bp = to, g, margin
			}
		}
	}
	if best == nil {
		return "Nothing's worth carrying anywhere just now."
	}
	mer.Coin += float64(amount)
	run := w.startRun(mer, home, best, bg, w.Day(), amount)
	if run == nil {
		mer.Coin -= float64(amount)
		return "The merchants can't raise the rest. Try another time."
	}
	p.Coins -= amount
	return fmt.Sprintf("Corin writes it down: %d of yours in %s's run of %s from %s to %s, back in about %d days. \"Your share of whatever it makes. Or loses. That's trade.\"", amount, mer.Name, run.Good, run.From, run.To, (run.Arrive-run.Depart)*2+2)
}

// stakeReturns: the caravan brings back your share (it waits till then).
func (w *World) stakeReturns(run *TradeRun) {
	p := w.Player
	if p == nil {
		return
	}
	if p.P.Stakes == nil {
		p.P.Stakes = []int{}
	}
	p.P.Stakes = append(p.P.Stakes, run.ID)
}

// collectStakes: what's come back with the caravan, paid by Corin.
func (w *World) collectStakes() string {
	p := w.Player
	ec := w.econ()
	if ec == nil || len(p.P.Stakes) == 0 {
		return ""
	}
	var lines []string
	total := 0
	for _, id := range p.P.Stakes {
		for _, run := range ec.Runs {
			if run.ID == id {
				total += run.Return
				switch {
				case run.Fate != "sold":
					lines = append(lines, fmt.Sprintf("the %s to %s was lost on the road: your %d is gone", run.Good, run.To, run.Stake))
				default:
					lines = append(lines, fmt.Sprintf("the %s to %s: your %d came back as %d", run.Good, run.To, run.Stake, run.Return))
				}
				run.Stake = 0
			}
		}
	}
	p.P.Stakes = nil
	p.Coins += total
	return "From your trade runs: " + strings.Join(lines, "; ") + "."
}

// stakeLine: how your money's doing, from Corin.
func (w *World) stakeLine() string {
	ec := w.econ()
	if ec == nil {
		return ""
	}
	for _, run := range ec.Runs {
		if run.Stake > 0 && !run.Done {
			return fmt.Sprintf("Your %d's with %s's %s, on the road to %s.", run.Stake, firstName(run.Merchant), run.Good, run.To)
		}
	}
	return ""
}

// tradeLine: what's known of a place's trade, for the realm map.
func (w *World) tradeLine(s *Settlement) string {
	ec := w.econ()
	if ec == nil || s.Home {
		return ""
	}
	m := ec.Markets[s.Name]
	if m == nil {
		return ""
	}
	type gp struct {
		g string
		r float64
	}
	var gs []gp
	for _, g := range tradeGoods {
		gs = append(gs, gp{g, m.Price[g] / goodBase[g]})
	}
	sort.Slice(gs, func(i, j int) bool { return gs[i].r < gs[j].r || gs[i].r == gs[j].r && gs[i].g < gs[j].g })
	s1 := fmt.Sprintf("cheap: %s; dear: %s", gs[0].g, gs[len(gs)-1].g)
	if k := w.Realm.K(s.Kingdom); k != nil {
		s1 += fmt.Sprintf("; coin: %s (%.2f)", ec.Coin[k.Name], ec.Rate[k.Name])
	}
	return s1
}

// valleyPrice: how the realm's markets move prices in Thistledown (through
// Kingsbridge, where its goods come from).
func (w *World) valleyPrice(id ItemID) float64 {
	ec := w.econ()
	if ec == nil {
		return 1
	}
	m := ec.Markets["Kingsbridge"]
	if m == nil {
		return 1
	}
	g := ""
	it := Items[id]
	if it == nil {
		return 1
	}
	switch {
	case id == IIronOre || id == IIronIngot:
		g = "ore"
	case it.Weapon != nil || it.Cat == CatTool:
		g = "tools"
	case it.Slot != SlotNone:
		g = "cloth"
	case id == IWood:
		g = "timber"
	case it.Food > 0:
		g = "grain"
	}
	if g == "" {
		return 1
	}
	return math.Max(0.8, math.Min(1.3, math.Sqrt(m.Price[g]/goodBase[g])))
}

// InvestMenu: how much to put in.
type InvestMenu struct {
	l   list
	amt []int
}

func (m *InvestMenu) Name() string { return "invest" }

func (m *InvestMenu) Update(g *Game) bool {
	w := g.W
	m.amt = m.amt[:0]
	m.l.items = m.l.items[:0]
	for _, a := range []int{10, 25, 50, 100, 250} {
		if w.Player.Coins >= a {
			m.amt = append(m.amt, a)
			m.l.items = append(m.l.items, fmt.Sprintf("%d coins", a))
		}
	}
	m.l.items = append(m.l.items, "Never mind")
	m.l.x, m.l.y, m.l.w, m.l.rowH, m.l.max = ScreenW/2-80, 140, 160, 14, 8
	c := m.l.update(g)
	if c == -2 || c == len(m.amt) {
		return true
	}
	if c >= 0 {
		w.Toast(w.Invest(m.amt[c]), 0xe0e0d0)
		return true
	}
	return false
}

func (m *InvestMenu) Draw(g *Game, fb *Img) {
	panel(fb, ScreenW/2-90, 116, 180, 30+len(m.l.items)*14)
	fb.Text(ScreenW/2-80, 124, "Into a trade run:", uiSel, 1)
	m.l.draw(fb, uiInk)
}

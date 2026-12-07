package game

import (
	"fmt"
	"math"
	"sort"

	e "github.com/b-neless/7ds/engine"
)

// Mounts. Gil breeds horses, ponies, donkeys and mules, and each is its
// own animal to ride and keep:
//
//   - a horse is the fastest and the flightiest: wolves near and she may
//     rear and throw you, less so the more she trusts you;
//   - a pony is smaller and slower, hardier and steadier, and goes on for
//     longer;
//   - a donkey is slow and tireless, carries a great deal, goes through mud
//     as if it weren't there, eats little and keeps itself in winter, and
//     has a mind of its own: until it trusts you it'll plant its feet now
//     and then and you'll wait;
//   - a mule is between them: steady, sure-footed, tireless, a fine pack
//     animal, faster than a donkey.
//
// To ride you need a bridle (no steering without one), and a saddle to go
// faster than a walk in comfort; Gil's horses and ponies come in their
// tack, broken to the saddle. His donkeys and mules come halter-broken
// only: they'll follow on a lead and carry a pack, but they need working
// on the lead rein on three days before they'll take a rider. Saddlebags
// let any of them carry things for you; a pack saddle on a donkey or a
// mule carries a great deal more (but nobody rides a packed animal). Tack
// is made at the bench from hides, wood and rope, or bought from Gil.
//
// Ridden, a mount tires (galloping most) and must rest or graze it off;
// a blown mount won't gallop and soon won't trot. Lead one (it walks
// behind you), let it graze, or stable it with Gil for two coins a day,
// and he'll feed, water and brush it. The Kingsbridge caravan comes with
// a pack mule and stables it at Gil's while it trades.

type mountKind struct {
	Key, Name     string
	Ride, Run     float64 // ridden speeds, over walking pace
	Stamina       float64 // game minutes of riding at a walk before it's blown
	Carry         int     // things its saddlebags hold (a pack saddle doubles it, and more)
	Spook         float64 // how easily wolves frighten it
	Stubborn      float64 // how often it plants its feet, until it trusts you
	SureFoot      bool    // through mud as if it weren't there
	Hardy         bool    // finds its own keep in winter
	Price         int
	Size          float64 // as drawn, against a horse
	Coats         []int   // its colours, from horseCoats
	EarLen        int
	TrainedAtSale bool
}

const (
	mHorse = iota
	mPony
	mDonkey
	mMule
)

var mountKinds = []mountKind{
	{"horse", "horse", 1.85, 2.3, 240, 8, 0.25, 0, false, false, 150, 1, []int{0, 1, 2, 3, 4, 5}, 2, true},
	{"pony", "pony", 1.55, 1.95, 360, 6, 0.12, 0.04, false, true, 90, 0.8, []int{0, 1, 2, 3, 4, 5}, 2, true},
	{"donkey", "donkey", 1.3, 1.55, 600, 14, 0.04, 0.3, true, true, 60, 0.74, []int{6, 7, 8}, 5, false},
	{"mule", "mule", 1.45, 1.8, 600, 18, 0.07, 0.08, true, true, 110, 0.9, []int{0, 3, 7}, 4, false},
}

func mkOf(hs *Horse) *mountKind { return &mountKinds[hs.Kind%len(mountKinds)] }

func init() {
	horseCoats = append(horseCoats,
		struct {
			name       string
			body, mane uint32
		}{"grey", 0x8a8a8a, 0x4a4a4a},
		struct {
			name       string
			body, mane uint32
		}{"brown", 0x6a5240, 0x3a2a20},
		struct {
			name       string
			body, mane uint32
		}{"mouse-dun", 0x8a7a68, 0x3a3028},
	)
	Items[ISaddle] = &ItemDef{Name: "Saddle", Cat: CatMaterial, Price: 22, Desc: "A riding saddle of leather on a wooden tree. Put it on your mount (talk to it) to ride faster than a walk in comfort."}
	Items[IBridle] = &ItemDef{Name: "Bridle", Cat: CatMaterial, Price: 8, Desc: "Headstall, bit and reins. Without one there's no steering a mount, and no riding."}
	Items[ISaddlebags] = &ItemDef{Name: "Saddlebags", Cat: CatMaterial, Price: 14, Desc: "A pair of leather bags to sling behind a saddle. Your mount carries what you put in them."}
	Items[IPackSaddle] = &ItemDef{Name: "Pack saddle", Cat: CatMaterial, Price: 16, Desc: "A wooden frame with panniers for a donkey or a mule: it carries a great deal more than saddlebags, but nobody rides a packed animal."}
	finishItems(ISaddle, IBridle, ISaddlebags, IPackSaddle)
	Recipes = append(Recipes,
		Recipe{ISaddle, 1, StBench, map[ItemID]int{IDeerHide: 2, IWood: 1}, 1},
		Recipe{IBridle, 1, StBench, map[ItemID]int{IDeerHide: 1, IRope: 1}, 1},
		Recipe{ISaddlebags, 1, StBench, map[ItemID]int{IDeerHide: 2}, 1},
		Recipe{IPackSaddle, 1, StBench, map[ItemID]int{IWood: 2, IRope: 2}, 1},
	)
}

// mountCapacity: how many things it can carry for you now.
func mountCapacity(hs *Horse) int {
	mk := mkOf(hs)
	switch {
	case hs.Pack:
		return mk.Carry * 3
	case hs.Bags:
		return mk.Carry
	}
	return 0
}

func mountLoad(hs *Horse) int {
	n := 0
	for _, c := range hs.Load {
		n += c
	}
	return n
}

// BuyMount: Gil sells one of his.
func (w *World) BuyMount(seller *Actor, kind int) string {
	p := w.Player
	mk := &mountKinds[kind]
	if p.Coins < mk.Price && !w.Admin.On(CheatInfGold) {
		return fmt.Sprintf("A good %s is %d gold. I'll not sell you a bad one for less.", mk.Name, mk.Price)
	}
	if !w.Admin.On(CheatInfGold) {
		p.Coins -= mk.Price
	}
	seller.Coins += mk.Price
	coat := mk.Coats[w.Rng.Intn(len(mk.Coats))]
	name := horseNames[w.Rng.Intn(len(horseNames))]
	h := w.SpawnHorse(w.Over, seller.X+30, seller.Y+10, coat, name, p.ID)
	if seller.Map != w.Over {
		h.X, h.Y = tileCenter(40, 62)
	}
	hs := h.Horse
	hs.Kind = kind
	hs.Bond, hs.FedDay = 10, w.today1()
	if mk.TrainedAtSale {
		hs.Trained, hs.Saddle, hs.Bridle = 3, true, true
	}
	w.ChronicleKind(HPlayer, 1, p.Name+" bought a "+horseCoats[coat].name+" "+mk.Name+" called "+name+" from "+seller.Name+".", p.ID)
	switch kind {
	case mPony:
		return "This is " + name + ". Small, but she'll go all day. Saddled and bridled, and she knows her work."
	case mDonkey:
		return "This is " + name + ". Carries more than you'd credit and goes through any mud. Halter-broken only: lead her and work her on the rein a few days before you try sitting on her. And she'll decide for herself now and then."
	case mMule:
		return "This is " + name + ". Steady as a wall and never tires. Halter-broken: work her on the rein a few days before you ride."
	}
	return keyText("This is " + name + ". Gentle, sure-footed, eats like a bishop. Whistle ({Whistle}) and she'll come.")
}

// BuyTack: Gil's tack.
func (w *World) BuyTack(seller *Actor, id ItemID) string {
	p := w.Player
	price := Items[id].Price
	if p.Coins < price && !w.Admin.On(CheatInfGold) {
		return fmt.Sprintf("That's %d for the %s.", price, lower(Items[id].Name))
	}
	if !w.Admin.On(CheatInfGold) {
		p.Coins -= price
	}
	seller.Coins += price
	p.Inv.Add(id, 1)
	return "There you are: " + aOrAn(lower(Items[id].Name)) + ", good leather."
}

// Tack: put a piece on, or take it off.
func (w *World) Tack(p, h *Actor, id ItemID, on bool) string {
	hs := h.Horse
	slot := map[ItemID]*bool{ISaddle: &hs.Saddle, IBridle: &hs.Bridle, ISaddlebags: &hs.Bags, IPackSaddle: &hs.Pack}[id]
	if slot == nil {
		return ""
	}
	name := lower(Items[id].Name)
	if !on {
		if !*slot {
			return ""
		}
		if (id == ISaddlebags || id == IPackSaddle) && mountLoad(hs) > 0 {
			return "Empty the " + name + " first."
		}
		*slot = false
		p.Inv.Add(id, 1)
		return "You take the " + name + " off " + h.Name + "."
	}
	if *slot {
		return h.Name + " has one on already."
	}
	if p.Inv.Count(id) == 0 {
		return "You've no " + name + "."
	}
	if id == IPackSaddle && hs.Kind != mDonkey && hs.Kind != mMule {
		return "A pack saddle is for a donkey or a mule."
	}
	if id == IPackSaddle && (hs.Saddle || hs.Bags) || (id == ISaddle || id == ISaddlebags) && hs.Pack {
		return "Not with the other on. Take it off first."
	}
	p.Inv.Take(id, 1)
	*slot = true
	return "You put the " + name + " on " + h.Name + "."
}

// TrainOnRein: a session on the lead rein, once a day.
func (w *World) TrainOnRein(p, h *Actor) string {
	hs := h.Horse
	if hs.Trained >= 3 {
		return h.Name + " is broken to the saddle already."
	}
	if hs.TrainDay == w.today1() {
		return "Enough for today. " + h.Name + " has had her lesson."
	}
	if p.St < 20 {
		return "You're too tired to work her today."
	}
	p.St -= 20
	hs.TrainDay = w.today1()
	hs.Trained++
	hs.Bond = math.Min(100, hs.Bond+4)
	switch hs.Trained {
	case 1:
		return "You walk " + h.Name + " round and round on the long rein, a blanket over her back. She tolerates it."
	case 2:
		return "Round on the rein again, and you lean your weight across her back. She shifts, and lets you."
	}
	return h.Name + " stands for the girth and the bit and takes your weight. She's broken to the saddle."
}

// canRide: why not, if she won't carry you.
func (w *World) canRide(h *Actor) string {
	hs := h.Horse
	mk := mkOf(hs)
	switch {
	case hs.Pack:
		return "Nobody rides a packed " + mk.Name + "."
	case hs.Trained < 3:
		return h.Name + " won't take a rider yet. Work her on the lead rein first."
	case !hs.Bridle:
		return "No bridle: there'd be no steering her."
	case hs.Stabled:
		return h.Name + " is in Gil's stable. Take her out first."
	}
	return ""
}

// mountPace: the ridden speed factor (over walking pace), walking or
// galloping, for tack, kind, tiredness and the ground.
func (w *World) mountPace(p *Actor, running bool) float64 {
	h := p.Riding
	hs := h.Horse
	mk := mkOf(hs)
	dry, running := w.thirstPace(hs, running) // water and lameness (mount_care.go)
	if childAboard(p) {
		running = false // a child up with you: you keep her to a walk and a trot (ride_double.go)
	}
	v := mk.Ride
	if running && hs.Saddle && hs.Tire < 0.85 {
		v = mk.Run
	}
	v *= dry
	if !hs.Saddle {
		v = math.Min(v, 1.4) // bareback: no faster than a jog you can sit
	}
	if hs.Tire > 0.6 {
		v *= 1 - (hs.Tire-0.6)*0.9 // blown
	}
	if hs.balkT > 0 {
		v = 0
	}
	if !mk.SureFoot {
		v *= w.mudSpeed(&Actor{Map: p.Map, X: p.X, Y: p.Y})
	}
	v *= passengerPace(p)
	return v * w.horseSpeed(hs)
}

// mountTick, each tick for the ridden mount: tiring, frights, balking.
func (w *World) mountTick(p *Actor, dt float64, running bool) {
	h := p.Riding
	if h == nil {
		return
	}
	hs := h.Horse
	mk := mkOf(hs)
	dm := w.gameMinutes(dt)
	w.lameTick(p, h, dm, running)
	if p.Moving {
		rate := 1 / mk.Stamina
		if running {
			rate *= 4
		}
		if mountLoad(hs) > 0 {
			rate *= 1.3
		}
		rate *= passengerTire(p)
		hs.Tire = math.Min(1, hs.Tire+rate*dm)
		if hs.Tire >= 0.85 && !hs.blownTold {
			hs.blownTold = true
			w.Toast(h.Name+" is blown, flanks heaving. She needs rest.", 0xe0d0b0)
		}
	} else {
		hs.Tire = math.Max(0, hs.Tire-dm/90)
	}
	if hs.balkT > 0 {
		hs.balkT -= dt
		return
	}
	r := w.amb()
	// a donkey with a mind of its own
	if p.Moving && mk.Stubborn > 0 && hs.Bond < 60 && r.Chance(mk.Stubborn*dm*0.05*(1-hs.Bond/60)) {
		hs.balkT = r.FRange(2, 5)
		w.Toast(h.Name+" plants her feet and won't budge. You wait.", 0xe0d0b0)
		return
	}
	// wolves
	for _, b := range w.Actors {
		if b.Mon == nil || b.Removed || b.Map != p.Map || (b.Kind != KWolf && b.Kind != KAlpha) || dist(b.X, b.Y, p.X, p.Y) > 6*TS {
			continue
		}
		if r.Chance(mk.Spook * dt * (1 - hs.Bond/150)) {
			if childAboard(p) {
				// riding carefully with a child up with you: you feel her
				// gather and get down holding them, before she can throw you
				who := ""
				if c := p.CarryingActor; c != nil && carryingLittle(p) {
					who = littleName(c) + " held tight"
					if c.NPC != nil {
						c.Say(pickAmb(w, "*clings to you*", "*buries their face in your shoulder*"), 3)
					}
				}
				if t := p.Pillion; t != nil {
					if who != "" {
						who += " and "
					}
					who += firstName(t.Name) + " with you"
					t.Say(pickAmb(w, "*clings to you*", "*holds on to your arm*"), 3)
					w.LetDown(p, false)
				}
				w.Dismount(p)
				hs.HomeX, hs.HomeY = h.X+(h.X-b.X), h.Y+(h.Y-b.Y)
				hs.Led = false
				w.Toast(h.Name+" rears at the wolf! You slide down with "+who+", and she bolts.", 0xffb0a0)
				break
			}
			if t := p.Pillion; t != nil {
				w.Toast(w.LetDown(p, true), 0xffb0a0) // a grown passenger comes off as you do
			}
			w.Dismount(p)
			p.HP = math.Max(1, p.HP-6)
			p.Cb.Stun = math.Max(p.Cb.Stun, 1)
			hs.HomeX, hs.HomeY = h.X+(h.X-b.X), h.Y+(h.Y-b.Y) // off she bolts
			hs.Led = false
			w.Toast(h.Name+" rears at the wolf and throws you!", 0xffb0a0)
		}
		break
	}
}

// mountsDay: rest, Gil's stable, and the hardy finding their own keep.
func (w *World) mountsDay() {
	gil := w.ByName["Gil Barrow"]
	for _, h := range w.Actors {
		hs := h.Horse
		if hs == nil || h.Removed {
			continue
		}
		mk := mkOf(hs)
		hs.blownTold = false
		if hs.Stabled {
			p := w.actorByID(hs.Owner)
			paid := false
			if p != nil && p == w.Player && (p.Coins >= stableFee || w.Admin.On(CheatInfGold)) {
				if !w.Admin.On(CheatInfGold) {
					p.Coins -= stableFee
				}
				paid = true
			} else if p != nil && p.NPC != nil && p.Coins >= stableFee {
				p.Coins -= stableFee
				paid = true
			}
			if paid {
				if gil != nil {
					gil.Coins += stableFee
				}
				hs.FedDay, hs.BrushDay, hs.Tire = w.today1(), w.today1(), 0
				hs.Bond = math.Min(100, hs.Bond+1)
			} else {
				hs.Stabled = false
				if p == w.Player {
					w.Toast("Gil turned "+h.Name+" out of his stable: you'd no money for her keep.", 0xe0c0a0)
				}
			}
			continue
		}
		if mk.Hardy && h.Map == w.Over {
			tx, ty := int(h.X)/TS, int(h.Y)/TS
			if t := h.Map.At(tx, ty); t == TGrass || t == TDirt {
				hs.FedDay = w.today1() // a donkey finds a living anywhere
			}
		}
	}
}

const stableFee = 2

// stableSpot: where Gil keeps the animals in his care.
func (w *World) stableSpot(i int) (float64, float64) {
	return tileCenter(38+i%4, 60+i/4)
}

// Stable / Unstable: into Gil's care, or out of it.
func (w *World) StableMount(p, h *Actor) string {
	hs := h.Horse
	if hs.Stabled {
		hs.Stabled = false
		hs.Led = true
		return "You take " + h.Name + " out of Gil's stable. She's fed, brushed and fresh."
	}
	if p.Coins < stableFee && !w.Admin.On(CheatInfGold) && p == w.Player {
		return fmt.Sprintf("Gil's stable is %d a day.", stableFee)
	}
	if p.Riding == h {
		w.Dismount(p)
	}
	hs.Stabled, hs.Led = true, false
	n := 0
	for _, a := range w.Actors {
		if a.Horse != nil && a.Horse.Stabled && a != h {
			n++
		}
	}
	hs.HomeX, hs.HomeY = w.stableSpot(n)
	return fmt.Sprintf("%s goes into Gil's stable: fed, watered and brushed for %d a day.", h.Name, stableFee)
}

// MountBagsMenu: what your mount is carrying.
type MountBagsMenu struct {
	Horse *Actor
	side  int
	l     [2]list
	msg   string
}

func (m *MountBagsMenu) Name() string { return "mountbags" }

func (m *MountBagsMenu) Update(g *Game) bool {
	in := g.In
	w := g.W
	a := w.Player
	hs := m.Horse.Horse
	if hs.Load == nil {
		hs.Load = map[ItemID]int{}
	}
	var cids []ItemID
	for id, n := range hs.Load {
		if n > 0 {
			cids = append(cids, id)
		}
	}
	sort.Slice(cids, func(i, j int) bool { return cids[i] < cids[j] })
	pids := a.Inv.Sorted(-1)
	m.l[0].items, m.l[1].items = nil, nil
	for _, id := range cids {
		m.l[0].items = append(m.l[0].items, fmt.Sprintf("%s x%d", Items[id].Name, hs.Load[id]))
	}
	for _, id := range pids {
		m.l[1].items = append(m.l[1].items, fmt.Sprintf("%s x%d", Items[id].Name, a.Inv.Count(id)))
	}
	m.l[0].x, m.l[0].y, m.l[0].w = 60, 80, 240
	m.l[1].x, m.l[1].y, m.l[1].w = 340, 80, 240
	if in.Pressed(e.ALeft) {
		m.side = 0
	}
	if in.Pressed(e.ARight) {
		m.side = 1
	}
	for s := 0; s < 2; s++ {
		if s != m.side && !(in.UsingMouse && mouseIn(g, m.l[s].x, 70, 260, 240)) {
			continue
		}
		m.side = s
		c := m.l[s].update(g)
		if c == -2 {
			return true
		}
		if c >= 0 {
			if s == 0 && c < len(cids) {
				hs.Load[cids[c]]--
				a.Inv.Add(cids[c], 1)
				m.msg = ""
			} else if s == 1 && c < len(pids) {
				m.msg = w.loadMount(a, m.Horse, pids[c])
			}
		}
		break
	}
	return false
}

// loadMount: one thing from your bag onto your mount.
func (w *World) loadMount(a, h *Actor, id ItemID) string {
	hs := h.Horse
	if mountLoad(hs) >= mountCapacity(hs) {
		return "She can't carry any more."
	}
	if !a.Inv.Take(id, 1) {
		return ""
	}
	if hs.Load == nil {
		hs.Load = map[ItemID]int{}
	}
	hs.Load[id]++
	return ""
}

func (m *MountBagsMenu) Draw(g *Game, fb *Img) {
	hs := m.Horse.Horse
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x60000000)
	panel(fb, 40, 40, 560, 280)
	what := "saddlebags"
	if hs.Pack {
		what = "packs"
	}
	header(fb, 56, 48, fmt.Sprintf("%s's %s (%d of %d)", m.Horse.Name, what, mountLoad(hs), mountCapacity(hs)))
	fb.Text(340, 54, "Your bag", uiInk2, 1)
	if m.msg != "" {
		fb.Text(56, 300, m.msg, uiSel, 1)
	}
	for s := 0; s < 2; s++ {
		ink := uiInk
		if s != m.side {
			ink = uiInk2
		}
		m.l[s].draw(fb, ink)
	}
}

// ---------------------------------------------------------------------
// Pictures: the same build as the horse, shorter in the leg and smaller
// for a pony, long-eared for donkeys and mules.

func paintMountSide(kind int, body, mane uint32, f int) *Img {
	img := paintHorseSide(body, mane, f)
	mk := &mountKinds[kind%len(mountKinds)]
	if mk.Size < 0.99 {
		img = mountShrink(img, mk.Size)
	}
	if mk.EarLen > 2 {
		ear := e.Hex(body)
		x := int(6 * mk.Size)
		for k := 0; k < mk.EarLen; k++ {
			img.Set(x, 2-k+1, ear)
			img.Set(x+1, 2-k+2, ear)
		}
		if kind == mDonkey {
			// the pale muzzle and belly
			pale := e.Lighten(e.Hex(body), 0.35)
			img.Set(0, int(7*mk.Size), pale)
			img.Set(1, int(7*mk.Size), pale)
		}
	}
	return img
}

func paintMountFront(kind int, body, mane uint32, f int, back bool) *Img {
	img := paintHorseFront(body, mane, f, back)
	mk := &mountKinds[kind%len(mountKinds)]
	if mk.Size < 0.99 {
		img = mountShrink(img, mk.Size)
	}
	if mk.EarLen > 2 && !back {
		ear := e.Hex(body)
		for k := 0; k < mk.EarLen-1; k++ {
			img.Set(int(5*mk.Size), int(2*mk.Size)-k, ear)
			img.Set(int(14*mk.Size), int(2*mk.Size)-k, ear)
		}
	}
	return img
}

// mountShrink: a picture scaled down, keeping its feet on the ground.
func mountShrink(src *Img, k float64) *Img {
	w, h := int(float64(src.W)*k+0.5), int(float64(src.H)*k+0.5)
	out := e.NewImage(w, h+3) // (headroom for ears)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sx, sy := int(float64(x)/k), int(float64(y)/k)
			out.Set(x, y+3, src.At(min(src.W-1, sx), min(src.H-1, sy)))
		}
	}
	return out
}

var mountSheets = map[[2]int]*HorseSheet{}

func mountSheet(kind, coat int) *HorseSheet {
	if kind == mHorse {
		return horseSheet(coat)
	}
	key := [2]int{kind, coat}
	if s := mountSheets[key]; s != nil {
		return s
	}
	s := &HorseSheet{}
	c := horseCoats[coat%len(horseCoats)]
	for f := 0; f < 4; f++ {
		side := paintMountSide(kind, c.body, c.mane, f)
		s.frames[DirLeft][f] = side
		s.frames[DirRight][f] = side.FlippedX()
		s.frames[DirDown][f] = paintMountFront(kind, c.body, c.mane, f, false)
		s.frames[DirUp][f] = paintMountFront(kind, c.body, c.mane, f, true)
	}
	mountSheets[key] = s
	return s
}

func paintTackIcon(m *Img, id ItemID) bool {
	leather, dark, wood := e.Hex(0x8a5a32), e.Hex(0x5a3a1e), e.Hex(0x9a7a4a)
	switch id {
	case ISaddle:
		m.FillEllipse(2, 6, 12, 6, leather)
		m.FillRect(3, 4, 3, 3, dark)
		m.FillRect(11, 5, 3, 2, dark)
		m.VLine(8, 11, 14, dark)
	case IBridle:
		m.Line(4, 2, 4, 12, dark)
		m.Line(4, 2, 11, 2, dark)
		m.Line(11, 2, 11, 12, dark)
		m.Line(4, 12, 11, 12, e.Hex(0xb0b0b8))
		m.Line(11, 12, 14, 15, dark)
	case ISaddlebags:
		m.FillRect(1, 6, 6, 7, leather)
		m.FillRect(9, 6, 6, 7, leather)
		m.HLine(1, 15, 5, dark)
		m.Set(3, 9, dark)
		m.Set(11, 9, dark)
	case IPackSaddle:
		m.Line(3, 3, 8, 8, wood)
		m.Line(13, 3, 8, 8, wood)
		m.FillRect(1, 8, 5, 6, e.Hex(0xb09060))
		m.FillRect(10, 8, 5, 6, e.Hex(0xb09060))
	default:
		return false
	}
	return true
}

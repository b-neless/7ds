package game

import (
	"fmt"
	"math"

	e "github.com/b-neless/7ds/engine"
)

// Three Crowns, the tavern dice game. Each side throws three dice; three of
// a kind beats a pair, a pair beats a plain throw, and ties go to the
// higher dice, then the higher total. Best of three throws takes the stake.
// Villagers relaxing at the inn with coin to spare will play; the dice are
// honest, and a good loser warms to you for the game.

type diceThrow [3]int

// diceRank orders a throw: (kind, main value, total).
func diceRank(t diceThrow) (int, int, int) {
	a, b, c := t[0], t[1], t[2]
	total := a + b + c
	switch {
	case a == b && b == c:
		return 3, a, total
	case a == b || a == c:
		return 2, a, total
	case b == c:
		return 2, b, total
	}
	return 1, max(a, max(b, c)), total
}

// diceBeats: +1 if x wins, -1 if y wins, 0 for a draw.
func diceBeats(x, y diceThrow) int {
	k1, m1, t1 := diceRank(x)
	k2, m2, t2 := diceRank(y)
	switch {
	case k1 != k2:
		return sign(k1 - k2)
	case m1 != m2:
		return sign(m1 - m2)
	}
	return sign(t1 - t2)
}

func sign(n int) int {
	if n > 0 {
		return 1
	}
	if n < 0 {
		return -1
	}
	return 0
}

func throwName(t diceThrow) string {
	k, m, _ := diceRank(t)
	switch k {
	case 3:
		return fmt.Sprintf("three %ss", diceWord[m])
	case 2:
		return fmt.Sprintf("a pair of %ss", diceWord[m])
	}
	return fmt.Sprintf("%s high", diceWord[m])
}

var diceWord = [7]string{"", "ace", "deuce", "trey", "four", "five", "six"}

// willDice: will this villager sit down to a game, and for how much?
func (w *World) willDice(npc *Actor) bool {
	n := npc.NPC
	if n == nil || npc.Sleeping || n.Role == RoleChild || npc.Coins < 5 {
		return false
	}
	b := w.BuildingAt(npc.Map, npc.X, npc.Y)
	if b == nil || b.Kind != BTavern {
		return false
	}
	if n.Act != nil && n.Act.Kind == ActWork {
		return false // the staff are busy
	}
	return n.Tr.Social+n.Tr.Temper*0.3 > 0.35
}

// DiceMenu is a game of Three Crowns against one villager.
type DiceMenu struct {
	Opp      *Actor
	l        list
	stake    int
	round    int
	won      int
	lost     int
	mine     diceThrow
	theirs   diceThrow
	rollT    float64
	msg      string
	finished bool
	started  bool
}

func (m *DiceMenu) Name() string { return "dice" }

func (m *DiceMenu) Update(g *Game) bool {
	w := g.W
	p := w.Player
	r := w.amb()
	if m.rollT > 0 {
		m.rollT -= 1.0 / 60
		for i := range m.mine {
			m.mine[i], m.theirs[i] = 1+r.Intn(6), 1+r.Intn(6)
		}
		if m.rollT <= 0 {
			m.settleThrow(w)
		}
		return false
	}
	switch {
	case !m.started:
		opts := []int{5, 10, 20}
		m.l.items = nil
		m.l.off = nil
		for _, s := range opts {
			m.l.items = append(m.l.items, fmt.Sprintf("Play for %d coins", s))
			m.l.off = append(m.l.off, p.Coins < s || m.Opp.Coins < s)
		}
		m.l.items = append(m.l.items, "Not tonight")
		m.l.off = append(m.l.off, false)
		m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-80, 240, 180, 13
		c := m.l.update(g)
		switch {
		case c >= 0 && c < len(opts):
			m.stake, m.started = opts[c], true
			m.msg = fmt.Sprintf("Best of three for %d coins. Your throw.", m.stake)
			m.l.sel = 0
		case c == len(opts) || c == -2:
			return true
		}
	case !m.finished:
		m.l.items = []string{"Throw the dice", "Forfeit"}
		m.l.off = nil
		m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-80, 240, 180, 13
		switch m.l.update(g) {
		case 0:
			m.rollT = 0.6
			w.Sound("clink", nil)
		case 1, -2:
			m.lost = 2
			m.finish(w)
		}
	default:
		m.l.items = []string{"Another game", "Leave the table"}
		m.l.off = []bool{p.Coins < m.stake || m.Opp.Coins < m.stake, false}
		m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-80, 240, 180, 13
		switch m.l.update(g) {
		case 0:
			*m = DiceMenu{Opp: m.Opp, stake: m.stake, started: true, msg: "Again, then. Your throw."}
		case 1, -2:
			return true
		}
	}
	return false
}

func (m *DiceMenu) settleThrow(w *World) {
	m.round++
	switch diceBeats(m.mine, m.theirs) {
	case 1:
		m.won++
		m.msg = fmt.Sprintf("Your %s beats %s.", throwName(m.mine), throwName(m.theirs))
	case -1:
		m.lost++
		m.msg = fmt.Sprintf("%s's %s beats yours.", firstName(m.Opp.Name), throwName(m.theirs))
	default:
		m.msg = "Dead level. Throw again."
	}
	if m.won >= 2 || m.lost >= 2 {
		m.finish(w)
	}
}

func (m *DiceMenu) finish(w *World) {
	p := w.Player
	o := m.Opp
	n := o.NPC
	m.finished = true
	r := n.R(p.ID)
	if m.won > m.lost {
		pay := min(m.stake, o.Coins)
		o.Coins -= pay
		p.Coins += pay
		m.msg += fmt.Sprintf(" You win %d coins.", pay)
		if n.Tr.Temper > 0.6 {
			r.Aff = math.Max(-100, r.Aff-2)
			o.Say(pickAmb(w, "Hmph. Luck, that's all.", "Again. I want my coin back."), 3)
		} else {
			r.Aff = math.Min(100, r.Aff+1)
			o.Say(pickAmb(w, "Well thrown!", "You've the devil's own luck."), 3)
		}
		n.Remember(w, MemDuelLost, p.ID, 0.2, "lost at dice to you")
	} else {
		pay := min(m.stake, p.Coins)
		p.Coins -= pay
		o.Coins += pay
		m.msg += fmt.Sprintf(" You lose %d coins.", pay)
		r.Aff = math.Min(100, r.Aff+2)
		o.Say(pickAmb(w, "Ha! The crowns favour me tonight.", "Better luck next time, friend."), 3)
		n.Remember(w, MemDuelWon, p.ID, 0.2, "beat you at dice")
	}
	r.Fam = math.Min(100, r.Fam+3)
	w.Sound("coin", nil)
}

func drawDie(fb *Img, x, y, v int, col uint32) {
	fb.FillRect(x, y, 22, 22, cOutline)
	fb.FillRect(x+1, y+1, 20, 20, col)
	fb.FillRect(x+1, y+18, 20, 3, e.Shade(col, 0.82))
	pip := func(px, py int) { fb.FillRect(x+px-1, y+py-1, 3, 3, e.Hex(0x2a2228)) }
	l, c, r := 6, 11, 16
	switch v {
	case 1:
		pip(c, c)
	case 2:
		pip(l, l)
		pip(r, r)
	case 3:
		pip(l, l)
		pip(c, c)
		pip(r, r)
	case 4:
		pip(l, l)
		pip(r, l)
		pip(l, r)
		pip(r, r)
	case 5:
		pip(l, l)
		pip(r, l)
		pip(c, c)
		pip(l, r)
		pip(r, r)
	case 6:
		pip(l, l)
		pip(r, l)
		pip(l, c)
		pip(r, c)
		pip(l, r)
		pip(r, r)
	}
}

func (m *DiceMenu) Draw(g *Game, fb *Img) {
	x0, y0 := ScreenW/2-150, 92
	panel(fb, x0, y0, 300, 212)
	fb.Text(x0+14, y0+12, "Three Crowns with "+m.Opp.Name, uiSel, 1)
	fb.Text(x0+14, y0+24, "Three of a kind > a pair > high die. Best of three.", uiInk2, 1)
	if m.started {
		fb.Text(x0+20, y0+44, "You", uiInk, 1)
		fb.Text(x0+170, y0+44, firstName(m.Opp.Name), uiInk, 1)
		if m.round > 0 || m.rollT > 0 {
			for i := 0; i < 3; i++ {
				drawDie(fb, x0+20+i*28, y0+58, m.mine[i], e.Hex(0xf4efe0))
				drawDie(fb, x0+170+i*28, y0+58, m.theirs[i], e.Hex(0xe8dcc0))
			}
		}
		fb.Text(x0+20, y0+88, fmt.Sprintf("Won %d", m.won), uiInk2, 1)
		fb.Text(x0+170, y0+88, fmt.Sprintf("Won %d", m.lost), uiInk2, 1)
		fb.Text(x0+20, y0+100, fmt.Sprintf("Stake %d · your purse %d", m.stake, g.W.Player.Coins), uiInk2, 1)
	}
	for i, l := range e.Wrap(m.msg, 270) {
		if i < 2 {
			fb.Text(x0+14, y0+114+i*11, l, e.Hex(0xffe0c0), 1)
		}
	}
	m.l.draw(fb, uiInk)
}

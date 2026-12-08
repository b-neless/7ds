package game

import (
	"fmt"

	e "github.com/b-neless/7ds/engine"
)

// The family tree: your grandparents, your parents (and their brothers and
// sisters), you with your brothers and sisters (and whoever you married),
// and your children, each with their face, name, what they are to you and
// their age, or that they've died. Seen in the journal at any age, a baby's
// included.

type treeNode struct {
	a    *Actor
	f    *Folk  // a relative kept in the realm's records (not living near you)
	sh   *Sheet // their likeness, drawn from the record
	id   int
	kin  string
	you  bool
	x, y int
}

// parents: the node's mother and father.
func (n *treeNode) parents() [2]int {
	if n.a != nil {
		return parentIDs(n.a)
	}
	if n.f != nil {
		return n.f.Parents
	}
	return [2]int{}
}

// familyTree: the generations, oldest first.
func (w *World) familyTree(p *Actor) [][]*treeNode {
	node := func(id int, kin string) *treeNode {
		if id == 0 {
			return nil
		}
		a := w.actorByID(id)
		if a == nil {
			if f := w.folkIdx().byID[id]; f != nil {
				// a relative out in the realm's records: their grandparents,
				// aunts and uncles in other households of the place
				if kin == "" {
					kin = folkKinWord(f.Fem, kin)
				}
				return &treeNode{f: f, id: id, kin: kin, sh: NewSheet(w.folkLook(f, w.dayIndex()))}
			}
			return &treeNode{id: id, kin: kin}
		}
		if kin == "" {
			kin = w.kinWord(p, a)
		}
		return &treeNode{a: a, id: id, kin: kin}
	}
	seen := map[int]bool{p.ID: true}
	add := func(row *[]*treeNode, n *treeNode) {
		if n != nil && !seen[n.id] {
			seen[n.id] = true
			*row = append(*row, n)
		}
	}
	var gps, pars, mine, kids []*treeNode
	pp := parentIDs(p)
	for i, pid := range pp {
		par := w.actorByID(pid)
		if par == nil {
			continue
		}
		gp := parentIDs(par)
		for _, g := range gp {
			kin := ""
			if f := w.folkIdx().byID[g]; f != nil && w.actorByID(g) == nil {
				kin = map[bool]string{true: "Gran", false: "Grandad"}[f.Fem]
			}
			add(&gps, node(g, kin))
		}
		// brothers and sisters of theirs kept in the realm's records
		if par.NPC != nil && par.NPC.Region != "" && gp != [2]int{} {
			for _, f := range w.Folk {
				if f.ID == pid || w.actorByID(f.ID) != nil || len(pars) >= 6 {
					continue
				}
				if sh, _ := shareParent(gp, f.Parents); sh {
					add(&pars, node(f.ID, map[bool]string{true: "Aunt", false: "Uncle"}[f.Fem]))
				}
			}
		}
		_ = i
		add(&pars, node(pid, ""))
		// the parent's brothers and sisters
		for _, a := range w.Actors {
			if a.NPC == nil || a == par || a.Removed && !a.NPC.Dead {
				continue
			}
			if sh, _ := shareParent(gp, a.NPC.Parents); sh && len(pars) < 6 {
				add(&pars, node(a.ID, ""))
			}
		}
	}
	if g := p.P; g != nil && g.Guardian != 0 && !hasParent(pp, g.Guardian) {
		add(&pars, node(g.Guardian, "Guardian"))
	}
	mine = append(mine, &treeNode{a: p, id: p.ID, kin: "You", you: true})
	for _, a := range w.Actors {
		if a.NPC == nil || a == p {
			continue
		}
		if sh, _ := shareParent(pp, a.NPC.Parents); sh && len(mine) < 7 {
			add(&mine, node(a.ID, ""))
		}
	}
	add(&mine, node(spouseID(p), ""))
	for _, id := range childIDs(p) {
		if len(kids) < 7 {
			add(&kids, node(id, ""))
		}
	}
	var out [][]*treeNode
	for _, r := range [][]*treeNode{gps, pars, mine, kids} {
		if len(r) > 0 {
			out = append(out, r)
		}
	}
	return out
}

// drawFamilyTree: the tree in a box on the page.
func (g *Game) drawFamilyTree(fb *Img, x0, y0, W, H int) {
	w := g.W
	p := w.Player
	rows := w.familyTree(p)
	if len(rows) == 1 && len(rows[0]) == 1 {
		fb.Text(x0, y0, "No family that you know of.", uiInk2, 1)
		return
	}
	const nw, nh = 76, 34
	gap := (H - nh*len(rows)) / max(1, len(rows))
	gap = min(max(gap, 8), 26)
	for ri, r := range rows {
		y := y0 + ri*(nh+gap)
		span := len(r)*nw + (len(r)-1)*6
		x := x0 + (W-span)/2
		for i, n := range r {
			n.x, n.y = x+i*(nw+6), y
		}
	}
	// lines: each person down to their children on the row below
	ink := e.Mix(uiInk2, uiParch, 0.3)
	for ri := 0; ri+1 < len(rows); ri++ {
		for _, up := range rows[ri] {
			for _, dn := range rows[ri+1] {
				if (dn.a != nil || dn.f != nil) && hasParent(dn.parents(), up.id) {
					ux, uy := up.x+nw/2, up.y+nh
					dx, dy := dn.x+nw/2, dn.y
					my := (uy + dy) / 2
					fb.VLine(ux, uy, my, ink)
					fb.HLine(min(ux, dx), max(ux, dx), my, ink)
					fb.VLine(dx, my, dy, ink)
				}
			}
		}
	}
	for _, r := range rows {
		for _, n := range r {
			g.drawTreeNode(fb, n, nw, nh)
		}
	}
}

func (g *Game) drawTreeNode(fb *Img, n *treeNode, nw, nh int) {
	w := g.W
	x, y := n.x, n.y
	bg := uiParch2
	if n.you {
		bg = uiGold
	}
	fb.FillRect(x-1, y-1, nw+2, nh+2, uiFrameD)
	fb.FillRect(x, y, nw, nh, bg)
	dead := n.a == nil && (n.f == nil || n.f.Died != 0) || n.a != nil && n.a.NPC != nil && n.a.NPC.Dead
	sh := n.sh
	if n.a != nil {
		sh = n.a.Sheet
	}
	if sh != nil {
		fb.FillRect(x+2, y+2, 22, 22, e.Mix(bg, uiFrameD, 0.25))
		fb.DrawRegion(sh.PortraitSmall(), 9, 7, 22, 22, x+2, y+2)
		if dead {
			fb.BlendRect(x+2, y+2, 22, 22, 0x70806850)
		}
	}
	name := "?"
	if n.a != nil {
		name = firstName(n.a.Name)
	} else if n.f != nil {
		name = firstName(n.f.Name)
	}
	fb.Text(x+27, y+3, name, uiInk, 1)
	fb.Text(x+27, y+13, n.kin, uiSel, 1)
	age := ""
	switch {
	case n.a == nil && n.f != nil && n.f.Died == 0:
		age = w.yearsLabel(w.folkAge(n.f, w.dayIndex()))
	case n.a == nil && n.f != nil:
		age = "died"
	case n.a == nil:
		age = "long gone"
	case dead:
		age = "died"
		if n.a.NPC.DeathDay != 0 {
			age = fmt.Sprintf("died, day %d", n.a.NPC.DeathDay+1)
		}
	default:
		age = w.ageLabel(n.a)
	}
	fb.Text(x+3, y+25, age, uiInk2, 1)
}

// FamilyTreeMenu: the tree on a page of its own.
type FamilyTreeMenu struct{}

func (m *FamilyTreeMenu) Name() string { return "familytree" }

func (m *FamilyTreeMenu) Update(g *Game) bool {
	in := g.In
	if in.Pressed(e.ACancel) || in.Pressed(e.AMenu) || in.Pressed(e.AConfirm) {
		in.Consume(e.ACancel)
		in.Consume(e.AMenu)
		in.Consume(e.AConfirm)
		return true
	}
	return false
}

func (m *FamilyTreeMenu) Draw(g *Game, fb *Img) {
	fb.BlendRect(0, 0, ScreenW, ScreenH, 0x80000000)
	panel(fb, 20, 24, 600, 312)
	header(fb, 36, 32, "Your family")
	g.drawFamilyTree(fb, 36, 62, 568, 250)
	fb.Text(36, 320, "Enter or Esc: back", uiInk2, 1)
}

// folkKinWord: a relative in the records, by sex, when nothing more is
// known of how they're related.
func folkKinWord(fem bool, kin string) string {
	if kin != "" {
		return kin
	}
	return map[bool]string{true: "Kinswoman", false: "Kinsman"}[fem]
}

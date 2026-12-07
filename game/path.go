package game

import (
	"container/heap"
	"math"
)

type node struct {
	i    int
	f, g float32
	idx  int
}

type nodeHeap []*node

func (h nodeHeap) Len() int           { return len(h) }
func (h nodeHeap) Less(i, j int) bool { return h[i].f < h[j].f }
func (h nodeHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i]; h[i].idx = i; h[j].idx = j }
func (h *nodeHeap) Push(x any)        { n := x.(*node); n.idx = len(*h); *h = append(*h, n) }
func (h *nodeHeap) Pop() any          { old := *h; n := old[len(old)-1]; *h = old[:len(old)-1]; return n }

// pathScratch is reused between searches to avoid allocations.
type pathScratch struct {
	g      []float32
	from   []int32
	closed []uint32
	stamp  uint32
}

var scratch = map[*Map]*pathScratch{}

// FindPath runs A* over the tile grid. Roads are cheaper so villagers keep
// to the paths; avoid is an optional extra-cost tile (used when blocked).
func (w *World) FindPath(a *Actor, m *Map, sx, sy, gx, gy int, avoid *pt) []pt {
	if !m.In(gx, gy) || !m.In(sx, sy) {
		return nil
	}
	if !w.canEnter(a, m, gx, gy) {
		// pick the nearest enterable tile around the goal, in the same building
		gb := m.BldAt(gx, gy)
		best, bd := pt{-1, -1}, 1e9
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 3; dx++ {
				x, y := gx+dx, gy+dy
				if !w.canEnter(a, m, x, y) {
					continue
				}
				d := float64(dx*dx + dy*dy)
				if m.BldAt(x, y) != gb || (gb >= 0 && !w.Buildings[gb].Inside(x, y)) {
					d += 100
				}
				if d < bd {
					bd, best = d, pt{x, y}
				}
			}
		}
		if best.X < 0 {
			return nil
		}
		gx, gy = best.X, best.Y
	}
	ps := scratch[m]
	if ps == nil || len(ps.g) != m.W*m.H {
		ps = &pathScratch{g: make([]float32, m.W*m.H), from: make([]int32, m.W*m.H), closed: make([]uint32, m.W*m.H)}
		scratch[m] = ps
	}
	ps.stamp += 2
	open := ps.stamp // marks "seen this search"
	closed := ps.stamp + 1
	start, goal := sy*m.W+sx, gy*m.W+gx
	h := func(i int) float32 {
		x, y := i%m.W, i/m.W
		dx, dy := math.Abs(float64(x-gx)), math.Abs(float64(y-gy))
		return float32(math.Max(dx, dy) + 0.41*math.Min(dx, dy))
	}
	pq := &nodeHeap{}
	ps.g[start] = 0
	ps.from[start] = -1
	ps.closed[start] = open
	heap.Push(pq, &node{i: start, g: 0, f: h(start)})
	limit := 9000
	for pq.Len() > 0 && limit > 0 {
		limit--
		n := heap.Pop(pq).(*node)
		if ps.closed[n.i] == closed {
			continue
		}
		ps.closed[n.i] = closed
		if n.i == goal {
			// already there is a path too (an empty one), not a failure:
			// someone standing beside their bed can still get into it
			out := []pt{}
			for i := goal; i != start && i >= 0; i = int(ps.from[i]) {
				out = append(out, pt{i % m.W, i / m.W})
			}
			for l, r := 0, len(out)-1; l < r; l, r = l+1, r-1 {
				out[l], out[r] = out[r], out[l]
			}
			return out
		}
		x, y := n.i%m.W, n.i/m.W
		for _, d := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			nx, ny := x+d[0], y+d[1]
			if !w.canEnter(a, m, nx, ny) {
				continue
			}
			cost := float32(1)
			if d[0] != 0 && d[1] != 0 {
				if !w.canEnter(a, m, x+d[0], y) || !w.canEnter(a, m, x, y+d[1]) {
					continue
				}
				cost = 1.414
			}
			switch m.At(nx, ny) {
			case TDirt, TCobble, TBridge, TFloorWood, TFloorStone, TDoorway, TStairs:
				cost *= 0.7
			case TFarm:
				cost *= 1.6
			}
			if avoid != nil && nx == avoid.X && ny == avoid.Y {
				cost += 12
			}
			if w.knownHazard(a, m, nx, ny) {
				cost += 40 // the villagers know where the mud is
			}
			ni := ny*m.W + nx
			if ps.closed[ni] == closed {
				continue
			}
			g := n.g + cost
			if ps.closed[ni] == open && g >= ps.g[ni] {
				continue
			}
			ps.closed[ni] = open
			ps.g[ni] = g
			ps.from[ni] = int32(n.i)
			heap.Push(pq, &node{i: ni, g: g, f: g + h(ni)*1.05})
		}
	}
	return nil
}

// portalRoute returns the first portal to take from map a toward map b.
func (w *World) portalRoute(from, to *Map) *Portal {
	if from == to {
		return nil
	}
	type st struct {
		m     *Map
		first *Portal
	}
	seen := map[*Map]bool{from: true}
	q := []st{{from, nil}}
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, p := range c.m.Portals {
			if seen[p.To] {
				continue
			}
			f := c.first
			if f == nil {
				f = p
			}
			if p.To == to {
				return f
			}
			seen[p.To] = true
			q = append(q, st{p.To, f})
		}
	}
	return nil
}

// GoTo sets a navigation goal (any map). Returns false if unreachable.
func (w *World) GoTo(a *Actor, m *Map, x, y float64) bool {
	a.ghostEnd = false
	// plain destinations always land on a free tile
	if tx, ty := int(x)/TS, int(y)/TS; !w.canEnter(a, m, tx, ty) {
		best, bd := pt{-1, -1}, 1e9
		for dy := -3; dy <= 3; dy++ {
			for dx := -3; dx <= 3; dx++ {
				if w.canEnter(a, m, tx+dx, ty+dy) && m.BldAt(tx+dx, ty+dy) == m.BldAt(tx, ty) {
					if d := float64(dx*dx + dy*dy); d < bd {
						bd, best = d, pt{tx + dx, ty + dy}
					}
				}
			}
		}
		if best.X >= 0 {
			x, y = tileCenter(best.X, best.Y)
		}
	}
	a.GoalMap, a.GoalX, a.GoalY = m, x, y
	a.HasGoal = true
	a.repaths = 0
	a.PathFail = false
	return w.repath(a, nil)
}

// GoToSpot targets an exact furniture spot (may be on a blocked tile).
func (w *World) GoToSpot(a *Actor, m *Map, x, y float64) bool {
	a.GoalMap, a.GoalX, a.GoalY = m, x, y
	a.HasGoal = true
	a.repaths = 0
	a.PathFail = false
	a.ghostEnd = true
	return w.repath(a, nil)
}

func (w *World) repath(a *Actor, avoid *pt) bool {
	tm := a.GoalMap
	gx, gy := int(a.GoalX)/TS, int(a.GoalY)/TS
	if tm != a.Map {
		p := w.portalRoute(a.Map, tm)
		if p == nil {
			a.Path = nil
			a.PathFail = true
			return false
		}
		gx, gy = p.TX, p.TY
	}
	sx, sy := a.TileXY()
	if !w.canEnter(a, a.Map, sx, sy) {
		// standing on a blocked tile (e.g. after furniture): path from a neighbour
		for _, d := range [][2]int{{0, 1}, {1, 0}, {-1, 0}, {0, -1}} {
			if w.canEnter(a, a.Map, sx+d[0], sy+d[1]) {
				sx, sy = sx+d[0], sy+d[1]
				break
			}
		}
	}
	a.Path = w.FindPath(a, a.Map, sx, sy, gx, gy, avoid)
	a.PathI = 0
	if a.Path == nil && !(sx == gx && sy == gy) {
		a.PathFail = true
		return false
	}
	return true
}

// Navigate advances an actor along its path. Returns true on arrival.
func (w *World) Navigate(a *Actor, dt, speed float64) bool {
	if !a.HasGoal {
		return true
	}
	if a.Seat != nil {
		w.StandUp(a)
	}
	if a.holdT > 0 && a.NPC != nil {
		// up from bed: a stretch before setting off (beds.go)
		a.holdT -= w.gameMinutes(dt)
		a.Moving = false
		return false
	}
	var tx, ty float64
	final := false
	if a.PathI < len(a.Path) {
		p := a.Path[a.PathI]
		tx, ty = tileCenter(p.X, p.Y)
		if a.PathI == len(a.Path)-1 && a.GoalMap == a.Map {
			tx, ty = a.GoalX, a.GoalY
			final = true
		}
	} else {
		if a.GoalMap != a.Map {
			// arrived on a portal tile: travel
			ptx, pty := a.TileXY()
			if p := a.Map.PortalAt(ptx, pty); p != nil {
				x, y := tileCenter(p.ToX, p.ToY)
				w.Teleport(a, p.To, x, y)
				a.HasGoal = true
				a.Dir = p.Dir
				w.repath(a, nil)
				return false
			}
			w.repath(a, nil)
			return false
		}
		tx, ty = a.GoalX, a.GoalY
		final = true
	}
	dx, dy := tx-a.X, ty-a.Y
	d := math.Hypot(dx, dy)
	step := speed * dt
	if d <= math.Max(step, 1.5) {
		if final {
			a.X, a.Y = tx, ty
			a.HasGoal = false
			a.Moving = false
			a.Path = nil
			return true
		}
		a.PathI++
		return false
	}
	ox, oy := a.X, a.Y
	vx, vy := dx/d*step, dy/d*step
	saved := a.Ghost
	if final && a.ghostEnd && d < 52 && w.LineOfSight(a.Map, a.X, a.Y-4, tx, ty-4) {
		a.Ghost = true // allow stepping onto furniture spots
	}
	w.moveBy(a, vx, vy)
	a.Ghost = saved
	a.Moving = true
	a.Dir = dirFromVec(dx, dy)
	if math.Hypot(a.X-ox, a.Y-oy) < step*0.3 {
		a.stuckT += dt
		if a.stuckT > 0.6 {
			a.stuckT = 0
			a.repaths++
			var av *pt
			if a.PathI < len(a.Path) {
				p := a.Path[a.PathI]
				av = &p
			}
			if a.repaths > 6 {
				a.HasGoal = false
				a.PathFail = true
				return false
			}
			if !w.repath(a, av) {
				// nudge out of corners (with collision)
				w.moveBy(a, float64(w.Rng.Intn(5)-2), float64(w.Rng.Intn(5)-2))
			}
		}
	} else {
		a.stuckT = 0
	}
	return false
}

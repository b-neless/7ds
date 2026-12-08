package game

import "fmt"

// The realm's lands as they are (WORLD BIRTH §2, §21): its map counted,
// not claimed: how many separate pieces of land the sea leaves (the main
// land, and any islands off it), and how many of the realm's settlements
// stand on each. Lakes are counted with the land round them.

// landmasses: each separate land's size in squares and its settlements,
// biggest first.
func (w *World) landmasses() (sizes []int, towns []int) {
	r := w.Realm
	if r == nil || r.W == 0 {
		return nil, nil
	}
	id := make([]int, r.W*r.H)
	for i := range id {
		id[i] = -1
	}
	n := 0
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			if r.at(x, y) == RBSea || id[y*r.W+x] >= 0 {
				continue
			}
			size := 0
			stack := [][2]int{{x, y}}
			id[y*r.W+x] = n
			for len(stack) > 0 {
				c := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				size++
				for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
					nx, ny := c[0]+d[0], c[1]+d[1]
					if nx < 0 || ny < 0 || nx >= r.W || ny >= r.H || r.at(nx, ny) == RBSea || id[ny*r.W+nx] >= 0 {
						continue
					}
					id[ny*r.W+nx] = n
					stack = append(stack, [2]int{nx, ny})
				}
			}
			sizes = append(sizes, size)
			n++
		}
	}
	towns = make([]int, n)
	for _, s := range r.Settlements {
		if s.Abandoned || s.X < 0 || s.Y < 0 || s.X >= r.W || s.Y >= r.H {
			continue
		}
		if i := id[s.Y*r.W+s.X]; i >= 0 {
			towns[i]++
		}
	}
	// biggest first
	for i := 1; i < n; i++ {
		for j := i; j > 0 && sizes[j] > sizes[j-1]; j-- {
			sizes[j], sizes[j-1] = sizes[j-1], sizes[j]
			towns[j], towns[j-1] = towns[j-1], towns[j]
		}
	}
	return sizes, towns
}

// landsCensus: the census's line on the lands.
func (w *World) landsCensus() string {
	sizes, towns := w.landmasses()
	if len(sizes) == 0 {
		return ""
	}
	isl, islTowns := 0, 0
	for i := 1; i < len(sizes); i++ {
		isl++
		islTowns += towns[i]
	}
	s := fmt.Sprintf("The land: one continent of %d squares with %d settlements", sizes[0], towns[0])
	if isl > 0 {
		s += fmt.Sprintf(", and %d %s off it (%d %s on them)", isl, plural(isl, "island", "islands"), islTowns, plural(islTowns, "settlement", "settlements"))
	}
	return s + "; no other continent is known to the realm (the sea rings it).\n"
}

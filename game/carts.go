package game

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The village handcart. It stands by the market and anyone may borrow it.
// Push it about (a little slower than walking; it won't go indoors), load
// it with whatever you're carrying, and park it in the square on a market
// day: while you stand by it, villagers passing with coin in their purse
// buy from it at market prices.

type Cart struct {
	Store  *Object // its load, as a container
	SoldT  float64
	Earned int
}

func (w *World) SpawnCart(m *Map, x, y float64) *Actor {
	a := &Actor{ID: w.NewID(), Name: "Handcart", Kind: KCart, Map: m, X: x, Y: y, Inv: NewInv(), Size: 8, Dir: DirRight}
	a.Cart = &Cart{Store: &Object{Kind: OCart, Name: "The handcart", Map: m, Bld: -1, Items: map[ItemID]int{}}}
	w.Actors = append(w.Actors, a)
	return a
}

func (w *World) carts() []*Actor {
	var out []*Actor
	for _, a := range w.Actors {
		if a.Cart != nil && !a.Removed {
			out = append(out, a)
		}
	}
	return out
}

// placeCart stands the handcart by the market.
func (w *World) placeCart(m *Map) {
	for r := 0; r < 5; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				x, y := tileCenter(44+dx, 47+dy)
				if w.cartFits(m, x, y) {
					w.SpawnCart(m, x, y)
					return
				}
			}
		}
	}
}

// cartFits: the cart's wheels on open ground outdoors.
func (w *World) cartFits(m *Map, x, y float64) bool {
	if m == nil || m.Indoor || m.Under {
		return false
	}
	for _, c := range [][2]float64{{x - 12, y - 6}, {x + 12, y - 6}, {x - 12, y + 2}, {x + 12, y + 2}} {
		tx, ty := int(math.Floor(c[0]/TS)), int(math.Floor(c[1]/TS))
		if !m.Walkable(tx, ty) || m.BldAt(tx, ty) >= 0 || m.At(tx, ty).IsWater() {
			return false
		}
	}
	return true
}

// cartSpot is where a pushed cart rolls: just ahead of whoever pushes it.
func cartSpot(x, y float64, dir int) (float64, float64) {
	fx, fy := dirVec(dir)
	return x + fx*26, y + fy*18
}

// PushCart takes hold of the cart.
func (w *World) PushCart(p, c *Actor) string {
	switch {
	case p.Riding != nil:
		return "Get down off your horse first."
	case p.InBoat != nil:
		return "Not from a boat."
	case p.Hauling != nil || p.CarryingActor != nil:
		return "Your arms are full."
	}
	p.Pushing = c
	p.FaceToward(c.X, c.Y)
	w.Sound("thwack", c)
	return ""
}

// LetGo leaves the cart where it stands.
func (w *World) LetGo(p *Actor) {
	if c := p.Pushing; c != nil {
		c.Moving = false
	}
	p.Pushing = nil
}

// pushMove moves the pusher and the cart, or neither.
func (w *World) pushMove(a *Actor, dx, dy float64) {
	c := a.Pushing
	dx, dy = dx*0.85, dy*0.85
	// the cart swings round in front when you turn, if there's room
	if cx, cy := cartSpot(a.X, a.Y, a.Dir); w.cartFits(a.Map, cx, cy) {
		c.X, c.Y, c.Dir = cx, cy, a.Dir
	} else {
		a.Dir = c.Dir
	}
	try := func(nx, ny float64) bool {
		cx, cy := cartSpot(nx, ny, c.Dir)
		if !w.cartFits(a.Map, cx, cy) {
			return false
		}
		ox, oy := a.X, a.Y
		w.moveBy(a, nx-a.X, ny-a.Y)
		if a.X == ox && a.Y == oy {
			return false
		}
		c.X, c.Y = cartSpot(a.X, a.Y, c.Dir)
		return true
	}
	moved := false
	if dx != 0 && try(a.X+dx, a.Y) {
		moved = true
	}
	if dy != 0 && try(a.X, a.Y+dy) {
		moved = true
	}
	c.Moving = moved
	c.Map = a.Map
	if moved {
		c.AnimT += 0.05
	}
}

// inSquare: parked where the market is.
func inSquare(c *Actor) bool {
	return dist(c.X/TS, c.Y/TS, 60, 45.5) < 11
}

// cartTrade: while the player stands by the parked cart in the square during
// market hours, passers-by buy from it.
func (w *World) cartTrade(dm float64) {
	p := w.Player
	if p == nil {
		return
	}
	h := w.Hour()
	if h < 8 || h >= 18 {
		return
	}
	for _, c := range w.carts() {
		if p.Pushing == c || c.Map != p.Map || !inSquare(c) || dist(c.X, c.Y, p.X, p.Y) > 2.5*TS {
			continue
		}
		st := c.Cart.Store
		var goods []ItemID
		for id, n := range st.Items {
			if n > 0 && Items[id].Price > 0 {
				goods = append(goods, id)
			}
		}
		sort.Slice(goods, func(i, j int) bool { return goods[i] < goods[j] })
		if len(goods) == 0 || !w.amb().Chance(dm*0.06) {
			continue
		}
		id := goods[w.amb().Intn(len(goods))]
		price := max(1, w.Price(nil, id, true))
		for _, b := range w.Actors {
			if b.NPC == nil || b.Map != c.Map || !b.Alive() || b.Sleeping || b.Talking != nil || b.Coins < price || b.NPC.Role == RoleChild {
				continue
			}
			if dist(b.X, b.Y, c.X, c.Y) > 5*TS {
				continue
			}
			// food sells to anyone; anything else to someone who can spare it
			if Items[id].Cat != CatFood && b.Coins < price*3 {
				continue
			}
			b.Coins -= price
			p.Coins += price
			st.Items[id]--
			b.Inv.Add(id, 1)
			c.Cart.Earned += price
			b.FaceToward(c.X, c.Y)
			if b.BubbleT <= 0 {
				b.Say(pickAmb(w, "I'll have one of those.", "How much? Go on then.", "Just what I needed.", "One, please."), 2.5)
			}
			b.NPC.R(p.ID).Aff = math.Min(100, b.NPC.R(p.ID).Aff+0.5)
			w.Sound("coin", nil)
			w.Toast(fmt.Sprintf("%s bought %s from your cart: +%d coins.", firstName(b.Name), aOrAn(strings.ToLower(Items[id].Name)), price), 0xffe080)
			break
		}
	}
}

// cartFrame: the cart's sprite (the prop_cart art slot if repainted).
func cartFrame(a *Actor) *Img {
	// the handle faces whoever pushes it, behind the cart
	flip := a.Dir == DirRight
	key := "cart"
	if flip {
		key += "/f"
	}
	if img, ok := cartCache[key]; ok {
		return img
	}
	var img *Img
	if art := propOverride("prop_cart"); art != nil && len(art.Frames) > 0 {
		img = art.Frames[0]
	} else {
		img = halfImg(PaintCart(), false)
	}
	if flip {
		img = img.FlippedX()
	}
	cartCache[key] = img
	return img
}

var cartCache = map[string]*Img{}

// CartMenu: push it, load it, or leave it.
type CartMenu struct {
	Cart *Actor
	l    list
}

func (m *CartMenu) Name() string { return "cart" }
func (m *CartMenu) Update(g *Game) bool {
	w := g.W
	m.l.items = []string{"Push the cart", "Load or unload", "Never mind"}
	m.l.x, m.l.y, m.l.w, m.l.rowH = ScreenW/2-80, 168, 180, 16
	switch m.l.update(g) {
	case 0:
		if msg := w.PushCart(w.Player, m.Cart); msg != "" {
			w.Toast(msg, 0xe0e0e0)
		}
		return true
	case 1:
		st := m.Cart.Cart.Store
		st.Owner, st.Map = w.Player, m.Cart.Map // a borrowed cart's load is yours
		g.UI.close(m)
		g.UI.open(&ContainerMenu{Obj: st})
		return false
	case 2, -2:
		return true
	}
	return false
}

func (m *CartMenu) Draw(g *Game, fb *Img) {
	w := g.W
	c := m.Cart
	panel(fb, ScreenW/2-110, 116, 220, 120)
	fb.Text(ScreenW/2-96, 126, "The village handcart", uiSel, 1)
	n := 0
	for _, v := range c.Cart.Store.Items {
		n += v
	}
	load := "Empty."
	if n > 0 {
		load = fmt.Sprintf("Loaded with %d thing(s).", n)
	}
	fb.Text(ScreenW/2-96, 140, load, uiInk, 1)
	hint := "Park it in the square to sell from it."
	if inSquare(c) {
		h := w.Hour()
		if h >= 8 && h < 18 {
			hint = "In the square: stand by it and folk will buy."
		} else {
			hint = "In the square. Market hours are 8 till 18."
		}
	}
	fb.Text(ScreenW/2-96, 152, hint, uiInk2, 1)
	m.l.draw(fb, uiInk)
}

// ---- saving

type CartSave struct {
	Map    string
	X, Y   float64
	Dir    int
	Items  map[ItemID]int `json:",omitempty"`
	Earned int            `json:",omitempty"`
}

func (w *World) saveCarts() []CartSave {
	out := []CartSave{}
	for _, c := range w.carts() {
		out = append(out, CartSave{Map: c.Map.ID, X: c.X, Y: c.Y, Dir: c.Dir, Items: c.Cart.Store.Items, Earned: c.Cart.Earned})
	}
	return out
}

func (w *World) loadCarts(cs []CartSave) {
	keep := w.Actors[:0]
	for _, a := range w.Actors {
		if a.Cart == nil {
			keep = append(keep, a)
		}
	}
	w.Actors = keep
	for _, s := range cs {
		m := w.Maps[s.Map]
		if m == nil {
			m = w.Over
		}
		c := w.SpawnCart(m, s.X, s.Y)
		c.Dir = s.Dir
		c.Cart.Earned = s.Earned
		for id, n := range s.Items {
			c.Cart.Store.Items[id] = n
		}
	}
}

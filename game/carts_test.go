package game

import "testing"

func TestHandcartPushAndSell(t *testing.T) {
	g := newTestGame(t)
	w := g.W
	p := w.Player
	cs := w.carts()
	if len(cs) != 1 {
		t.Fatalf("%d carts, want the village handcart", len(cs))
	}
	c := cs[0]
	w.Teleport(p, c.Map, c.X-30, c.Y)
	p.Dir = DirRight
	it := w.FindInteract(p)
	if it == nil || it.Act != c {
		t.Fatalf("facing the cart should offer it: %+v", it)
	}
	g.doInteract(it)
	m, ok := g.UI.top().(*CartMenu)
	if !ok {
		t.Fatal("using the cart should open its menu")
	}
	_ = m
	if msg := w.PushCart(p, c); msg != "" || p.Pushing != c {
		t.Fatalf("couldn't take hold of the cart: %q", msg)
	}
	g.UI.reset()
	// push it toward the square: it rolls ahead and stays outdoors
	sx, sy := tileCenter(60, 47)
	for i := 0; i < 2000 && dist(p.X, p.Y, sx, sy) > 3*TS; i++ {
		dx, dy := sx-p.X, sy-p.Y
		if dx*dx > dy*dy {
			p.Dir = map[bool]int{true: DirRight, false: DirLeft}[dx > 0]
		} else {
			p.Dir = map[bool]int{true: DirDown, false: DirUp}[dy > 0]
		}
		fx, fy := dirVec(p.Dir)
		w.movePlayer(p, fx*1.6, fy*1.6)
		if !w.cartFits(c.Map, c.X, c.Y) {
			t.Fatal("the cart rolled somewhere it can't go")
		}
		if d := dist(p.X, p.Y, c.X, c.Y); d > 40 {
			t.Fatalf("the cart came loose from the pusher (%.0f)", d)
		}
	}
	if !inSquare(c) {
		t.Fatalf("couldn't push the cart into the square (at %d,%d)", int(c.X)/TS, int(c.Y)/TS)
	}
	w.LetGo(p)
	// load it and stand by it on a market morning
	c.Cart.Store.Items[ICarrot] = 6
	for w.Hour() < 9 || w.Hour() >= 17 {
		w.Clock += 30
	}
	for _, b := range w.Actors {
		if b.NPC != nil && b.NPC.Role != RoleChild && !b.Removed {
			b.Coins = 50
			w.Teleport(b, c.Map, c.X+float64(b.ID%5)*12-24, c.Y+40)
		}
	}
	coins := p.Coins
	for i := 0; i < 600 && c.Cart.Store.Items[ICarrot] == 6; i++ {
		w.cartTrade(1)
	}
	if c.Cart.Store.Items[ICarrot] == 6 || p.Coins <= coins {
		t.Fatal("nobody bought from the cart in the square")
	}
	// it keeps its place and load across a save
	if err := g.Save(0); err != nil {
		t.Fatal(err)
	}
	if err := g.Load(0); err != nil {
		t.Fatal(err)
	}
	c2 := g.W.carts()
	if len(c2) != 1 || dist(c2[0].X, c2[0].Y, c.X, c.Y) > 1 || c2[0].Cart.Store.Items[ICarrot] != c.Cart.Store.Items[ICarrot] {
		t.Fatal("the cart didn't come back where and as it was")
	}
}

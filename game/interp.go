package game

// Render interpolation (CAMERA §7-9). The world is stepped sixty times a
// second; the screen may be drawn at any other moment (a 59.94, 75 or 144
// Hz display, or a frame that came a little late). A frame drawn between
// two ticks shows everything where it is at that moment: the camera,
// every person and animal, particles and projectiles are put between
// where they were at the last two ticks, all with the same fraction, so
// nothing moves in uneven steps and nothing moves against anything else.
// Sprite animation frames are untouched: a walk cycle keeps its few
// frames while the walker glides.
//
// The positions are put back once the frame is drawn: the simulation
// never sees them.

import "math"

// snapMoves: anything that moved further than this in one tick was
// teleported (a door, a map change), and is drawn where it is.
const snapMoves = 3 * TS

// snapshotMotion records where things are as a tick begins.
func (g *Game) snapshotMotion() {
	g.camPrev, g.camPrevOK = g.Cam, true
	w := g.W
	if w == nil {
		return
	}
	for _, a := range w.Actors {
		a.rpx, a.rpy, a.rpMap = a.X, a.Y, a.Map
	}
	for _, pt := range w.Parts {
		pt.rpx, pt.rpy, pt.rpz, pt.rpOK = pt.X, pt.Y, pt.Z, true
	}
	for _, pr := range w.Projs {
		pr.rpx, pr.rpy, pr.rpOK = pr.X, pr.Y, true
	}
}

// renderAlpha: where between the last tick and this one the frame falls.
func (g *Game) renderAlpha() float64 {
	if !g.Interp {
		return 1
	}
	return math.Max(0, math.Min(1, g.RenderAlpha))
}

func lerpTo(a, b, t float64) float64 { return a + (b-a)*t }

// beginLerp puts everything where it is at this moment and returns what
// puts it back.
func (g *Game) beginLerp() func() {
	t := g.renderAlpha()
	w := g.W
	if t >= 1 || w == nil {
		return func() {}
	}
	c := &g.Cam
	saved := *c
	if p := &g.camPrev; g.camPrevOK && math.Hypot(c.X-p.X, c.Y-p.Y) < snapMoves {
		c.X, c.Y = lerpTo(p.X, c.X, t), lerpTo(p.Y, c.Y, t)
		c.sx, c.sy = lerpTo(p.sx, c.sx, t), lerpTo(p.sy, c.sy, t)
		c.Zoom = lerpTo(p.Zoom, c.Zoom, t)
	}
	type spot struct {
		x, y *float64
		v    [2]float64
	}
	var keep []spot
	move := func(x, y *float64, px, py float64) {
		if math.Abs(*x-px) > snapMoves || math.Abs(*y-py) > snapMoves {
			return
		}
		keep = append(keep, spot{x, y, [2]float64{*x, *y}})
		*x, *y = lerpTo(px, *x, t), lerpTo(py, *y, t)
	}
	for _, a := range w.Actors {
		if a.rpMap == a.Map && a.Map != nil {
			move(&a.X, &a.Y, a.rpx, a.rpy)
		}
	}
	var zs []*Particle
	var zv []float64
	for _, pt := range w.Parts {
		if pt.rpOK {
			move(&pt.X, &pt.Y, pt.rpx, pt.rpy)
			zs, zv = append(zs, pt), append(zv, pt.Z)
			pt.Z = lerpTo(pt.rpz, pt.Z, t)
		}
	}
	for _, pr := range w.Projs {
		if pr.rpOK {
			move(&pr.X, &pr.Y, pr.rpx, pr.rpy)
		}
	}
	return func() {
		*c = saved
		for _, s := range keep {
			*s.x, *s.y = s.v[0], s.v[1]
		}
		for i, pt := range zs {
			pt.Z = zv[i]
		}
	}
}

// Frame pacing (CAMERA §10, §11): the platform notes how long each frame
// took from one presentation to the next; the FPS readout and the
// Windows self-test report the spread, not just the average, since an
// even 60 matters more than a high one.
type frameLog struct {
	d    [240]float64 // milliseconds
	n, i int
}

// NoteFrame records one frame's interval, in milliseconds.
func (g *Game) NoteFrame(ms float64) {
	f := &g.frames
	f.d[f.i] = ms
	f.i = (f.i + 1) % len(f.d)
	if f.n < len(f.d) {
		f.n++
	}
}

// FrameStats: the mean interval, its standard deviation and the worst,
// over the last few seconds.
func (g *Game) FrameStats() (mean, sd, worst float64, n int) {
	f := &g.frames
	n = f.n
	if n == 0 {
		return
	}
	for i := 0; i < n; i++ {
		mean += f.d[i]
		worst = math.Max(worst, f.d[i])
	}
	mean /= float64(n)
	for i := 0; i < n; i++ {
		sd += (f.d[i] - mean) * (f.d[i] - mean)
	}
	sd = math.Sqrt(sd / float64(n))
	return
}

// ViewCamera: where the camera is for the frame about to be drawn (the
// platform's self-test measures how evenly it moves).
func (g *Game) ViewCamera() (float64, float64) {
	restore := g.beginLerp()
	x, y := g.Cam.X, g.Cam.Y
	restore()
	return x, y
}

// GoToTitle: back to the title screen (and its slowly drifting view).
func (g *Game) GoToTitle() { g.toTitle() }

// SetWorldRes: the world's resolution, for measuring (1-4).
func (g *Game) SetWorldRes(k int) { g.Set.WorldRes, g.Set.WorldResSet = k, true }

package game

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// TestRecordCameraComparison records the camera comparison (CAMERA §11)
// as 60 fps frames: on top the renderer as it was (320x180, nearest
// texels, frames showing the latest tick), below as it is now (640x360,
// smoothed texel edges, frames drawn for the moment they're shown). Both
// play the same seconds of the same world on a 60 Hz display whose
// frames arrive with the small timing wobble a real machine has. First
// the title screen's drifting camera, then walking across the square.
//
//	EVERWOVEN_RECORD=/tmp/frames go test ./game -run TestRecordCameraComparison
//	ffmpeg -framerate 60 -i /tmp/frames/%04d.png -c:v libx264 -preset veryfast -crf 16 -pix_fmt yuv420p out.mp4
func TestRecordCameraComparison(t *testing.T) {
	dir := os.Getenv("EVERWOVEN_RECORD")
	if dir == "" {
		t.Skip("set EVERWOVEN_RECORD to a folder to record")
	}
	os.MkdirAll(dir, 0o755)
	type side struct {
		g      *Game
		k      int
		smooth bool
		interp bool
		acc    float64
	}
	mk := func(k int, smooth, interp bool) *side {
		g := NewGame(DefaultSettings(), t.TempDir(), nil)
		g.Set.WorldRes, g.Set.WorldResSet, g.Set.HardTexels = k, true, !smooth
		g.toTitle()
		return &side{g: g, k: k, smooth: smooth, interp: interp}
	}
	before, after := mk(1, false, false), mk(2, true, true)
	frame := 0
	out := e.NewImage(ScreenW, ScreenH*2+4)
	fb := e.NewImage(ScreenW, ScreenH)
	step := 1.0 / 60
	advance := func(s *side, f int) {
		// a 60 Hz display, each frame a little early or late
		s.acc += step + 0.0007*math.Sin(float64(f)*2.3)*math.Cos(float64(f)*0.37)
		for s.acc >= step {
			s.g.Update()
			s.acc -= step
		}
		s.g.Interp = s.interp
		s.g.RenderAlpha = s.acc / step
	}
	shoot := func(label string) {
		for i, s := range []*side{before, after} {
			restore := s.g.beginLerp()
			s.g.DrawWorld(fb)
			restore()
			out.DrawRegion(fb, 0, 0, ScreenW, ScreenH, 0, i*(ScreenH+4))
		}
		out.FillRect(0, ScreenH, ScreenW, 4, e.Hex(0xffffff))
		out.TextShadow(6, 4, "BEFORE: 320x180, nearest texels, latest tick  ("+label+")", e.Hex(0xffffff), e.Hex(0x000000), 1)
		out.TextShadow(6, ScreenH+8, "NOW: 640x360, smoothed texel edges, interpolated frames", e.Hex(0xffffff), e.Hex(0x000000), 1)
		e.SavePNG(out, filepath.Join(dir, fmt.Sprintf("%04d.png", frame)))
		frame++
	}
	for f := 0; f < 60*6; f++ {
		advance(before, f)
		advance(after, f)
		shoot("title screen camera")
	}
	// walking: the same new life in both, the player walking east then
	// down and right across the square
	for _, s := range []*side{before, after} {
		pd := NewPlayerData()
		pd.Look = Look{Race: Human, Skin: 0xe2ad80, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
		s.g.StartNew("Rowan", pd, 5)
		s.g.UI.reset()
		w := s.g.W
		for w.Hour() < 11 {
			w.Step(tick)
		}
		w.SetWeather(WClear)
		x, y := tileCenter(52, 42)
		w.Teleport(w.Player, w.Over, x, y)
		for i := 0; i < 90; i++ {
			s.g.Update()
		}
		s.g.fade = 0
		s.acc = 0
	}
	for f := 0; f < 60*6; f++ {
		for _, s := range []*side{before, after} {
			in := s.g.In
			in.SetAction(e.ARight, true)
			in.SetAction(e.ADown, f > 150)
			in.SetAction(e.ARun, f > 240)
			advance(s, f)
		}
		shoot("walking, then running, across the square")
	}
	t.Logf("%d frames in %s", frame, dir)
}

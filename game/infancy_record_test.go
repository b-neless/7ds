package game

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	e "github.com/b-neless/7ds/engine"
)

// TestRecordInfancy records a demonstration of a new life (BIRTH §237) as
// 60 fps frames, played as the game plays it: the first moments after the
// birth in the mother's arms; a stretch later when hunger comes and the
// crying brings someone on foot to feed the baby; and bedtime, when the
// baby is laid in the family's cradle. Between the stretches the
// recording (not the game) jumps ahead, and the caption says by how much.
//
//	EVERWOVEN_RECORD=/tmp/infancy go test ./game -run TestRecordInfancy
//	ffmpeg -framerate 60 -i /tmp/infancy/%04d.png -c:v libx264 -preset veryfast -crf 18 -pix_fmt yuv420p infancy.mp4
func TestRecordInfancy(t *testing.T) {
	dir := os.Getenv("EVERWOVEN_RECORD")
	if dir == "" {
		t.Skip("set EVERWOVEN_RECORD to a folder to record")
	}
	os.MkdirAll(dir, 0o755)
	g := bornGame(t, 777)
	w := g.W
	p := w.Player
	g.Interp = true
	fb := e.NewImage(ScreenW, ScreenH)
	frame := 0
	shoot := func(caption string, secs float64) {
		for i := 0; i < int(secs*60); i++ {
			g.Update()
			g.RenderAlpha = 1
			g.Draw(fb)
			if caption != "" {
				fb.BlendRect(0, ScreenH-22, ScreenW, 22, 0xb0000000)
				fb.TextShadow(8, ScreenH-16, caption, e.Hex(0xfff0d0), e.Hex(0x000000), 1)
			}
			e.SavePNG(fb, filepath.Join(dir, fmt.Sprintf("%04d.png", frame)))
			frame++
		}
	}
	skip := func(until func() bool, maxMin int) int {
		n := 0
		for ; n < maxMin*60 && !until(); n++ {
			g.Update()
			g.UI.reset()
		}
		return n / 60
	}
	shoot("Just born, at home with your family, in the night. (Movement keys look about; 1-5 are a baby's actions.)", 8)
	c := w.careOf(p)
	mins := skip(func() bool { return c.Crying && c.CryWhy == "hungry" }, 60*8)
	shoot(fmt.Sprintf("(recording skipped %dh%02d) Hungry: you cry, and whoever hears comes on foot.", mins/60, mins%60), 10)
	mins = skip(func() bool { return c.Cradle }, 60*20)
	shoot(fmt.Sprintf("(recording skipped %dh%02d) Laid in the cradle your family made.", mins/60, mins%60), 6)
	t.Logf("%d frames in %s", frame, dir)
}

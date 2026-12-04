package game

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writePNG(t *testing.T, path string, w, h int, fill func(x, y int) color.NRGBA) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, fill(x, y))
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

// Dropping PNGs into an art folder replaces the built-in art of the same
// name: characters keep recolouring through the key palette, props, portraits
// and icons are drawn as painted, and sheets are sliced by their manifest.
func TestArtOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EVERWOVEN_ART", dir)
	resetArt()
	defer resetArt()
	skinKey := color.NRGBA{246, 206, 164, 255} // the character family's skin key colour
	red := color.NRGBA{200, 30, 30, 255}
	// a head: left half skin key (recoloured), right half literal red
	writePNG(t, filepath.Join(dir, "head_short_down.png"), 18, 16, func(x, y int) color.NRGBA {
		if y < 4 {
			return color.NRGBA{}
		}
		if x < 9 {
			return skinKey
		}
		return red
	})
	writePNG(t, filepath.Join(dir, "prop_crate.png"), 20, 18, func(x, y int) color.NRGBA { return color.NRGBA{10, 200, 10, 255} })
	writePNG(t, filepath.Join(dir, "portrait_marta_hollis.png"), 80, 80, func(x, y int) color.NRGBA { return color.NRGBA{1, 2, 3, 255} })
	// a sheet with two icons and a manifest
	writePNG(t, filepath.Join(dir, "icons.png"), 32, 16, func(x, y int) color.NRGBA {
		if x < 16 {
			return color.NRGBA{250, 200, 0, 255}
		}
		return color.NRGBA{0, 0, 250, 255}
	})
	os.WriteFile(filepath.Join(dir, "icons.json"), []byte(`{"image":"icons.png","sprites":[{"name":"icon_bread_loaf","x":0,"y":0,"w":16,"h":16},{"name":"icon_river_trout","x":16,"y":0,"w":16,"h":16,"ax":8,"ay":15}]}`), 0o644)

	sp := pxl("head_short_down")
	if sp == nil || sp.src == "" || filepath.Dir(sp.src+"x") == "" {
		t.Fatal("head override not loaded")
	}
	if sp.px[5*18+2] != 's' || sp.px[5*18+12] != '#' {
		t.Fatalf("key colour should become the skin class and red stay literal: %q %q", sp.px[5*18+2], sp.px[5*18+12])
	}
	l := Look{Race: Human, Skin: 0x8a5a3a, Hair: HairShort, HairC: 0x222222, Eye: 0x3a7bd5, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36}
	img := e_frame(l)
	gotSkin, gotRed := false, false
	for _, c := range img.Pix {
		if c&0xffffff == 0x8a5a3a {
			gotSkin = true
		}
		if c&0xffffff == 0xc81e1e {
			gotRed = true
		}
	}
	if !gotSkin || !gotRed {
		t.Fatalf("the replacement head is not in the frame (skin %v, literal %v)", gotSkin, gotRed)
	}
	w := GenerateWorld(777)
	w.SpawnRoster()
	var crate *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCrate {
			crate = o
			break
		}
	}
	if a := objOverride(crate); a == nil || a.Frames[0].At(3, 3)&0xffffff != 0x0ac80a || a.OX != 10 || a.OY != 17 {
		t.Fatalf("crate override wrong: %+v", a)
	}
	marta := w.ByName["Marta Hollis"]
	if pt := actorPortrait(marta, false, 0); pt == nil || pt.At(40, 40)&0xffffff != 0x010203 {
		t.Fatal("portrait override not used")
	}
	if ic := iconOverride(IBread); ic == nil || ic.At(4, 4)&0xffffff != 0xfac800 {
		t.Fatal("icon from a sheet not used")
	}
	if pxl("icon_river_trout").ax != 8 {
		t.Fatal("manifest anchor ignored")
	}
}

func e_frame(l Look) *Img { return NewSheet(l).Frame(AnIdle, DirDown, 0, HNone) }

// A Wavefront OBJ with its texture replaces an object's sprite with a model.
func TestModelOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("EVERWOVEN_ART", dir)
	resetArt()
	defer resetArt()
	obj := "v -0.4 0 -0.4\nv 0.4 0 -0.4\nv 0.4 0.8 -0.4\nv -0.4 0.8 -0.4\nvt 0 0\nvt 1 0\nvt 1 1\nvt 0 1\nf 1/1 2/2 3/3 4/4\n"
	os.WriteFile(filepath.Join(dir, "model_crate.obj"), []byte(obj), 0o644)
	writePNG(t, filepath.Join(dir, "model_crate.png"), 8, 8, func(x, y int) color.NRGBA { return color.NRGBA{180, 120, 60, 255} })
	w := GenerateWorld(777)
	var crate *Object
	for _, o := range w.Over.Objects {
		if o.Kind == OCrate {
			crate = o
			break
		}
	}
	ms := objModel(crate)
	if ms == nil || len(ms.tris) != 2 || ms.tris[0].tex == nil {
		t.Fatalf("model not loaded: %+v", ms)
	}
	if ms.maxX != 0.4*TS || ms.tris[0].a.V != 8 {
		t.Fatalf("units or UVs wrong: maxX %v, v %v", ms.maxX, ms.tris[0].a.V)
	}
}

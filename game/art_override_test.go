package game

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strings"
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

// The exported animal sheet loads back unchanged, and a repaint shows up.
func TestPetArtRoundTrip(t *testing.T) {
	kit := t.TempDir()
	if err := ExportArtKit(kit); err != nil {
		t.Fatal(err)
	}
	w := newTestWorld(t)
	dog := findPetKind(w, PetDog)
	dog.Dir = DirRight
	resetArt()
	before := petFrame(dog)
	t.Setenv("EVERWOVEN_ART", filepath.Join(kit, "sheets"))
	resetArt()
	defer resetArt()
	if sp := pxl("pet_dog_left_0"); sp == nil || !strings.Contains(sp.src, "animals.png") {
		t.Fatal("the animals sheet was not loaded")
	}
	after := petFrame(dog)
	if before.W != after.W || before.H != after.H {
		t.Fatalf("round trip changed the dog's size: %dx%d -> %dx%d", before.W, before.H, after.W, after.H)
	}
	for i := range before.Pix {
		if before.Pix[i] != after.Pix[i] {
			t.Fatalf("round trip changed pixel %d", i)
		}
	}
	// repaint the eye a literal blue in the sheet: the game uses it
	f, _ := os.Open(filepath.Join(kit, "sheets", "animals.png"))
	src, _ := png.Decode(f)
	f.Close()
	img := image.NewNRGBA(src.Bounds())
	draw.Draw(img, img.Bounds(), src, image.Point{}, draw.Src)
	eye := color.NRGBA{28, 22, 38, 255}
	blue := color.NRGBA{0, 0, 255, 255}
	n := 0
	for y := 0; y < 16; y++ {
		for x := 0; x < 26*4; x++ {
			if img.NRGBAAt(x, y) == eye {
				img.SetNRGBA(x, y, blue)
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("no eye pixels in the exported dog")
	}
	out, _ := os.Create(filepath.Join(kit, "sheets", "animals.png"))
	png.Encode(out, img)
	out.Close()
	resetArt()
	blueSeen := false
	for _, c := range petFrame(dog).Pix {
		if c&0xffffff == 0x0000ff {
			blueSeen = true
		}
	}
	if !blueSeen {
		t.Fatal("the repainted eye did not reach the game")
	}
}

// The exported wildlife sheet loads back unchanged.
func TestWildArtRoundTrip(t *testing.T) {
	kit := t.TempDir()
	if err := ExportArtKit(kit); err != nil {
		t.Fatal(err)
	}
	w := newTestWorld(t)
	resetArt()
	var before []*Img
	var who []*Actor
	for _, k := range []WildKind{WildRabbit, WildDeer, WildBoar} {
		a := w.SpawnWild(w.Over, 100, 100, k)
		for _, d := range []int{DirLeft, DirDown, DirUp} {
			a.Dir = d
			before = append(before, wildFrame(a))
			who = append(who, a)
		}
	}
	t.Setenv("EVERWOVEN_ART", filepath.Join(kit, "sheets"))
	resetArt()
	defer resetArt()
	if sp := pxl("wild_boar_left_0"); sp == nil || !strings.Contains(sp.src, "wildlife.png") {
		t.Fatal("the wildlife sheet was not loaded")
	}
	i := 0
	for k := 0; k < 3; k++ {
		for _, d := range []int{DirLeft, DirDown, DirUp} {
			a := who[i]
			a.Dir = d
			after := wildFrame(a)
			b := before[i]
			if b.W != after.W || b.H != after.H {
				t.Fatalf("%s %d: size %dx%d -> %dx%d", a.Name, d, b.W, b.H, after.W, after.H)
			}
			for j := range b.Pix {
				if b.Pix[j] != after.Pix[j] {
					t.Fatalf("%s %d: pixel %d changed", a.Name, d, j)
				}
			}
			i++
		}
	}
}

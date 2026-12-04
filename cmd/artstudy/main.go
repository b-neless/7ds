// Command artstudy measures pixel art: canvas and visible size, bounding
// box, foot anchor, colour palette and frequencies, connected regions,
// silhouette, and differences between animation frames. It writes enlarged
// nearest-neighbour previews with a pixel grid, bounding box and anchor
// overlays, silhouettes and palette swatches. Development tool only; it is
// not part of the game.
//
//	artstudy measure -in sprite.png [-crop x,y,w,h] [-down 3.75] [-bg auto|none|r,g,b] [-tol 24] [-name N] [-out dir]
//	artstudy diff -a frame0.png -b frame1.png [-out dir] [-name N]
//	artstudy side -out compare.png -zoom 8 a.png b.png c.png ...
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: artstudy measure|diff|side ...")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "measure":
		measure(os.Args[2:])
	case "diff":
		diff(os.Args[2:])
	case "side":
		side(os.Args[2:])
	default:
		fmt.Println("unknown command", os.Args[1])
		os.Exit(2)
	}
}

func load(path string) *image.NRGBA {
	f, err := os.Open(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		fail(err)
	}
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			out.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

func save(img image.Image, path string) {
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	png.Encode(f, img)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "artstudy:", err)
	os.Exit(1)
}

func ints(s string) []int {
	var out []int
	for _, p := range strings.Split(s, ",") {
		v, _ := strconv.Atoi(strings.TrimSpace(p))
		out = append(out, v)
	}
	return out
}

// crop and optionally downsample a screenshot back toward native pixels
// (nearest: the centre of each source block).
func prepare(img *image.NRGBA, crop string, down float64) *image.NRGBA {
	if crop != "" {
		c := ints(crop)
		r := image.Rect(c[0], c[1], c[0]+c[2], c[1]+c[3]).Intersect(img.Bounds())
		out := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
		for y := 0; y < r.Dy(); y++ {
			for x := 0; x < r.Dx(); x++ {
				out.Set(x, y, img.At(r.Min.X+x, r.Min.Y+y))
			}
		}
		img = out
	}
	if down > 1 {
		w, h := int(float64(img.Bounds().Dx())/down), int(float64(img.Bounds().Dy())/down)
		out := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				out.Set(x, y, img.At(int((float64(x)+0.5)*down), int((float64(y)+0.5)*down)))
			}
		}
		img = out
	}
	return img
}

type metrics struct {
	Name           string        `json:"name"`
	Canvas         [2]int        `json:"canvas"`
	Visible        int           `json:"visible_pixels"`
	Transparent    int           `json:"transparent_pixels"`
	BBox           [4]int        `json:"bbox_xywh"`
	FootAnchor     [2]int        `json:"foot_anchor"`
	CentreX        float64       `json:"centre_x"`
	UniqueColours  int           `json:"unique_colours"`
	TopColours     []colourCount `json:"top_colours"`
	Regions        int           `json:"connected_colour_regions"`
	RowWidths      []int         `json:"row_widths"`
	DarkestOutline string        `json:"darkest_colour"`
}

type colourCount struct {
	Hex   string `json:"hex"`
	Count int    `json:"count"`
}

func hexOf(c color.NRGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

func near(a, b color.NRGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

// mask: which pixels belong to the subject. With alpha, alpha >= 128. For
// screenshots, flood the background in from the border by colour tolerance.
func subjectMask(img *image.NRGBA, bg string, tol int) []bool {
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	m := make([]bool, W*H)
	hasAlpha := false
	for i := 0; i < W*H; i++ {
		if img.Pix[i*4+3] < 255 {
			hasAlpha = true
			break
		}
	}
	if bg == "none" || (bg == "auto" && hasAlpha) {
		for i := 0; i < W*H; i++ {
			m[i] = img.Pix[i*4+3] >= 128
		}
		return m
	}
	var key color.NRGBA
	if bg != "auto" {
		c := ints(bg)
		key = color.NRGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255}
	} else {
		key = img.NRGBAAt(0, 0)
	}
	for i := range m {
		m[i] = true
	}
	var stack [][2]int
	for x := 0; x < W; x++ {
		stack = append(stack, [2]int{x, 0}, [2]int{x, H - 1})
	}
	for y := 0; y < H; y++ {
		stack = append(stack, [2]int{0, y}, [2]int{W - 1, y})
	}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		x, y := p[0], p[1]
		if x < 0 || y < 0 || x >= W || y >= H || !m[y*W+x] {
			continue
		}
		if !near(img.NRGBAAt(x, y), key, tol) {
			continue
		}
		m[y*W+x] = false
		stack = append(stack, [2]int{x + 1, y}, [2]int{x - 1, y}, [2]int{x, y + 1}, [2]int{x, y - 1})
	}
	return m
}

func measure(args []string) {
	fs := flag.NewFlagSet("measure", flag.ExitOnError)
	in := fs.String("in", "", "input PNG")
	crop := fs.String("crop", "", "x,y,w,h")
	down := fs.Float64("down", 1, "downsample factor (screenshot scale back to native)")
	bg := fs.String("bg", "auto", "auto | none | r,g,b")
	tol := fs.Int("tol", 24, "background colour tolerance")
	name := fs.String("name", "", "name for outputs")
	out := fs.String("out", "study", "output folder")
	zoom := fs.Int("zoom", 12, "preview enlargement")
	fs.Parse(args)
	img := prepare(load(*in), *crop, *down)
	if *name == "" {
		*name = strings.TrimSuffix(filepath.Base(*in), ".png")
	}
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	mask := subjectMask(img, *bg, *tol)
	mt := metrics{Name: *name, Canvas: [2]int{W, H}}
	x0, y0, x1, y1 := W, H, -1, -1
	counts := map[color.NRGBA]int{}
	sumX := 0
	mt.RowWidths = make([]int, H)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if !mask[y*W+x] {
				mt.Transparent++
				continue
			}
			mt.Visible++
			mt.RowWidths[y]++
			sumX += x
			x0, y0 = min(x0, x), min(y0, y)
			x1, y1 = max(x1, x), max(y1, y)
			c := img.NRGBAAt(x, y)
			c.A = 255
			counts[c]++
		}
	}
	if mt.Visible == 0 {
		fail(fmt.Errorf("nothing visible in %s", *in))
	}
	mt.BBox = [4]int{x0, y0, x1 - x0 + 1, y1 - y0 + 1}
	mt.CentreX = float64(sumX) / float64(mt.Visible)
	// foot anchor: centre of the lowest visible row
	fx, fn := 0, 0
	for x := 0; x < W; x++ {
		if mask[y1*W+x] {
			fx += x
			fn++
		}
	}
	mt.FootAnchor = [2]int{fx / max(fn, 1), y1}
	type kv struct {
		c color.NRGBA
		n int
	}
	var list []kv
	darkest, dl := color.NRGBA{}, 1e9
	for c, n := range counts {
		list = append(list, kv{c, n})
		l := 0.3*float64(c.R) + 0.59*float64(c.G) + 0.11*float64(c.B)
		if l < dl {
			darkest, dl = c, l
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].n > list[j].n })
	mt.UniqueColours = len(list)
	for i, e := range list {
		if i >= 32 {
			break
		}
		mt.TopColours = append(mt.TopColours, colourCount{hexOf(e.c), e.n})
	}
	mt.DarkestOutline = hexOf(darkest)
	// connected regions of identical colour (4-neighbour)
	seen := make([]bool, W*H)
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			i := y*W + x
			if !mask[i] || seen[i] {
				continue
			}
			mt.Regions++
			c := img.NRGBAAt(x, y)
			st := [][2]int{{x, y}}
			for len(st) > 0 {
				p := st[len(st)-1]
				st = st[:len(st)-1]
				px, py := p[0], p[1]
				if px < 0 || py < 0 || px >= W || py >= H {
					continue
				}
				j := py*W + px
				if seen[j] || !mask[j] || img.NRGBAAt(px, py) != c {
					continue
				}
				seen[j] = true
				st = append(st, [2]int{px + 1, py}, [2]int{px - 1, py}, [2]int{px, py + 1}, [2]int{px, py - 1})
			}
		}
	}
	// previews
	z := *zoom
	grid := image.NewNRGBA(image.Rect(0, 0, W*z+1, H*z+1))
	sil := image.NewNRGBA(image.Rect(0, 0, W*z, H*z))
	for y := 0; y < H*z+1; y++ {
		for x := 0; x < W*z+1; x++ {
			sx, sy := min(x/z, W-1), min(y/z, H-1)
			c := color.NRGBA{235, 235, 235, 255}
			if (sx+sy)%2 == 0 {
				c = color.NRGBA{215, 215, 215, 255}
			}
			if mask[sy*W+sx] {
				c = img.NRGBAAt(sx, sy)
				c.A = 255
			}
			if x%z == 0 || y%z == 0 {
				c = color.NRGBA{c.R / 2, c.G / 2, c.B / 2, 255}
				if !mask[sy*W+sx] {
					c = color.NRGBA{190, 190, 190, 255}
				}
			}
			grid.Set(x, y, c)
			if x < W*z && y < H*z {
				sc := color.NRGBA{255, 255, 255, 255}
				if mask[sy*W+sx] {
					sc = color.NRGBA{30, 30, 40, 255}
				}
				sil.Set(x, y, sc)
			}
		}
	}
	rect := func(img *image.NRGBA, x, y, w, h int, c color.NRGBA) {
		for i := 0; i <= w; i++ {
			img.Set(x+i, y, c)
			img.Set(x+i, y+h, c)
			img.Set(x+i, y+1, c)
			img.Set(x+i, y+h-1, c)
		}
		for i := 0; i <= h; i++ {
			img.Set(x, y+i, c)
			img.Set(x+w, y+i, c)
			img.Set(x+1, y+i, c)
			img.Set(x+w-1, y+i, c)
		}
	}
	rect(grid, x0*z, y0*z, (x1-x0+1)*z, (y1-y0+1)*z, color.NRGBA{220, 40, 40, 255})
	ax, ay := mt.FootAnchor[0]*z+z/2, (mt.FootAnchor[1]+1)*z
	for d := -z; d <= z; d++ {
		for t := -1; t <= 1; t++ {
			grid.Set(ax+d, ay+t, color.NRGBA{30, 170, 60, 255})
			grid.Set(ax+t, ay+d, color.NRGBA{30, 170, 60, 255})
		}
	}
	save(grid, filepath.Join(*out, *name+"_grid.png"))
	save(sil, filepath.Join(*out, *name+"_silhouette.png"))
	sw := image.NewNRGBA(image.Rect(0, 0, 16*len(mt.TopColours)+1, 24))
	for i, e := range list {
		if i >= len(mt.TopColours) {
			break
		}
		for y := 0; y < 24; y++ {
			for x := 0; x < 15; x++ {
				sw.Set(i*16+x, y, e.c)
			}
		}
	}
	save(sw, filepath.Join(*out, *name+"_palette.png"))
	data, _ := json.MarshalIndent(mt, "", " ")
	os.WriteFile(filepath.Join(*out, *name+".json"), data, 0o644)
	fmt.Printf("%s: canvas %dx%d, visible %dx%d at (%d,%d), foot (%d,%d), %d colours, %d regions, darkest %s\n",
		*name, W, H, mt.BBox[2], mt.BBox[3], mt.BBox[0], mt.BBox[1], mt.FootAnchor[0], mt.FootAnchor[1], mt.UniqueColours, mt.Regions, mt.DarkestOutline)
}

func diff(args []string) {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	a := fs.String("a", "", "frame A")
	b := fs.String("b", "", "frame B")
	out := fs.String("out", "study", "output folder")
	name := fs.String("name", "diff", "name")
	zoom := fs.Int("zoom", 12, "enlargement")
	fs.Parse(args)
	A, B := load(*a), load(*b)
	W, H := max(A.Bounds().Dx(), B.Bounds().Dx()), max(A.Bounds().Dy(), B.Bounds().Dy())
	z := *zoom
	img := image.NewNRGBA(image.Rect(0, 0, W*z, H*z))
	changed := 0
	rowsChanged := map[int]bool{}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			ca, cb := A.NRGBAAt(x, y), B.NRGBAAt(x, y)
			if ca.A < 128 {
				ca = color.NRGBA{}
			}
			if cb.A < 128 {
				cb = color.NRGBA{}
			}
			c := color.NRGBA{240, 240, 240, 255}
			if cb.A > 0 {
				c = color.NRGBA{uint8(150 + int(cb.R)/3), uint8(150 + int(cb.G)/3), uint8(150 + int(cb.B)/3), 255}
			}
			if ca != cb {
				changed++
				rowsChanged[y] = true
				c = color.NRGBA{230, 40, 40, 255}
				if cb.A == 0 {
					c = color.NRGBA{40, 90, 230, 255} // pixel removed
				}
			}
			for dy := 0; dy < z; dy++ {
				for dx := 0; dx < z; dx++ {
					img.Set(x*z+dx, y*z+dy, c)
				}
			}
		}
	}
	save(img, filepath.Join(*out, *name+"_diff.png"))
	var rows []int
	for r := range rowsChanged {
		rows = append(rows, r)
	}
	sort.Ints(rows)
	fmt.Printf("%s: %d pixels differ; rows %v\n", *name, changed, rows)
}

func side(args []string) {
	fs := flag.NewFlagSet("side", flag.ExitOnError)
	out := fs.String("out", "side.png", "output")
	zoom := fs.Int("zoom", 8, "enlargement")
	fs.Parse(args)
	var imgs []*image.NRGBA
	W, H := 0, 0
	for _, p := range fs.Args() {
		im := load(p)
		imgs = append(imgs, im)
		W += im.Bounds().Dx()*(*zoom) + 8
		H = max(H, im.Bounds().Dy()*(*zoom))
	}
	o := image.NewNRGBA(image.Rect(0, 0, W, H))
	for i := range o.Pix {
		o.Pix[i] = 255
	}
	x := 0
	for _, im := range imgs {
		z := *zoom
		for y := 0; y < im.Bounds().Dy()*z; y++ {
			for xx := 0; xx < im.Bounds().Dx()*z; xx++ {
				c := im.NRGBAAt(xx/z, y/z)
				if c.A < 128 {
					c = color.NRGBA{230, 230, 230, 255}
					if (xx/z+y/z)%2 == 0 {
						c = color.NRGBA{214, 214, 214, 255}
					}
				}
				c.A = 255
				o.Set(x+xx, H-im.Bounds().Dy()*z+y, c)
			}
		}
		x += im.Bounds().Dx()*z + 8
	}
	save(o, *out)
	_ = math.Abs
}

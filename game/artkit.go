package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/b-neless/7ds/assets"
	e "github.com/b-neless/7ds/engine"
)

// ExportArtKit writes everything an artist needs to replace EVERWOVEN's art:
// the current art as editable PNG sheets with their manifests, every prop,
// icon and portrait slot as its own PNG, the key palettes, and guides. Any of
// these files placed in an "art" folder beside the exe replaces the built-in
// art of the same slot the next time the game starts. See ART_SPEC.md.
func ExportArtKit(dir string) error {
	loadPxl()
	for _, d := range []string{"sheets", "props", "icons", "portraits", "palettes", "guides"} {
		if err := os.MkdirAll(filepath.Join(dir, d), 0o755); err != nil {
			return err
		}
	}
	// ---- sheets of the authored families, in key colours
	type cell struct {
		Name   string `json:"name"`
		X      int    `json:"x"`
		Y      int    `json:"y"`
		W      int    `json:"w"`
		H      int    `json:"h"`
		AX     *int   `json:"ax,omitempty"`
		AY     *int   `json:"ay,omitempty"`
		bottom bool
		centre bool
	}
	ip := func(v int) *int { return &v }
	writeSheet := func(name string, cells []cell) error {
		W, H := 0, 0
		for _, c := range cells {
			W, H = max(W, c.X+c.W), max(H, c.Y+c.H)
		}
		img := e.NewImage(W, H)
		for _, c := range cells {
			if k := keyImage(c.Name); k != nil {
				x, y := c.X, c.Y
				if c.bottom {
					y = c.Y + c.H - k.H
				}
				if c.centre {
					x = c.X + (c.W-k.W)/2
				}
				img.Draw(k, x, y)
			}
		}
		if err := e.SavePNG(img, filepath.Join(dir, "sheets", name+".png")); err != nil {
			return err
		}
		man := map[string]any{"image": name + ".png", "sprites": cells}
		data, _ := json.MarshalIndent(man, "", " ")
		return os.WriteFile(filepath.Join(dir, "sheets", name+".json"), data, 0o644)
	}
	dirs := []string{"down", "up", "left", "right"}
	var cells []cell
	for r, st := range []string{"short", "messy", "long", "bun", "bald"} {
		for c, d := range dirs {
			cells = append(cells, cell{Name: "head_" + st + "_" + d, X: c * 20, Y: r * 21, W: 18, H: 19, bottom: true, centre: true})
		}
	}
	if err := writeSheet("characters_heads", cells); err != nil {
		return err
	}
	cells = nil
	for r, st := range []string{"tunic", "apron", "dress"} {
		col := 0
		for _, d := range dirs {
			for f := 0; f < 3; f++ {
				cells = append(cells, cell{Name: "body_" + st + "_" + d + "_" + itoa(f), X: col * 20, Y: r * 16, W: 18, H: 14, bottom: true, centre: true})
				col++
			}
		}
	}
	if err := writeSheet("characters_bodies", cells); err != nil {
		return err
	}
	cells = nil
	for r, h := range []string{"cap", "hood", "straw", "chef", "helm", "scarf", "circlet", "feather", "bandana"} {
		for c, d := range dirs {
			cells = append(cells, cell{Name: "hat_" + h + "_" + d, X: c * 22, Y: r * 20, W: 20, H: 18})
		}
	}
	if err := writeSheet("characters_hats", cells); err != nil {
		return err
	}
	cells = nil
	for r, b := range []string{"stubble", "full", "moustache", "goatee", "long"} {
		for c, d := range []string{"down", "left", "right"} {
			cells = append(cells, cell{Name: "beard_" + b + "_" + d, X: c * 18, Y: r * 10, W: 16, H: 8})
		}
	}
	if err := writeSheet("characters_beards", cells); err != nil {
		return err
	}
	cells = nil
	for i, n := range []string{"tree_round_0", "tree_round_1", "tree_pine_0", "tree_pine_1", "tree_birch_0", "tree_birch_1"} {
		c := cell{Name: n, X: i * 34, Y: 0, W: 32, H: 42, bottom: true}
		if sp := pxl(n); sp != nil {
			base := sp.h - 1
			for y := sp.h - 1; y > 0; y-- {
				if sp.px[y*sp.w+sp.w/2] != '.' {
					base = y
					break
				}
			}
			c.AX, c.AY = ip(16), ip(42-sp.h+base)
		}
		cells = append(cells, c)
	}
	cells = append(cells, cell{Name: "bush_0", X: 0, Y: 44, W: 18, H: 15, AX: ip(9), AY: ip(14)})
	if err := writeSheet("foliage", cells); err != nil {
		return err
	}
	cells = nil
	for i, n := range []string{"tile_grass_0", "tile_grass_1", "tile_path", "tile_paving", "tile_wood", "tile_stone"} {
		cells = append(cells, cell{Name: n, X: i * 18, Y: 0, W: 16, H: 16})
	}
	if err := writeSheet("ground", cells); err != nil {
		return err
	}
	cells = nil
	x := 0
	for _, n := range []string{"wall_plaster", "wall_stone", "wall_planks", "wall_brick", "window", "shutter", "door", "roof_shingle", "roof_thatch", "roof_slate"} {
		if sp := pxl(n); sp != nil {
			cells = append(cells, cell{Name: n, X: x, Y: 0, W: sp.w, H: sp.h})
			x += sp.w + 2
		}
	}
	if err := writeSheet("building", cells); err != nil {
		return err
	}
	cells = nil
	for r, k := range []string{"dog", "cat", "fox", "hen"} {
		col := 0
		for _, d := range []struct {
			dir string
			n   int
		}{{"left", 4}, {"down", 3}, {"up", 3}} {
			for f := 0; f < d.n; f++ {
				cells = append(cells, cell{Name: "pet_" + k + "_" + d.dir + "_" + itoa(f), X: col * 26, Y: r * 18, W: 24, H: 16, bottom: true, centre: true})
				col++
			}
		}
	}
	if err := writeSheet("animals", cells); err != nil {
		return err
	}
	cells = nil
	// the farm animals are bigger: a sheet of their own
	for r, k := range []string{"goat", "sheep", "sheepshorn"} {
		col := 0
		for _, d := range []struct {
			dir string
			n   int
		}{{"left", 4}, {"down", 3}, {"up", 3}} {
			for f := 0; f < d.n; f++ {
				cells = append(cells, cell{Name: "pet_" + k + "_" + d.dir + "_" + itoa(f), X: col * 30, Y: r * 22, W: 28, H: 20, bottom: true, centre: true})
				col++
			}
		}
	}
	if err := writeSheet("livestock", cells); err != nil {
		return err
	}
	cells = nil
	for r, k := range []string{"rabbit", "deer", "boar"} {
		col := 0
		for _, d := range []struct {
			dir string
			n   int
		}{{"left", 4}, {"down", 3}, {"up", 3}} {
			for f := 0; f < d.n; f++ {
				name := "wild_" + k + "_" + d.dir + "_" + itoa(f)
				if pxl(name) != nil {
					cells = append(cells, cell{Name: name, X: col * 28, Y: r * 26, W: 26, H: 24, bottom: true, centre: true})
				}
				col++
			}
		}
	}
	if err := writeSheet("wildlife", cells); err != nil {
		return err
	}
	// ---- props, icons and portraits as single files (copy only what you change)
	single := func(sub, name string, img *Img, ax, ay int) error {
		if img == nil {
			return nil
		}
		if err := e.SavePNG(img, filepath.Join(dir, sub, name+".png")); err != nil {
			return err
		}
		if ax < 0 {
			return nil
		}
		man := map[string]any{"image": name + ".png", "sprites": []cell{{Name: name, X: 0, Y: 0, W: img.W, H: img.H, AX: ip(ax), AY: ip(ay)}}}
		data, _ := json.MarshalIndent(man, "", " ")
		return os.WriteFile(filepath.Join(dir, sub, name+".json"), data, 0o644)
	}
	w := GenerateWorld(1)
	w.SpawnRoster()
	done := map[string]bool{}
	var mapIDs []string
	for id := range w.Maps {
		mapIDs = append(mapIDs, id)
	}
	sort.Strings(mapIDs)
	for _, id := range mapIDs {
		for _, o := range w.Maps[id].Objects {
			if o.Art == nil || o.Kind == OTree || o.Kind == OBush || len(o.Art.Frames) == 0 {
				continue
			}
			slot := "prop_" + kindSlug(o.Kind)
			if o.Kind == OStall || o.Kind == ONotice || o.Kind == OWell {
				slot = "prop_" + artSlug(o.Name)
			}
			if slot == "prop_" || done[slot] {
				continue
			}
			done[slot] = true
			a := o.Art.seasonal()
			for i, f := range a.Frames {
				name := slot
				if len(a.Frames) > 1 {
					name = slot + "_" + itoa(i)
				}
				if err := single("props", name, f, a.OX, a.OY); err != nil {
					return err
				}
			}
		}
	}
	// the handcart is a movable thing now, but keeps its prop slot
	if !done["prop_cart"] {
		c := cartFrame(&Actor{Dir: DirLeft})
		if err := single("props", "prop_cart", c, c.W/2, c.H-1); err != nil {
			return err
		}
	}
	for id := ItemID(1); int(id) < len(Items); id++ {
		if it := Items[id]; it != nil && it.Icon != nil {
			if err := single("icons", "icon_"+artSlug(it.Name), it.Icon, -1, -1); err != nil {
				return err
			}
		}
	}
	for _, a := range w.Actors {
		if a.NPC != nil && a.Sheet != nil {
			if err := single("portraits", "portrait_"+artSlug(a.Name), actorPortrait(a, false, 0), -1, -1); err != nil {
				return err
			}
		}
	}
	// ---- palettes
	data, _ := assets.FS.ReadFile("palettes.json")
	os.WriteFile(filepath.Join(dir, "palettes", "palettes.json"), data, 0o644)
	var fams []string
	for f := range keyPalRGB {
		fams = append(fams, f)
	}
	sort.Strings(fams)
	swatch := e.NewImage(360, 16+len(fams)*22)
	swatch.Clear(e.Hex(0xf4f0e6))
	swatch.Text(6, 4, "EVERWOVEN key palettes: paint with these exact colours to recolour", e.Hex(0x302820), 1)
	for i, f := range fams {
		var b strings.Builder
		fmt.Fprintf(&b, "GIMP Palette\nName: EVERWOVEN %s keys\nColumns: 8\n#\n", f)
		var keys []string
		for k := range keyPalRGB[f] {
			keys = append(keys, string(k))
		}
		sort.Strings(keys)
		y := 18 + i*22
		swatch.Text(6, y+5, f, e.Hex(0x302820), 1)
		for j, k := range keys {
			c := keyPalRGB[f][k[0]]
			fmt.Fprintf(&b, "%3d %3d %3d\t%s\n", c>>16&255, c>>8&255, c&255, k)
			swatch.FillRect(70+j*11, y, 10, 10, c)
			swatch.Text(72+j*11, y+11, k, e.Hex(0x302820), 1)
		}
		os.WriteFile(filepath.Join(dir, "palettes", f+".gpl"), []byte(b.String()), 0o644)
	}
	e.SavePNG(swatch, filepath.Join(dir, "palettes", "key_palettes.png"))
	// ---- guides
	writeGuides(filepath.Join(dir, "guides"))
	// ---- the spec
	if spec, err := assets.FS.ReadFile("ART_SPEC.md"); err == nil {
		os.WriteFile(filepath.Join(dir, "ART_SPEC.md"), spec, 0o644)
	}
	return nil
}

// keyImage renders a sprite with its family's key colours (outlines as the
// plain key, not tinted), so the PNG round-trips exactly.
func keyImage(name string) *Img {
	sp := pxl(name)
	if sp == nil {
		return nil
	}
	pal := keyPalRGB[artFamily(name)]
	img := e.NewImage(sp.w, sp.h)
	for i, c := range sp.px {
		switch c {
		case '.':
		case '#':
			img.Pix[i] = sp.lit[i]
		default:
			if v, ok := pal[c]; ok {
				img.Pix[i] = v
			} else {
				img.Pix[i] = e.Hex(0xff00ff)
			}
		}
	}
	return img
}

// writeGuides draws enlarged reference diagrams of the frame layouts.
func writeGuides(dir string) {
	const z = 8
	ink, red, blue, green := e.Hex(0x303040), e.Hex(0xd03030), e.Hex(0x3060d0), e.Hex(0x20a040)
	// character frame
	g := e.NewImage(32*z+220, 32*z+20)
	g.Clear(e.Hex(0xf8f6f0))
	for i := 0; i <= 32; i++ {
		c := e.Hex(0xe0dcd4)
		if i%8 == 0 {
			c = e.Hex(0xb8b4ac)
		}
		g.FillRect(10+i*z, 10, 1, 32*z, c)
		g.FillRect(10, 10+i*z, 32*z, 1, c)
	}
	if fr := NewSheet(Look{Race: Human, Build: 1, Height: 1, Skin: 0xf4c99f, Hair: HairShort, HairC: 0xd0692e, Eye: 0x3a7bd5, Top: TopTunic, C1: 0x3c6eb8, C2: 0x8a5a36, Pants: 0x5a4a3a, Boots: 0x3a2a22}).Frame(AnIdle, DirDown, 0, HNone); fr != nil {
		g.DrawScaled(fr, 10, 10, z)
	}
	g.RectLine(10+7*z, 10+1*z, 18*z, 19*z, red)
	g.RectLine(10+7*z, 10+17*z, 18*z, 14*z, blue)
	g.FillRect(10, 10+31*z-z/2, 32*z, 2, green)
	g.FillRect(10+16*z-2, 10+31*z-z/2-6, 4, 12, green)
	tx := 32*z + 22
	g.Text(tx, 14, "Character frame 32x32", ink, 1)
	g.Text(tx, 30, "red: head cell 18x19; its lowest", red, 1)
	g.Text(tx, 42, "  painted row (chin) lands on 19", red, 1)
	g.Text(tx, 54, "  centred on column 16", red, 1)
	g.Text(tx, 70, "blue: body cell 18x14; soles", blue, 1)
	g.Text(tx, 78, "  (lowest row) land on row 30", blue, 1)
	g.Text(tx, 86, "green: feet on row 30,", green, 1)
	g.Text(tx, 98, "  anchor (16,31)", green, 1)
	g.Text(tx, 114, "Head drawn over body.", ink, 1)
	g.Text(tx, 130, "Facings: down, up, left, right", ink, 1)
	g.Text(tx, 142, "  (right blank = left mirrored)", ink, 1)
	g.Text(tx, 158, "Bodies: 0 stand, 1 step, 2 step", ink, 1)
	g.Text(tx, 170, "Walk plays 1,0,2,0 at 8 fps", ink, 1)
	e.SavePNG(g, filepath.Join(dir, "character_frame_guide.png"))
	// tile
	t := e.NewImage(16*z+20, 16*z+60)
	t.Clear(e.Hex(0xf8f6f0))
	if sp := keyImage("tile_grass_0"); sp != nil {
		t.DrawScaled(sp, 10, 10, z)
	}
	for i := 0; i <= 16; i++ {
		t.FillRect(10+i*z, 10, 1, 16*z, e.WithAlpha(0x000000, 40))
		t.FillRect(10, 10+i*z, 16*z, 1, e.WithAlpha(0x000000, 40))
	}
	t.Text(10, 16*z+18, "Ground tile 16x16, seamless.", ink, 1)
	t.Text(10, 16*z+30, "One tile = one map square.", ink, 1)
	e.SavePNG(t, filepath.Join(dir, "ground_tile_guide.png"))
	// tree
	tr := e.NewImage(32*z+220, 42*z+20)
	tr.Clear(e.Hex(0xf8f6f0))
	if sp := keyImage("tree_round_0"); sp != nil {
		tr.DrawScaled(sp, 10, 10+(42-sp.H)*z, z)
	}
	tr.RectLine(10, 10, 32*z, 42*z, red)
	tr.FillRect(10+16*z-2, 10+40*z, 4, z, green)
	tr.Text(32*z+22, 14, "Tree cell 32x42", ink, 1)
	tr.Text(32*z+22, 30, "Two map squares wide.", ink, 1)
	tr.Text(32*z+22, 46, "green: anchor = bottom of the", green, 1)
	tr.Text(32*z+22, 58, "  trunk in the centre column", green, 1)
	tr.Text(32*z+22, 74, "Leaves 1-4 recolour by season", ink, 1)
	e.SavePNG(tr, filepath.Join(dir, "tree_guide.png"))
}

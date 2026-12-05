package game

import (
	"bufio"
	"io/fs"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/b-neless/7ds/assets"
	e "github.com/b-neless/7ds/engine"
)

// Low-poly models. A Wavefront OBJ named model_<slot>.obj (with its texture
// model_<slot>.png) in the art folder, or compiled in from assets/art,
// replaces the sprite of any object whose prop slot is <slot> (by name
// first, then by kind, as for sprites): model_fountain.obj, model_crate.obj,
// model_fish_stall.obj... Units are map squares (1.0 = one tile = 32 world
// units); the origin is the object's anchor point on the ground; +X is east
// (screen right), +Y is up, +Z is south (toward the camera). Faces may be
// triangles or polygons (fanned); texture coordinates follow OBJ (0,0 is the
// bottom-left of the PNG). Shading comes from each face's facing against the
// game's fixed sun, so no normals or materials are needed.

var modelCache = map[string]*mesh3{}

func loadModel(slot string) *mesh3 {
	if ms, ok := modelCache[slot]; ok {
		return ms
	}
	var ms *mesh3
	name := "model_" + slot
	for _, src := range modelSources() {
		data, err := fs.ReadFile(src, name+".obj")
		if err != nil {
			continue
		}
		tex := spriteImage(name) // the PNG, loaded with the other art
		ms = parseOBJ(string(data), tex)
	}
	modelCache[slot] = ms
	return ms
}

func modelSources() []fs.FS {
	var out []fs.FS
	if sub, err := fs.Sub(assets.FS, "art"); err == nil {
		out = append(out, sub)
	}
	for _, d := range artDirs() {
		out = append(out, os.DirFS(d))
	}
	return out
}

func parseOBJ(src string, tex *Img) *mesh3 {
	var vs [][3]float64
	var vts [][2]float64
	ms := &mesh3{minX: math.Inf(1), maxX: math.Inf(-1), minZ: math.Inf(1), maxZ: math.Inf(-1)}
	tw, th := 1.0, 1.0
	if tex != nil {
		tw, th = float64(tex.W), float64(tex.H)
	}
	sun := [3]float64{-0.35, 0.82, 0.45}
	sl := math.Sqrt(sun[0]*sun[0] + sun[1]*sun[1] + sun[2]*sun[2])
	for i := range sun {
		sun[i] /= sl
	}
	sc := bufio.NewScanner(strings.NewReader(src))
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	num := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		switch f[0] {
		case "v":
			if len(f) >= 4 {
				vs = append(vs, [3]float64{num(f[1]) * TS, num(f[2]) * TS, num(f[3]) * TS})
			}
		case "vt":
			if len(f) >= 3 {
				vts = append(vts, [2]float64{num(f[1]), num(f[2])})
			}
		case "f":
			type ref struct{ v, t int }
			var refs []ref
			for _, p := range f[1:] {
				parts := strings.Split(p, "/")
				vi, _ := strconv.Atoi(parts[0])
				ti := 0
				if len(parts) > 1 && parts[1] != "" {
					ti, _ = strconv.Atoi(parts[1])
				}
				if vi < 0 {
					vi = len(vs) + vi + 1
				}
				if ti < 0 {
					ti = len(vts) + ti + 1
				}
				refs = append(refs, ref{vi - 1, ti - 1})
			}
			for k := 1; k+1 < len(refs); k++ {
				tri := [3]ref{refs[0], refs[k], refs[k+1]}
				ok := true
				for _, r := range tri {
					if r.v < 0 || r.v >= len(vs) {
						ok = false
					}
				}
				if !ok {
					continue
				}
				a, b, c := vs[tri[0].v], vs[tri[1].v], vs[tri[2].v]
				u := [3]float64{b[0] - a[0], b[1] - a[1], b[2] - a[2]}
				v := [3]float64{c[0] - a[0], c[1] - a[1], c[2] - a[2]}
				n := [3]float64{u[1]*v[2] - u[2]*v[1], u[2]*v[0] - u[0]*v[2], u[0]*v[1] - u[1]*v[0]}
				nl := math.Sqrt(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])
				sh := float32(0.8)
				if nl > 0 {
					d := math.Abs(n[0]*sun[0]+n[1]*sun[1]+n[2]*sun[2]) / nl
					sh = float32(0.58 + 0.42*d)
				}
				var vv [3]e.Vert
				for i, r := range tri {
					p := vs[r.v]
					tu, tv := 0.5, 0.5
					if r.t >= 0 && r.t < len(vts) {
						tu, tv = vts[r.t][0], vts[r.t][1]
					}
					vv[i] = vtx(p[0], p[1], p[2], tu*tw, (1-tv)*th, sh)
					ms.minX, ms.maxX = math.Min(ms.minX, p[0]), math.Max(ms.maxX, p[0])
					ms.minZ, ms.maxZ = math.Min(ms.minZ, p[2]), math.Max(ms.maxZ, p[2])
				}
				ms.tri(vv[0], vv[1], vv[2], tex, e.ModeOpaque)
			}
		}
	}
	if len(ms.tris) == 0 {
		return nil
	}
	return ms
}

// objModel: the supplied model for an object, by name then kind.
func objModel(o *Object) *mesh3 {
	if o.Name != "" {
		if ms := loadModel(artSlug(o.Name)); ms != nil {
			return ms
		}
	}
	if o.Kind == OFence && o.Var != fenceWorld {
		return nil // hurdles and palisades someone put up: their own look
	}
	if k := kindSlug(o.Kind); k != "" {
		return loadModel(k)
	}
	return nil
}

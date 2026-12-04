// Command mkrsrc writes cmd/everwoven/rsrc_windows_amd64.syso: a COFF object
// holding the application icon (RT_ICON + RT_GROUP_ICON), painted by the
// game's own icon painter. The Go linker embeds it into the .exe so that
// Explorer shows the icon. Run: go run ./tools/mkrsrc
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"

	e "github.com/b-neless/7ds/engine"
	"github.com/b-neless/7ds/game"
)

type le = binary.ByteOrder

func scaled(size int) *e.Image {
	src := game.PaintAppIcon(32)
	out := e.NewImage(size, size)
	e.ScaleInto(out, src, 0, 0, 32, 32)
	return out
}

func dib(img *e.Image) []byte {
	w, h := img.W, img.H
	var b bytes.Buffer
	mask := ((w + 31) / 32) * 4 * h
	hdr := []any{uint32(40), int32(w), int32(h * 2), uint16(1), uint16(32), uint32(0), uint32(w*h*4 + mask), int32(0), int32(0), uint32(0), uint32(0)}
	for _, v := range hdr {
		binary.Write(&b, binary.LittleEndian, v)
	}
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			binary.Write(&b, binary.LittleEndian, img.Pix[y*w+x])
		}
	}
	b.Write(make([]byte, mask))
	return b.Bytes()
}

func pngData(img *e.Image) []byte {
	m := image.NewNRGBA(image.Rect(0, 0, img.W, img.H))
	for y := 0; y < img.H; y++ {
		for x := 0; x < img.W; x++ {
			c := img.Pix[y*img.W+x]
			m.SetNRGBA(x, y, color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), uint8(c >> 24)})
		}
	}
	var b bytes.Buffer
	png.Encode(&b, m)
	return b.Bytes()
}

func main() {
	sizes := []int{16, 32, 64, 256}
	var icons [][]byte
	for _, s := range sizes {
		img := scaled(s)
		if s == 256 {
			icons = append(icons, pngData(img))
		} else {
			icons = append(icons, dib(img))
		}
	}
	// group icon directory
	var grp bytes.Buffer
	binary.Write(&grp, binary.LittleEndian, []uint16{0, 1, uint16(len(icons))})
	for i, s := range sizes {
		d := byte(s)
		if s == 256 {
			d = 0
		}
		grp.Write([]byte{d, d, 0, 0})
		binary.Write(&grp, binary.LittleEndian, uint16(1))
		binary.Write(&grp, binary.LittleEndian, uint16(32))
		binary.Write(&grp, binary.LittleEndian, uint32(len(icons[i])))
		binary.Write(&grp, binary.LittleEndian, uint16(i+1))
	}

	// Resource section layout:
	// root dir (2 types) | RT_ICON name dir (n) | RT_GROUP name dir (1) | lang dirs (n+1) | data entries (n+1) | data
	n := len(icons)
	dirSize := func(entries int) int { return 16 + 8*entries }
	offRoot := 0
	offIconNames := offRoot + dirSize(2)
	offGroupNames := offIconNames + dirSize(n)
	offLang := offGroupNames + dirSize(1)
	offData := offLang + (n+1)*dirSize(1)
	offBlobs := offData + (n+1)*16
	var sec bytes.Buffer
	dir := func(count int) { binary.Write(&sec, binary.LittleEndian, []uint32{0, 0}); binary.Write(&sec, binary.LittleEndian, []uint16{0, 0, 0, uint16(count)}) }
	ent := func(id, off uint32) { binary.Write(&sec, binary.LittleEndian, []uint32{id, off}) }
	const sub = 0x80000000
	dir(2)
	ent(3, sub|uint32(offIconNames))
	ent(14, sub|uint32(offGroupNames))
	dir(n)
	for i := 0; i < n; i++ {
		ent(uint32(i+1), sub|uint32(offLang+i*dirSize(1)))
	}
	dir(1)
	ent(1, sub|uint32(offLang+n*dirSize(1)))
	for i := 0; i <= n; i++ {
		dir(1)
		ent(0x0409, uint32(offData+i*16))
	}
	blobs := append(append([][]byte{}, icons...), grp.Bytes())
	var relocs []uint32
	pos := offBlobs
	for _, bl := range blobs {
		relocs = append(relocs, uint32(sec.Len()))
		binary.Write(&sec, binary.LittleEndian, []uint32{uint32(pos), uint32(len(bl)), 0, 0})
		pos += (len(bl) + 7) &^ 7
	}
	for _, bl := range blobs {
		sec.Write(bl)
		for sec.Len()%8 != 0 {
			sec.WriteByte(0)
		}
	}
	data := sec.Bytes()

	// COFF object
	var out bytes.Buffer
	ptrRaw := 20 + 40
	ptrRel := ptrRaw + len(data)
	ptrSym := ptrRel + 10*len(relocs)
	binary.Write(&out, binary.LittleEndian, uint16(0x8664))
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint32(0))
	binary.Write(&out, binary.LittleEndian, uint32(ptrSym))
	binary.Write(&out, binary.LittleEndian, uint32(1))
	binary.Write(&out, binary.LittleEndian, uint16(0))
	binary.Write(&out, binary.LittleEndian, uint16(0))
	out.Write([]byte(".rsrc\x00\x00\x00"))
	binary.Write(&out, binary.LittleEndian, []uint32{0, 0, uint32(len(data)), uint32(ptrRaw), uint32(ptrRel), 0})
	binary.Write(&out, binary.LittleEndian, []uint16{uint16(len(relocs)), 0})
	binary.Write(&out, binary.LittleEndian, uint32(0x40000040))
	out.Write(data)
	for _, r := range relocs {
		binary.Write(&out, binary.LittleEndian, r)
		binary.Write(&out, binary.LittleEndian, uint32(0))
		binary.Write(&out, binary.LittleEndian, uint16(3)) // IMAGE_REL_AMD64_ADDR32NB
	}
	out.Write([]byte(".rsrc\x00\x00\x00"))
	binary.Write(&out, binary.LittleEndian, uint32(0))
	binary.Write(&out, binary.LittleEndian, int16(1))
	binary.Write(&out, binary.LittleEndian, uint16(0))
	out.Write([]byte{3, 0})
	binary.Write(&out, binary.LittleEndian, uint32(4))
	if err := os.WriteFile("cmd/everwoven/rsrc_windows_amd64.syso", out.Bytes(), 0o644); err != nil {
		panic(err)
	}
	os.WriteFile("build/icon256.png", pngData(scaled(256)), 0o644)
}

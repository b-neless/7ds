// Command mkrsrc writes cmd/everwoven/rsrc_windows_amd64.syso: a COFF object
// holding the application icon (RT_ICON + RT_GROUP_ICON), painted by the
// game's own icon painter, the version information (RT_VERSION: the
// program's name, maker, description and version, as Explorer's
// Properties shows them) and an application manifest (RT_MANIFEST: runs
// as the user, asInvoker, on Windows 10 and later). The Go linker embeds
// it into the .exe. Run: go run ./tools/mkrsrc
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

	// the version information and the application manifest: what Windows
	// (and a virus scanner) reads to know what program this is and who it's
	// from, and that it runs as the user, asking for nothing more
	res := []resource{}
	for i, ic := range icons {
		res = append(res, resource{typ: 3, id: uint32(i + 1), data: ic})
	}
	res = append(res,
		resource{typ: 14, id: 1, data: grp.Bytes()},
		resource{typ: 16, id: 1, data: versionInfo()},
		resource{typ: 24, id: 1, data: []byte(manifest)},
	)
	data, relocs := resourceSection(res)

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

type resource struct {
	typ, id uint32
	data    []byte
}

// resourceSection lays out the .rsrc section: the root directory of types
// (ascending), a directory of names under each, a language directory under
// each name, the data entries, then the data. Returns the section and the
// offsets of the data entries' RVAs (to be relocated).
func resourceSection(res []resource) ([]byte, []uint32) {
	var types []uint32
	byType := map[uint32][]resource{}
	for _, r := range res {
		if len(byType[r.typ]) == 0 {
			types = append(types, r.typ)
		}
		byType[r.typ] = append(byType[r.typ], r)
	}
	dirSize := func(entries int) int { return 16 + 8*entries }
	offNames := map[uint32]int{}
	off := dirSize(len(types))
	for _, t := range types {
		offNames[t] = off
		off += dirSize(len(byType[t]))
	}
	offLang := off
	off += len(res) * dirSize(1)
	offData := off
	off += len(res) * 16
	offBlobs := off

	var sec bytes.Buffer
	dir := func(count int) {
		binary.Write(&sec, binary.LittleEndian, []uint32{0, 0})
		binary.Write(&sec, binary.LittleEndian, []uint16{0, 0, 0, uint16(count)})
	}
	ent := func(id, off uint32) { binary.Write(&sec, binary.LittleEndian, []uint32{id, off}) }
	const sub = 0x80000000
	dir(len(types))
	for _, t := range types {
		ent(t, sub|uint32(offNames[t]))
	}
	k := 0
	var order []resource
	for _, t := range types {
		dir(len(byType[t]))
		for _, r := range byType[t] {
			ent(r.id, sub|uint32(offLang+k*dirSize(1)))
			order = append(order, r)
			k++
		}
	}
	for i := range order {
		dir(1)
		ent(0x0409, uint32(offData+i*16))
	}
	var relocs []uint32
	pos := offBlobs
	for _, r := range order {
		relocs = append(relocs, uint32(sec.Len()))
		binary.Write(&sec, binary.LittleEndian, []uint32{uint32(pos), uint32(len(r.data)), 0, 0})
		pos += (len(r.data) + 7) &^ 7
	}
	for _, r := range order {
		sec.Write(r.data)
		for sec.Len()%8 != 0 {
			sec.WriteByte(0)
		}
	}
	return sec.Bytes(), relocs
}

// utf16z: a string as UTF-16LE with its terminating zero.
func utf16z(s string) []byte {
	var b bytes.Buffer
	for _, r := range s {
		binary.Write(&b, binary.LittleEndian, uint16(r))
	}
	b.Write([]byte{0, 0})
	return b.Bytes()
}

// block: one VERSIONINFO block (its key, a value, and the blocks under it),
// each part aligned to four bytes as Windows reads them.
func block(key string, value []byte, text bool, children ...[]byte) []byte {
	var b bytes.Buffer
	b.Write([]byte{0, 0, 0, 0, 0, 0}) // wLength, wValueLength, wType: filled in below
	b.Write(utf16z(key))
	for b.Len()%4 != 0 {
		b.WriteByte(0)
	}
	b.Write(value)
	for _, c := range children {
		for b.Len()%4 != 0 {
			b.WriteByte(0)
		}
		b.Write(c)
	}
	out := b.Bytes()
	vlen, typ := len(value), uint16(0)
	if text {
		vlen, typ = len(value)/2, 1
	}
	binary.LittleEndian.PutUint16(out[0:], uint16(len(out)))
	binary.LittleEndian.PutUint16(out[2:], uint16(vlen))
	binary.LittleEndian.PutUint16(out[4:], typ)
	return out
}

// versionInfo: the program's VS_VERSIONINFO.
func versionInfo() []byte {
	const major, minor = 1, 0
	var fixed bytes.Buffer
	binary.Write(&fixed, binary.LittleEndian, []uint32{
		0xFEEF04BD, 0x00010000, // signature, structure version
		major<<16 | minor, 0, // file version
		major<<16 | minor, 0, // product version
		0x3F, 0, // flags mask, flags
		0x00040004, // VOS_NT_WINDOWS32
		1, 0,       // VFT_APP
		0, 0, // date
	})
	str := func(k, v string) []byte { return block(k, utf16z(v), true) }
	strings := block("040904B0", nil, false,
		str("CompanyName", "b-neless"),
		str("FileDescription", "Everwoven, a medieval life game"),
		str("FileVersion", "1.0.0.0"),
		str("InternalName", "Everwoven"),
		str("LegalCopyright", "Copyright (c) b-neless"),
		str("OriginalFilename", "Everwoven.exe"),
		str("ProductName", "Everwoven"),
		str("ProductVersion", "1.0.0.0"),
	)
	var tr bytes.Buffer
	binary.Write(&tr, binary.LittleEndian, []uint16{0x0409, 0x04B0})
	return block("VS_VERSION_INFO", fixed.Bytes(), false,
		block("StringFileInfo", nil, true, strings),
		block("VarFileInfo", nil, true, block("Translation", tr.Bytes(), false)),
	)
}

// manifest: runs as the user who started it (asks for nothing more), made
// for Windows 10 and later.
const manifest = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <assemblyIdentity version="1.0.0.0" processorArchitecture="amd64" name="Everwoven" type="win32"/>
  <description>Everwoven, a medieval life game</description>
  <trustInfo xmlns="urn:schemas-microsoft-com:asm.v3">
    <security>
      <requestedPrivileges>
        <requestedExecutionLevel level="asInvoker" uiAccess="false"/>
      </requestedPrivileges>
    </security>
  </trustInfo>
  <compatibility xmlns="urn:schemas-microsoft-com:compatibility.v1">
    <application>
      <supportedOS Id="{8e0f7a12-bfb3-4fe8-b9a5-48fd50a15a9a}"/>
    </application>
  </compatibility>
</assembly>
`

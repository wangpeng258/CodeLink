// Command resources builds an icon and architecture-specific COFF objects
// using the Go standard library. Run from the repository root before go build.
package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"os"
)

var order = binary.LittleEndian

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func put(b *bytes.Buffer, v any) { must(binary.Write(b, order, v)) }

// Render each ICO resolution directly from the supplied PNG. Accumulate
// premultiplied samples, keeping the rounded transparent edges antialiased.
func icon(src image.Image, size int) []byte {
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	bounds := src.Bounds()
	for y := range size {
		for x := range size {
			var r, g, b, a, count uint64
			for sy := y * bounds.Dy() / size; sy < (y+1)*bounds.Dy()/size; sy++ {
				for sx := x * bounds.Dx() / size; sx < (x+1)*bounds.Dx()/size; sx++ {
					cr, cg, cb, ca := src.At(bounds.Min.X+sx, bounds.Min.Y+sy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					b += uint64(cb)
					a += uint64(ca)
					count++
				}
			}
			if a == 0 {
				continue
			}
			channel := func(v uint64) uint8 { return uint8((v*255 + a/2) / a) }
			dst.SetNRGBA(x, y, color.NRGBA{R: channel(r), G: channel(g), B: channel(b), A: uint8((a/count + 128) / 257)})
		}
	}
	var buf bytes.Buffer
	must(png.Encode(&buf, dst))
	return buf.Bytes()
}

type resource struct {
	kind uint32
	data [][]byte
}

func main() {
	manifest, err := os.ReadFile("resources/manifest.xml")
	must(err)
	logo, err := os.ReadFile("resources/logo.png")
	must(err)
	src, err := png.Decode(bytes.NewReader(logo))
	must(err)
	if src.Bounds().Dx() != src.Bounds().Dy() || src.Bounds().Dx() < 256 {
		panic("expected a square PNG of at least 256 px")
	}
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	var pictures [][]byte
	var ico, group bytes.Buffer
	for _, b := range []*bytes.Buffer{&ico, &group} {
		put(b, []uint16{0, 1, uint16(len(sizes))})
	}
	offset := 6 + 16*len(sizes)
	for i, size := range sizes {
		data := icon(src, size)
		pictures = append(pictures, data)
		for _, b := range []*bytes.Buffer{&ico, &group} {
			put(b, []byte{byte(size), byte(size), 0, 0})
			put(b, []uint16{1, 32})
			put(b, uint32(len(data)))
		}
		put(&group, uint16(i+1))
		put(&ico, uint32(offset))
		offset += len(data)
	}
	for _, p := range pictures {
		ico.Write(p)
	}
	must(os.WriteFile("resources/icon.ico", ico.Bytes(), 0644))
	entries := []resource{{3, pictures}, {14, [][]byte{group.Bytes()}}, {24, [][]byte{manifest}}}
	for arch, machine := range map[string]uint16{"amd64": pe.IMAGE_FILE_MACHINE_AMD64, "arm64": pe.IMAGE_FILE_MACHINE_ARM64} {
		data := coff(entries, machine)
		must(os.WriteFile("cmd/codelink/resources_windows_"+arch+".syso", data, 0644))
	}
}

// A resource directory has three levels: type, numeric ID, and language.
// Each leaf address has a single ADDR32NB relocation against .rsrc.
func coff(entries []resource, machine uint16) []byte {
	var data []byte
	reserve := func(size int) uint32 {
		off := uint32(len(data))
		data = append(data, make([]byte, (size+3)&^3)...)
		return off
	}
	directory := func(count int) uint32 {
		off := reserve(16 + 8*count)
		order.PutUint16(data[off+14:], uint16(count))
		return off + 16
	}
	entry := func(off, key, value uint32) {
		order.PutUint32(data[off:], key)
		order.PutUint32(data[off+4:], value)
	}
	var relocs []pe.Reloc
	typ := uint16(3)
	if machine == pe.IMAGE_FILE_MACHINE_ARM64 {
		typ = 2
	}
	const subdir = 0x80000000
	root := directory(len(entries))
	for i, item := range entries {
		ids := directory(len(item.data))
		entry(root+uint32(8*i), item.kind, subdir|(ids-16))
		for j, raw := range item.data {
			lang := directory(1)
			entry(ids+uint32(8*j), uint32(j+1), subdir|(lang-16))
			leaf := reserve(16)
			entry(lang, 0, leaf)
			blob := reserve(len(raw))
			copy(data[blob:], raw)
			entry(leaf, blob, uint32(len(raw)))
			relocs = append(relocs, pe.Reloc{VirtualAddress: leaf, Type: typ})
		}
	}
	size := uint32(len(data))
	var name [8]byte
	copy(name[:], ".rsrc")
	var b bytes.Buffer
	put(&b, pe.FileHeader{Machine: machine, NumberOfSections: 1, PointerToSymbolTable: 60 + size + uint32(10*len(relocs)), NumberOfSymbols: 1})
	put(&b, pe.SectionHeader32{Name: name, SizeOfRawData: size, PointerToRawData: 60, PointerToRelocations: 60 + size, NumberOfRelocations: uint16(len(relocs)), Characteristics: 0x40000040})
	b.Write(data)
	put(&b, relocs)
	put(&b, pe.COFFSymbol{Name: name, SectionNumber: 1, StorageClass: 3})
	put(&b, uint32(4))
	return b.Bytes()
}

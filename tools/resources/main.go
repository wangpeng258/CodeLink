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
	"math"
	"os"
)

var order = binary.LittleEndian

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func put(b *bytes.Buffer, v any) { must(binary.Write(b, order, v)) }

// Draw two linked loops in a rounded tile at each target resolution.
func icon(size int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var red, green, blue, alpha int
			for sy := range 4 {
				for sx := range 4 {
					u := (float64(x)+(float64(sx)+.5)/4)*64/float64(size) - 32
					v := (float64(y)+(float64(sy)+.5)/4)*64/float64(size) - 32
					if math.Hypot(max(math.Abs(u)-17, 0), max(math.Abs(v)-17, 0)) > 14 {
						continue
					}
					r, g, b := 0, 112, 104
					a, t := (u-v)/math.Sqrt2, (u+v)/math.Sqrt2
					d := math.Hypot(max(math.Abs(math.Abs(a)-12)-5, 0), t)
					if (math.Abs(d-9) < 2.8 && (math.Abs(a) > 6 || math.Abs(t) > 5)) || math.Hypot(max(math.Abs(a)-8, 0), t) < 2.7 {
						r, g, b = 236, 255, 250
					}
					red += r
					green += g
					blue += b
					alpha++
				}
			}
			if alpha != 0 {
				img.SetNRGBA(x, y, color.NRGBA{uint8(red / alpha), uint8(green / alpha), uint8(blue / alpha), uint8(alpha * 255 / 16)})
			}
		}
	}
	var b bytes.Buffer
	must(png.Encode(&b, img))
	return b.Bytes()
}

type resource struct {
	kind uint32
	data [][]byte
}

func main() {
	manifest, err := os.ReadFile("resources/manifest.xml")
	must(err)
	sizes := []int{16, 24, 32, 48, 64, 128, 256}
	var pictures [][]byte
	var ico, group bytes.Buffer
	for _, b := range []*bytes.Buffer{&ico, &group} {
		put(b, []uint16{0, 1, uint16(len(sizes))})
	}
	offset := 6 + 16*len(sizes)
	for i, size := range sizes {
		data := icon(size)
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

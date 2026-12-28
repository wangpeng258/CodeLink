package ui

import "unsafe"

type switchStyle struct {
	width, height            int
	background, track, thumb uintptr
	on                       bool
}

// Sample both curves in device pixels. Pixel centres use twice the sampling
// scale so odd diameters and fractional Windows scaling stay symmetric.
func (s switchStyle) raster() []uint32 {
	const samples = 8
	const count = samples * samples
	pixels := make([]uint32, s.width*s.height)
	r := s.height * samples
	left, right := r, 2*s.width*samples-r
	center := left
	if s.on {
		center = right
	}
	thumb := (7*r + 5) / 10
	for y := range s.height {
		for x := range s.width {
			var t, k int
			for j := range samples {
				dy := 2*(y*samples+j) + 1 - r
				for i := range samples {
					u := 2*(x*samples+i) + 1
					dx := u - center
					edge := u - min(right, max(left, u))
					if dx*dx+dy*dy <= thumb*thumb {
						k++
					} else if edge*edge+dy*dy <= r*r {
						t++
					}
				}
			}
			// BI_RGB stores the low byte first (B, G, R, unused).
			var pixel uint32
			for shift := 0; shift <= 16; shift += 8 {
				channel := func(c uintptr) int { return int(c >> shift & 255) }
				sum := (count-t-k)*channel(s.background) + t*channel(s.track) + k*channel(s.thumb)
				pixel |= uint32((sum+count/2)/count) << shift
			}
			pixels[y*s.width+x] = pixel
		}
	}
	return pixels
}

func (a *window) drawSwitch(dc uintptr, area rect, bg uintptr, on bool) {
	s := switchStyle{a.px(36), a.px(20), bg, a.p.inactive, 0xffffff, on}
	if on {
		s.track = a.p.accent
		if a.dark {
			s.thumb = a.p.onAccent
		}
	}
	pixels := a.switches[s]
	if pixels == nil {
		pixels = s.raster()
		a.switches[s] = pixels
	}
	x, y := int(area.L)+a.px(4), (int(area.T+area.B)-s.height)/2
	// Top-down 32-bit BITMAPINFOHEADER. No stretch or colour-key fringes.
	header := [10]uint32{40, uint32(s.width), uint32(-s.height), 0x00200001}
	setDIBitsToDevice.Call(dc, n(x), n(y), n(s.width), n(s.height), 0, 0, 0, n(s.height),
		uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&header)), 0)
}

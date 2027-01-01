package main

import (
	"encoding/binary"
	"image"
	"image/color"
)

// All shapes are drawn in a 32-unit square, then supersampled for crisp
// edges even at 16px. Distinct silhouettes complement the status colors.
func auditGlyph(state string, n int) *image.NRGBA {
	ink := color.NRGBA{0x12, 0x29, 0x3d, 255}
	white := color.NRGBA{255, 255, 255, 255}
	red := color.NRGBA{0xf0, 0x21, 0x34, 255}
	amber := color.NRGBA{0xff, 0xb7, 0x29, 255}
	green := color.NRGBA{0x05, 0x76, 0x5c, 255}
	orange := color.NRGBA{0xff, 0x8e, 0x45, 255}
	pixel := func(x, y float64) color.NRGBA {
		dx, dy := x-16, y-16
		r2 := dx*dx + dy*dy
		if r2 > 15.75*15.75 {
			return color.NRGBA{}
		}
		if r2 > 14.5*14.5 {
			return ink
		}
		if r2 > 12.6*12.6 {
			return white
		}
		switch state {
		case "recording":
			return red
		case "paused":
			if y >= 8 && y < 24 && ((x >= 8 && x < 14) || (x >= 18 && x < 24)) {
				return amber
			}
			return ink
		case "finished":
			if (x >= 6.5 && x <= 14 && y-x >= 5.5 && y-x <= 11.0) ||
				(x >= 14 && x <= 25.5 && x+y >= 33.5 && x+y <= 39) {
				return white
			}
			return green
		default:
			// Bar chart for setup.
			if (x >= 8 && x < 12 && y >= 16 && y < 22) ||
				(x >= 14 && x < 18 && y >= 8 && y < 22) ||
				(x >= 20 && x < 24 && y >= 12 && y < 22) {
				return orange
			}
			return ink
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	const ss = 4
	scale := 32.0 / float64(n*ss)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var r, g, b, count int
			for i := 0; i < ss; i++ {
				for j := 0; j < ss; j++ {
					c := pixel((float64(x*ss+i)+0.5)*scale, (float64(y*ss+j)+0.5)*scale)
					if c.A == 0 {
						continue
					}
					r += int(c.R)
					g += int(c.G)
					b += int(c.B)
					count++
				}
			}
			if count != 0 {
				img.SetNRGBA(x, y, color.NRGBA{uint8(r / count), uint8(g / count), uint8(b / count), uint8((255*count + ss*ss/2) / (ss * ss))})
			}
		}
	}
	return img
}

// A single RT_ICON image. Both the bottom-up BGRA color plane and the
// one-bit transparency mask use DWORD-aligned rows.
func auditIconDIB(state string, n int) []byte {
	img := auditGlyph(state, n)
	stride := ((n + 31) / 32) * 4
	maskOffset := 40 + n*n*4
	data := make([]byte, maskOffset+n*stride)
	le := binary.LittleEndian
	le.PutUint32(data[0:], 40)
	le.PutUint32(data[4:], uint32(n))
	le.PutUint32(data[8:], uint32(2*n))
	le.PutUint16(data[12:], 1)
	le.PutUint16(data[14:], 32)
	le.PutUint32(data[20:], uint32(n*n*4))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			c := img.NRGBAAt(x, n-y-1)
			off := 40 + 4*(y*n+x)
			data[off], data[off+1], data[off+2], data[off+3] = c.B, c.G, c.R, c.A
			if c.A == 0 {
				data[maskOffset+y*stride+x/8] |= 0x80 >> uint(x%8)
			}
		}
	}
	return data
}

package main

import (
	"encoding/binary"
	"testing"
)

func TestAuditIconPixels(t *testing.T) {
	for _, n := range []int{16, 20, 24, 32, 40, 48, 64} {
		live := auditGlyph("recording", n)
		paused := auditGlyph("paused", n)
		center := live.NRGBAAt(n/2, n/2)
		if center.R < 200 || center.G > 65 || center.A != 255 {
			t.Fatalf("%dpx live icon missing red dot", n)
		}
		if paused.NRGBAAt(n/2, n/2).R > 75 {
			t.Fatalf("%dpx pause bars not separated", n)
		}
		for _, x := range []int{n / 3, 2 * n / 3} {
			c := paused.NRGBAAt(x, n/2)
			if c.R < 245 || c.G < 140 || c.G > 210 || c.B > 70 {
				t.Fatalf("%dpx pause glyph not amber at %d", n, x)
			}
		}
		for _, state := range []string{"ready", "recording", "paused", "finished"} {
			img := auditGlyph(state, n)
			dib := auditIconDIB(state, n)
			stride := ((n + 31) / 32) * 4
			bp := 40 + 4*n*n
			if len(dib) != bp+n*stride || binary.LittleEndian.Uint32(dib[8:]) != uint32(n*2) ||
				binary.LittleEndian.Uint16(dib[14:]) != 32 || dib[bp]&128 == 0 {
				t.Fatalf("bad transparency or DIB size for %s at %dpx", state, n)
			}
			for y := 0; y < n; y++ {
				for x := 0; x < n; x++ {
					i := 40 + 4*(y*n+x)
					c := img.NRGBAAt(x, n-y-1)
					if dib[i] != c.B || dib[i+1] != c.G || dib[i+2] != c.R || dib[i+3] != c.A ||
						(dib[bp+y*stride+x/8]&(0x80>>uint(x%8)) != 0) != (c.A == 0) {
						t.Fatalf("DIB mismatch %s, %dpx at (%d,%d)", state, n, x, y)
					}
				}
			}
		}
	}
}

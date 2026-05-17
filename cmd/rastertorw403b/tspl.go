// tspl.go — TSPL Mode 1 (uncompressed bitmap) builder for the Munbyn RW403B.
//
// Bit polarity: 0 = black (printed dot), 1 = white (no dot).
// Within each byte the MSB is the leftmost pixel.
// Trailing pad bits at the right edge of a row are kept 1 (white).
//
// Protocol reference: reverse/RW403B_NOTES.md in the blender-tool repository.
//
// Author: Dirk Brammertz <mail@dirk-brammertz.de>

package main

import (
	"bytes"
	"fmt"
	"math"
)

const (
	printerDPI      = 203 // RW403B head resolution in dots per inch
	bitmapThreshold = 128 // grayscale cutoff: < 128 → black, >= 128 → white
)

type raster1Bit struct {
	bitmap     []byte
	widthBytes int
	height     int
}

// toRaster1Bit converts 8-bit grayscale rows into a packed 1-bit TSPL bitmap.
// Each row must be exactly width bytes (one byte per pixel, 0=black, 255=white).
func toRaster1Bit(rows [][]byte, width, height int) *raster1Bit {
	widthBytes := (width + 7) / 8
	bitmap := make([]byte, 0, widthBytes*height)

	for _, row := range rows {
		for xb := 0; xb < widthBytes; xb++ {
			packed := byte(0xFF) // default: all white (pad bits stay 1)
			for bit := 0; bit < 8; bit++ {
				x := xb*8 + bit
				if x >= width {
					break
				}
				var gray uint8
				if x < len(row) {
					gray = row[x]
				} else {
					gray = 0xFF
				}
				if gray < bitmapThreshold {
					packed &^= 1 << (7 - bit) // clear bit → black dot
				}
			}
			bitmap = append(bitmap, packed)
		}
	}

	return &raster1Bit{bitmap: bitmap, widthBytes: widthBytes, height: height}
}

// buildTSPL encodes a 1-bit raster into a complete TSPL print job.
// Label size is derived from the raster pixel dimensions at the hardware DPI.
func buildTSPL(r *raster1Bit, opts PrintOptions) []byte {
	sizeW := int(math.Round(float64(r.widthBytes*8) * 25.4 / float64(printerDPI)))
	sizeH := int(math.Round(float64(r.height) * 25.4 / float64(printerDPI)))

	var buf bytes.Buffer
	_, _ = fmt.Fprintf(&buf, "SIZE %d mm,%d mm\r\n", sizeW, sizeH)

	switch opts.MediaType {
	case 0: // Continuous — no gap
		_, _ = fmt.Fprintf(&buf, "GAP 0 mm,0 mm\r\n")
	case 2: // Black-line sensor
		_, _ = fmt.Fprintf(&buf, "BLINE %d mm,0 mm\r\n", opts.GapHeight)
	default: // Gap labels
		_, _ = fmt.Fprintf(&buf, "GAP %d mm,%d mm\r\n", opts.GapHeight, opts.GapOffset)
	}

	_, _ = fmt.Fprintf(&buf, "REFERENCE 0,0\r\n")
	_, _ = fmt.Fprintf(&buf, "OFFSET 0 mm\r\n")
	_, _ = fmt.Fprintf(&buf, "SETC AUTODOTTED OFF\r\n")
	_, _ = fmt.Fprintf(&buf, "SETC PAUSEKEY OFF\r\n")
	_, _ = fmt.Fprintf(&buf, "DENSITY %d\r\n", opts.Darkness)
	_, _ = fmt.Fprintf(&buf, "SPEED %d\r\n", opts.Speed)
	_, _ = fmt.Fprintf(&buf, "DIRECTION 0,0\r\n")
	_, _ = fmt.Fprintf(&buf, "CLS\r\n")
	_, _ = fmt.Fprintf(&buf, "BITMAP 0,0,%d,%d,1,", r.widthBytes, r.height)
	buf.Write(r.bitmap)
	buf.WriteString("\r\nPRINT 1,1\r\n")

	return buf.Bytes()
}

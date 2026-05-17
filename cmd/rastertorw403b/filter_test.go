package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"strings"
	"testing"
)

// ── parseOptions ──────────────────────────────────────────────────────────────

func TestParseOptionsDefaults(t *testing.T) {
	opts := parseOptions("")
	if opts.Darkness != 12 {
		t.Errorf("Darkness: got %d, want 12", opts.Darkness)
	}
	if opts.Speed != 4 {
		t.Errorf("Speed: got %d, want 4", opts.Speed)
	}
	if opts.MediaType != 1 {
		t.Errorf("MediaType: got %d, want 1", opts.MediaType)
	}
	if opts.GapHeight != 3 {
		t.Errorf("GapHeight: got %d, want 3", opts.GapHeight)
	}
	if opts.GapOffset != 0 {
		t.Errorf("GapOffset: got %d, want 0", opts.GapOffset)
	}
}

func TestParseOptionsValues(t *testing.T) {
	opts := parseOptions("Darkness=8 PrintSpeed=60 MediaType=2 GapHeight=5 GapOffset=2")
	if opts.Darkness != 8 {
		t.Errorf("Darkness: got %d, want 8", opts.Darkness)
	}
	if opts.Speed != 6 {
		t.Errorf("Speed (PrintSpeed=60): got %d, want 6", opts.Speed)
	}
	if opts.MediaType != 2 {
		t.Errorf("MediaType: got %d, want 2", opts.MediaType)
	}
	if opts.GapHeight != 5 {
		t.Errorf("GapHeight: got %d, want 5", opts.GapHeight)
	}
	if opts.GapOffset != 2 {
		t.Errorf("GapOffset: got %d, want 2", opts.GapOffset)
	}
}

func TestParseOptionsPrintSpeedEncoding(t *testing.T) {
	// PPD encodes speed as 10× the TSPL SPEED value.
	cases := []struct{ ppd, want int }{
		{10, 1}, {20, 2}, {40, 4}, {70, 7}, {80, 8},
	}
	for _, c := range cases {
		opts := parseOptions(fmt.Sprintf("PrintSpeed=%d", c.ppd))
		if opts.Speed != c.want {
			t.Errorf("PrintSpeed=%d: Speed=%d, want %d", c.ppd, opts.Speed, c.want)
		}
	}
}

func TestParseOptionsOutOfRange(t *testing.T) {
	// All values out of range — defaults must be preserved.
	opts := parseOptions("Darkness=0 Darkness=17 PrintSpeed=0 PrintSpeed=90 MediaType=3 GapHeight=11 GapOffset=11")
	if opts.Darkness != 12 {
		t.Errorf("Darkness: got %d, want 12", opts.Darkness)
	}
	if opts.Speed != 4 {
		t.Errorf("Speed: got %d, want 4", opts.Speed)
	}
	if opts.MediaType != 1 {
		t.Errorf("MediaType: got %d, want 1", opts.MediaType)
	}
	if opts.GapHeight != 3 {
		t.Errorf("GapHeight: got %d, want 3", opts.GapHeight)
	}
}

func TestParseOptionsMalformed(t *testing.T) {
	opts := parseOptions("Darkness= foo=bar =5 Darkness")
	if opts.Darkness != 12 {
		t.Errorf("malformed tokens must not change defaults; Darkness=%d", opts.Darkness)
	}
}

// ── toRaster1Bit ──────────────────────────────────────────────────────────────

func TestToRaster1BitAllBlack(t *testing.T) {
	row := make([]byte, 8) // all zeros → all black
	r := toRaster1Bit([][]byte{row}, 8, 1)
	if r.bitmap[0] != 0x00 {
		t.Errorf("all-black row: got %02x, want 00", r.bitmap[0])
	}
}

func TestToRaster1BitAllWhite(t *testing.T) {
	row := bytes.Repeat([]byte{0xFF}, 8)
	r := toRaster1Bit([][]byte{row}, 8, 1)
	if r.bitmap[0] != 0xFF {
		t.Errorf("all-white row: got %02x, want ff", r.bitmap[0])
	}
}

func TestToRaster1BitThreshold(t *testing.T) {
	// pixel 127 → black (< 128), pixel 128 → white (>= 128)
	// 2 active pixels packed MSB-first into one byte; bits 5–0 are padding (white=1)
	// expected: 0b01111111 = 0x7F
	row := []byte{127, 128}
	r := toRaster1Bit([][]byte{row}, 2, 1)
	if r.bitmap[0] != 0x7F {
		t.Errorf("threshold: got %02x, want 7f", r.bitmap[0])
	}
}

func TestToRaster1BitMSBFirst(t *testing.T) {
	// pixel 0 = black, pixel 1 = white → bit7=0, bit6=1, bits5-0=pad(1) → 0x7F
	row := []byte{0, 255}
	r := toRaster1Bit([][]byte{row}, 2, 1)
	if r.bitmap[0] != 0x7F {
		t.Errorf("MSB-first: got %02x, want 7f", r.bitmap[0])
	}
}

func TestToRaster1BitWidthPadding(t *testing.T) {
	// 9 black pixels → 2 bytes; byte 1: bit7=black(0), bits6-0=pad(1) → 0x7F
	row := make([]byte, 9)
	r := toRaster1Bit([][]byte{row}, 9, 1)
	if r.widthBytes != 2 {
		t.Errorf("widthBytes: got %d, want 2", r.widthBytes)
	}
	if r.bitmap[0] != 0x00 {
		t.Errorf("bitmap[0]: got %02x, want 00", r.bitmap[0])
	}
	if r.bitmap[1] != 0x7F {
		t.Errorf("bitmap[1]: got %02x, want 7f", r.bitmap[1])
	}
}

func TestToRaster1BitDimensions(t *testing.T) {
	rows := make([][]byte, 3)
	for i := range rows {
		rows[i] = make([]byte, 16)
	}
	r := toRaster1Bit(rows, 16, 3)
	if r.widthBytes != 2 {
		t.Errorf("widthBytes: got %d, want 2", r.widthBytes)
	}
	if r.height != 3 {
		t.Errorf("height: got %d, want 3", r.height)
	}
	if len(r.bitmap) != 6 {
		t.Errorf("bitmap len: got %d, want 6", len(r.bitmap))
	}
}

// ── buildTSPL ─────────────────────────────────────────────────────────────────

// 200×200 pixels: widthBytes=25, sizeW=round(200*25.4/203)=25mm, sizeH=25mm
func make200x200Raster() *raster1Bit {
	rows := make([][]byte, 200)
	for i := range rows {
		rows[i] = make([]byte, 200)
	}
	return toRaster1Bit(rows, 200, 200)
}

func TestBuildTSPLSizeCommand(t *testing.T) {
	out := string(buildTSPL(make200x200Raster(), defaultOptions()))
	if !strings.Contains(out, "SIZE 25 mm,25 mm\r\n") {
		t.Errorf("SIZE command missing or wrong in output")
	}
}

func TestBuildTSPLGapLabel(t *testing.T) {
	opts := defaultOptions() // MediaType=1, GapHeight=3, GapOffset=0
	out := string(buildTSPL(make200x200Raster(), opts))
	if !strings.Contains(out, "GAP 3 mm,0 mm\r\n") {
		t.Errorf("GAP command missing or wrong in output")
	}
}

func TestBuildTSPLContinuous(t *testing.T) {
	opts := defaultOptions()
	opts.MediaType = 0
	out := string(buildTSPL(make200x200Raster(), opts))
	if !strings.Contains(out, "GAP 0 mm,0 mm\r\n") {
		t.Errorf("continuous: expected GAP 0 mm,0 mm in output")
	}
}

func TestBuildTSPLBlackLine(t *testing.T) {
	opts := defaultOptions()
	opts.MediaType = 2
	opts.GapHeight = 5
	out := string(buildTSPL(make200x200Raster(), opts))
	if !strings.Contains(out, "BLINE 5 mm,0 mm\r\n") {
		t.Errorf("black-line: expected BLINE 5 mm,0 mm in output")
	}
}

func TestBuildTSPLDensityAndSpeed(t *testing.T) {
	opts := PrintOptions{Darkness: 7, Speed: 3, MediaType: 1, GapHeight: 3}
	out := string(buildTSPL(make200x200Raster(), opts))
	if !strings.Contains(out, "DENSITY 7\r\n") {
		t.Errorf("DENSITY 7 missing in output")
	}
	if !strings.Contains(out, "SPEED 3\r\n") {
		t.Errorf("SPEED 3 missing in output")
	}
}

func TestBuildTSPLBitmapHeader(t *testing.T) {
	// widthBytes=25 for a 200-pixel-wide raster
	out := string(buildTSPL(make200x200Raster(), defaultOptions()))
	if !strings.Contains(out, "BITMAP 0,0,25,200,1,") {
		t.Errorf("BITMAP header missing or wrong in output")
	}
}

func TestBuildTSPLEndsWithPrint(t *testing.T) {
	out := buildTSPL(make200x200Raster(), defaultOptions())
	if !bytes.HasSuffix(out, []byte("PRINT 1,1\r\n")) {
		t.Errorf("output does not end with PRINT 1,1\\r\\n")
	}
}

// ── readSyncWord ──────────────────────────────────────────────────────────────

func TestReadSyncWord(t *testing.T) {
	cases := []struct {
		word  string
		order binary.ByteOrder
	}{
		{"RaS2", binary.BigEndian},
		{"RaSh", binary.BigEndian},
		{"RaS3", binary.BigEndian},
		{"2SaR", binary.LittleEndian},
		{"hSaR", binary.LittleEndian},
		{"3SaR", binary.LittleEndian},
	}
	for _, c := range cases {
		t.Run(c.word, func(t *testing.T) {
			order, err := readSyncWord(strings.NewReader(c.word))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if order != c.order {
				t.Errorf("got %v, want %v", order, c.order)
			}
		})
	}
}

func TestReadSyncWordUnknown(t *testing.T) {
	_, err := readSyncWord(strings.NewReader("XXXX"))
	if err == nil {
		t.Error("expected error for unknown sync word")
	}
}

func TestReadSyncWordEOF(t *testing.T) {
	_, err := readSyncWord(strings.NewReader(""))
	if err == nil {
		t.Error("expected error for empty input")
	}
}

// ── readPageHeader ────────────────────────────────────────────────────────────

func makePageHeaderBuf(order binary.ByteOrder, width, height, bpc, bpp, bpl uint32) []byte {
	buf := make([]byte, 1796)
	order.PutUint32(buf[372:], width)
	order.PutUint32(buf[376:], height)
	order.PutUint32(buf[384:], bpc)
	order.PutUint32(buf[388:], bpp)
	order.PutUint32(buf[392:], bpl)
	return buf
}

func TestReadPageHeaderBigEndian(t *testing.T) {
	buf := makePageHeaderBuf(binary.BigEndian, 800, 600, 8, 8, 800)
	hdr, err := readPageHeader(bytes.NewReader(buf), binary.BigEndian)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hdr.Width != 800 {
		t.Errorf("Width: got %d, want 800", hdr.Width)
	}
	if hdr.Height != 600 {
		t.Errorf("Height: got %d, want 600", hdr.Height)
	}
	if hdr.BitsPerColor != 8 {
		t.Errorf("BitsPerColor: got %d, want 8", hdr.BitsPerColor)
	}
	if hdr.BitsPerPixel != 8 {
		t.Errorf("BitsPerPixel: got %d, want 8", hdr.BitsPerPixel)
	}
	if hdr.BytesPerLine != 800 {
		t.Errorf("BytesPerLine: got %d, want 800", hdr.BytesPerLine)
	}
}

func TestReadPageHeaderLittleEndian(t *testing.T) {
	buf := makePageHeaderBuf(binary.LittleEndian, 400, 300, 8, 8, 400)
	hdr, err := readPageHeader(bytes.NewReader(buf), binary.LittleEndian)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hdr.Width != 400 {
		t.Errorf("Width: got %d, want 400", hdr.Width)
	}
	if hdr.Height != 300 {
		t.Errorf("Height: got %d, want 300", hdr.Height)
	}
}

func TestReadPageHeaderEOF(t *testing.T) {
	_, err := readPageHeader(bytes.NewReader(nil), binary.BigEndian)
	if err != io.EOF {
		t.Errorf("expected io.EOF, got %v", err)
	}
}

func TestReadPageHeaderTruncated(t *testing.T) {
	_, err := readPageHeader(bytes.NewReader(make([]byte, 100)), binary.BigEndian)
	if err == nil || err == io.EOF {
		t.Errorf("expected truncation error, got %v", err)
	}
}

// ── readRows ──────────────────────────────────────────────────────────────────

func TestReadRows(t *testing.T) {
	hdr := &pageHeader{Width: 3, Height: 2, BytesPerLine: 4}
	// 2 rows × 4 bytes; 4th byte per row is line-end padding and must be dropped
	data := []byte{10, 20, 30, 0, 40, 50, 60, 0}
	rows, err := readRows(bytes.NewReader(data), hdr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("row count: got %d, want 2", len(rows))
	}
	if len(rows[0]) != 3 {
		t.Errorf("row[0] len: got %d, want 3 (padding stripped)", len(rows[0]))
	}
	want0 := []byte{10, 20, 30}
	if !bytes.Equal(rows[0], want0) {
		t.Errorf("row[0]: got %v, want %v", rows[0], want0)
	}
	want1 := []byte{40, 50, 60}
	if !bytes.Equal(rows[1], want1) {
		t.Errorf("row[1]: got %v, want %v", rows[1], want1)
	}
}

func TestReadRowsTruncated(t *testing.T) {
	hdr := &pageHeader{Width: 3, Height: 2, BytesPerLine: 4}
	_, err := readRows(bytes.NewReader(make([]byte, 3)), hdr)
	if err == nil {
		t.Error("expected error for truncated row data")
	}
}

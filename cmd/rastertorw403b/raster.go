// raster.go — CUPS raster binary format reader.
//
// Implements a minimal parser for cups_page_header2_t as defined in
// https://www.cups.org/doc/spec-raster.html
//
// Byte offsets inside cups_page_header2_t (1796 bytes total):
//
//	372  cupsWidth        uint32
//	376  cupsHeight       uint32
//	384  cupsBitsPerColor uint32
//	388  cupsBitsPerPixel uint32
//	392  cupsBytesPerLine uint32
//
// Author: Dirk Brammertz <mail@dirk-brammertz.de>

package main

import (
	"encoding/binary"
	"fmt"
	"io"
)

// pageHeader holds the fields we extract from cups_page_header2_t.
type pageHeader struct {
	Width        uint32
	Height       uint32
	BitsPerColor uint32
	BitsPerPixel uint32
	BytesPerLine uint32
}

// readSyncWord reads the 4-byte CUPS raster sync word and returns the stream byte order.
// Supports big-endian v1 "RaSh", big-endian v2 "RaS2", big-endian v3 "RaS3",
// little-endian v1 "hSaR", little-endian v2 "2SaR", and little-endian v3 "3SaR".
func readSyncWord(r io.Reader) (binary.ByteOrder, error) {
	var b [4]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return nil, fmt.Errorf("failed to read sync word: %w", err)
	}
	switch string(b[:]) {
	case "RaS2", "RaSh", "RaS3":
		return binary.BigEndian, nil
	case "2SaR", "hSaR", "3SaR":
		return binary.LittleEndian, nil
	default:
		return nil, fmt.Errorf("unknown CUPS raster sync word %q", string(b[:]))
	}
}

// readPageHeader reads a 1796-byte cups_page_header2_t.
// Returns io.EOF when the stream ends cleanly before the first byte of the header.
func readPageHeader(r io.Reader, order binary.ByteOrder) (*pageHeader, error) {
	buf := make([]byte, 1796)
	n, err := io.ReadFull(r, buf)
	if err != nil {
		if n == 0 && err == io.EOF {
			return nil, io.EOF
		}
		return nil, fmt.Errorf("truncated page header after %d bytes: %w", n, err)
	}

	u32 := func(off int) uint32 { return order.Uint32(buf[off : off+4]) }

	return &pageHeader{
		Width:        u32(372),
		Height:       u32(376),
		BitsPerColor: u32(384),
		BitsPerPixel: u32(388),
		BytesPerLine: u32(392),
	}, nil
}

// readRows reads hdr.Height scan lines, each hdr.BytesPerLine bytes wide.
// Returns one []byte per row clipped to hdr.Width pixels (line-end padding is dropped).
func readRows(r io.Reader, hdr *pageHeader) ([][]byte, error) {
	rows := make([][]byte, hdr.Height)
	lineBuf := make([]byte, hdr.BytesPerLine)
	for i := range rows {
		if _, err := io.ReadFull(r, lineBuf); err != nil {
			return nil, fmt.Errorf("row %d: %w", i, err)
		}
		row := make([]byte, hdr.Width)
		copy(row, lineBuf[:hdr.Width])
		rows[i] = row
	}
	return rows, nil
}

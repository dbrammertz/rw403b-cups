// rastertorw403b — CUPS raster filter for the Munbyn RW403B label printer.
//
// Reads CUPS raster (application/vnd.cups-raster) from stdin or a file,
// converts each page to a TSPL Mode 1 (uncompressed bitmap) print job,
// and writes the result to stdout. CUPS delivers the output to the USB device.
//
// Called by CUPS as:
//
//	rastertorw403b job user title copies options [file]
//
// Author: Dirk Brammertz <mail@dirk-brammertz.de>

package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) < 6 {
		_, _ = fmt.Fprintf(os.Stderr, "Usage: rastertorw403b job user title copies options [file]\n")
		os.Exit(1)
	}

	opts := parseOptions(os.Args[5])

	in := os.Stdin
	if len(os.Args) == 7 {
		f, err := os.Open(os.Args[6])
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
			os.Exit(1)
		}
		defer func(f *os.File) {
			err := f.Close()
			if err != nil {
			}
		}(f)
		in = f
	}

	if err := processRaster(in, os.Stdout, opts); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
		os.Exit(1)
	}
}

// processRaster reads all pages from a CUPS raster stream and writes TSPL to out.
func processRaster(in io.Reader, out io.Writer, opts PrintOptions) error {
	order, err := readSyncWord(in)
	if err != nil {
		return fmt.Errorf("invalid CUPS raster stream: %w", err)
	}

	for page := 1; ; page++ {
		hdr, err := readPageHeader(in, order)
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("page %d: %w", page, err)
		}

		if hdr.BitsPerPixel != 8 {
			return fmt.Errorf("page %d: unsupported bits-per-pixel %d (expected 8)", page, hdr.BitsPerPixel)
		}
		if hdr.Width == 0 || hdr.Height == 0 {
			return fmt.Errorf("page %d: invalid dimensions %dx%d", page, hdr.Width, hdr.Height)
		}
		if hdr.BytesPerLine < hdr.Width {
			return fmt.Errorf("page %d: bytes-per-line %d < width %d", page, hdr.BytesPerLine, hdr.Width)
		}

		rows, err := readRows(in, hdr)
		if err != nil {
			return fmt.Errorf("page %d: %w", page, err)
		}

		raster := toRaster1Bit(rows, int(hdr.Width), int(hdr.Height))
		tspl := buildTSPL(raster, opts)

		if _, err := out.Write(tspl); err != nil {
			return fmt.Errorf("page %d: failed to write output: %w", page, err)
		}
	}

	return nil
}

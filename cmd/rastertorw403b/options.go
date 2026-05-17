// options.go — CUPS options string parser.
//
// Parses the space-separated key=value options argument passed by CUPS into
// PrintOptions. Keys match the *OpenUI option names in the PPD file.
//
// Author: Dirk Brammertz <mail@dirk-brammertz.de>

package main

import (
	"strconv"
	"strings"
)

// PrintOptions holds printer settings resolved from the PPD option string.
type PrintOptions struct {
	Darkness  int // TSPL DENSITY 1–16         (PPD default 12)
	Speed     int // TSPL SPEED   1–8          (PPD default 4)
	MediaType int // 0=Continuous 1=Gap 2=BLine (PPD default 1)
	GapHeight int // GAP height mm 0–10        (PPD default 3)
	GapOffset int // GAP offset mm 0–10        (PPD default 0)
}

func defaultOptions() PrintOptions {
	return PrintOptions{
		Darkness:  12,
		Speed:     4,
		MediaType: 1,
		GapHeight: 3,
		GapOffset: 0,
	}
}

// parseOptions parses the CUPS options string (space-separated key=value pairs).
// Unrecognised or out-of-range values are silently ignored; defaults are preserved.
func parseOptions(optStr string) PrintOptions {
	opts := defaultOptions()
	for _, token := range strings.Fields(optStr) {
		kv := strings.SplitN(token, "=", 2)
		if len(kv) != 2 {
			continue
		}
		n, err := strconv.Atoi(kv[1])
		if err != nil {
			continue
		}
		switch kv[0] {
		case "Darkness":
			if n >= 1 && n <= 16 {
				opts.Darkness = n
			}
		case "PrintSpeed":
			// PPD encodes speed as 10×TSPL value (10=speed1 … 80=speed8).
			speed := n / 10
			if speed >= 1 && speed <= 8 {
				opts.Speed = speed
			}
		case "MediaType":
			if n >= 0 && n <= 2 {
				opts.MediaType = n
			}
		case "GapHeight":
			if n >= 0 && n <= 10 {
				opts.GapHeight = n
			}
		case "GapOffset":
			if n >= 0 && n <= 10 {
				opts.GapOffset = n
			}
		}
	}
	return opts
}

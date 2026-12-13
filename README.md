# Munbyn RW403 USB cups drivers

CUPS raster filter for the Munbyn RW403B USB thermal label printer.

The RW403B ships with no Linux driver. This filter bridges the gap: it accepts standard CUPS raster jobs and converts them to native TSPL commands the printer understands. Once installed, any application that can print to CUPS — including LibreOffice, label design tools, and command-line utilities — works out of the box.

## Requirements

- Linux (Debian, Raspberry Pi OS, or any derivative)
- CUPS ≥ 1.2
- Munbyn RW403B connected via USB
- Go 1.27+ and `make` — only needed when building from source

Pre-built `.deb` packages are provided for **amd64 / x86_64**, **arm64 / aarch64** (e.g. Raspberry Pi 4/5, 64-bit), and **armhf / ARMv7** (e.g. Raspberry Pi 3/4, 32-bit).

## Installation

Download the `.deb` for your architecture from the [Releases](../../releases) page and install it:

```bash
# amd64 / x86_64
$ sudo dpkg -i munbyn-rw403b_1.0.0_amd64.deb

# arm64 / aarch64 (e.g. 64-bit Raspberry Pi)
$ sudo dpkg -i munbyn-rw403b_1.0.0_arm64.deb

# armhf / ARMv7 (e.g. 32-bit Raspberry Pi)
$ sudo dpkg -i munbyn-rw403b_1.0.0_armhf.deb
```

CUPS is restarted automatically so it picks up the new filter and PPD.

## Printer Setup

Add the printer with `lpadmin`. First identify the network port of the printer with `lpinfo´.

```bash
$ sudo lpinfo -v | grep RW403B
direct usb://Munbyn/RW403B?serial=xxxx

$ sudo lpadmin -p RW403B -E \
    -v usb://Munbyn/RW403B?serial=xxxx \
    -P /usr/share/ppd/munbyn/RW403B.ppd
```

Verify the printer is ready:

```bash
$ lpstat -p RW403B
```

Print a test page:

```bash
$ lp -d RW403B /usr/share/cups/data/testprint
```

Remove the printer:
```bash
$ sudo lpadmin -x RW403B
```

## Build from Source

```bash
make test           # Run unit tests

make build          # Build for the current host → bin/rastertorw403b
make build-amd64    # Cross-compile for Linux amd64 / x86_64
make build-arm64    # Cross-compile for Linux arm64 / aarch64
make build-armv7    # Cross-compile for Linux armhf / ARMv7
make build-all      # All four targets (tests run before each)

make deb-amd64      # .deb for amd64 only
make deb-arm64      # .deb for arm64 only
make deb-armv7      # .deb for armhf only
make deb-all        # All three  targets

make all            # Build .deb packages for all architectures → dist/deb/
make clean          # Remove all build artefacts
```

Cross-compilation requires no additional toolchain — the Go compiler handles it natively via `GOOS`/`GOARCH`.

## PPD Options

### Paper Sizes

| Name        | Dimensions              |
|-------------|-------------------------|
| 40×30 mm    | 40 × 30 mm              |
| 50×25 mm    | 50 × 25 mm              |
| 57×32 mm    | 57 × 32 mm              |
| 63×38 mm    | 63 × 38 mm              |
| 76×51 mm    | 76 × 51 mm              |
| 76×127 mm   | 76 × 127 mm             |
| 101×152 mm  | 101 × 152 mm (default)  |

Custom sizes up to 107 × 2286 mm are supported via the CUPS custom page size mechanism.

### Print Settings

| Option       | Values                        | Default |
|--------------|-------------------------------|---------|
| Label Type   | Gap / Continuous / Black Line | Gap     |
| Gap Height   | 0 – 10 mm                     | 3 mm    |
| Gap Offset   | 0 – 10 mm                     | 0 mm    |
| Print Speed  | 1 – 8                         | 4       |
| Darkness     | 1 – 16                        | 12      |

## How It Works

The filter is a standard CUPS raster filter invoked as:

```
rastertorw403b job user title copies options [file]
```

It reads `application/vnd.cups-raster` from stdin and writes a TSPL byte stream to stdout. CUPS delivers that stream to the printer over USB.

Data flow:

```
stdin (CUPS raster)
  → parse sync word & page header
  → read 8-bit grayscale scan lines
  → threshold to 1-bit bitmap  (pixel < 128 → black dot, MSB = left)
  → emit TSPL MODE 1 commands  SIZE / GAP / BITMAP / PRINT
stdout → CUPS → USB → printer
```

No external libraries are used beyond the Go standard library.

## License

MIT License — Copyright (c) 2026 Dirk Brammertz <mail@dirk-brammertz.de>

See [LICENSE](LICENSE) for the full text.
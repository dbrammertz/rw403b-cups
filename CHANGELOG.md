# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-05-16

### Added

- CUPS raster filter (`rastertorw403b`) converting `application/vnd.cups-raster` to TSPL Mode 1 (uncompressed bitmap) for the Munbyn RW403B thermal label printer
- Support for 8-bit grayscale CUPS raster input; pixels below threshold 128 are printed as black dots
- PPD file (`RW403B.ppd`) with configurable label type (Gap / Continuous / Black Line), gap height and offset (0–10 mm), print speed (1–8), and darkness (1–16)
- Seven preset paper sizes from 40×30 mm to 101×152 mm; custom sizes up to 107×2286 mm
- Debian packages for amd64 / x86_64, arm64 / aarch64, and armhf / ARMv7
- `postinst`/`prerm`/`postrm` scripts for automatic CUPS integration on Debian-based systems
- Makefile targets: `test`, `build`, `build-amd64`, `build-arm64`, `build-armv7`, `build-all`, `deb-amd64`, `deb-arm64`, `deb-armv7`, `deb-all`, `all`, `clean`
- Unit tests covering options parsing, 1-bit raster conversion, TSPL output, raster sync word detection, page header parsing, and row reading

[1.0.0]: https://github.com/dbrammertz/RW403-cups/releases/tag/v1.0.0
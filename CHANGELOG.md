<!-- markdownlint-disable no-duplicate-heading -->
# morsetrie Changelog

All notable changes to morsetrie will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

### Changed

### Fixed

### Removed

## [1.1.0] - 2026-12-27

### Added

- `Trie.Clone()` returns a deep copy. Use `StaticTrie.Clone()` to customize
  mappings without changing package-level decoding. Synchronize writes to a
  shared trie with all readers, including calls to `Clone()`.
- Expanded tests and fuzzing cover malformed tries, Unicode, separator handling,
  buffer growth, and clone independence. New benchmarks cover large messages
  with varying symbol density and output sizes.

### Changed

- The decoder caps its initial buffer at 4 KiB and samples the remaining input
  as the buffer fills. In the 1 MiB dense ASCII benchmark, allocations fell
  from eight to two per decode. Sparse input still used one 4 KiB allocation.
- After detecting an unknown Morse sequence, the decoder skips the remaining
  signals in that symbol and resumes at the next separator.

### Fixed

- Nil and empty tries now decode each symbol as `?`. Missing or out-of-range
  child indices in custom tries no longer cause panics. Omitted child indices
  no longer discard signals or restart decoding mid-symbol.
- Invalid rune values in custom tries now produce `?`, keeping output valid UTF-8.
- Errors now show the full unsupported Unicode character or quote the malformed
  UTF-8 byte. They still match `ErrUnexpectedChar` through `errors.Is`.
- Fresh checkouts now include the output directory for `make coverage`.

## [1.0.4] - 2026-12-13

### Changed

- Updated the required Go version from 1.26.9 to 1.26.12.
- Updated GitHub Actions and pinned action versions by commit SHA.

## [1.0.3] - 2026-10-15

### Chnaged

- Bump Go from v1.26.6 to v1.26.9

## [1.0.2] - 2026-08-27

### Chnaged

- Bump Go from 1.26.4 to 1.26.6

## [1.0.1] - 2026-06-07

### Changed

- Bump Go from 1.26.1 to 1.26.4

## [1.0.0] - 2026-03-22

- Initial release.

[unreleased]: https://github.com/pierow2k/morsetrie/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/pierow2k/morsetrie/compare/v1.0.4...v1.1.0
[1.0.4]: https://github.com/pierow2k/morsetrie/compare/v1.0.3...v1.0.4
[1.0.3]: https://github.com/pierow2k/morsetrie/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/pierow2k/morsetrie/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/pierow2k/morsetrie/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/pierow2k/morsetrie/releases/tag/v1.0.0

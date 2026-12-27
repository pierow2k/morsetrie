<!-- markdownlint-disable no-duplicate-heading -->
# morsetrie Changelog

All notable changes to morsetrie will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Benchmark large messages with word breaks, Unicode, padding, and changes in signal density.
- Check that unsupported whitespace and control bytes reject the whole message.
- Test that package decoding follows a replaced or edited `StaticTrie` while clones stay independent.
- Verify multibyte output and error handling as the decode buffer fills and grows.
- Check the largest valid child index and recovery from malformed links below the root.
- Test empty input, mixed whitespace, incomplete symbols, and recovery at separators.
- Fuzz custom node indices, rune values, UTF-8 output, and empty results on errors.
- Document and test existing behavior for leading, repeated, and trailing word separators.
- `Trie.Clone` creates independent node storage for safe customization of shared tries.

### Changed

- Estimate large output sizes from a bounded sample after filling the initial buffer.
  Dense ASCII messages now use two allocations in the 1 MiB benchmark.
- Skip remaining signals in unknown symbols while still checking the next delimiter.
- Grow full buffers explicitly to reduce reallocations for large decoded messages.
- Cap the initial decode buffer at 4 KiB to reduce memory retained by short results from long inputs.

### Fixed

- Keep the report directory in Git so `make coverage` can write its HTML output.
- Report unsupported Unicode characters in full and quote malformed UTF-8 bytes.
- Invalid rune values in custom tries now decode as `?` and keep the output valid UTF-8.
- Omitted child indices no longer drop signals or restart decoding mid-symbol.
- Decode treats missing and out-of-range paths in nil, empty, or malformed tries as unknown symbols.

### Removed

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
[1.0.3]: https://github.com/pierow2k/morsetrie/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/pierow2k/morsetrie/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/pierow2k/morsetrie/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/pierow2k/morsetrie/releases/tag/v1.0.0

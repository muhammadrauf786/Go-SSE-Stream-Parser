# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-03-22, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- Go SSE parser for LLM streaming: data line extraction over channels, comment heartbeat skipping, [DONE] sentinel handling, zero dependencies
- One happy path test covering comments, two chunks, [DONE], and trailing data. Read, not run, during the 2026-12-27 write-up because Go was unavailable in that environment
- Professional README and community files, with verified limitations including ignored event id retry fields, multi-line data not joined, no JSON parsing, about 64 KB scanner line limit, no context cancellation, and completion never signalled

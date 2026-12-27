# Changelog

All notable changes to this project are documented in this file. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.2.9](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.8...v0.2.9) (2026-12-27)


### Performance

* **qsf:** reduce emission and formatting overhead ([#68](https://github.com/thedavidweng/qualtrics-cli/issues/68)) ([e6c6af9](https://github.com/thedavidweng/qualtrics-cli/commit/e6c6af9f2b9d24ca050f1402da936c52532752d7))
* **qualtrics:** accelerate client scanning and pagination ([#66](https://github.com/thedavidweng/qualtrics-cli/issues/66)) ([d8c8b69](https://github.com/thedavidweng/qualtrics-cli/commit/d8c8b69ddeed9a783da2acd5fd852b6f02710ece))
* stream output rendering and harden config store ([#65](https://github.com/thedavidweng/qualtrics-cli/issues/65)) ([086868d](https://github.com/thedavidweng/qualtrics-cli/commit/086868daf5aae8a801f12feefcf6339c9840855b))

## [0.2.8](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.7...v0.2.8) (2026-12-25)


### Performance

* **qsf:** replace regex parser with lexer, restructure compiler pipeline ([#64](https://github.com/thedavidweng/qualtrics-cli/issues/64)) ([0939046](https://github.com/thedavidweng/qualtrics-cli/commit/0939046d678e7688e4b200241fe3a7949eda748f))
* stream envelope decode and parallelize offset pagination ([#61](https://github.com/thedavidweng/qualtrics-cli/issues/61)) ([c344623](https://github.com/thedavidweng/qualtrics-cli/commit/c344623c898509448f2bdea9861ca42a117dc972))

## [0.2.7](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.6...v0.2.7) (2026-12-13)


### Refactoring

* **qualtrics:** stream transfers, unify retry loop, dedupe pagination ([#54](https://github.com/thedavidweng/qualtrics-cli/issues/54)) ([c13ffce](https://github.com/thedavidweng/qualtrics-cli/commit/c13ffcee6ce6e142b6ca62f9abe2e08561e6010e))

## [0.2.6](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.5...v0.2.6) (2026-12-08)


### Performance

* **qsf:** zero-copy typed QSF summary and definition conversion ([#48](https://github.com/thedavidweng/qualtrics-cli/issues/48)) ([9f9c5b2](https://github.com/thedavidweng/qualtrics-cli/commit/9f9c5b284291c81c0cd73b9dd87e6d35b2655cea))


### Refactoring

* **cli:** decompose definitions, deduplicate helpers, stream extractZip ([#50](https://github.com/thedavidweng/qualtrics-cli/issues/50)) ([f6bce0e](https://github.com/thedavidweng/qualtrics-cli/commit/f6bce0ed5297ef4eb69da09ce4dbb6bc20231097))
* **qsf:** decompose qsf.go god-file and optimize markdown parser ([#49](https://github.com/thedavidweng/qualtrics-cli/issues/49)) ([606b5a6](https://github.com/thedavidweng/qualtrics-cli/commit/606b5a6d08535f2669a7aa03534575926dd8597f))

## [0.2.5](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.4...v0.2.5) (2026-12-07)


### Bug Fixes

* **ci:** enforce agent entrypoint and reject no-op live tests ([#46](https://github.com/thedavidweng/qualtrics-cli/issues/46)) ([961bde2](https://github.com/thedavidweng/qualtrics-cli/commit/961bde28c9dfc6bca9f46d48e467d8793f6d8512))

## [0.2.4](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.3...v0.2.4) (2026-10-26)


### Bug Fixes

* **ci:** select the exact source-built linter binary ([#24](https://github.com/thedavidweng/qualtrics-cli/issues/24)) ([b27c57f](https://github.com/thedavidweng/qualtrics-cli/commit/b27c57fadc7f077f7f7a13dfa2324047fb6e2ccb))

## [0.2.3](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.2...v0.2.3) (2026-10-26)


### Bug Fixes

* **release:** notarize macOS executables and refresh Go tooling ([#22](https://github.com/thedavidweng/qualtrics-cli/issues/22)) ([aaf12a2](https://github.com/thedavidweng/qualtrics-cli/commit/aaf12a2d1005dad0a9f935d3ba93b541ae3b42c3))

## [0.2.2](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.1...v0.2.2) (2026-10-11)


### Documentation

* **agents:** refactor guidance with progressive disclosure ([#12](https://github.com/thedavidweng/qualtrics-cli/issues/12)) ([d3e67de](https://github.com/thedavidweng/qualtrics-cli/commit/d3e67def08660fbb062eda17f852c7b3389b07ed))

## [0.2.1](https://github.com/thedavidweng/qualtrics-cli/compare/v0.2.0...v0.2.1) (2026-10-09)


### Documentation

* use the Qualtrics XM mark as the project icon ([76612a6](https://github.com/thedavidweng/qualtrics-cli/commit/76612a63b71cc38c67f5f69eb819eed135a890df))

## [0.2.0](https://github.com/thedavidweng/qualtrics-cli/compare/v0.1.0...v0.2.0) (2026-09-22)


### Features

* complete QSF survey builder DSL and align CI workflow ([fc8027c](https://github.com/thedavidweng/qualtrics-cli/commit/fc8027c47b9d3e0d3c1ce4bd2d27b9afa8593425))

## [Unreleased]

### Fixed

- Spec conformance pass: `meta.request_id` is now present on error envelopes;
  `RESOURCE_NOT_FOUND` exits 6; `API_SCHEMA_CHANGED` is documented in
  `JSON_SCHEMA.md`.
- `raw` write methods go through the safety gates (POST/PUT need `--confirm`,
  DELETE is destructive); JSON-mode destructive commands never prompt (exit 10
  without `--confirm`); `--confirm` satisfies non-typed destructives; only
  `surveys delete` requires typing the ID when interactive.
- `--full` is honored by every human summary; `--dry-run` prints the plan in
  human mode; progress, prompts, and CLI errors go to stderr; `-o -` with
  `--json` is rejected instead of mixing bytes with the envelope.
- `distributions links delete` implemented (typed client, command, catalog);
  `definitions questions show` added to the endpoint catalog.
- Every list command accepts `--all` (mutually exclusive with `--offset`);
  client honors the HTTP `Retry-After` header; 401 maps to invalid-token only
  for `DCD_7`/empty codes; `responses import start` supports `--wait`.
- Async jobs share one `Job` type; response fixtures live in
  `internal/qualtrics/testdata/`; `convert` skips Trash blocks like `summary`.

### Added

- Repository skeleton: cobra root with `--json`/`--pretty`/`--read-only`/`--dry-run`/
  `--confirm`/`--timeout`/`--profile` persistent flags with `QUALTRICS_*` env fallbacks.
- `internal/qualtrics` REST client: idempotent-method retries with `Retry-After`,
  10MB response cap, redirect rejection, Qualtrics error-envelope mapping
  (`DCD_7` → invalid token, `AuthZ_2.0` → no API access, `QVAL_*` → validation).
- `internal/output` JSON envelope with `meta.pagination`, `internal/errors` taxonomy
  with exit codes, `internal/safety` operation tiers.
- `internal/config` YAML profiles with datacenter/base_url resolution and `env:NAME`
  secret indirection; config store writes at 0600.
- Commands: `auth status|set-token|set-datacenter|logout`, `doctor`, `version`,
  `completion`, `raw`.
- Endpoint catalog (`docs/endpoints.yaml`) with CI drift check, ADRs 0001–0006,
  `CONTEXT.md` glossary.

## [Unreleased] — survey platform core

### Added

- `surveys list|show|create|delete` with `--limit/--offset/--all`, edit and preview
  links in `surveys show`, and typed-ID confirmation for delete.
- `definitions show|export|import` plus granular `questions`, `blocks`, `flow`, and
  `options` CRUD; payloads read from `-f <file>` (`-` for stdin).
- `runList` runner populating `meta.pagination{limit,offset,total,has_more}`.
- Transport-stub contract tests pinning request paths, methods, query strings, and
  bodies for every new endpoint (18 catalog entries now `done`).

### Added — async response jobs

- `responses export start|status|download` with format/label/timezone/breakout options,
  `--wait` polling, and `--extract` unzipping (zip-slip protected).
- `responses import start|status|upload` with multipart file upload.
- Binary download and multipart upload paths in the client, with retry on downloads.
- 24 catalog entries now `done`.

### Added — distributions, directories, and events

- `distributions list|show|create|delete` and `distributions links list|show|create|update`.
- `directories list|show|create|update|delete`.
- `directories mailinglists list|show|create|update|delete`.
- `directories mailinglists contacts list|show|create|update|delete`.
- `events subscriptions create|get|delete`.
- All 49 survey platform endpoints in `docs/endpoints.yaml` are now implemented and tested.

### Added — offline survey toolchain (qsf compiler)

- `internal/qsf`: pure-Go markdown-to-QSF compiler (`ParseSurvey`, `BuildQSF`,
  `SummarizeQSF`, `ConvertQSFToDefinition`). Supports blocks, page breaks, 9 question
  types, matrix questions with scale/scale-translations, branch-if, loop-from,
  carry-from, show-if display logic, skip-if skip logic, recode values, variable
  names, and inline text entry.
- `definitions build <spec.md> [-o out.qsf]` compiles survey markdown to QSF offline.
- `definitions qsf summary <file.qsf>` inspects QSF structure and question counts.
- `definitions qsf convert <file.qsf> [-o out.json]` extracts survey definition JSON.
- ADR-0007 documents the offline compiler architecture.

### Added — e2e tests and release scaffolding

- `tests/e2e/binary_test.go`: builds real binary, tests `--help` command discovery
  against `requiredCommands` golden list, tests `version --json` envelope contract,
  `doctor`, and `definitions build` + `qsf summary`.
- Installer scripts: `install.sh` and `install.ps1`.
- Release automation: `.goreleaser.yaml`, `.github/workflows/release.yml`, and
  `release-please.yml`.

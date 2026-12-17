# Changelog

## Unreleased

### Added
- Declarative request assertions (`assertions`) checked by `postboy run`: status, body, JSON path and header values with `eq`, `contains` and `exists` operations.
- Pre-request variable injection (`set_vars`) expanded with the standard template engine before each request.
- `postboy config validate` checks the raw on-disk config files and exits non-zero on problems.
- JSON Schemas for `config.json` and `collections.json` under `schemas/`.
- `postboy help`, `postboy version` and `postboy completion <shell>` commands; global flags work on either side of a subcommand.
- Demo GIF generated from `tui.tape` on CI, embedded in the README and the website.
- Fuzz targets for curl parsing/tokenization and template expansion.
- Web smoke tests that server-render the page and verify the generated demo asset.

### Changed
- TUI package split into focused model/state/view/response files without changing behavior.
- CI Actions bumped to `checkout@v7`, `setup-go@v7`, `setup-node@v7` and `goreleaser-action@v7`.
- Go 1.27.5 is required to clear standard-library vulnerability advisories.

## v1.0.0

### Added
- Saved requests organized in collections with unsaved-change tracking.
- Request editor for URL, method, query params, headers, body, auth.
- Auth modes: none, Bearer, Basic, API key header/query.
- Body types: raw, URL-encoded form, multipart form with files, binary file.
- curl import/export and Postman v2.1 import/export.
- Environments, secrets, built-in `{{$uuid}}`-style variables.
- Headless runner `postboy run "<collection>" --env <env>`.
- Collection variables, `expected_status`, and response `captures` for extracting values.
- Search/filter/copy/save response body from the TUI.
- Race-safe tests, CI checks, and GoReleaser release pipeline.

### Changed
- TUI was rebuilt as a dual-pane request/response workspace.
- CLI package moved to `cmd/postboy` so installs produce the `postboy` binary.
- Removed deprecated GoReleaser Homebrew block.
- Headless runner exits non-zero on request errors, HTTP 4xx/5xx, and expected status mismatches.

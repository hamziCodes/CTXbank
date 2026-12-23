# Changelog

## Unreleased

### Removed
- `docs/design-system/`, which CTXbank does not use.

## v0.3.1 — 2026-12-23

### Added
- `SECURITY.md`, a code of conduct, and screenshots and a usage example in the README.
- CI checks formatting and vet, runs the end-to-end script on Linux, and tries
  both install scripts on Linux, macOS and Windows. Releases run tests first.

### Fixed
- `scripts/e2e-verify.sh` wrote to the real project registry on Windows.

### Removed
- Internal planning notes and a generated prompt file that held a local path.

## v0.3.0 — 2026-12-22

Findings from a full hands-on audit: data loss, two dashboard security holes,
and a resume command that did not do what it claimed.

### Security
- The dashboard's ingest commit accepted any target and source path, so a
  token holder could write outside `memory-bank/` and copy other files into it.
  Targets are now limited to the seven memory files and the source path sent by
  the browser is ignored.
- `ctx ui` served `internal/ui/web/` from the opened repository, letting a
  cloned repo supply the dashboard code. It now always serves the embedded
  assets (`CTX_UI_DEV=1` restores the old behaviour for CTXbank development).
- Install scripts verify the release's SHA-256 checksum and stop on mismatch.

### Fixed
- Concurrent saves lost data (12 parallel `ctx pause` runs left 1 checkpoint).
  All writers now share a lock.
- `ctx init --force` destroyed hand-written files. It now backs them up, and a
  plain `ctx init` restores missing files.
- `ctx audit --apply` overwrote hand-written text in `techContext.md` and
  `systemPatterns.md`. Generated text now lives in a marked block.
- `ctx pause` without `--focus` replaced the Focus with a placeholder, ignored
  a positional note, and could drop the note when a section was missing.
- `ctx resume` only echoed `activeContext.md`. It now prints a pickup brief and
  fails on a missing, empty or binary file.
- `ctx doctor` passed with missing or empty memory files.
- `ctx list --depth N` searched a directory called `N`.
- The status box was misaligned by multi-byte or long text.
- MCP: replies to notifications, fixed protocol version and `0.1.0` server
  version; `update_milestone` duplicated or malformed entries; empty writes
  were accepted.
- `ctx lint-memory --fix` reported success when the file was still over budget.
- Dashboard: empty file list on a fresh clone, oldest checkpoints in the graph,
  blank checkpoint labels, `vv` version, lint fix allowed over GET.
- Windows: atomic rename retries; the test suite no longer writes to the real
  project registry.
- The dashboard broke below tablet width. The sidebar now becomes a tab row,
  the graph scrolls in its own box and phone toasts no longer cover buttons.
- Checkpoint nodes in the graph read "0 lines".

### Changed
- New website at https://ctxbank.hamzicodes.me and no more old branding.
- README claims corrected (no rollback, no fixed 72-byte reply).
- The dashboard matches the website: light by default with an ink-blue dark
  mode, the notebook favicon and plain wording.

## v0.2.1 — 2026-11-14

### Changed
- **All frontends restyled to the Wavia "Marigold Market" theme** (Theme B,
  the Wavia engine brand layer): warm paper `#fff6e5`, burnt marigold
  `#b45309`, ink `#1c1408`, palm-green verified states, brass accents;
  Bricolage Grotesque display, Instrument Sans body, Space Mono mono.
  Applies to the local dashboard (light + dark act `#16120b`), the Connect
  website, and the VS Code extension webview. Retires the old VERTEX
  Soft Harbor palette everywhere.

## v0.2.0 — 2026-11-14

The "loop actually closes" release. v0.2.0 is the first version where the
workflow the README sells — pause at night, resume in the morning — works
end to end through the CLI alone, and where ingestion is safe to run from
scripts and agents.

### Fixed
- **Pause → resume loop closed.** `ctx pause` (and MCP `request_checkpoint`,
  `prompt-sync`, and the dashboard snapshot button) now write the checkpoint
  into `activeContext.md` — title stamp, Focus, and the Recent list (newest
  first, capped at 3) — so `ctx resume`, `ctx status`, `ctx list`, and the
  dashboard show what you actually paused on instead of the init template.
- **Ingest can no longer auto-confirm.** EOF or non-interactive stdin
  without `--yes` now aborts with a non-zero exit instead of silently
  applying the proposal. Scripts can gate on the exit code.
- **`ctx ingest <file> --yes` works in the documented order** (flags are
  now scanned position-independently; Go's flag package previously stopped
  parsing at the filename).
- **Ingest files notes where they belong.** A deterministic classifier
  routes decision-led notes to `decisionLog.md`, tech notes to
  `techContext.md`, architecture to `systemPatterns.md`, and product notes
  to `productContext.md` (previously everything landed in productContext).
- **Deduplication that actually dedupes.** Repeated lines inside one note,
  lines already recorded anywhere in the bank, and whole re-ingested notes
  are all dropped; re-ingesting the same file now reports "already present"
  and changes nothing.

- **MCP `append_memory_delta` corrupted the first heading** when called
  with no section: it built the header `"## "`, matched the prefix of
  `## Focus`, and inserted the delta between them. An empty section now
  appends at the end of the file, and named sections match whole heading
  lines only.
- **Corrupt manifest self-heals.** A checkpoint now rebuilds a corrupt or
  missing `manifest.json` from the files on disk instead of leaving it
  broken forever (`ctx doctor` still reports the corruption until then).

### Changed
- **Ingest never moves your original file.** It archives a *copy* under
  `research/archive/` and leaves the source in place.
- Audit `--apply` no longer writes empty sections; it states plainly when
  no manifests or components were detected.

### Repository
- Internal planning docs moved to `docs/internal/`; the VERTEX design
  system moved to `docs/design-system/`.
- `memory-bank/.state/` (checkpoints, manifest, dashboard token) is no
  longer tracked in git.

## v0.1.0 — 2026-09-05

Initial public release: 7-file memory bank, checkpoint engine, MCP agent
bridge with delta responses, local dashboard with per-project tokens,
brownfield audit, prompt-sync, and the VS Code extension.

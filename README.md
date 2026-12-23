# CTXbank

**Your AI forgets. Your repo doesn't.**

[![CI](https://github.com/hamziCodes/CTXbank/actions/workflows/ci.yml/badge.svg)](https://github.com/hamziCodes/CTXbank/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/hamziCodes/CTXbank)](https://github.com/hamziCodes/CTXbank/releases/latest)
[![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue)](LICENSE)

A local-first memory bank for AI coding sessions. Seven markdown files sit next to your code, and a fresh session reads them and carries on. No account, no cloud.

[Website](https://ctxbank.hamzicodes.me) · [Install](#quickstart-under-60-seconds) · [Usage](#usage-example) · [Changelog](CHANGELOG.md) · [Contributing](CONTRIBUTING.md) · [Security](SECURITY.md)

[![The CTXbank notebook: one tab for each of the seven memory files](docs/images/notebook.png)](https://ctxbank.hamzicodes.me)

---

## What is CTXbank? (The Simple Explanation)

If you use AI coding assistants like **Cursor, Claude Code, Antigravity, or VS Code**, you've probably noticed three frustrating problems:

1. **AI Amnesia:** When a chat gets too long, the AI forgets decisions you made an hour ago.
2. **Context Switching:** You take a break for a weekend, come back, and have no idea where you or the AI left off.
3. **Token Burn:** Every time an AI reads your entire codebase just to fix a single bug, you burn thousands of tokens on things that haven't changed.

**CTXbank solves this.** Think of it as a **universal save-state system and brain backup** for your project. It keeps a clean folder of notes called `memory-bank/`, tracks changes with safe snapshots, and tells your AI exactly what it needs to know—and nothing more.

---

## How It Works (In 3 Plain-English Concepts)

### 1. The Memory Bank (The Knowledge Base)
When you run `ctx init`, CTXbank creates a folder named `memory-bank/` with 7 simple markdown files:
- **`projectbrief.md`** — What are we building? (The core mission).
- **`productContext.md`** — Why does this exist and how should users experience it?
- **`systemPatterns.md`** — How is the code structured? (Architecture rules).
- **`techContext.md`** — What tech stack, libraries, and tools are we using?
- **`activeContext.md`** — What are we working on *right now*? (Kept short: under 150 lines).
- **`progress.md`** — What's done, what's in progress, and what's next?
- **`decisionLog.md`** — Why did we make key decisions? (Prevents circular debates).

### 2. The Checkpoint Engine (The Save Button)
Whenever you finish a task, want to switch git branches, or log off for the night, run:
```bash
ctx pause
```
CTXbank takes a snapshot of your git state, records your recent changes, creates a restore point, and writes your note and focus straight into `activeContext.md`. When you return, just run:
```bash
ctx resume
```
It prints a pickup brief: branch and commit, uncommitted files, last checkpoint, active context, milestones and recent decisions, so you (or a fresh agent) can carry on. It exits non-zero if the context file is missing, empty or not text.

### 3. The Agent Bridge (Zero Token Waste)
Instead of your AI re-reading hundreds of files on every message, CTXbank acts as a local server (using the Model Context Protocol / MCP). 
- If no files changed since the session last read them, the reply is a short `{"unchanged": true, "unchanged_files": [...]}` instead of the file contents.
- After a change, only the changed files are sent again.

---

## Quickstart (Under 60 Seconds)

### Step 1: Install CTXbank

Choose the easiest install method for your system:

#### Windows (PowerShell)
```powershell
irm https://raw.githubusercontent.com/hamziCodes/CTXbank/main/scripts/install.ps1 | iex
```

#### macOS & Linux (Terminal)
```bash
curl -fsSL https://raw.githubusercontent.com/hamziCodes/CTXbank/main/scripts/install.sh | sh
```

#### Go Developers
```bash
go install github.com/hamziCodes/CTXbank/cmd/ctx@latest
```

*(Or download the standalone `.zip` / `.tar.gz` for your OS directly from [GitHub Releases](https://github.com/hamziCodes/CTXbank/releases)).*

### Step 2: Initialize Your Project
Open a terminal in your project root and run:
```bash
ctx init
```
This generates your `memory-bank/` folder and setup rules for Cursor, Claude, and GitHub Copilot. Running it again only restores missing files. `ctx init --force` starts over and first copies your edited files to `memory-bank/.state/backups/`.

### Step 3: Scan an Existing Project (Optional)
If you already have code in your project, run:
```bash
ctx audit --apply
```
CTXbank will scan your dependencies, project structure, and exported functions, and automatically fill out `techContext.md` and `systemPatterns.md`. It writes inside a marked block, so your own text in those files stays.

---

## Usage example

Save where you are before you stop:

```bash
ctx pause "Paging is half done on GET /notes" --focus "Add paging to GET /notes"
```

Next session, you or your agent run `ctx resume` (output from a small demo project, trimmed):

```text
=== CTXbank Pickup Brief ===

Branch: master @ 803c0202 add notes endpoint
Uncommitted: 3 file(s)
   M main.go
   M memory-bank/activeContext.md
   M memory-bank/decisionLog.md
Last checkpoint: ckpt_20261223_075227 (2026-12-23 12:52)

# Active Context — updated ckpt_20261223_075227

## Focus

Add paging to GET /notes
```

---

## Everyday Commands Cheat Sheet

| Command | What it does |
|---|---|
| `ctx ui` (or `ctx dashboard`) | Launches this project's local web dashboard. Your project token is embedded in the URL — all API calls require it. |
| `ctx status` | Shows a clean terminal card with your git branch, dirty files, and current focus. |
| `ctx init [--force]` | Creates the memory bank. `--force` reinitializes and backs up edited files first. |
| `ctx pause ["note"] [--focus "…"]` | Saves a snapshot and writes the note into `activeContext.md`. Without `--focus`, the current Focus is kept. `ctx checkpoint` is the same command. |
| `ctx resume` | Prints the pickup brief for you or a fresh agent. |
| `ctx audit` | Scans your project structure, code symbols, and git history without changing code. |
| `ctx ingest <file.md> [--yes]` | Files a note where it belongs (decisions → `decisionLog.md`, tech → `techContext.md`, …), removes duplicates, and proposes the diff first. Your original file is never moved — a copy is archived. Non-interactive runs must pass `--yes`. |
| `ctx list [dir]` | Shows your recent CTXbank projects (or scans a directory for workspaces). |
| `ctx lint-memory` | Checks that your memory bank files aren't bloated (activeContext budget: 150 lines). `--fix` trims old entries and tells you if the file is still over. |
| `ctx prompt-sync` | Generates an AI directive prompt so your agent can populate the memory bank, then verifies the result. |
| `ctx doctor` | Self-check: binary, git, memory-bank health, manifest drift — plus the MCP snippet for your editor. |
| `ctx completion <shell>` | Prints shell completions (bash, zsh, fish, powershell). |
| `ctx token [--regenerate]` | Shows this project's dashboard token (paste it on the Connect page). |
| `ctx serve --mcp` | Starts the background server so AI tools can talk to CTXbank directly. |

---

## Interactive Visual Interfaces

CTXbank offers two rich, zero-learning-curve visual interfaces:

### 1. Local Web Dashboard (`ctx ui`)
One dashboard per project, running entirely on your machine. Run a single command in your terminal:
```bash
ctx ui
```

![The local dashboard showing the current focus, git state and line budget](docs/images/dashboard.png)

This instantly boots a local web dashboard (served directly from the static binary on `http://localhost:4242`) with:
- **Interactive SVG Architecture Graph:** Clickable nodes representing core components, test suites, and memory files with live line counts and status rings.
- **Visual Memory Cards:** Live preview and tabbed editor for all 7 memory bank files with real-time budget meter warning before hitting line limits.
- **Drag-and-Drop Ingestion:** Drop meeting notes, markdown brainstorms, or research documents into the browser to auto-deduplicate (SimHash) and merge into memory files.
- **Checkpoints:** create a snapshot and browse the history. Restoring from a snapshot is not built yet.

**Project tokens:** every project gets its own dashboard token — a private key printed by `ctx init` and retrievable anytime with `ctx token`. The dashboard requires it on every request, so a stray browser tab cannot read or change your memory bank without it. Paste the token on the [Connect page](https://ctxbank.hamzicodes.me/#connect) to open your local dashboard from the website. Lost it? `ctx token --regenerate` makes a new one.

**Dashboard extras:** a built-in **Guide** tab explains every view and command in plain English; if you open the dashboard URL without its `?token=…`, it asks for the token instead of showing a dead page. The footer shows your project path and `ctx` version — the Connect page uses that version to tell you when your `ctx` is too old to connect (update with `go install github.com/hamziCodes/CTXbank/cmd/ctx@latest`).

### 2. Native VS Code & Cursor Extension
Install the official extension directly in VS Code or Cursor — download the `.vsix` first (`code --install-extension` does not accept URLs):
```bash
curl -fsSL -o ctxbank.vsix https://github.com/hamziCodes/CTXbank/releases/download/v0.1.0/ctxbank-0.1.0.vsix
code --install-extension ctxbank.vsix
```
*(Or download `ctxbank-0.1.0.vsix` from [Releases](https://github.com/hamziCodes/CTXbank/releases/tag/v0.1.0) and run `Extensions -> Install from VSIX...`). This prebuilt package is version 0.1.0; newer extension changes are only in the source.*

**Features inside your IDE:**
- **Activity Bar Sidebar:** Dedicated CTXbank icon with 3 collapsible views:
  - **Active Focus:** Current task objective, token budget meter, and active branch.
  - **Memory Bank Files:** Direct file explorer with line counts and quick-edit actions.
  - **Checkpoints:** Snapshot history.
- **Status Bar Integration:** Shows current memory token health (`CTX: 48/150 lines`) right in your bottom status bar.
- **Visual Webview Panel:** Run `CTXbank: Open Visual Architecture Tree` to inspect your project's component tree right inside an editor tab.


---

## How to Connect Your AI Tools

Install `ctx` so it is on your `PATH`, then add this to the MCP configuration of your tool (Cursor, Claude Code, Antigravity and others). `ctx doctor` prints it with your project path filled in.

```json
{
  "mcpServers": {
    "ctxbank": {
      "command": "ctx",
      "args": ["serve", "--mcp"],
      "cwd": "/path/to/your/project"
    }
  }
}
```

---

## How CTXbank treats your files

- Writes are atomic: a temporary file is flushed to disk, then renamed over the old one.
- Writers (CLI, MCP server, dashboard) take a shared lock, so concurrent saves are not lost.
- `init --force` and `audit --apply` keep your hand-written text, as a backup or in place.
- `.state/` holds local tokens, checkpoints and backups, and ignores itself in git.

---

## Project status and limits

- Restoring from a checkpoint is not built yet. Checkpoints are a record, not a rollback.
- The prebuilt VS Code `.vsix` is version 0.1.0.
- The binaries are not code-signed. The install scripts check SHA-256 sums from the same release.

## Contributing and security

See [CONTRIBUTING.md](CONTRIBUTING.md) and the [code of conduct](CODE_OF_CONDUCT.md). Report vulnerabilities privately, as described in [SECURITY.md](SECURITY.md).

## License
MIT License. Free and open source for individual developers and teams.

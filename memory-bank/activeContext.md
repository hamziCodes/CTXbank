# Active Context — v0.3.0 audit and website remake (2026-12-22)

## Focus
v0.3.0 fixes (data safety, MCP protocol, dashboard security) and the new website in `website/` are on main.

## Recent (last 3 checkpoints)
- Audit fixes: bank write lock, init backup, audit keeps hand text, MCP handshake, ingest whitelist, HTML escaping in dashboard.
- Website rebuilt as one page with a notebook centrepiece; checked at 1280x720, 1366x768, 1440x900, 1920x1080 and 390x844.

## Public release pass (2026-12-23, v0.3.1)
- Repo was already public. History pattern scan found no keys or tokens; GitHub secret scanning: 0 alerts.
- Added SECURITY.md, code of conduct, README screenshots, CI e2e and installer jobs.
- Never push `preserve/claude-context` (local-only session notes).

## Next steps
1. Roadmap: restore from checkpoint; rebuild the VS Code .vsix (prebuilt is 0.1.0).

## Open decisions
- Keep or remove `docs/design-system/` (VERTEX toolkit, currently public under MIT).
- Old commits are authored "Kai"; history not rewritten.

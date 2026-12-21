# Active Context — v0.3.0 audit and website remake (2026-12-22)

## Focus
v0.3.0 fixes (data safety, MCP protocol, dashboard security) and the new website in `website/` are on main.

## Recent (last 3 checkpoints)
- Audit fixes: bank write lock, init backup, audit keeps hand text, MCP handshake, ingest whitelist, HTML escaping in dashboard.
- Website rebuilt as one page with a notebook centrepiece; checked at 1280x720, 1366x768, 1440x900, 1920x1080 and 390x844.

## Dashboard restyle (2026-12-22)
- `internal/ui/web` now matches the website; checked at 1280x720, 768x800 and 390x844, light and dark. Rebuild `ctx` to see it (assets are embedded).

## Next steps
1. Decide whether to tag v0.3.0 (latest GitHub release is still v0.2.1).
2. Run scripts/e2e-verify.sh and install.sh on Linux.
3. Roadmap: restore from checkpoint; rebuild the VS Code .vsix (prebuilt is 0.1.0).

## Open decisions
- Release tag for v0.3.0.

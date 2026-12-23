# Security Policy

## Supported versions

Only the latest release gets fixes.

## Reporting a vulnerability

Use [GitHub private vulnerability reporting](https://github.com/hamziCodes/CTXbank/security/advisories/new). Do not open a public issue with exploit details, tokens or private repository contents.

Please include the `ctx --version` output, your OS, and steps to reproduce. This is a one-maintainer project, so there is no guaranteed response time.

## What counts

- The dashboard (`ctx ui`): token bypass, reads or writes outside `memory-bank/`, script injection from project text.
- The MCP server (`ctx serve --mcp`): writes outside `memory-bank/`.
- The install scripts and release workflow.
- Data loss or corruption in memory files.

## Known limits

- The dashboard is plain HTTP on localhost, protected by a per-project token. It answers cross-origin requests from any site, so the token is what keeps them out. Do not share the URL that contains it.
- Release checksums come from the same release as the binaries, and binaries are not code-signed.
- Memory files are committed with your code. Do not write secrets into them.

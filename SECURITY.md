# Security Policy

## Reporting a vulnerability

Please report security vulnerabilities privately through a [GitHub Security Advisory](https://github.com/MorenoLand/Moreno.Mail/security/advisories/new). Include the affected commit or version, operating-system and WebView2 details, reproduction steps, and the impact. Do not publish credentials, private endpoint URLs, or an exploit before a fix is available.

If private advisories are unavailable, open a minimal GitHub issue without sensitive details and request a private follow-up.

## Scope and security notes

The supported implementation is the `features/wails3` branch. Security-relevant areas include the remote WebView page, the Wails raw bridge, the trusted local `op.txt` configuration, Windows `mailto:` registration, and the single-instance IPC file. The application intentionally preserves the original WebView certificate-error compatibility argument; configure it only with endpoints you trust.

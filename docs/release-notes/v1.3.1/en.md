### Fixed: missing Windows archives in v1.3.0
The v1.3.0 release was missing `codepic-windows-amd64.zip` and `codepic-windows-amd64-cjk.zip` — the CI step that collects artifacts had no explicit check for the file, and `fyne-cross` on this runner produced output that didn't match the expected name. The GUI for Windows was still available via the CLI executable, but the standalone archive was absent.

This release includes the correct Windows GUI archives for both editions. No code changes — this is a CI packaging fix only.
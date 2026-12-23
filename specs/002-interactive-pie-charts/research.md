# Research: Interactive Pie Charts

## Desktop runtime and photo protection

**Decision**: Retain Wails and WebView2. Use a dedicated local WebView2 profile and keep
analysis and chart state in memory. The user explicitly permits the runtime's profile files
and clarified that read-only means photo contents must not change.

**Rationale**: Microsoft's WebView2 documentation says each session has a user-data folder,
created on startup if absent, that requires read/write permissions. Wails v2.15.0 passes a
profile path and defaults to `%APPDATA%\[BinaryName.exe]`. The earlier absolute no-file-writes
interpretation is no longer the user's requirement.

**Alternatives considered**: A different UI stack was not selected; deleting the profile on
exit is unnecessary and may destroy data after an interrupted or shared session. Do not use
a profile belonging to another application.

**Sources**: [Microsoft WebView2 user-data folders](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/user-data-folder);
locally installed Wails v2.15.0 `pkg/options/windows/windows.go` and go-webview2 v1.0.22
`pkg/edge/chromium.go`.

## Operating-system timestamps

**Decision**: Permit OS-maintained access-time updates while prohibiting intentional photo
content or embedded-metadata changes. Verify photo hashes and paths, and observe actual
application writes; do not alter machine-wide settings.

**Rationale**: Windows last-access behavior depends on filesystem and system configuration;
the user clarified that unchanged photo contents are the read-only concern. On this machine,
the read-only `fsutil behavior query disablelastaccess` reported system-managed updates
enabled. This is not a guarantee about any specific volume or file.

**Alternative**: Disable access-time updates machine-wide. Rejected as unnecessary and
outside the application's control.

**Source**: [Microsoft fsutil behavior documentation](https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/fsutil-behavior).

## Offline operation

**Decision**: Bundle existing frontend assets and use locally available dependencies and
images. Require explicit errors for unavailable local prerequisites or network-backed inputs.
Verify zero external network attempts for the application and its runtime components; this
is a release gate, not a claim about the existing application.

**Rationale**: Microsoft documents offline WebView2 runtime distribution, but that does not
by itself establish that WebView2, the native picker, or other components make no external
requests. Wails v2.15.0's Windows request handling leaves non-asset-origin requests to
WebView2, so embedded assets alone do not prove the restriction. File dialogs, UNC paths,
mapped drives, cloud placeholders, and executable lookup also require careful local-only
handling before any network retrieval.

Microsoft documents that WebView2 collects required diagnostic data regardless of the
Windows diagnostic-data setting, and that crash dumps are sent to Microsoft by default.
It documents controls for SmartScreen and custom crash reporting, but does not establish
that these controls prevent every external network attempt or specify when required
diagnostic data is transmitted. Web-resource interception addresses page requests, not a
documented guarantee over runtime-internal traffic. These are unresolved feasibility
concerns for FR-015; do not assume the existing runtime is compliant.

**Alternative**: Block traffic with a firewall and call the application offline. Rejected:
blocked requests are still attempts and fail SC-006. Monitoring must include failed attempts.

**Sources**: [Microsoft WebView2 distribution documentation](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/distribution);
[WebView2 data and privacy](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/data-privacy);
[Web-resource request handling](https://learn.microsoft.com/en-us/microsoft-edge/webview2/how-to/webresourcerequested);
locally installed Wails v2.15.0 `internal/frontend/desktop/windows/frontend.go`.

### Implementation investigation: blocked

- The current packaging script invokes `wails build` without specifying a WebView2
  installation strategy. In Wails v2.15.0, the default is `download`: when the runtime is
  missing or outdated, the application may offer to download an installer. Wails also
  supports an `error` build strategy that reports a missing runtime instead. This addresses
  that installer path only; it does not establish zero runtime network attempts.
- The local Wails Windows implementation disables its SmartScreen feature by default using
  a WebView2 browser flag. Microsoft cautions against relying on browser flags in production.
  The installed Wails Windows options do not expose WebView2's custom crash-reporting
  setting, and the installed Go loader's environment options do not implement that setting.
- Microsoft documents required diagnostic collection and default crash-report transmission.
  No supported configuration has been established that prevents every external attempt.
  No desktop runtime was launched during this investigation, and no monitored isolated
  environment has been established. T002 remains incomplete; the offline gate is blocked.

**Additional sources**: [Microsoft WebView2 browser flags](https://learn.microsoft.com/en-us/microsoft-edge/webview2/concepts/webview-features-flags);
`scripts/package-windows.ps1` and locally installed Wails v2.15.0
`cmd/wails/flags/build.go`, `internal/wv2installer/download.go`,
`internal/wv2installer/error.go`, and `pkg/options/windows/windows.go`; locally installed
go-webview2 v1.0.22 `webviewloader/env_create_options.go`.

## Charts and aggregation

**Decision**: Keep Recharts and the existing Go distribution contract. Group numeric
measurements before formatting; render only positive-count pie categories; use an accessible
legend and text table. Keep selections in memory and reset them after every successful
analysis, including re-analysis of the same folder.

**Rationale**: This reuses the installed stack and existing counts, denominator, unknown
count, and issue reporting. Verify fractional and shutter-speed boundary precision against
actual metadata values rather than rounding them into an adjacent interval.

**Alternative**: Group already formatted labels in the frontend. Rejected because parsing
display strings can lose numeric precision and duplicate aggregation behavior.

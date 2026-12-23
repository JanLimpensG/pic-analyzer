# Quickstart: Interactive Pie Charts

This is a validation guide for the implemented feature, not a claim that the current
application already satisfies it. See the [interface contract](./contracts/desktop-interface.md)
and [data model](./data-model.md).

## Prerequisites

- Windows desktop with the existing Go, Node.js, Wails, WebView2, Recharts, and ExifTool
  dependencies already installed locally. Do not download dependencies during validation.
- A small local test-copy collection of Fujifilm RAF and JPEG images with known values,
  including fractional focal lengths, shutter-speed boundaries, and missing metadata.
  Do not transmit images or metadata to a service.
- A suitable local monitor that records attempted external network connections, including
  blocked attempts and activity attributable to WebView2 and other app components, plus
  application-initiated file writes. If unavailable, mark offline and write monitoring
  unverified; a firewall or an empty HTTP log alone is insufficient.
- A controlled test environment for connected and disconnected scenarios. Do not change
  shared machine-wide network or filesystem settings without authorization.

## Focused Checks

From the project directory, with all dependencies already cached:

```powershell
$env:GOPROXY = 'off'
$env:GOSUMDB = 'off'
$env:npm_config_offline = 'true'
go test ./...
npm --prefix frontend run build
```

These settings affect only the current shell. Disabling the Go checksum service here avoids
network requests; use only previously verified local dependencies. If dependencies are
missing, stop and report the failure rather than downloading them.

Tests should cover the specified range boundaries, fractional values, invalid and unknown
values, denominators, and one contribution per inspected image. Build success alone does not
verify native interaction, read-only behavior, or offline behavior.

## Desktop Walkthrough

1. In a controlled environment, record the test photos' paths and content hashes. Start
   monitoring before application startup, including its runtime components.
2. With no network connectivity, start the packaged application, select the local collection,
   and confirm the eight pie charts, their counts and percentages, and skipped-file reporting.
3. Hover and click slices; focus legend entries and activate them with Enter or Space. Verify
   pinned selection toggles and changes, no chart counts change, and all categories remain
   accessible. Re-analyze the same folder and a different folder to check reset; cancel a
   selection and check that the prior result remains.
4. Verify the specified boundary groups; check zero, partial, and all-unknown metadata.
   Unknown must be absent from a pie legend when its count is zero. An empty collection
   must show the empty state.
5. Shut down and compare photo paths and hashes. Confirm monitoring shows no writes to photo
   contents or other user data. WebView2 profile files and OS-maintained access-time updates
   are allowed; do not treat them as changed photo contents.
6. Repeat the runtime scenario with connectivity available under controlled monitoring.
   Confirm zero external communication attempts, including blocked attempts, from the app
   and attributable components. Verify unavailable network-backed inputs are reported
   without retrieval. Include a controlled application-component crash using test data,
   because WebView2 documents default crash-report transmission. A detected attempt or
   missing evidence fails the offline release gate.

No large fixtures or elaborate testing infrastructure are required. The native walkthrough,
runtime write monitoring, and both network scenarios remain unverified until actually run.

# Research: Multi-Brand Photo Analysis

## Metadata, formats, and samples

**Decision**: Extend the existing local ExifTool reader to request recorded lens
manufacturer alongside camera make and model. Keep `-config ""`, JSON long output,
`-n`, `SaveBin=1`, the stdin argument file, batched reads, path matching, per-image error
handling, and rational-exposure parsing. Verify compatible actual `FileType` values for
each extension rather than assuming all camera formats are represented identically.

**Rationale**: The bundled ExifTool 13.70 lists RAF, ARW, NEF, NRW, RW2, ORF, and JPEG
extensions. Read-only inspection of the user-authorized samples produced 9 JPEG, 9 RAF,
8 RW2, and 12 ORF records. Their recorded makes were `FUJIFILM`, `Panasonic`, and
`OLYMPUS IMAGING CORP.`; the latter must be recognized as Olympus, not discarded as an
unsupported or conflicting manufacturer. `LensMake` was present in 18 of 38 and
`LensModel` in 30 of 38; absence must remain unknown, not be filled from camera brand.
All 38 sampled exposures exposed rational values in this check. These observations are
not proof that other camera models or all manufacturer tags behave identically.

The current adapter checks `FileType` against the requested format and matches batched
records by source path. RAF, RW2, and ORF matched the requested types in the real samples;
real ARW, NEF, NRW, and new-brand JPEG files were not available. Synthetic cases should
verify intended matching and errors, while real-file compatibility for those formats
remains unverified until representative local files are available.

**Alternatives considered**: Implement separate proprietary parsers or fetch sample photos
online. Rejected: existing ExifTool handles these extensions, and the user requested a
local, read-only workflow without uploads/downloads.

## Manufacturer identity and equipment grouping

**Decision**: Normalize known camera-make aliases case-insensitively with surrounding
whitespace removed, including observed vendor strings and Panasonic/Lumix; do not use
arbitrary substring matches. Map each RAW extension to its expected supported brand for
conflict detection, without deriving a missing recorded make from that extension. Keep
camera and lens manufacturers separate, show a known model even when its manufacturer is
missing, and avoid repeating an already present manufacturer in a label.

**Rationale**: JPEG eligibility, RAW conflict reporting, brand distribution, and equipment
grouping need consistent identity. Distinct known manufacturers with equal model names
must remain separate; display labels and category identities must not accidentally merge.
The user explicitly selected the lens maker, not camera maker, for lens labels.

**Alternatives considered**: Prefix all lenses with the camera brand, or infer missing makes
from extension/model text. Rejected because both invent or misrepresent metadata.

## Chart and table interaction

**Decision**: Reuse the current distribution shape, chart component, keyboard legend, and
collection-version reset. Add one brand distribution. Keep an independent sort state per
chart and derive a separate table row list; sort by actual numeric share/count or label,
with label-ascending exact-tie resolution. Use semantic table heading controls and expose
the current direction via `aria-sort`.

**Rationale**: This preserves the existing pie order and pinned interaction while enabling
mouse, keyboard, and assistive-technology access. Percentage display rounding must not drive
the order, and positive Unknown participates like other rows.

**Alternatives considered**: Reorder the backend categories or the shared slice array.
Rejected because table interactions must not change the pie, legend, or other charts.

## Verification and runtime constraints

**Decision**: Use small standard-library Go tests and synthetic frontend interactions, plus
the authorized local sample collection read-only. Compare path sets and photo content hashes
before and after the local sample run, and report real versus synthetic coverage separately.
Retain existing stack and avoid new dependencies. Record missing native, traffic-monitoring,
and upload-prevention evidence explicitly.

**Rationale**: This covers the requested behavior proportionately for personal use without
sharing or modifying photos. Existing evidence does not establish that the desktop runtime
makes zero external network attempts; photo hashes alone cannot prove absence of uploads.
The user previously authorized chart implementation while the older offline gate remained
open. See [previous runtime research](../002-interactive-pie-charts/research.md).

**Alternatives considered**: A large camera fixture corpus, downloading representative RAWs,
or claiming offline compliance based on embedded assets. Rejected: unnecessary scope,
privacy/offline constraints, and insufficient evidence respectively.

# Research: Photo Ratings

## Embedded sources and interpretation

**Decision**: Inspect embedded `Rating` tags with group and duplicate identity preserved.
Use embedded `XMP-xmp:Rating` as the authoritative source when present. Otherwise use a
recognized embedded whole-star rating from `FujiFilm` or `Sony`. Per the user's explicit
clarification, ignore Nikon camera-specific and Windows/IFD0 ratings for now, including
nonzero values; if no other source is available those images are unrated. Repeated tags
within the authoritative source must agree; if no XMP exists, multiple recognized tags must
agree. A conflict, malformed value, unsupported rating-bearing group, or detectable
unreadable rating is invalid when it prevents a reliable determination, not unrated.
Lower-priority camera/EXIF values do not override an existing XMP rating. Invalid XMP is
not rescued by a lower-priority source. Missing recognized tags with no evidence of an
unreadable or unsupported rating are unrated.

**Rationale**: XMP's `Rating` is the metadata working group's required rating property
in the bundled ExifTool `MWG.pm`; an edit may coexist with an older camera value. ExifTool's
`XMP.pm` describes 0-5 and -1 for rejected; -1 is invalid for this feature, not unrated.
`Sony.pm` describes 0-5 and a special 4294967295 value; it is invalid. `Nikon.pm` contains
a 0-5 rating in one Nikon table, not a guarantee about every Nikon group. `FujiFilm.pm`
identifies an unsigned `Rating` but does not state its scale. `Exif.pm` identifies an
IFD0 `Rating`, but the bundled definition does not establish a scale. The user confirmed
that Fujifilm uses 0 for unrated and 1-5 for stars in their RAW and JPEG files, and directed
that Nikon camera-specific and Windows/IFD0 ratings be ignored and treated as unrated
for now. Other unverified rating sources remain invalid rather than being invented.
Do not treat `RatingPercent`, rejected flags, or an arbitrary tag merely named Rating as
an interchangeable star count.

ExifTool `-n -l -a -G1:4` preserves numeric values, long-format values and duplicate group
identities. Parse every candidate including `CopyN`, not only the first JSON key. Obtain
grouped ratings without changing the existing ungrouped metadata decoding and its
precedence: a separate read-only grouped pass per analysis batch is a straightforward
option. Propagate its process and record errors; don't report an unreadable record as
missing. Detectable rating-related warnings must not silently become No rating. Document
the unavoidable limitation that metadata corruption ExifTool does not expose cannot be
distinguished from missing metadata.

**Evidence and limits**: On 42 authorized local images, a read-only aggregate probe with
the production `-config` empty argument, `-n`, `-l`, `-a`, `-G1:4`, and `SaveBin=1`
found 18 FujiFilm, 4 Sony and 12 XMP rating tags, all numeric zero; four XMP tags had a
`Copy1` identity. No nonzero rating or conflicting values were verified with real files.
The probe did not modify files or disclose paths or individual metadata. It does not prove
every format's rating scale, precedence, corrupt-data detection, or native runtime behavior.
The bundled FujiFilm and EXIF tag lists give no scale for those tags; the Fujifilm mapping
is based on the user's confirmation, not nonzero sample evidence. XMP remains authoritative
when present, even when ignored Nikon or IFD0 tags coexist.

**Alternatives considered**: Ungrouped `-Rating` loses sources and duplicates; treating all
numeric tags identically or falling back from an invalid authoritative value can fabricate
a rating. Declaring all disagreements invalid would hide an embedded XMP edit whenever an
older camera default remains, so XMP is preferred. Sidecars and catalogs are out of scope.

## Filter calculation

**Decision**: Filter retained observations first by the selected rating and then by the
optional chart identity. Derive the source chart from the rating-only baseline and all
other charts from the intersection. Validate chart IDs against positive categories of
the original collection, even when the current baseline has zero of that category.

**Rationale**: This preserves independent filters, stable labels and category identities,
and enables clearing a now-empty chart selection. Zero denominators produce explicit empty
states, not fabricated percentages.

**Alternatives considered**: Recomputing buckets on each subset breaks stable labels and
range identities. Rejecting a previously valid category on rating change prevents clearing
the filter. Rereading photos is unnecessary.

## Desktop state and accessibility

**Decision**: Return a single revision-bound snapshot containing both criteria, counts and
all distributions. Initial successful analysis publishes a No rating snapshot with no
chart filter. While pending, block competing actions; commit controls and distributions
together only after success, and keep the previous state on errors or cancellation.
Provide named keyboard-operable stars and distinct Any and No rating states.

**Rationale**: A single committed snapshot avoids mixed selection and chart states; native
button semantics and explicit selected state do not rely on color.

**Alternatives considered**: Updating the UI optimistically risks inconsistent charts on
failure; conflating zero filled stars with Any violates the specification.

## Validation scope

**Decision**: Use a few focused Go tests and a synthetic UI walkthrough, with optional
read-only local sample checks. Keep dependencies offline and avoid new test frameworks.

**Rationale**: This matches the single-user personal-use scope while checking rating
semantics, intersection, zero counts, state preservation and no rereads. Synthetic UI or
photo hashes alone cannot establish native WebView2 offline or network behavior.

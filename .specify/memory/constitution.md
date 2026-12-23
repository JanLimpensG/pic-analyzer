<!--
Sync Impact Report
Version change: unratified scaffold -> 1.0.0
Modified principles: none (initial adoption)
Added sections: Core Principles, Application Constraints, Development Workflow, Governance
Removed sections: none
Follow-up TODOs: none
Remove this report before committing the amended constitution.
-->

# pic-analyzer Constitution

## Core Principles

### I. Single-User Simplicity

The application MUST serve a single user. Features and architecture MUST remain proportionate
to that purpose; multi-user accounts, collaboration, and related infrastructure MUST NOT be
introduced without amending this constitution.

### II. Read-Only Operation

The application MUST treat user data as read-only. It MUST NOT create, modify, move, or delete
image files or alter their metadata during analysis. Analysis MUST NOT modify other user data.

### III. Image Metadata Statistics

The application MUST read metadata from RAW and JPEG image files and present statistics derived
from that metadata. Features MUST support this purpose. Missing, unsupported, or unreadable
metadata MUST be handled explicitly rather than represented as fabricated values.

### IV. Complete Documentation

All code MUST be documented: modules, classes, functions, and non-obvious internal behavior
MUST have documentation appropriate to their language and purpose. Documentation MUST describe
interfaces, relevant inputs and outputs, and important constraints or failure modes, and MUST
be updated with the code it describes.

### V. Verifiable Correctness

Changes MUST be validated with tests or other documented checks appropriate to their behavior.
Metadata interpretation, statistics, read-only operation, and error handling MUST be covered
by focused checks when introduced or changed. Failures MUST be surfaced rather than silently
reported as successful analysis.

## Application Constraints

- The application MUST operate as a single-user, read-only image metadata statistics tool.
- RAW and JPEG support MUST be maintained; unsupported formats or metadata MUST be identified
  explicitly.
- Image contents and metadata MUST remain unchanged by application operations.

## Development Workflow

- Specifications, plans, and implementations MUST identify how they preserve read-only behavior
  and support the application's single-user purpose.
- Each change MUST include corresponding code documentation and focused validation.
- Reviews MUST check compliance with every applicable principle and record any unresolved issue.

## Governance

This constitution governs project specifications, plans, implementation, and review. An
amendment MUST document its rationale and impact, update this constitution, and be approved by
the project owner before adoption. Incompatible amendments MUST include a migration plan.

Constitution versions follow semantic versioning: MAJOR for backward-incompatible principle
removals or redefinitions, MINOR for new principles or materially expanded guidance, and PATCH
for clarifications or other non-semantic refinements. Every review MUST assess applicable
constitutional requirements; exceptions require an approved amendment rather than silent
noncompliance.

**Version**: 1.0.0 | **Ratified**: 2026-12-23 | **Last Amended**: 2026-12-23

# Changelog

All notable changes to sirena will be documented in this file.

## Unreleased

## v0.7.2 — 2026-12-04

- Accept fractions such as `.5` in diagram metadata and layout values.

## v0.7.1 — 2026-12-04

- Accept trailing commas in metadata, override, selector, and layout pin lists.
- Report source ranges for syntax errors and recover later declarations when possible.

## v0.6.1 — 2026-10-01

- Keep class and ER storyboard cards wide and tall enough for every authored state.
- Reserve relationship gutters for captions that grow in later states without changing actor positions.

## v0.6.0 — 2026-10-01

- Add line/scatter, radar and weighted DAG Sankey diagrams, with native Scene3D projections for line/scatter and radar.
- Import bounded Mermaid sequence, state, class and mindmap syntax with source diagnostics for unsupported constructs.
- Add stable SVG storyboards, shared chart domains, `sirena storyboard`, and warmed pipeline measurements with `sirena bench`.
- Reuse complete SVG label runs; the fixed 500-card fixture is 82% smaller and protected by a byte ceiling.
- Preserve authored identities alongside generated state/mindmap nodes; validate class members and clean obsolete generated storyboard frames on reruns.

## v0.0.1-internal — 2026-05-28

First internal release. IR frozen per ADR 0001.

### Added

- Tree-sitter grammar (gotreesitter-compiled) covering element/boundary/edge declarations, qualified identifier refs, view declarations with layout hints + budgets, `@override` annotations.
- Typed IR with byte-accurate `Range` provenance on every node.
- Canonical printer with round-trip + format-determinism laws.
- Workspace + symbol-table resolver, edge-target binding, fence-mode synthesis (self-contained / workspace-resolving).
- View evaluation pipeline (selection → collapse → expand → preset render defaults) and `ViewHash` for deterministic layout caching.
- Budget evaluator with four suggestion kinds and strict/permissive `Render` entrypoint.
- Round-trip mechanism for code-generated diagrams: ULID `EmitSIDs`, `Reconcile` with SID > source_ref > fuzzy > new precedence, `MergeOverride` for field-scoped overrides, `ReconcileWithOrphans` with configurable grace period.
- Diagnostic plumbing: `Document.Diagnostics()`, lint sub-package with 6 rules covering kind violations, refs, overrides, orphans, version skew.
- CLI: `sirena parse [--json]`, `sirena fmt [-w] [--check]`, `sirena lint`, `sirena new system|view`.
- 87-case conformance corpus with IR + format goldens.

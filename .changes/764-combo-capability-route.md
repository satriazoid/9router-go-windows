### Combo capability routing (vision vs text) and a `Coding` capability

- A combo can now opt into filtering its members by the request's modality,
  not only reordering them. New per-combo `capabilityRoute` flag, stored in the
  same `comboStrategies` row as `respectStoredOrder`; absent = old behaviour.
- `FilterByCapabilities` drops members that do not fit the turn:
  - a turn carrying a hard input capability (vision/pdf/audioInput/videoInput)
    keeps only members that satisfy every such capability;
  - a text-only turn keeps members flagged `Reasoning` or `Coding`.
  Rotation still runs first and an empty result falls back to the full member
  list, so a misconfigured combo degrades to the old reorder path.
- New `Coding` capability (`Capabilities.Coding`, `IsCodingModel`): explicit flag
  plus a segment-delimited name heuristic (`code`, `coder`, `codex`, `codestral`,
  ...). `llama-decode` is not matched. Serialized as `coding` in
  `/v1/models`; parsed from custom-model `caps["coding"]`.
- Dashboard: "Route by capability" checkbox on each combo card, persisted via
  `PATCH /api/settings`.
- Also fixes pre-existing markup breakage in `CreateComboModal.svelte` (invalid
  name regex class) and `ModelPickerModal.svelte` (unclosed backdrop `<div>`)
  that stopped the SPA from building.

Verified: `go build ./...`, `go test ./internal/handlers/chat/ -run
TestFilterByCapabilities`, `go test ./internal/providers/ -run TestIsCodingModel`,
`bunx tsc -b`, `bun run build` all pass.

Divergence from upstream `decolua/9router`: upstream only reorders by
capabilities (`reorderByCapabilities`); dropping members and the `Coding`
capability are local additions.

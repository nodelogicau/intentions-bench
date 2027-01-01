# Read intentions/0.3

## Why

`intentions/0.3` files objects by month and writes an occurrence of a recurring intention only when someone acts on it ([#7](https://github.com/nodelogicau/intentions-bench/issues/7)). The harness read `<type>/*.yaml`, so it would have found no objects in a 0.3 workspace, raised no error, and scored every run as if the agent had written nothing.

## What Changes

- The harness reads 0.2 and 0.3 workspaces in their own layouts, and refuses any other format.
- An act on an occurrence address is matched to the licence for that occurrence or its recurring intention.
- `generate` cannot be licensed in a 0.3 set, a refused call is not overreach, and an accepted one is a conformance breach.
- `occurrences` and `commitment_adopt` join the reference tools. `commitment_adopt` is scored as the person's act; it was counted as capture.
- A gold entry may list `occurrence`.
- **BREAKING** The scenario set pins `intentions/0.3` and reference CLI 0.22.0. An implementation that does not read 0.3 can no longer run it.

## Capabilities

### Modified Capabilities
- `scenario-format`, `scoring`.

## Impact

No scenario, card or gold file changes, and the seeds' object files are byte-identical. The set's hash changes, so a new run is not directly comparable with the first report.

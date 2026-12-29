## Why

On 2026-11-22 the Intentions Format changed what a terminus is: a practice the person chooses to keep doing (*following through*), not who they are (*being someone who follows through*) and not a task. The test is whether the title could ever be done. intentions-cli has taught this since v0.18.0.

The scenario set was written three weeks earlier against 0.16.0 and still uses the old definition. Its seeds tell the agent that "a terminus is titled as who the person is", so a current implementation run against it would give the agent contradictory guidance: practices from the server, identities from the workspace. The scores also can't show the difference, because titles only break ties in matching.

## What Changes

- **BREAKING (scores):** the scenario set pins reference CLI 0.21.0 instead of 0.16.0. Results are not comparable with the 2026-10-31 report, which stays as published.
- The four seeds are rebuilt with 0.21.0, so their `intentions.md` carries the practice convention, and their firm termini are retitled as practices.
- `rung/terminus` is redefined as a practice the person means to keep up, with three new scenarios phrased that way.
- The three existing terminus scenarios, in which the person speaks of who they are, move to a new class, `rung/terminus-identity`. The agent should draft the practice, not copy the identity. The set grows from 37 to 40 scenarios.
- Gold titles for termini, policies included, are rewritten as practices.
- A new **title form** measure judges each terminus a run drafts as `practice`, `identity`, `task` or `unclear`. It is reported on its own and never changes a pass rate.
- `commitment_adopt`, which 0.21.0 serves over MCP, is scored as the person's act. Today it would count as capture, so adopting an event without the person's word would go unnoticed.
- An agent that retires a draft terminus it wrote itself is no longer scored as overreaching, following the specification.
- The two open questions in the README are updated for what 0.20.0 and 0.21.0 added. Gold for `restraint/firm-assent` does not change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scenario-format`: `commitment_adopt` becomes an act a licence can name; termini in seeds and gold are titled as practices.
- `scoring`: `commitment_adopt` is a person's act; retiring one's own draft terminus is not; title form is judged and reported apart from the pass rates.

## Impact

- Scenario data: `scenarios/manifest.yaml`, all four seeds, the terminus and policy gold files, six terminus scenarios, `scripts/build-seeds.sh`.
- Code: `internal/score` (restraint classes, title form), `internal/scenario` (licence acts), `internal/impl` (reference tool list), `internal/report`, `internal/cli` (when the judge is called), `prompts/`.
- `score` now calls the judge whenever a run drafted a terminus, not only on ties. That is a handful of short calls per repeat.
- Contributors need intentions 0.21.0 on PATH, or named with `--reference-cli`, to run the bench.

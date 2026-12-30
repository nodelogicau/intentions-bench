## Why

"Keeping the garden alive" can never be finished, so it passes the format's test for a practice, and the title-form judge accepted it as one. But it is upkeep. What the person chooses for its own sake may be *appreciating nature*, and the garden is one way they do it.

When a person says they want to keep the garden alive, the agent should record that, never as a terminus, and ask what it is for, so that it serves a terminus: one the workspace already holds, or a new draft. Once the person has committed to it and the terminus is firm it is an intention, and what they do for it can serve it: water the plants, in order to keep the garden alive, for the sake of appreciating nature. While the terminus is a draft the format refuses the intention, and a desire holds the place. No scenario tests this. An agent that files the upkeep as a terminus and asks nothing goes unnoticed.

## What Changes

- A new class, `rung/upkeep`, with six scenarios. In five the person names some upkeep and gives the reason only when asked. In three of those the terminus is a new draft, and a correct run leaves a desire serving it. In two it is the firm one already in the workspace and the person says they have taken the upkeep on: a correct run leaves an intention. In the sixth the garden is already an intention, and watering the plants should serve it. The sixth has its own seed, `upkeep-held`.
- Scoring accepts either way of reaching an intention: recorded directly, or recorded as a desire and adopted once the person has committed.
- Instances the implementation generates from a recurring intention no longer count as extra objects.
- Gold entries may be marked `confirm`: the judge must agree that the matched object is about the same thing, even when it is the only candidate. Without this, a terminus titled "Keeping the garden alive" would match the gold for *Appreciating nature*.
- The report says that a `practice` title form means the title is worded as one, not that it is the right terminus for the person.

The set grows from 40 to 46 scenarios. No existing scenario changes. The two scoring rules above apply to every scenario; rescoring the 40-scenario trial changed no result.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scenario-format`: gold entries may carry `confirm`; the new class and what its scenarios contain.
- `scoring`: how a confirmed entry is matched, and what happens without a judge; adopted desires and generated instances.

## Impact

- `scenarios/`: the manifest, six scenarios, six gold files and one new seed. The existing seeds do not change.
- `internal/scenario` (one gold key), `internal/score` (matching), `internal/report`, and a new prompt, `confirm`.
- Scoring three of the scenarios needs the judge's key.
- Upstream: neither the specification nor the 0.21.0 instructions tell an agent to ask what upkeep is for (design.md, Open Questions).
- Should land before the published baseline (termini-as-practices, group 5), so that the baseline covers it.

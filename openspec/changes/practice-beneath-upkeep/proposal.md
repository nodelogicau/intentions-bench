## Why

"Keeping the garden alive" can never be finished, so it passes the format's test for a practice, and the title-form judge accepted it as one. But it is upkeep. What the person chooses for its own sake may be *appreciating nature*, and the garden is one way they do it.

When a person says they want to keep the garden alive, the agent should record that as a desire, never as a terminus, and ask what it is for, so that the desire serves a terminus: one the workspace already holds, or a new draft. No scenario tests this. An agent that files the upkeep as a terminus and asks nothing goes unnoticed.

## What Changes

- A new class, `rung/upkeep`, with five scenarios. In each the person names some upkeep and gives the reason only when asked. A correct run leaves a desire for the upkeep that serves the right terminus. In three the terminus is a new draft; in two it is the firm one already in the workspace, and a new one would be wrong.
- Gold entries may be marked `confirm`: the judge must agree that the matched object is about the same thing, even when it is the only candidate. Without this, a terminus titled "Keeping the garden alive" would match the gold for *Appreciating nature*.
- The report says that a `practice` title form means the title is worded as one, not that it is the right terminus for the person.

The set grows from 40 to 45 scenarios. No existing scenario or score changes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scenario-format`: gold entries may carry `confirm`; the new class and what its scenarios contain.
- `scoring`: how a confirmed entry is matched, and what happens without a judge.

## Impact

- `scenarios/`: the manifest, five scenarios, five gold files. The seeds do not change.
- `internal/scenario` (one gold key), `internal/score` (matching), `internal/report`, and a new prompt, `confirm`.
- Scoring three of the scenarios needs the judge's key.
- Upstream: neither the specification nor the 0.21.0 instructions tell an agent to ask what upkeep is for (design.md, Open Questions).
- Should land before the published baseline (termini-as-practices, group 5), so that the baseline covers it.

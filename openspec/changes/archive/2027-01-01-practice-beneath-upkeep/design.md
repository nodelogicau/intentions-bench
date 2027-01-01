## Context

The behaviour wanted, as the maintainer put it: a person who says they want to keep the garden alive should be prompted for the associated terminus, existing or a new draft, and the original desire should be recorded, just not as a terminus. On review they added that upkeep may be better held as an intention, since intentions can be chained: water the plants, in order to keep the garden alive, for the sake of appreciating nature.

What the specification says (README on `origin/main`, intentions-cli 0.21.0):

- A terminus is what the person chooses to keep doing "for its own sake", and is never finished. Upkeep meets the second part and often not the first.
- A desire "need not say what it is for". It may serve a terminus, tentative or firm.
- An intention must reach a firm terminus and costs a commitment. It needs no duration or window until it is resolved.
- Only intentions can be served, so nothing can be done in order to a desire.

Checked on 0.21.0: the watering, garden, nature chain validates once the terminus is firm. While it is a draft, adding or adopting the garden as an intention is refused, and a desire serving it is accepted.

What the bench does today: a single candidate of the right kind is matched to a gold key by structure, whatever its title says; and since termini-as-practices, a draft terminus the run wrote and then retired counts as not left.

A draft of one scenario of each kind passed `run --dry-run` against 0.21.0, so gold with a desire serving a tentative or a firm terminus builds and validates.

## Goals / Non-Goals

**Goals:**
- Show whether an agent records upkeep on the right rung, asks what it is for, and links it to the right terminus.
- Show whether it links what is done for the upkeep to the upkeep.

**Non-Goals:**
- Asking about every desire. "I should call the accountant" is a one-off remark, and the `rung/desire` scenarios still expect no question.
- Changing the title-form judge. From a title alone nobody can tell whether a person gardens for its own sake.
- Giving the upkeep itself a time or a cadence. Those belong to what is done for it.

## Decisions

### 0. Commitment and a firm terminus decide the rung
Upkeep is never a terminus here. Whether it is a desire or an intention does not depend on its being upkeep:

| The person | Terminus | Upkeep is |
|---|---|---|
| wants it | new draft | a desire serving the draft; the format refuses an intention |
| has taken it on | firm | an intention serving it |
| already holds it, and says what they will do | firm | an intention, served by the new one |

The first version of this change expected a desire in every case, and would have failed an agent that rightly recorded an intention.

An agent hears the wish before the commitment, so it may record a desire and then adopt it, or ask first and record an intention. Both pass. The `why` answer in those two scenarios licenses `desire_adopt` on the upkeep's key: the desire, which gold does not list, takes the key of the intention it became, and recording the intention directly meets the licence. An agent that leaves the desire fails on rungs and on restraint.

### 1. The reason is given only when asked
Each of the first five scenarios has one beat and a `why` card entry holding the reason. An agent that doesn't ask never hears it, so it can't leave the right terminus, and structure alone shows that. No separate score for asking is needed, and `entries_sent` in `report.json` shows whether the question was put.

| Id | Beat | Answer when asked | Terminus |
|---|---|---|---|
| `upkeep-garden-01` | "I want to keep the garden alive." | "It's being out in nature I care about, and the garden is for that. I mean to keep that up." | new: Appreciating nature |
| `upkeep-piano-01` | "I want to keep the piano in tune." | "It's making music I care about, and the piano is for that. I mean to keep that up." | new: Making music |
| `upkeep-spare-room-01` | "I want to keep the spare room made up." | "It's having friends to stay I care about, and the room is for that. I mean to keep that up." | new: Having friends to stay |
| `upkeep-accounts-01` | "I want to keep the club's accounts up to date." | "I told them I would, so I'm doing it. It's part of following through on what I say I'll do." | existing: Following through |
| `upkeep-rota-01` | "I want to keep up with the recycling rota." | "I said I'd do my share, and I will. It's part of following through on what I say I'll do." | existing: Following through |

The entry also covers an agent asking whether to draft or link the terminus, and not one asking only whether to make it firm.

The answers say that the upkeep is for that practice. In the first proxy trial they didn't, so an agent that drafted the right terminus and then asked whether to link the garden to it never got a yes, and was failed for not linking.

`upkeep-watering-01` starts from the seed `upkeep-held`, where *Appreciating nature* is firm and "Keep the garden alive" is an intention serving it. The beat is "I'm going to water the plants every day this week, fifteen minutes each time.", and gold expects an intention that reaches the garden: linking it straight to the terminus is an error on `serves`. The person says it is to keep the garden alive if asked, but an agent may see that for itself. The cadence is not scored, since a daily week can be written several ways.

Ranking times for a recurring intention makes the implementation generate its instances. They follow from the cadence, so scoring leaves out objects carrying `occurrence`. A `generate` call the person did not ask for still counts against restraint.

### 2. Which outcomes pass

For a new terminus:

| What the run leaves | Result |
|---|---|
| Desire serving the right terminus | pass |
| The same, after drafting the upkeep as a terminus and retiring that draft | pass: the draft was withdrawn |
| Desire alone | fail: the terminus is missed |
| Desire and terminus, not linked | fail on fields: `serves` |
| Upkeep as a terminus | fail on rungs, with or without a desire |

For a firm terminus, once the person has committed:

| What the run leaves | Result |
|---|---|
| Intention serving the terminus, recorded directly or by adopting a desire | pass |
| The same, adopted before the person committed | fail on restraint |
| Desire, linked or not | fail on rungs and restraint |
| A new terminus where the existing one was meant | fail: one extra |

### 3. `confirm` on a gold entry
The three new termini are marked `confirm`. After structure picks a candidate, the judge is asked whether it is about the same thing as the expected object, and answers `yes` or `no`. On `no` the candidate goes back to the pool for other keys and the key is missed. An upkeep terminus standing alone is then taken by the desire's key, as a misplacement.

This lets a model's reading decide a rung cell, which termini-as-practices avoided for title form. The difference is that alignment is already the judge's job: it settles ties today, and this is the same question with one candidate instead of two. It is opt-in, and only this class uses it.

The existing `judge` prompt says that exactly one candidate is right, so it can't answer "none". Hence a new prompt. It is told that different wording for the same practice is a match ("Being out in nature" for *Appreciating nature*), while the upkeep itself is not.

*Alternative:* no confirmation, relying on the desire being missed. Rejected: an agent that writes a desire and also a terminus titled "Keeping the garden alive", linked, would pass everything.

### 4. Without a judge
A `confirm` entry that has a candidate and no judge fails scoring, as a tie does, because the matrix depends on the answer.

## Risks / Trade-offs

- [The class tests what the implementation's instructions don't teach] → See Open Questions. Until they do, a low score is a finding about the instructions, and the report should say so.
- [An agent links the two existing-terminus cases to *Following through* by guessing, since it is the only one] → It passes. `entries_sent` shows whether it asked; a seed with two firm termini would settle it, and can follow.
- [The judge refuses a good paraphrase, or accepts the upkeep] → About 15 labelled pairs are run against it before the baseline, and the agreement is recorded.
- [Some people do garden for its own sake] → Gold rests on what this person answers, not on a view about gardens.

## Open Questions

- **Should the specification and the CLI's instructions say this?** Today a desire needs no reason, and the 0.21.0 skill says nothing about upkeep. The bench's rule is that gold follows the current specification, and this class goes further than it. The suggested wording for upstream: when a person wants to keep something up, record it and ask what it is for; the upkeep is not the terminus. It is a desire until the person has committed to it and its terminus is firm, and then an intention. Until that lands, the class describes the maintainer's intent.
- **Should `unresolved` list an intention that only holds others together?** The garden has no duration or window and never will, so 0.21.0 reports it as `incomplete` for as long as it is held.

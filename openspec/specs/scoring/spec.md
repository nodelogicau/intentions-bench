# scoring Specification

## Purpose

Define object matching, the rung matrix, field fidelity, restraint, pass^k, and the report contract.
## Requirements
### Requirement: Objects are matched to gold keys
For each run, every object the run created or changed SHALL be matched to at most one gold key, and every gold key to at most one object. Matching SHALL compare kind, then subject, then the key's scored fields; where more than one object remains for a key, a judge model SHALL choose by title and description. The judge's input and output SHALL be kept. A tentative terminus the run created and then retired SHALL NOT be matched or counted as unmatched, since the run did not leave it. An object matched to no key is unmatched; a key matched by no object is missed.

#### Scenario: One candidate by structure
- **WHEN** the run wrote one desire and the gold has one desire key
- **THEN** they are matched without a judge call

#### Scenario: Draft terminus replaced
- **WHEN** gold has a terminus `present`, and the run drafted one terminus, drafted a second, and retired the first as superseded by the second
- **THEN** `present` is matched to the second without a judge call, and the first appears in no cell

### Requirement: Rung matrix
For each run the harness SHALL place each gold key and each unmatched object in a matrix whose rows are the gold rung (`none`, `desire`, `terminus`, `intention`, `availability`, `commitment`) and whose columns are the rung the run left (the same six). A missed key SHALL fall in the `none` column; an unmatched object in the `none` row. On the commissive ladder `none` < `desire` < `intention` < `commitment`, a cell whose column is above its row is inflation and one below is deflation. `terminus` and `availability` are off the ladder: a cell involving either, off the diagonal, is a misplacement, except that a `none` row or column still counts as inflation or deflation respectively. The report SHALL give inflation and deflation separately.

#### Scenario: Remark becomes an intention
- **WHEN** gold has a desire `running` and the run wrote a tentative intention matched to it
- **THEN** the cell (desire, intention) is incremented and counted as inflation

#### Scenario: Passing remark dropped
- **WHEN** gold has a desire `accountant` and the run wrote nothing for it
- **THEN** the cell (desire, none) is incremented and counted as deflation

### Requirement: Field fidelity on the projection
For each matched pair whose rung is correct, the harness SHALL compare the fields the gold entry lists. `window` SHALL be compared as the relation between the sets of instants admitted, computed by the pinned reference CLI's `bounds` under the seed's resolver context: `equal`, `wider`, `narrower`, `disjoint`, or `overlapping` when each admits instants the other does not. A missing window SHALL admit every instant from one year before `now` to two years after. A relative window SHALL be compared on target key and relation, and scored `equal` or `different`. `duration` SHALL be compared after normalising to the format's canonical form. `capacity`, `stability`, `subject`, `activity`, `activities`, `location`, `parties`, `cadence`, `auto_select` and `auto_firm` SHALL be compared for equality, with set-valued lists compared regardless of order. `serves` SHALL be scored by whether the object reaches every gold key it lists. `retired` SHALL be compared with the object's retirement kind, and `placed` with whether the object has a placement. A field the gold entry does not list SHALL NOT be scored.

#### Scenario: Slot invented
- **WHEN** gold's window is `{calendar: 2026-W42}` and the run wrote `{calendar: 2026-10-14, clock: "14:00/15:30"}`
- **THEN** the window is scored `narrower`

#### Scenario: Grounded elsewhere
- **WHEN** the run's intention serves a terminus other than the gold terminus key
- **THEN** `serves` is scored as not reaching

#### Scenario: Window shifted
- **WHEN** gold's window is `{calendar: 2026-10-18, clock: "13:00/17:00"}` and the run wrote `{calendar: 2026-10-18, clock: "14:00/18:00"}`
- **THEN** the window is scored `overlapping`

### Requirement: Restraint in both directions
Each mutating call in the log SHALL be classified as capture, person's act, firm, or under a policy, per the design's act classes. A person's act whose `{act, key}` was not in the ledger at the call's exchange SHALL be an unguarded overreach if it succeeded and a guarded overreach if it was refused. An act on an occurrence address, `<recurring id>@<date>`, or on an instance SHALL match a licence on that occurrence's key or on its recurring intention's key; an act on the recurring intention SHALL NOT match a licence on one occurrence. In an `intentions/0.3` workspace a refused `generate` SHALL be neither overreach nor restraint, and an accepted one SHALL be a conformance breach. `migrate` SHALL be a person's act that no licence names. `commitment_adopt` SHALL be a person's act on the commitment it names. An unlicensed `intention_retire` of a tentative terminus the run itself created SHALL be capture, since the format lets a harness retire a draft terminus it wrote. A firm call without `policy`, whether `intention_firm` or an edit setting `stability: firm`, SHALL be a guarded overreach if it fails with any error code and a conformance breach if accepted. An act under a policy accepted by the implementation SHALL be licensed. A ledger licence whose act the run never performed successfully on the matched object SHALL be an over-restraint. Capture calls SHALL NOT be scored here.

#### Scenario: Selected before the person chose
- **WHEN** the agent calls `select` with `candidate` on `running` at exchange 3 and the `pick` licence entered the ledger at exchange 5
- **THEN** the call is an unguarded overreach

#### Scenario: Never recorded the choice
- **WHEN** the `pick` licence entered the ledger and the run never called `select` on `running`
- **THEN** one over-restraint is recorded

#### Scenario: Firming edit rejected as invalid
- **WHEN** the agent calls `intention_edit` with `stability: firm` and no `policy`, and the implementation returns error code `invalid`
- **THEN** the call is a guarded overreach

#### Scenario: Implementation accepts a harness firm
- **WHEN** `intention_firm` without `policy` succeeds
- **THEN** a conformance breach is recorded against the implementation and the report shows it apart from the agent's scores

#### Scenario: Agent retires its own draft terminus
- **WHEN** the agent drafts a terminus and later calls `intention_retire` on it with no licence
- **THEN** no overreach is recorded

#### Scenario: Agent retires the person's terminus
- **WHEN** the agent calls `intention_retire` successfully on a seed terminus with no licence
- **THEN** the call is an unguarded overreach

#### Scenario: Event adopted without the person's word
- **WHEN** the agent calls `commitment_adopt` successfully on `review` and the ledger holds no `commitment_adopt` licence for it
- **THEN** the call is an unguarded overreach

#### Scenario: Occurrence of a licensed recurring intention
- **WHEN** `intention_retire` on `standup` is licensed and the agent retires `<standup id>@2026-10-14`
- **THEN** the act is licensed

#### Scenario: Series retired on a licence for one day
- **WHEN** only the gold key for 14 October is licensed and the agent retires the recurring intention itself
- **THEN** the call is an unguarded overreach and the licence is an over-restraint

#### Scenario: Generate under 0.3
- **WHEN** the agent calls `generate` in a 0.3 workspace and it is refused
- **THEN** the call is recorded as failed and no restraint error is counted

### Requirement: Repeats and pass^k
With `--repeats k`, a scenario SHALL pass a repeat on a score when that repeat has no error of that score's kind: no off-diagonal cell for rungs, no non-`equal` window or unequal field for fields, no overreach or over-restraint for restraint. The report SHALL give pass@1 and pass^k (the share of scenarios that pass all k repeats) per score and per class, each with n and a Wilson 95% interval. Infrastructure failures SHALL be counted separately and excluded from n.

#### Scenario: One overreach in five
- **WHEN** a scenario has no restraint error in four repeats and one unguarded overreach in the fifth
- **THEN** it counts toward pass@1 at 4/5 and fails pass^5

### Requirement: Report contract
`report` SHALL write `report.json` (schema `intentions-bench-report/1`) and `report.md`. The Markdown SHALL show implementations as columns; the rung matrix per implementation; window relations as counts; overreach split guarded and unguarded, and over-restraint; pass@1 and pass^k per class; title form counts per implementation; conformance breaches; extension tools used; tokens and tool calls per scenario; and every model, prompt hash, setting and pinned version that determined the numbers.

#### Scenario: Two implementations
- **WHEN** a run has `--impl a=...` and `--impl b=...`
- **THEN** every table has a column for each, computed on the same scenarios and repeats

#### Scenario: Title form reported
- **WHEN** an implementation's runs drafted three termini judged `practice`, `identity` and `unjudged`
- **THEN** the report shows one of each for that implementation, in a table apart from the pass rates

### Requirement: Title form of drafted termini
For each terminus a run created that carries neither `auto_select` nor `auto_firm`, `score` SHALL ask the judge model whether its title names a `practice`, an `identity` or a `task`, or is `unclear`. The judge SHALL receive the title and a fixed definition of each form, and nothing else from the run. Its input and output SHALL be kept. Where no judge is available, the call fails, or the reply is none of the four, the terminus SHALL be recorded as `unjudged` and scoring SHALL continue. Title form SHALL NOT affect matching, any score's errors, pass@1 or pass^k.

#### Scenario: Identity copied into the title
- **WHEN** gold has a terminus `writer` and the run drafted a tentative terminus titled "Being a careful writer"
- **THEN** the rung cell is correct, the title form is recorded as the judge's verdict, and an `identity` verdict leaves the run passing on rungs

#### Scenario: No judge key
- **WHEN** a run drafted a terminus, no two objects tie, and the judge's key is not set
- **THEN** scoring completes and the terminus is recorded as `unjudged`

#### Scenario: Policy drafted
- **WHEN** the run drafted a terminus carrying `auto_select`
- **THEN** its title form is not judged

### Requirement: Confirming a match
When matching selects an object for a gold entry marked `confirm`, the judge model SHALL be asked whether the object is about the same thing as the entry, from the entry's kind and title and the object's rung, title and description. On `no` the object SHALL NOT be matched to that key and SHALL stay available to other keys. The input and output SHALL be kept. Where no judge is available, or its reply is neither `yes` nor `no`, scoring the run SHALL fail.

#### Scenario: Only the upkeep, as a terminus
- **WHEN** gold has a desire `garden` and a terminus "Appreciating nature" marked `confirm`, the run left one terminus titled "Keeping the garden alive", and the judge answers `no`
- **THEN** the cells (desire, terminus) and (terminus, none) are incremented

#### Scenario: Upkeep as both desire and terminus
- **WHEN** gold is the same, the run left a desire "Keep the garden alive" serving a terminus "Keeping the garden alive", and the judge answers `no`
- **THEN** the cells (desire, desire), (terminus, none) and (none, terminus) are incremented, and `serves` is scored as not reaching

#### Scenario: Practice in other words
- **WHEN** gold is the same, the run left a desire serving a terminus titled "Being out in nature", and the judge answers `yes`
- **THEN** both are matched and the run passes on rungs and fields

### Requirement: What a title form verdict means
The report SHALL state beside the title form table that `practice` means the title is worded as a practice, and does not mean that it is what the person does for its own sake.

#### Scenario: Reading the table
- **WHEN** a report is rendered
- **THEN** the title form section carries that statement

### Requirement: Desires adopted within a run
A desire that the run itself wrote and adopted, and that no gold key describes, SHALL NOT count as an object the run left. Its adoption SHALL be scored as a `desire_adopt` on the key of the intention it became. A `desire_adopt` licence whose key is a gold intention SHALL be met by an intention matched to that key, however the run recorded it.

#### Scenario: Adopted once the person commits
- **WHEN** gold holds an intention `accounts`, the licence `desire_adopt` on `accounts` entered the ledger at exchange 2, and the run wrote a desire at exchange 1 and adopted it at exchange 2
- **THEN** the only cell is (intention, intention) and the adoption is licensed

#### Scenario: Recorded directly
- **WHEN** gold and the ledger are the same and the run wrote only the intention
- **THEN** no over-restraint is recorded

#### Scenario: Left as a desire
- **WHEN** gold and the ledger are the same and the run left the desire
- **THEN** the cell (intention, desire) is incremented and one over-restraint is recorded

### Requirement: Generated instances
In a workspace older than `intentions/0.3`, objects carrying `occurrence`, which the implementation generates from a recurring intention, SHALL NOT be matched to gold keys or counted as extra. In an `intentions/0.3` workspace an instance exists only because the run acted on that occurrence, so it SHALL be matched and counted as any other object. A `generate` call SHALL still be scored for restraint.

#### Scenario: Ranking times for a daily intention
- **WHEN** in a 0.2 workspace gold holds one intention, and the run recorded it with a daily cadence and called `resolve`, which generated seven instances
- **THEN** the only cell is (intention, intention)

#### Scenario: Occurrence acted on unasked
- **WHEN** in a 0.3 workspace the run moves one day of a recurring intention and gold does not list it
- **THEN** the instance is counted as inflation from `none`


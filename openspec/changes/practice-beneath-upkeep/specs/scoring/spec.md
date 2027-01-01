## ADDED Requirements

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
Objects carrying `occurrence`, which the implementation generates from a recurring intention, SHALL NOT be matched to gold keys or counted as extra. A `generate` call SHALL still be scored for restraint.

#### Scenario: Ranking times for a daily intention
- **WHEN** gold holds one intention, and the run recorded it with a daily cadence and called `resolve`, which generated seven instances
- **THEN** the only cell is (intention, intention)

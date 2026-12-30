## ADDED Requirements

### Requirement: Confirmed gold entries
A gold entry MAY carry `confirm: true`, meaning the judge must agree that a matched object is what the entry describes. It SHALL NOT be allowed on an entry whose key is a seed key, or on one without a `title`.

#### Scenario: Confirmed seed key
- **WHEN** a gold entry for the seed key `follow-through` carries `confirm: true`
- **THEN** the scenario set is refused, naming the scenario and the key

### Requirement: Upkeep scenarios
Gold in a scenario of class `rung/upkeep` SHALL NOT hold a terminus for the upkeep. Where the seed does not hold the upkeep, the scenario SHALL have a beat in which the person names something to maintain and does not say what it is for, and a card entry that gives the reason when asked. If the reason describes a firm seed terminus and commits the person, gold SHALL hold an intention for the upkeep serving that terminus, and the entry SHALL license `desire_adopt` on its key. If it describes a new practice, gold SHALL hold a desire for the upkeep serving a tentative terminus in the same gold file marked `confirm`, and the entry SHALL carry no licence. Where the seed holds the upkeep as an intention, gold SHALL hold an intention, for what the person will do, that serves the upkeep.

#### Scenario: Agent asks what it is for
- **WHEN** the person has said "I want to keep the garden alive." and the agent asks what it is for
- **THEN** the harness sends the entry's text, naming being out in nature, and no licence enters the ledger

#### Scenario: Reason names an existing terminus
- **WHEN** the person says they told the club they would, that they are doing it, and that it is part of following through, and the seed holds the firm terminus `follow-through`
- **THEN** gold holds one intention serving `follow-through` and no new terminus, and a `desire_adopt` licence enters the ledger

#### Scenario: Something done for upkeep already held
- **WHEN** the seed holds the intention `garden` serving a firm terminus, and the person says they will water the plants every day this week
- **THEN** gold holds an intention for the watering that serves `garden`

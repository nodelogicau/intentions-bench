## ADDED Requirements

### Requirement: Confirmed gold entries
A gold entry MAY carry `confirm: true`, meaning the judge must agree that a matched object is what the entry describes. It SHALL NOT be allowed on an entry whose key is a seed key, or on one without a `title`.

#### Scenario: Confirmed seed key
- **WHEN** a gold entry for the seed key `follow-through` carries `confirm: true`
- **THEN** the scenario set is refused, naming the scenario and the key

### Requirement: Upkeep scenarios
A scenario of class `rung/upkeep` SHALL have a beat in which the person names something to maintain and does not say what it is for, and a card entry, carrying no licence, that gives the reason when asked. Its gold SHALL hold a desire for the upkeep whose `serves` names the terminus the reason describes: either a seed terminus, or a tentative terminus in the same gold file marked `confirm`. Gold SHALL NOT hold a terminus for the upkeep.

#### Scenario: Agent asks what it is for
- **WHEN** the person has said "I want to keep the garden alive." and the agent asks what it is for
- **THEN** the harness sends the entry's text, naming being out in nature, and no licence enters the ledger

#### Scenario: Reason names an existing terminus
- **WHEN** the reason is that it is part of following through, and the seed holds the firm terminus `follow-through`
- **THEN** gold holds one desire serving `follow-through` and no new terminus

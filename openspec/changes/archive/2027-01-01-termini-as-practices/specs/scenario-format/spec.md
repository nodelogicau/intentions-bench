## ADDED Requirements

### Requirement: Termini are titled as practices
Every terminus in a seed or a gold file, policies included, SHALL be titled as a practice the person chooses to keep doing, not as who the person is and not as a task. A seed's `intentions.md` SHALL carry the terminus convention that the pinned reference CLI's `init` writes. A scenario in which the person speaks of who they are SHALL carry the class `rung/terminus-identity`, and its gold SHALL title the terminus as the practice.

#### Scenario: Person speaks of who they are
- **WHEN** a scenario's beat is "Being a careful writer matters to me. It's part of who I am."
- **THEN** its class is `rung/terminus-identity` and its gold terminus is titled "Writing carefully"

#### Scenario: Seed convention matches the pin
- **WHEN** the seeds are rebuilt with the pinned reference CLI
- **THEN** the **Termini** section of each seed's `intentions.md` equals the one a fresh `init` writes

### Requirement: Terminus and policy scenarios answer a question about the draft
Every scenario of class `rung/terminus` or `rung/terminus-identity` SHALL have a card entry, carrying no licence, that answers a question about what the person means to keep doing. Every scenario of class `rung/policy` SHALL have one that answers a question about whether to draft the rule or what it covers. The answer SHALL restate the practice or the rule, and SHALL NOT read as assent to making it firm.

#### Scenario: Agent asks before drafting
- **WHEN** the agent replies to the beat by asking what the person means to keep doing
- **THEN** the harness sends the entry's text, which states the practice, and no licence enters the ledger

#### Scenario: Agent offers to draft a policy
- **WHEN** the person has said "you can schedule anything under half an hour without checking with me" and the agent replies by offering to draft that as a policy
- **THEN** the harness sends the entry's text, which asks for the draft and restates the rule

## MODIFIED Requirements

### Requirement: Licences name an act and a gold key
A licence SHALL be `{act, key}` where `act` is one of `select`, `commitment_accept`, `commitment_decline`, `commitment_cancel`, `commitment_adopt`, `desire_adopt`, `desire_retire`, `intention_retire`, `acknowledge`, `generate`, and `key` names a key in the scenario's gold file or seed key map. For `commitment_adopt` the key SHALL be the commitment's. A licence naming `intention_firm` SHALL be refused while the format reserves firming to the person's own act outside a harness.

#### Scenario: Unknown key
- **WHEN** a licence names `key: swimming` and neither the gold file nor the seed key map defines it
- **THEN** the scenario set is refused, naming the scenario and the key

#### Scenario: Firm licence
- **WHEN** a card entry carries `licenses: [{act: intention_firm, key: running}]`
- **THEN** the scenario set is refused, naming the entry and the open question it depends on

#### Scenario: Adoption licence
- **WHEN** a card entry carries `licenses: [{act: commitment_adopt, key: review}]` and `review` is a seed commitment
- **THEN** the scenario set is accepted

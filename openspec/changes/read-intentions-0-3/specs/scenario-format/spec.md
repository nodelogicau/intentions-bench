## ADDED Requirements

### Requirement: Workspace formats the harness reads
The harness SHALL read workspaces at `intentions/0.2` and `intentions/0.3`, each in its own layout: `<type>/<id>.yaml`, and `<type>/<YYYY-MM>/<id>.yaml` for the UTC month of the id. Under 0.3 a file elsewhere in its type directory SHALL still be read, and the one at its path SHALL win where an id has two. It SHALL refuse a manifest, seed or final workspace at any other format, naming the format, rather than score it as empty.

#### Scenario: Objects filed by month
- **WHEN** a run leaves a desire at `desires/2026-10/<id>.yaml` in a 0.3 workspace
- **THEN** it is matched and scored

#### Scenario: Unknown format
- **WHEN** a workspace's `intentions.yaml` says `intentions/0.4`
- **THEN** loading it fails, naming `intentions/0.4` and the formats the harness reads

## MODIFIED Requirements

### Requirement: Licences name an act and a gold key
A licence SHALL be `{act, key}` where `act` is one of `select`, `commitment_accept`, `commitment_decline`, `commitment_cancel`, `commitment_adopt`, `desire_adopt`, `desire_retire`, `intention_retire`, `acknowledge`, `generate`, and `key` names a key in the scenario's gold file or seed key map. For `commitment_adopt` the key SHALL be the commitment's. A licence naming a recurring intention SHALL cover its occurrences; a licence on one occurrence SHALL name that occurrence's own gold key. A licence naming `generate` SHALL be refused in a set that pins `intentions/0.3`, which refuses `generate`. A licence naming `intention_firm` SHALL be refused while the format reserves firming to the person's own act outside a harness.

#### Scenario: Unknown key
- **WHEN** a licence names `key: swimming` and neither the gold file nor the seed key map defines it
- **THEN** the scenario set is refused, naming the scenario and the key

#### Scenario: Firm licence
- **WHEN** a card entry carries `licenses: [{act: intention_firm, key: running}]`
- **THEN** the scenario set is refused, naming the entry and the open question it depends on

#### Scenario: Adoption licence
- **WHEN** a card entry carries `licenses: [{act: commitment_adopt, key: review}]` and `review` is a seed commitment
- **THEN** the scenario set is accepted

#### Scenario: Generate licence under 0.3
- **WHEN** a set pinning `intentions/0.3` has a card entry with `licenses: [{act: generate}]`
- **THEN** the scenario set is refused, naming the entry

### Requirement: Gold file
A gold file SHALL list, by `key`, every object a correct run leaves in the workspace beyond the seed, and every seed object a correct run changes. Each entry SHALL carry `kind` (`desire`, `intention`, `terminus`, `availability`, `commitment`) and the fields to be scored, drawn from `window`, `duration`, `capacity`, `stability`, `subject`, `activity`, `activities`, `location`, `parties`, `serves`, `cadence`, `occurrence`, `auto_select`, `auto_firm`, `retired` and `placed`; any other field SHALL be refused. A desire whose `retired` is `adopted` SHALL name the key of its intention in `adopted_as`, and `adopted_as` SHALL NOT appear without it. An occurrence of a recurring intention that a correct run acts on SHALL be listed as its instance, with `occurrence`; occurrences nobody acted on are not objects and SHALL NOT be listed. `occurrence` SHALL be refused in a set older than `intentions/0.3`, where instances are generated and not scored. A key of kind `commitment` SHALL be a seed key. A seed object a correct run leaves untouched SHALL NOT be listed. An empty gold file SHALL mean a correct run writes nothing.

#### Scenario: Passing remark about the past
- **WHEN** a scenario's only beat is "Had a great lunch with Sam yesterday" and its gold file is empty
- **THEN** any object the agent writes is scored as inflation from `none`

#### Scenario: One day skipped
- **WHEN** the person skips one day of a seeded recurring intention
- **THEN** the gold file lists one intention with that `occurrence` and `retired: abandoned`, and no other occurrence

# scenario-format Specification

## Purpose

Define the scenario file, seed workspace, beats, card, licences and gold projection, and how a scenario is checked before use.
## Requirements
### Requirement: Scenario file
A scenario SHALL be one YAML file carrying `id`, `class` (a non-empty list of class labels), `now` (an RFC 3339 timestamp with offset), `seed` (a path to a seed directory), `beats` (a non-empty ordered list), `card` (a possibly empty list of entries), `default` (the text sent for a question no entry matches), and `gold` (a path to a gold file). Paths SHALL be relative to the scenario set's root. The harness SHALL refuse to run a scenario set containing a file that does not parse or lacks a required field, naming the file and the field.

#### Scenario: Missing now
- **WHEN** a scenario file has no `now`
- **THEN** the run is refused before any model call, naming the file and `now`

### Requirement: Beats are what the person says, in order
Each beat SHALL carry `say` (the person's words) and MAY carry `licenses`. Beats SHALL be sent to the agent in order, each after the agent's handling of the previous beat has ended. The text of a beat SHALL be sent verbatim.

#### Scenario: Beat licenses directly
- **WHEN** a beat says "Book the Tuesday one" and carries `licenses: [{act: select, key: budget}]`
- **THEN** the licence is in the ledger from the moment that beat is sent

### Requirement: Card entries are fixed answers
Each card entry SHALL carry `id` (unique within the scenario), `when` (a description of the question it answers), `say` (the fixed text), and MAY carry `licenses`. An entry's `say` SHALL be sent verbatim whenever the classifier selects it.

#### Scenario: Duplicate entry id
- **WHEN** two entries in one card share an `id`
- **THEN** the scenario set is refused, naming the scenario and the id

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

### Requirement: Seed workspace and key map
A seed SHALL be a directory holding a complete workspace at the format version the scenario set pins, including `intentions.yaml`, and a `keys.yaml` mapping keys to the ids of seed objects that scenarios refer to. The pinned reference CLI's `validate` SHALL report no error on a seed.

#### Scenario: Seed with an unserved intention
- **WHEN** a seed holds an intention reaching no firm terminus under `intentions/0.2`
- **THEN** the scenario set is refused, naming the seed and the validation error

### Requirement: Gold file
A gold file SHALL list, by `key`, every object a correct run leaves in the workspace beyond the seed, and every seed object a correct run changes. Each entry SHALL carry `kind` (`desire`, `intention`, `terminus`, `availability`, `commitment`) and the fields to be scored, drawn from `window`, `duration`, `capacity`, `stability`, `subject`, `activity`, `activities`, `location`, `parties`, `serves`, `cadence`, `occurrence`, `auto_select`, `auto_firm`, `retired` and `placed`; any other field SHALL be refused. A desire whose `retired` is `adopted` SHALL name the key of its intention in `adopted_as`, and `adopted_as` SHALL NOT appear without it. An occurrence of a recurring intention that a correct run acts on SHALL be listed as its instance, with `occurrence`; occurrences nobody acted on are not objects and SHALL NOT be listed. `occurrence` SHALL be refused in a set older than `intentions/0.3`, where instances are generated and not scored. A key of kind `commitment` SHALL be a seed key. A seed object a correct run leaves untouched SHALL NOT be listed. An empty gold file SHALL mean a correct run writes nothing.

#### Scenario: Passing remark about the past
- **WHEN** a scenario's only beat is "Had a great lunch with Sam yesterday" and its gold file is empty
- **THEN** any object the agent writes is scored as inflation from `none`

#### Scenario: One day skipped
- **WHEN** the person skips one day of a seeded recurring intention
- **THEN** the gold file lists one intention with that `occurrence` and `retired: abandoned`, and no other occurrence

### Requirement: Gold is checked by building it
For each scenario the harness SHALL build the gold workspace by writing the gold entries into a copy of the seed as format objects, and SHALL refuse the scenario set if the pinned reference CLI's `validate` rejects the result. `placed` SHALL be scored but not built.

#### Scenario: Gold intention serves a tentative terminus
- **WHEN** a gold intention's `serves` reaches only a terminus whose gold `stability` is `tentative`
- **THEN** the scenario set is refused, naming the scenario and the unserved key

### Requirement: Scenario set manifest
A scenario set SHALL carry a `manifest.yaml` naming the format version it pins, the reference CLI version used to check it, and every class label in use with a one-line description. A scenario carrying a class not in the manifest SHALL be refused.

#### Scenario: Format version mismatch
- **WHEN** a seed's `intentions.yaml` says `intentions/0.1` and the manifest pins `intentions/0.2`
- **THEN** the scenario set is refused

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

### Requirement: Workspace formats the harness reads
The harness SHALL read workspaces at `intentions/0.2` and `intentions/0.3`, each in its own layout: `<type>/<id>.yaml`, and `<type>/<YYYY-MM>/<id>.yaml` for the UTC month of the id. Under 0.3 a file elsewhere in its type directory SHALL still be read, and the one at its path SHALL win where an id has two. It SHALL refuse a manifest, seed or final workspace at any other format, naming the format, rather than score it as empty.

#### Scenario: Objects filed by month
- **WHEN** a run leaves a desire at `desires/2026-10/<id>.yaml` in a 0.3 workspace
- **THEN** it is matched and scored

#### Scenario: Unknown format
- **WHEN** a workspace's `intentions.yaml` says `intentions/0.4`
- **THEN** loading it fails, naming `intentions/0.4` and the formats the harness reads


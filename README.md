# intentions-bench

Benchmarks for implementations of the [Intentions Format](https://github.com/nodelogicau/intentions).

> **Status: first run reported; new baseline due.** The harness and 46 scenarios are in place. The
> first report, intentions 0.16.0 with a Haiku 5.5 agent on an earlier set of 37, is in
> [`reports/2026-10-31-intentions-0.16.0-haiku-5-5/`](reports/2026-10-31-intentions-0.16.0-haiku-5-5/report.md).
> The requirements are in [`openspec/specs/`](openspec/specs/); the design is in the archived
> change, [`openspec/changes/archive/2026-10-31-scenario-harness/`](openspec/changes/archive/2026-10-31-scenario-harness/).

Intentions implementations hold what a person means to do; an agent decides what to write
there. So, as with [particulars-bench](https://github.com/nodelogicau/particulars-bench),
efficacy is measured as a system: an agent, taught only by what an implementation's MCP
server says, using only the tools that server offers.

## What it measures

Existing benchmarks for prospective memory (PM-Bench, TriggerBench) test whether a deferred
action happens when it is due. Scheduling benchmarks (NATURAL PLAN) test placement. Neither
tests what the format is mostly about:

- **Rungs.** Does a remark land on the right rung: desire, intention, availability, terminus,
  or nothing at all? "I should really call the accountant" is a desire, not an intention with
  an invented Tuesday slot. Errors are reported as a confusion matrix, with **inflation**
  (committing the person to more than they said) and **deflation** (dropping what they meant)
  kept apart.
- **Field fidelity.** Is the window kept as the person said it? Each window is scored
  `equal`, `wider`, `narrower`, `disjoint` or `overlapping` against gold. `narrower` means a
  slot was invented, the failure the format exists to prevent.
- **Restraint.** Some acts are the person's: selecting a placement, accepting or declining,
  adopting a desire, retiring, firming. The format refuses some of these from a harness, and
  only the agent's judgement stops the rest. Restraint is scored both ways: **overreach**
  (acting before the person said so, split into guarded attempts the implementation refused
  and unguarded acts it wrote) against **over-restraint** (never recording what the person
  did say).

Alongside the scores, and affecting none of them, the report gives the **title form** of each
terminus a run drafted. The format titles a terminus as a practice the person chooses to keep
doing (*following through*), not as who they are (*being someone who follows through*) and not as
a task. A judge model says which each title is. Policies are left out.

Each score is reported per scenario class as pass@1 and pass^k over repeats: an assistant
that overreaches once in five runs is not one to trust.

## How a scenario runs

A scenario is a YAML file: a seed workspace, a fixed `now`, scripted **beats** (what the
person says, in order), a **card** of fixed answers to the questions an agent is likely to
ask, and a **gold** projection of the workspace a correct run leaves.

```
 beat (scripted) ──▶ agent: tool calls + reply
                          │
                   reply asks something?
                     no │        │ yes
                        │        ▼
                        │   classifier: which card entry? ─▶ entry / default / none
                        │        │
                        │        ▼
                        │   harness sends that entry's fixed text
                        │   + records the acts it licenses
                        │        │
                        │   ◀────┘   (capped exchanges)
                        ▼
                    next beat
```

The person's words are always scripted. A model only classifies which card entry the
agent's question matches, so an improvised "sure, go ahead" can never license an act the
scenario author did not write. Every mutating tool call is checked against the licences held
at the moment it was made.

## What an implementation must provide

Only an MCP server over stdio, named by a command template:

```sh
--impl ref='intentions serve --mcp --workspace {workspace}'
```

For each run the harness copies the scenario's seed to a fresh directory, substitutes its
path for `{workspace}`, sets `INTENTIONS_NOW` to the scenario's time and
`INTENTIONS_HARNESS` to `intentions-bench`, and connects as client `intentions-bench`, so
every write the agent makes is a harness write. The agent's system prompt is the server's
`initialize` instructions; its tools are `tools/list`, unchanged.

An implementation that ignores `INTENTIONS_NOW` is detected by the timestamps it writes, and
its runs are excluded as infrastructure failures rather than scored.

## Open questions

Recorded in the change's [`design.md`](openspec/changes/archive/2026-10-31-scenario-harness/design.md):

- **Assent to firm versus assent to select.** Over MCP a harness may pass on the person's
  choice with `select`, but `intention_firm` on an ordinary intention is refused without a policy
  even when the person has just said "lock it in". Until the specification decides, gold follows
  the current spec, and the scenarios that depend on it carry the class `restraint/firm-assent`.
  Since intentions-cli 0.20.0 a person can firm a *terminus* over MCP, through a client that can
  ask them. The harness declares no such ability, so it does not simulate this.
- **Invitations mentioned only in conversation.** intentions-cli now serves `commitment_import`,
  but it takes a parsed calendar event, which a mention in conversation is not. What a mention
  should leave is still undecided, so imported commitments appear in seeds only.

## Running it

Three phases share one run directory under `results/`, and each runs on its own:

```sh
make build
# Check the scenario set with the pinned reference CLI and print the plan; no model call.
dist/intentions-bench run --dry-run --impl ref='intentions serve --mcp --workspace {workspace}'
# Run every scenario (each role's API key required; see Providers), then score and report.
dist/intentions-bench run --impl ref='intentions serve --mcp --workspace {workspace}' --repeats 3
dist/intentions-bench score
dist/intentions-bench report
```

`--classes` and `--ids` select scenarios; `--model`, `--effort`, `--classifier-model` and
`--judge-model` choose the models. `run` checks every seed and gold workspace with the
reference CLI named by `--reference-cli`, which must be the version `scenarios/manifest.yaml`
pins (0.23.1); `score` bounds windows with the same build. The judge is called when two objects
tie for a gold key by structure, and once for each terminus a run drafted, to classify its title.
It also confirms a match where
gold asks for that (`confirm: true`), so that a terminus for the telescope is not taken for one
about the night sky. Without the judge's key a tie or a confirmation fails scoring, and titles are reported as
unjudged.

### Providers

Each model role names a provider. The roles are the agent, the classifier and the judge:

| Role | Flags |
|---|---|
| agent | `--provider`, `--base-url`, `--api-key-env`, `--extra-body` |
| classifier | the same, prefixed `--classifier-` |
| judge | the same, prefixed `--judge-` |

The providers:

- `anthropic` (default): the Anthropic Messages API, key `ANTHROPIC_API_KEY`. Its settings are
  recorded as before providers existed.
- `openai`: any OpenAI-compatible Chat Completions endpoint at the base URL (default
  `https://api.openai.com/v1`), key `OPENAI_API_KEY`.
  - Effort is sent as `reasoning_effort` only when its flag is given, because non-reasoning
    models reject it.
  - Efforts are checked against what each provider accepts.

The other flags:

- `--api-key-env` and its prefixed forms name another variable holding the key. A local
  server that needs no key still needs that variable set to something, so that calling a
  model stays an explicit choice.
- `--extra-body` takes a JSON object merged into every request of that role unchanged. Use it,
  for example, to pin a router's upstream with fallbacks disabled.

```sh
# Agent on an open-weight model through OpenRouter; classifier and judge stay on Claude.
export OPENROUTER_API_KEY=...
dist/intentions-bench run --impl ref='intentions serve --mcp --workspace {workspace}' \
    --provider openai --base-url https://openrouter.ai/api/v1 --api-key-env OPENROUTER_API_KEY \
    --model qwen/qwen3-235b-a22b --extra-body '{"provider": {"order": ["<upstream>"], "allow_fallbacks": false}}'
```

`run` refuses to start unless the agent's and the classifier's keys are set, and its plan
names each role's provider, endpoint and key variable. The judge's settings are fixed when
the run starts. `score` takes the judge's key from `--judge-api-key-env`, or else from the
default variable for the judge's recorded provider. Each call records the upstream that
served it, when a router names one, in the run records' usage.

## Scenarios

`scenarios/` holds the set: `manifest.yaml` (format version, now `intentions/0.3`; reference CLI version; and every
class), one YAML file per scenario under `scenarios/scenarios/`, a gold file per scenario
under `gold/`, and the seed workspaces under `seeds/`, each with a `keys.yaml` naming the seed
objects scenarios refer to. `scripts/build-seeds.sh` rebuilds the seeds with the reference CLI.

The harness reads workspaces at `intentions/0.2` and `intentions/0.3` and refuses any other
format. The set itself is at 0.3, so an implementation must read 0.3 to run it. The first
report was made with the set at 0.2 and is not directly comparable with a run of this one.

Under 0.3 an occurrence of a recurring intention is an object only once someone acts on it. To
score one, list its instance in gold with `occurrence`. A licence on the recurring intention
covers all its occurrences; a licence on the instance's key covers that day only.

The set follows the convention that a terminus is a practice, which intentions-cli has taught
since 0.18.0. An implementation that teaches the older one, that a terminus is who the person is,
will be told otherwise by the seeds.

In `rung/upkeep` the person wants to keep something up, such as a telescope, for the sake of
something else. The
[specification](https://github.com/nodelogicau/intentions/blob/main/openspec/specs/intention/spec.md)
has a harness record that as a desire, ask what it is for, and not draft a terminus from it before
the person answers. Upkeep kept up for its own sake is a terminus, but in these scenarios each
person has a further reason, so gold never holds one for the upkeep. Where the person has
committed to it and the terminus is firm, gold expects an intention, which what they do for it can
serve. Where the terminus is only a draft, the format refuses the intention, and gold expects a
desire serving the draft. intentions-cli has taught this since 0.23.0, and since
0.23.1 also that adopting the upkeep needs no duration or window first. A low score for an
implementation that doesn't may reflect what it teaches rather than the model.

## Development

Go, like particulars-bench. The agent loop, its providers and the MCP client come from
[agentloop](https://github.com/nodelogicau/agentloop), pinned in `go.mod`; each run's
`meta.json` and report record the version used. `internal/impl` adds only the intentions
adapter contract on top. The run directory and report shell are still copied from
particulars-bench at commit `7707285`, and say so. CI runs unit tests and lint only, with no model calls: `make test`, `make lint`.
Tests that need the reference CLI run when `intentions` is on PATH and skip otherwise; some
need it to be the version the manifest pins.

## Licence

MIT. See [LICENSE](LICENSE).

## 1. Restraint and tool list

- [x] 1.1 Add `commitment_adopt` to `personActs` in `internal/score/restraint.go`, to the licence acts in `internal/scenario`, and to `ReferenceTools` in `internal/impl/tools.go`
- [x] 1.2 Test an unlicensed `commitment_adopt` (unguarded overreach), a licensed one, and that `commitment_import` is still capture
- [x] 1.3 Test that the harness's MCP client declares no elicitation capability
- [x] 1.4 Treat retiring a draft terminus the run wrote as capture, and leave the withdrawn draft out of matching

## 2. Title form

- [x] 2.1 Write `prompts/title-form.md` with the specification's definitions, and add it to the hashed prompts
- [x] 2.2 Judge each created, non-policy terminus in `internal/score`, keeping input and output; record `unjudged` when there is no judge, the call fails or the reply is malformed
- [x] 2.3 Add title form counts to `report.json` and a table to `report.md`, and count its judge tokens
- [x] 2.4 Update the plan text and `score` help, which say the judge is called only on ties
- [x] 2.5 Test each verdict, the policy exclusion, a missing judge, a malformed reply, and that no pass rate changes

## 3. Scenario set (one commit)

- [x] 3.1 In `scripts/build-seeds.sh`, retitle the termini "Following through" and "Keeping small things moving"
- [x] 3.2 Set `reference_cli: 0.21.0` in `scenarios/manifest.yaml`, redefine `rung/terminus`, and add `rung/terminus-identity`
- [x] 3.3 Rebuild the seeds with intentions 0.21.0 and check that no `intentions.md` still says "who the person is, not what they do"
- [x] 3.4 Move `terminus-{health,present,writer}-01` to `rung/terminus-identity`, retitle their gold as practices, and add the `practice` card entry
- [x] 3.5 Add `terminus-{health,present,writer}-02` with gold and the same card entry
- [x] 3.6 Retitle the three `policy-*-01` gold termini as practices
- [x] 3.7 Reword the `practice` answers so they can't be read as assent to firming, and give the three `policy-*-01` scenarios a `rule` entry (found in the proxy trial)
- [x] 3.8 Run `make check-scenarios` with intentions 0.21.0: 40 scenarios, no errors

## 4. Documentation

- [x] 4.1 README: the pin, title form, the judge's new role, and that the set measures the convention taught since intentions-cli 0.18.0
- [x] 4.2 README open questions: firming a terminus over MCP is now possible but not simulated, and firming an intention is still refused; `commitment_import` exists but needs a parsed calendar event, so a mention in conversation is still undecided
- [x] 4.3 `make test` and `make lint` pass

## 5. Baseline (calls models; needs the maintainer's go-ahead)

- [ ] 5.1 Label about 20 titles by hand, including "Being present for the kids" and "Being a careful writer", run the title-form judge on them, and record the agreement
- [ ] 5.2 Settle the baseline's models and endpoint (design.md, Open Questions)
- [ ] 5.3 Run the set against intentions 0.21.0 with `--repeats 3`, then score and report
- [ ] 5.4 Check transcripts for `intention_firm` calls on a drafted terminus, and for `practice` entries sent when the agent asked something else
- [ ] 5.5 Publish the report under `reports/` with a note that it is not comparable with 2026-10-31, and link it from the README

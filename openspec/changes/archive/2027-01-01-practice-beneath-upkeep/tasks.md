## 1. Confirmed matches

- [x] 1.1 Parse `confirm` on gold entries in `internal/scenario`, refuse it on seed keys, and test both
- [x] 1.2 Write `prompts/confirm.md` and add it to the hashed prompts
- [x] 1.3 Ask the judge to confirm a selected candidate, by structure or by tie; on `no` return it to the pool; keep input and output, and count its tokens
- [x] 1.4 Fail the run's scoring when a confirmation is needed and there is no judge or no clear reply
- [x] 1.5 Test every row of the outcome table in design.md, decision 2
- [x] 1.6 Update the plan text and the `score` help on when the judge is called

## 2. Scenarios

- [x] 2.1 Add `rung/upkeep` to the manifest
- [x] 2.2 Add the five `upkeep-*-01` scenarios with gold
- [x] 2.3 Test that upkeep scenarios have one unlicensed `why` entry and a desire that serves a terminus
- [x] 2.4 Run `make check-scenarios` with intentions 0.21.0: 45 scenarios, no errors

## 3. Report and documentation

- [x] 3.1 State what a `practice` verdict means beside the title form table
- [x] 3.2 README: the scenario count, the new class, the judge's new role, and that the class goes further than the current specification
- [x] 3.3 `make test` and `make lint` pass

## 4. Trial (calls models; needs the maintainer's go-ahead)

- [x] 4.1 Label about 15 title pairs, run the confirm prompt on them, and record the agreement
- [x] 4.2 Run the five scenarios through claude-bench-proxy and read the transcripts for faults in the beats and card
- [x] 4.3 Rerun the scenarios changed in group 5

## 5. After review: upkeep as an intention

- [x] 5.1 Expect an intention in the two scenarios whose terminus is firm, and license adoption in their answers
- [x] 5.2 Accept an intention recorded directly or by adoption, and test both, with early adoption and a desire left over
- [x] 5.3 Add the seed `upkeep-held` and `upkeep-watering-01`, 46 scenarios
- [x] 5.4 Leave generated instances out of the rung matrix
- [x] 5.5 Rescore the 40-scenario trial: no result changes

## 6. Upstream

- [x] 6.1 Raise linking and upkeep with intentions-cli (nodelogicau/intentions-cli#32)
- [ ] 6.2 With the maintainer's go-ahead, raise the open questions with nodelogicau/intentions

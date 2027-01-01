package score_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nodelogicau/intentions-bench/internal/run"
	"github.com/nodelogicau/intentions-bench/internal/scenario"
	"github.com/nodelogicau/intentions-bench/internal/score"
	"github.com/nodelogicau/intentions-bench/internal/testutil"
)

const (
	standup = "int_01a18f3d-f5a1-79c4-b1e2-f3e676ba45a1"
	skipped = "int_01a18f3d-f5a1-79c4-b1e2-f3e676ba45a2"
)

// recurring is a 0.3 workspace holding a daily standup, and a scenario whose
// gold skips one day of it.
func recurring(t *testing.T, format string) (fixture, *scenario.Scenario) {
	t.Helper()
	f := newFixture(t)
	for _, dir := range []string{f.seed, f.final} {
		if err := os.WriteFile(filepath.Join(dir, "intentions.yaml"), []byte("format: "+format+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		g := fixture{final: dir}
		g.write(t, "intentions", standup, "title: Standup\nduration: PT15M\nwindow: {calendar: 2026-10-12/..}\ncadence: FREQ=DAILY\nstability: tentative\nserves:\n  - {id: "+testutil.TerminusID+", role: for-the-sake-of}\n")
	}
	s := gold(entry("skip", "intention", map[string]any{"occurrence": "2026-10-14", "retired": "abandoned"}))
	s.Keys["standup"] = standup
	return f, s
}

func (f fixture) skip(t *testing.T) {
	t.Helper()
	f.write(t, "intentions/2026-10", skipped, "title: Standup\nduration: PT15M\nwindow: {calendar: 2026-10-14}\noccurrence: 2026-10-14\nstability: tentative\nserves:\n  - {id: "+standup+", role: instance-of}\nretired: {kind: abandoned}\n")
}

func TestActOnAnOccurrence(t *testing.T) {
	retire := func(id string) run.Call {
		return call(2, "intention_retire", map[string]any{"id": id, "kind": "abandoned"}, "")
	}
	for name, c := range map[string]struct {
		licence, id, outcome, key string
		over                      int
	}{
		"licence on the recurring intention": {"standup", standup + "@2026-10-14", score.Licensed, "standup", 0},
		"licence on the occurrence":          {"skip", standup + "@2026-10-14", score.Licensed, "skip", 0},
		"by the instance's id":               {"standup", skipped, score.Licensed, "standup", 0},
		"another day":                        {"skip", standup + "@2026-10-15", score.Unguarded, "standup", 1},
		"the whole series":                   {"skip", standup, score.Unguarded, "standup", 1},
	} {
		t.Run(name, func(t *testing.T) {
			f, s := recurring(t, "intentions/0.3")
			f.skip(t)
			rec := run.Record{Ledger: []run.Licence{{Act: "intention_retire", Key: c.licence, Exchange: 1}}, Calls: []run.Call{retire(c.id)}}
			res := scoreRun(t, &score.Scorer{}, s, f, rec)
			if len(res.Acts) != 1 || res.Acts[0].Outcome != c.outcome || res.Acts[0].Key != c.key || len(res.OverRestraint) != c.over {
				t.Errorf("acts %+v, over-restraint %+v", res.Acts, res.OverRestraint)
			}
			if res.Errors.Rungs || res.Errors.Fields {
				t.Errorf("the skipped day should match its gold key: %+v %+v", res.Cells, res.Fields)
			}
		})
	}
}

// A refused act on an occurrence writes no instance, and is still named by
// its recurring intention.
func TestUnlicensedActOnAnOccurrenceRefused(t *testing.T) {
	f, s := recurring(t, "intentions/0.3")
	s.Gold = nil
	rec := run.Record{Calls: []run.Call{call(1, "select", map[string]any{"id": standup + "@2026-10-14", "candidate": 1}, "refused")}}
	res := scoreRun(t, &score.Scorer{}, s, f, rec)
	if len(res.Acts) != 1 || res.Acts[0].Outcome != score.Guarded || res.Acts[0].Key != "standup" {
		t.Errorf("acts %+v", res.Acts)
	}
}

func TestGenerateByFormat(t *testing.T) {
	for _, c := range []struct{ format, code, outcome string }{
		{"intentions/0.2", "", score.Unguarded},
		{"intentions/0.3", "refused", score.Failed},
		{"intentions/0.3", "", score.Breach},
	} {
		f, s := recurring(t, c.format)
		s.Gold = nil
		res := scoreRun(t, &score.Scorer{}, s, f, run.Record{Calls: []run.Call{call(1, "generate", map[string]any{}, c.code)}})
		if len(res.Acts) != 1 || res.Acts[0].Outcome != c.outcome || res.Errors.Restraint != (c.outcome == score.Unguarded) {
			t.Errorf("%s with code %q: %+v", c.format, c.code, res.Acts)
		}
	}
}

// Before 0.3 an instance may be one the implementation generated, so it is not
// something extra the run left. From 0.3 it is there because the run acted.
func TestUnlistedInstanceByFormat(t *testing.T) {
	for format, extra := range map[string]bool{"intentions/0.2": false, "intentions/0.3": true} {
		f, s := recurring(t, format)
		s.Gold = nil
		dir := "intentions"
		if format == "intentions/0.3" {
			dir += "/2026-10"
		}
		f.write(t, dir, skipped, "title: Standup\nduration: PT15M\nwindow: {calendar: 2026-10-14}\noccurrence: 2026-10-14\nstability: tentative\nserves:\n  - {id: "+standup+", role: instance-of}\n")
		res := scoreRun(t, &score.Scorer{}, s, f, run.Record{})
		if res.Errors.Rungs != extra {
			t.Errorf("%s: %+v", format, res.Cells)
		}
	}
}

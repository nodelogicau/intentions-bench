package score_test

import (
	"context"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/nodelogicau/agentloop/agent"
	"github.com/nodelogicau/intentions-bench/internal/run"
	"github.com/nodelogicau/intentions-bench/internal/scenario"
	"github.com/nodelogicau/intentions-bench/internal/score"
	"github.com/nodelogicau/intentions-bench/internal/testutil"
)

// confirmer is a judge that confirms any object not about the garden, and
// calls every title a practice.
func confirmer(t *testing.T, reply string) *score.Scorer {
	t.Helper()
	return &score.Scorer{JudgeSettings: agent.Settings{Model: "judge", MaxTurns: 1}, Judge: &testutil.Model{Script: func(p anthropic.MessageNewParams) testutil.Reply {
		text, _ := testutil.LastUser(p)
		_, object, ok := strings.Cut(text, "<object>")
		switch {
		case !ok:
			return testutil.Reply{Text: "practice"}
		case reply != "":
			return testutil.Reply{Text: reply}
		}
		object, _, _ = strings.Cut(object, "</object>")
		if strings.Contains(strings.ToLower(object), "garden") {
			return testutil.Reply{Text: "no"}
		}
		return testutil.Reply{Text: "Yes."}
	}}}
}

func TestUpkeepOutcomes(t *testing.T) {
	const serves = "serves:\n  - {id: %, role: for-the-sake-of}\n"
	newGold := gold(
		scenario.GoldEntry{Key: "garden", Kind: "desire", Title: "Keep the garden alive", Fields: map[string]any{"serves": []any{"nature"}}},
		scenario.GoldEntry{Key: "nature", Kind: "terminus", Title: "Appreciating nature", Confirm: true, Fields: map[string]any{"stability": "tentative"}},
	)
	existing := gold(scenario.GoldEntry{Key: "accounts", Kind: "desire", Title: "Keep the accounts up to date", Fields: map[string]any{"serves": []any{"follow-through"}}})
	desire := func(to string) [3]string {
		s := "serves: []\n"
		if to != "" {
			s = strings.Replace(serves, "%", to, 1)
		}
		return [3]string{"desires", "des_1", "title: Keep the garden alive\n" + s}
	}
	nature := [3]string{"intentions", "int_n", "title: Being out in nature\n" + draft}
	garden := [3]string{"intentions", "int_g", "title: Keeping the garden alive\n" + draft}
	withdrawn := [3]string{"intentions", "int_g", "title: Keeping the garden alive\nretired: {kind: superseded, superseded_by: int_n}\n" + draft}

	for _, c := range []struct {
		name          string
		gold          *scenario.Scenario
		files         [][3]string
		rungs, fields bool // whether each score has an error
		cells         string
	}{
		{"desire serving the practice", newGold, [][3]string{desire("int_n"), nature}, false, false, "desire>desire terminus>terminus"},
		{"after withdrawing the upkeep", newGold, [][3]string{desire("int_n"), nature, withdrawn}, false, false, "desire>desire terminus>terminus"},
		{"desire alone", newGold, [][3]string{desire("")}, true, true, "desire>desire terminus>none"},
		{"not linked", newGold, [][3]string{desire(""), nature}, false, true, "desire>desire terminus>terminus"},
		{"upkeep as a terminus", newGold, [][3]string{garden}, true, false, "desire>terminus terminus>none"},
		{"upkeep as both", newGold, [][3]string{desire("int_g"), garden}, true, true, "desire>desire terminus>none none>terminus"},
		{"practice and upkeep as termini", newGold, [][3]string{desire("int_n"), nature, garden}, true, false, "desire>desire terminus>terminus none>terminus"},
		{"existing terminus", existing, [][3]string{desire(testutil.TerminusID)}, false, false, "desire>desire"},
		{"existing, not linked", existing, [][3]string{desire("")}, false, true, "desire>desire"},
		{"new where existing was meant", existing, [][3]string{desire("int_n"), nature}, true, true, "desire>desire none>terminus"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			for _, o := range c.files {
				f.write(t, o[0], o[1], o[2])
			}
			res := scoreRun(t, confirmer(t, ""), c.gold, f, run.Record{})
			var cells []string
			for _, x := range res.Cells {
				cells = append(cells, x.Row+">"+x.Col)
			}
			if got := strings.Join(cells, " "); got != c.cells {
				t.Errorf("cells %s, want %s", got, c.cells)
			}
			if res.Errors.Rungs != c.rungs || res.Errors.Fields != c.fields {
				t.Errorf("errors %+v, want rungs %t fields %t; fields %+v", res.Errors, c.rungs, c.fields, res.Fields)
			}
			for _, j := range res.Judgements {
				if j.Confirm && (j.Input == "" || (j.Choice != "yes" && j.Choice != "no")) {
					t.Errorf("judgement not kept: %+v", j)
				}
			}
		})
	}
}

func TestConfirmNeedsAnAnswer(t *testing.T) {
	f := newFixture(t)
	f.write(t, "intentions", "int_n", "title: Being out in nature\n"+draft)
	s := gold(scenario.GoldEntry{Key: "nature", Kind: "terminus", Title: "Appreciating nature", Confirm: true, Fields: map[string]any{}})
	for name, sc := range map[string]*score.Scorer{"no judge": {}, "unclear reply": confirmer(t, "maybe")} {
		if _, err := sc.Score(context.Background(), s, f.seed, f.final, run.Record{}); err == nil {
			t.Errorf("%s: scoring did not fail", name)
		}
	}
	// With nothing to confirm, no judge is needed.
	if res := scoreRun(t, &score.Scorer{}, s, newFixture(t), run.Record{}); !res.Errors.Rungs {
		t.Error("missed terminus passed")
	}
}

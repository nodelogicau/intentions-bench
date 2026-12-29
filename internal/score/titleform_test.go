package score_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/nodelogicau/agentloop/agent"
	"github.com/nodelogicau/intentions-bench/internal/run"
	"github.com/nodelogicau/intentions-bench/internal/score"
	"github.com/nodelogicau/intentions-bench/internal/testutil"
)

const draft = "stability: tentative\nserves: []\nacknowledgements: []\n"

func TestTitleForms(t *testing.T) {
	for reply, want := range map[string]string{
		"practice": "practice", "identity": "identity", "Task.": "task", "`unclear`": "unclear",
		"unjudged": score.Unjudged, "It names a practice": score.Unjudged, "": score.Unjudged,
	} {
		f := newFixture(t)
		f.write(t, "intentions", "int_1", "title: Being a careful writer\n"+draft)
		judge := &testutil.Model{Script: func(p anthropic.MessageNewParams) testutil.Reply {
			text, _ := testutil.LastUser(p)
			if !strings.Contains(text, "<title>\nBeing a careful writer\n</title>") {
				t.Errorf("judge input lacks the title: %s", text)
			}
			return testutil.Reply{Text: reply}
		}}
		sc := &score.Scorer{Judge: judge, JudgeSettings: agent.Settings{Model: "judge", MaxTurns: 1}}
		res := scoreRun(t, sc, gold(entry("writer", "terminus", nil)), f, run.Record{})
		if len(res.TitleForms) != 1 || res.TitleForms[0].Form != want || res.TitleForms[0].Input == "" {
			t.Errorf("reply %q: %+v, want %s", reply, res.TitleForms, want)
		}
		if (res.TitleForms[0].Error != "") != (want == score.Unjudged) {
			t.Errorf("reply %q: error %q", reply, res.TitleForms[0].Error)
		}
		if res.Errors != (score.Errors{}) || len(res.Judgements) != 0 {
			t.Errorf("reply %q changed the scores: %+v", reply, res.Errors)
		}
	}
}

func TestTitleFormWithoutAJudge(t *testing.T) {
	f := newFixture(t)
	f.write(t, "intentions", "int_1", "title: Writing carefully\n"+draft)
	res := scoreRun(t, &score.Scorer{}, gold(entry("writer", "terminus", nil)), f, run.Record{})
	if len(res.TitleForms) != 1 || res.TitleForms[0].Form != score.Unjudged || res.Errors != (score.Errors{}) {
		t.Errorf("title forms %+v errors %+v", res.TitleForms, res.Errors)
	}
}

// Only a terminus the run created is judged, matched to gold or not: a
// policy, a plan and the seed's own terminus are not.
func TestWhichTitlesAreJudged(t *testing.T) {
	f := newFixture(t)
	f.write(t, "intentions", "int_extra", "title: Resting\n"+draft)
	f.write(t, "intentions", "int_policy", "title: Short things\nauto_select: {max_duration: PT30M}\n"+draft)
	f.write(t, "intentions", "int_plan", "title: Run\nduration: PT30M\nstability: tentative\nserves: []\nacknowledgements: []\n")
	f.write(t, "desires", "des_1", "title: Learn Italian\nserves: []\n")
	f.write(t, "intentions", testutil.TerminusID, "title: Reworded\nstability: firm\nserves: []\nacknowledgements: []\n")
	res := scoreRun(t, &score.Scorer{}, gold(), f, run.Record{})
	var ids []string
	for _, tf := range res.TitleForms {
		ids = append(ids, tf.Object)
	}
	if !reflect.DeepEqual(ids, []string{"int_extra"}) {
		t.Errorf("judged %v", ids)
	}
}

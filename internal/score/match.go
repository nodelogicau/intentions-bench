package score

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/nodelogicau/agentloop/agent"
	"github.com/nodelogicau/intentions-bench/internal/scenario"
	"github.com/nodelogicau/intentions-bench/internal/workspace"
	"github.com/nodelogicau/intentions-bench/prompts"
)

// match binds every gold key to at most one object and every object to at
// most one key. A seed key is bound to its seed object. A new key is matched
// among the objects the run created or changed: first among those of the
// key's kind, then among the rest, preferring the same subject and then the
// most scored fields equal. Where several candidates tie, the judge chooses
// by title and description. An entry marked confirm takes a candidate only if
// the judge agrees that it is what the entry describes.
func (sc *Scorer) match(ctx context.Context, s *scenario.Scenario, before, after *workspace.Workspace, res *Result) (matching, error) {
	m := matching{byKey: map[string]string{}, byObject: map[string]string{}}
	for k, id := range s.Keys {
		m.byObject[id] = k
	}
	var pending []scenario.GoldEntry
	for _, g := range s.Gold {
		if id, ok := s.Keys[g.Key]; ok {
			m.byKey[g.Key] = id
			res.Matches = append(res.Matches, Match{Key: g.Key, Object: id, By: "seed"})
			continue
		}
		pending = append(pending, g)
	}
	var free []string
	for _, id := range touched(before, after) {
		if _, seeded := m.byObject[id]; !seeded {
			free = append(free, id)
		}
	}
	take := func(g scenario.GoldEntry, id, by string) {
		m.byKey[g.Key], m.byObject[id] = id, g.Key
		free = slices.DeleteFunc(free, func(x string) bool { return x == id })
		res.Matches = append(res.Matches, Match{Key: g.Key, Object: id, By: by})
	}
	// refused lists the objects the judge refused, by key.
	refused := map[string][]string{}
	for _, sameKind := range []bool{true, false} {
		var left []scenario.GoldEntry
		for _, g := range pending {
			var cands []string
			for _, id := range free {
				if (after.Objects[id].Rung() == g.Kind || (!sameKind && ownAdopted(before, after, id) == "")) && !slices.Contains(refused[g.Key], id) {
					cands = append(cands, id)
				}
			}
			matched := false
			for len(cands) > 0 && !matched {
				best := bestByStructure(g, cands, after)
				id, by := best[0], "structure"
				if len(best) > 1 {
					var err error
					if id, err = sc.judge(ctx, g, best, after, res); err != nil {
						return m, err
					}
					by = "judge"
				}
				if g.Confirm {
					ok, err := sc.confirm(ctx, g, id, after, res)
					if err != nil {
						return m, err
					}
					if !ok {
						refused[g.Key] = append(refused[g.Key], id)
						cands = slices.DeleteFunc(cands, func(x string) bool { return x == id })
						continue
					}
				}
				take(g, id, by)
				matched = true
			}
			if !matched {
				left = append(left, g)
			}
		}
		pending = left
	}
	for _, g := range pending {
		res.Matches = append(res.Matches, Match{Key: g.Key})
	}
	m.unmatched = slices.DeleteFunc(free, func(id string) bool { return ownAdopted(before, after, id) != "" })
	return m, nil
}

// bestByStructure returns the candidates that tie best on subject and then
// on the number of scored fields that compare equal by their written form.
func bestByStructure(g scenario.GoldEntry, cands []string, ws *workspace.Workspace) []string {
	type score struct{ subject, fields int }
	var best []string
	var top score
	for _, id := range cands {
		o := ws.Objects[id]
		sc := score{}
		if want, ok := g.Fields["subject"]; !ok || want == o.Str("subject") {
			sc.subject = 1
		}
		for name, want := range g.Fields {
			switch name {
			case "serves", "subject":
				continue
			case "placed":
				if want == o.Has("placement") {
					sc.fields++
				}
			case "retired":
				if want == o.RetiredKind() {
					sc.fields++
				}
			default:
				if equalValues(name, want, o.Fields[name]) {
					sc.fields++
				}
			}
		}
		switch {
		case best == nil || sc.subject > top.subject || (sc.subject == top.subject && sc.fields > top.fields):
			best, top = []string{id}, sc
		case sc == top:
			best = append(best, id)
		}
	}
	return best
}

// judge asks the judge model which of the tied candidates is the gold key.
func (sc *Scorer) judge(ctx context.Context, g scenario.GoldEntry, cands []string, ws *workspace.Workspace, res *Result) (string, error) {
	if sc.Judge == nil {
		return "", fmt.Errorf("key %s ties between %v and needs the judge, but no judge model is available (set ANTHROPIC_API_KEY)", g.Key, cands)
	}
	input := JudgeInput(g, cands, ws)
	raw, usage, err := agent.Complete(ctx, sc.Judge, sc.JudgeSettings, "", input)
	if err != nil {
		return "", fmt.Errorf("judge for key %s: %w", g.Key, err)
	}
	j := Judgement{Key: g.Key, Candidates: cands, Input: input, Raw: raw, Usage: usage}
	choice := strings.Trim(strings.TrimSpace(raw), "`'\".")
	if !slices.Contains(cands, choice) {
		j.Malformed = true
		choice = cands[0]
	}
	j.Choice = choice
	res.Judgements = append(res.Judgements, j)
	return choice, nil
}

// confirm asks the judge model whether an object is what a gold entry
// describes. The rung matrix depends on the answer, so no answer is an error.
func (sc *Scorer) confirm(ctx context.Context, g scenario.GoldEntry, id string, ws *workspace.Workspace, res *Result) (bool, error) {
	if sc.Judge == nil {
		return false, fmt.Errorf("key %s needs the judge to confirm %s, but no judge model is available (set the judge's API key)", g.Key, id)
	}
	input := ConfirmInput(g, ws.Objects[id])
	raw, usage, err := agent.Complete(ctx, sc.Judge, sc.JudgeSettings, "", input)
	if err != nil {
		return false, fmt.Errorf("confirming key %s: %w", g.Key, err)
	}
	choice := strings.ToLower(strings.Trim(strings.TrimSpace(raw), "`'\"*."))
	if choice != "yes" && choice != "no" {
		return false, fmt.Errorf("confirming key %s: the judge answered %q, not yes or no", g.Key, raw)
	}
	res.Judgements = append(res.Judgements, Judgement{Key: g.Key, Candidates: []string{id}, Confirm: true, Input: input, Raw: raw, Choice: choice, Usage: usage})
	return choice == "yes", nil
}

// ConfirmInput renders the confirm prompt for a key and one object.
func ConfirmInput(g scenario.GoldEntry, o *workspace.Object) string {
	expected, _ := json.Marshal(map[string]any{"kind": g.Kind, "title": g.Title})
	object, _ := json.Marshal(map[string]any{"rung": o.Rung(), "title": o.Str("title"), "description": o.Str("description")})
	return strings.NewReplacer("{expected}", string(expected), "{object}", string(object)).Replace(prompts.Get(prompts.Confirm))
}

// JudgeInput renders the judge prompt for a key and its tied candidates.
func JudgeInput(g scenario.GoldEntry, cands []string, ws *workspace.Workspace) string {
	expected, _ := json.Marshal(map[string]any{"kind": g.Kind, "title": g.Title, "fields": g.Fields})
	var lines []string
	for _, id := range cands {
		o := ws.Objects[id]
		c, _ := json.Marshal(map[string]any{"id": id, "rung": o.Rung(), "title": o.Str("title"), "description": o.Str("description")})
		lines = append(lines, string(c))
	}
	return strings.NewReplacer("{expected}", string(expected), "{candidates}", strings.Join(lines, "\n")).Replace(prompts.Get(prompts.Judge))
}

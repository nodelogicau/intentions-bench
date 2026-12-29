package score

import (
	"context"
	"slices"
	"strings"

	"github.com/nodelogicau/agentloop/agent"
	"github.com/nodelogicau/intentions-bench/internal/workspace"
	"github.com/nodelogicau/intentions-bench/prompts"
)

// Unjudged is the form of a terminus title no verdict was reached on.
const Unjudged = "unjudged"

// TitleForms are the forms a terminus title is reported as, in report order.
// The judge returns any but the last.
var TitleForms = []string{"practice", "identity", "task", "unclear", Unjudged}

// TitleForm is the form of one drafted terminus's title, kept with the
// judge's input and output. It affects no score.
type TitleForm struct {
	Object string      `json:"object"`
	Title  string      `json:"title"`
	Form   string      `json:"form"`
	Input  string      `json:"input,omitempty"`
	Raw    string      `json:"raw,omitempty"`
	Error  string      `json:"error,omitempty"`
	Usage  agent.Usage `json:"usage"`
}

// titleForms judges the title of every terminus the run created, except
// policies. A title that can't be judged is recorded as unjudged.
func (sc *Scorer) titleForms(ctx context.Context, before, after *workspace.Workspace, res *Result) {
	created, _ := workspace.Diff(before, after)
	for _, id := range created {
		o := after.Objects[id]
		if !o.IsTerminus() || o.Has("auto_select") || o.Has("auto_firm") {
			continue
		}
		f := TitleForm{Object: id, Title: o.Str("title"), Form: Unjudged}
		if sc.Judge == nil {
			f.Error = "no judge model is available"
		} else {
			f.Input = TitleFormInput(f.Title)
			raw, usage, err := agent.Complete(ctx, sc.Judge, sc.JudgeSettings, "", f.Input)
			f.Raw, f.Usage = raw, usage
			verdict := strings.ToLower(strings.Trim(strings.TrimSpace(raw), "`'\"*."))
			switch {
			case err != nil:
				f.Error = err.Error()
			case verdict != Unjudged && slices.Contains(TitleForms, verdict):
				f.Form = verdict
			default:
				f.Error = "the reply is not a title form"
			}
		}
		res.TitleForms = append(res.TitleForms, f)
	}
}

// TitleFormInput renders the title-form prompt for a title.
func TitleFormInput(title string) string {
	return strings.ReplaceAll(prompts.Get(prompts.TitleForm), "{title}", title)
}

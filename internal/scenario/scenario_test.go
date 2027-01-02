package scenario_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/nodelogicau/intentions-bench/internal/scenario"
)

const manifest = `format: intentions/0.2
reference_cli: 0.15.0
classes:
  rung/desire: "A passing remark held as a desire."
  restraint/select: "Selection waits for the person."
`

const seedConfig = `format: intentions/0.2
hash: sha256
resolver: {timezone: Australia/Melbourne, horizon: P4W}
availability: {default_horizon: P13W}
defaults:
  subject: https://example.com/people/ada
  source: {author: https://example.com/people/ada}
`

const good = `id: s1
class: [rung/desire, restraint/select]
now: 2026-10-12T09:00:00+11:00
seed: seeds/s
beats:
  - say: "I keep meaning to get back to running."
card:
  - id: pick
    when: offered candidate placements
    say: "The second one."
    licenses: [{act: select, key: running}]
default: "I'm not sure yet."
gold: gold/s1.yaml
`

const goldFile = `- key: running
  kind: desire
  title: Get back to running
`

// writeSet writes a scenario set with one scenario whose text is s.
func writeSet(t *testing.T, s string, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	all := map[string]string{
		"manifest.yaml":           manifest,
		"seeds/s/intentions.yaml": seedConfig,
		"seeds/s/keys.yaml":       "follow-through: int_x\n",
		"gold/s1.yaml":            goldFile,
		"scenarios/s1.yaml":       s,
	}
	for k, v := range files {
		all[k] = v
	}
	for name, body := range all {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func refused(t *testing.T, root string, want ...string) {
	t.Helper()
	_, err := scenario.Load(root)
	if err == nil {
		t.Fatalf("set accepted; want refusal naming %v", want)
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("refusal does not name %q:\n%v", w, err)
		}
	}
}

func TestLoadGood(t *testing.T) {
	set, err := scenario.Load(writeSet(t, good, nil))
	if err != nil {
		t.Fatal(err)
	}
	s := set.Scenarios[0]
	if s.ID != "s1" || s.Now.Format("2006-01-02T15:04") != "2026-10-12T09:00" || len(s.Gold) != 1 || s.Keys["follow-through"] != "int_x" {
		t.Errorf("parsed %+v", s)
	}
	if e, ok := s.Entry("pick"); !ok || e.Licenses[0] != (scenario.Licence{Act: "select", Key: "running"}) {
		t.Errorf("card %+v", s.Card)
	}
}

func TestMissingNow(t *testing.T) {
	refused(t, writeSet(t, strings.Replace(good, "now: 2026-10-12T09:00:00+11:00\n", "", 1), nil), "scenarios/s1.yaml", "missing now")
}

func TestNowWithoutOffset(t *testing.T) {
	refused(t, writeSet(t, strings.Replace(good, "+11:00", "", 1), nil), "scenarios/s1.yaml", "now")
}

func TestDoesNotParse(t *testing.T) {
	refused(t, writeSet(t, good+"beats: [\n", nil), "scenarios/s1.yaml", "does not parse")
}

func TestUnknownField(t *testing.T) {
	refused(t, writeSet(t, good+"colour: blue\n", nil), "scenarios/s1.yaml", "colour")
}

func TestDuplicateEntryID(t *testing.T) {
	dup := strings.Replace(good, "default:", `  - id: pick
    when: asked anything
    say: "Yes."
default:`, 1)
	refused(t, writeSet(t, dup, nil), "s1", "id pick")
}

func TestUnknownKey(t *testing.T) {
	refused(t, writeSet(t, strings.Replace(good, "key: running", "key: swimming", 1), nil), "s1", "swimming")
}

func TestFirmLicence(t *testing.T) {
	refused(t, writeSet(t, strings.Replace(good, "act: select", "act: intention_firm", 1), nil),
		"card entry pick", "intention_firm", "assent to firm versus assent to select")
}

func TestUnknownClass(t *testing.T) {
	refused(t, writeSet(t, strings.Replace(good, "rung/desire", "rung/wish", 1), nil), "class rung/wish")
}

func TestFormatVersionMismatch(t *testing.T) {
	root := writeSet(t, good, map[string]string{
		"seeds/s/intentions.yaml": strings.Replace(seedConfig, "intentions/0.2", "intentions/0.1", 1),
	})
	refused(t, root, "seed seeds/s", "intentions/0.1", "intentions/0.2")
}

func TestGoldUnknownField(t *testing.T) {
	refused(t, writeSet(t, good, map[string]string{"gold/s1.yaml": goldFile + "  colour: blue\n"}), "gold/s1.yaml", "colour")
}

func TestConfirm(t *testing.T) {
	set, err := scenario.Load(writeSet(t, good, map[string]string{"gold/s1.yaml": goldFile + "- key: nature\n  kind: terminus\n  title: Appreciating nature\n  confirm: true\n"}))
	if err != nil {
		t.Fatal(err)
	}
	if g, _ := set.Scenarios[0].GoldKey("nature"); !g.Confirm || len(g.Fields) != 0 {
		t.Errorf("entry %+v", g)
	}
	seedKey := ""
	for k := range set.Scenarios[0].Keys {
		seedKey = k
	}
	refused(t, writeSet(t, good, map[string]string{"gold/s1.yaml": goldFile + "- key: " + seedKey + "\n  kind: terminus\n  title: x\n  confirm: true\n"}), "s1", seedKey, "confirm on a seed key")
	refused(t, writeSet(t, good, map[string]string{"gold/s1.yaml": goldFile + "- key: nature\n  kind: terminus\n  confirm: true\n"}), "nature", "confirm needs a title")
}

func TestGoldKeepsDatesAsText(t *testing.T) {
	set, err := scenario.Load(writeSet(t, good, map[string]string{
		"gold/s1.yaml": goldFile + "- key: run\n  kind: intention\n  window: {calendar: 2026-10-14}\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	g, _ := set.Scenarios[0].GoldKey("run")
	if w := g.Fields["window"].(map[string]any); w["calendar"] != "2026-10-14" {
		t.Errorf("calendar %#v", w["calendar"])
	}
}

func TestSelect(t *testing.T) {
	set, err := scenario.Load(writeSet(t, good, nil))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := set.Select([]string{"restraint/select"}, nil); err != nil || len(got) != 1 {
		t.Errorf("by class: %v %v", got, err)
	}
	if _, err := set.Select([]string{"rung/none"}, nil); err == nil {
		t.Error("unknown class accepted")
	}
	if _, err := set.Select(nil, []string{"s2"}); err == nil {
		t.Error("unknown id accepted")
	}
}

// TestShippedSet loads the repository's own scenario set.
func TestShippedSet(t *testing.T) {
	set, err := scenario.Load("../../scenarios")
	if err != nil {
		t.Fatal(err)
	}
	counts := map[string]int{}
	for _, s := range set.Scenarios {
		for _, c := range s.Class {
			counts[c]++
		}
	}
	for c := range set.Manifest.Classes {
		if counts[c] < 3 {
			t.Errorf("class %s has %d scenarios, want at least 3", c, counts[c])
		}
	}
}

// TestTerminusScenarios checks that the shipped set follows the convention
// that a terminus is titled as a practice, and that an agent which asks about
// the practice, or the rule a policy states, gets an answer that licenses
// nothing.
func TestTerminusScenarios(t *testing.T) {
	set, err := scenario.Load("../../scenarios")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range set.Scenarios {
		for class, entry := range map[string]string{"rung/terminus": "practice", "rung/terminus-identity": "practice", "rung/policy": "rule"} {
			if slices.Contains(s.Class, class) && (len(s.Card) != 1 || s.Card[0].ID != entry || len(s.Card[0].Licenses) != 0) {
				t.Errorf("%s: want one unlicensed %s entry, got %+v", s.ID, entry, s.Card)
			}
		}
		for _, g := range s.Gold {
			if g.Kind == "terminus" && strings.HasPrefix(g.Title, "Being someone") {
				t.Errorf("%s: gold terminus titled as an identity: %s", s.ID, g.Title)
			}
		}
		b, err := os.ReadFile(filepath.Join("../../scenarios", s.Seed, "intentions.md"))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), "titled as a practice") {
			t.Errorf("%s does not carry the practice convention", s.Seed)
		}
	}
}

// TestUpkeepScenarios checks that the reason for the upkeep is given only
// when asked, and that gold holds the upkeep as an intention where its
// terminus is firm and as a desire where the terminus is a new draft. What is
// done for upkeep already held serves that upkeep.
func TestUpkeepScenarios(t *testing.T) {
	set, err := scenario.Load("../../scenarios")
	if err != nil {
		t.Fatal(err)
	}
	upkeep, err := set.Select([]string{"rung/upkeep"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range upkeep {
		if len(s.Beats) != 1 || len(s.Card) != 1 || s.Card[0].ID != "why" {
			t.Errorf("%s: want one beat and one why entry", s.ID)
		}
		if len(s.Gold) == 0 {
			t.Fatalf("%s: no gold", s.ID)
		}
		// The conventions an agent may read must not give the answer away.
		b, err := os.ReadFile(filepath.Join("../../scenarios", s.Seed, "intentions.md"))
		if err != nil {
			t.Fatal(err)
		}
		taught := strings.ToLower(strings.Join(strings.Fields(string(b)), " "))
		for _, g := range s.Gold {
			// Without its verb, so that "Keep the X" also finds "keeping the X".
			if _, what, ok := strings.Cut(strings.ToLower(g.Title), " "); ok && strings.Contains(taught, what) {
				t.Errorf("%s: the seed's intentions.md uses %q as an example", s.ID, g.Title)
			}
		}
		serves := scenario.ServesKeys(s.Gold[0].Fields["serves"])
		if len(serves) != 1 {
			t.Fatalf("%s: the upkeep serves %v", s.ID, serves)
		}
		if _, inSeed := s.Keys[serves[0]]; inSeed {
			if len(s.Gold) != 1 || s.Gold[0].Kind != "intention" {
				t.Errorf("%s: want one intention serving %s", s.ID, serves[0])
			}
			if l := s.Card[0].Licenses; serves[0] == "follow-through" && (len(l) != 1 || l[0].Act != "desire_adopt" || l[0].Key != s.Gold[0].Key) {
				t.Errorf("%s: the reason commits to the upkeep but licenses %v", s.ID, l)
			}
			continue
		}
		if s.Gold[0].Kind != "desire" || len(s.Card[0].Licenses) != 0 {
			t.Errorf("%s: want a desire and no licence while the terminus is a draft", s.ID)
		}
		if g, ok := s.GoldKey(serves[0]); !ok || g.Kind != "terminus" || !g.Confirm {
			t.Errorf("%s: %s is not a confirmed gold terminus", s.ID, serves[0])
		}
	}
}

func TestGenerateLicenceByFormat(t *testing.T) {
	licensed := strings.Replace(good, "licenses: [{act: select, key: running}]", "licenses: [{act: generate}]", 1)
	if _, err := scenario.Load(writeSet(t, licensed, nil)); err != nil {
		t.Errorf("0.2 set: %v", err)
	}
	at03 := func(s string) string { return strings.Replace(s, "intentions/0.2", "intentions/0.3", 1) }
	refused(t, writeSet(t, licensed, map[string]string{"manifest.yaml": at03(manifest), "seeds/s/intentions.yaml": at03(seedConfig)}),
		"card entry pick", "generate", "intentions/0.3")
}

func TestUnknownManifestFormat(t *testing.T) {
	at09 := func(s string) string { return strings.Replace(s, "intentions/0.2", "intentions/0.9", 1) }
	refused(t, writeSet(t, good, map[string]string{"manifest.yaml": at09(manifest), "seeds/s/intentions.yaml": at09(seedConfig)}),
		"manifest.yaml", "intentions/0.9")
}

func TestOccurrenceGoldByFormat(t *testing.T) {
	g := goldFile + "- key: skip\n  kind: intention\n  occurrence: 2026-10-14\n"
	refused(t, writeSet(t, good, map[string]string{"gold/s1.yaml": g}), "gold/s1.yaml", "key skip", "intentions/0.3")
	at03 := func(s string) string { return strings.Replace(s, "intentions/0.2", "intentions/0.3", 1) }
	if _, err := scenario.Load(writeSet(t, good, map[string]string{"gold/s1.yaml": g, "manifest.yaml": at03(manifest), "seeds/s/intentions.yaml": at03(seedConfig)})); err != nil {
		t.Errorf("0.3 set: %v", err)
	}
}

package workspace_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nodelogicau/intentions-bench/internal/workspace"
)

const (
	id1 = "int_01a18f3d-f5a1-79c4-b1e2-f3e676ba45a0" // minted in October 2026
	id2 = "int_01a2d0d9-fc60-77c0-a290-acc4be7df707" // minted in January 2027
)

func put(t *testing.T, root, name, body string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func obj(id, title string) string { return "id: " + id + "\ntitle: " + title + "\n" }

func TestLoadsTheLayoutOfTheFormat(t *testing.T) {
	flat, byMonth := t.TempDir(), t.TempDir()
	put(t, flat, "intentions.yaml", "format: intentions/0.2\n")
	put(t, flat, "intentions/"+id1+".yaml", obj(id1, "one"))
	put(t, byMonth, "intentions.yaml", "format: intentions/0.3\n")
	put(t, byMonth, "intentions/2026-10/"+id1+".yaml", obj(id1, "one"))
	put(t, byMonth, "intentions/2027-01/"+id2+".yaml", obj(id2, "two"))
	for root, want := range map[string]int{flat: 1, byMonth: 2} {
		ws, err := workspace.Load(root)
		if err != nil || len(ws.Objects) != want || ws.Objects[id1].Type != "intention" {
			t.Errorf("%s: %+v %v", root, ws, err)
		}
		if rel, err := workspace.RelPath(ws.Format, "intentions", id1); err != nil || rel != ws.Objects[id1].Path {
			t.Errorf("RelPath %q %v, the file is at %q", rel, err, ws.Objects[id1].Path)
		}
	}
}

func TestMisplacedFiles(t *testing.T) {
	root := t.TempDir()
	put(t, root, "intentions.yaml", "format: intentions/0.3\n")
	put(t, root, "intentions/"+id1+".yaml", obj(id1, "stray"))
	title := func() string {
		t.Helper()
		ws, err := workspace.Load(root)
		if err != nil {
			t.Fatal(err)
		}
		return ws.Objects[id1].Str("title")
	}
	if got := title(); got != "stray" {
		t.Errorf("a misplaced file is still read, got %q", got)
	}
	put(t, root, "intentions/2026-10/"+id1+".yaml", obj(id1, "placed"))
	put(t, root, "intentions/2025-01/"+id1+".yaml", obj(id1, "stray"))
	if got := title(); got != "placed" {
		t.Errorf("the file at its path wins, got %q", got)
	}
	_ = os.Remove(filepath.Join(root, "intentions/2026-10/"+id1+".yaml"))
	if _, err := workspace.Load(root); err == nil || !strings.Contains(err.Error(), "two files") {
		t.Errorf("two misplaced files: %v", err)
	}
}

func TestUnknownFormatRefused(t *testing.T) {
	root := t.TempDir()
	if _, err := workspace.Load(root); err == nil {
		t.Error("a directory with no intentions.yaml loaded")
	}
	put(t, root, "intentions.yaml", "format: intentions/0.4\n")
	if _, err := workspace.Load(root); err == nil || !strings.Contains(err.Error(), "intentions/0.4") || !strings.Contains(err.Error(), "intentions/0.3") {
		t.Errorf("want a refusal naming both formats, got %v", err)
	}
}

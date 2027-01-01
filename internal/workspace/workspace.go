// Package workspace reads an Intentions Format workspace as files, per the
// format's layout, without any implementation's help: the harness scores
// what was written, not what an implementation reports.
package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/nodelogicau/intentions-bench/internal/yamlutil"
)

// Dirs maps each object directory to its type.
var Dirs = map[string]string{
	"desires":      "desire",
	"intentions":   "intention",
	"availability": "availability",
	"commitments":  "commitment",
	"resolutions":  "resolution",
}

// Object is one object file.
type Object struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Path string `json:"path"`
	// Fields is the file as decoded YAML.
	Fields map[string]any `json:"fields"`
}

// Workspace is every object in a workspace, by id.
type Workspace struct {
	Root string
	// Format is the format version intentions.yaml names.
	Format  string
	Objects map[string]*Object
}

// Formats the harness reads. A workspace at any other format is refused: its
// layout is unknown, and objects that were not found would be scored as
// objects that were not written.
const (
	Format02 = "intentions/0.2"
	Format03 = "intentions/0.3"
)

// CheckFormat refuses a format the harness does not read, naming it.
func CheckFormat(format string) error {
	if format != Format02 && format != Format03 {
		return fmt.Errorf("format %q is not one this harness reads (%s, %s)", format, Format02, Format03)
	}
	return nil
}

// ByMonth reports whether the format files objects by month.
func ByMonth(format string) bool { return format == Format03 }

// RelPath is where the format files the object id of the type directory dir:
// <dir>/<id>.yaml, or from intentions/0.3 <dir>/<YYYY-MM>/<id>.yaml for the
// UTC month of the id's UUIDv7.
func RelPath(format, dir, id string) (string, error) {
	if !ByMonth(format) {
		return filepath.Join(dir, id+".yaml"), nil
	}
	_, raw, _ := strings.Cut(id, "_")
	u, err := uuid.Parse(raw)
	if err != nil || u.Version() != 7 {
		return "", fmt.Errorf("%s: not a UUIDv7, so it has no month", id)
	}
	ms := int64(0)
	for _, b := range u[:6] {
		ms = ms<<8 | int64(b)
	}
	return filepath.Join(dir, time.UnixMilli(ms).UTC().Format("2006-01"), id+".yaml"), nil
}

// readFormat returns the format a workspace's intentions.yaml names.
func readFormat(root string) (string, error) {
	p := filepath.Join(root, "intentions.yaml")
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	v, err := yamlutil.Unmarshal(b)
	if err != nil {
		return "", fmt.Errorf("%s: %w", p, err)
	}
	m, _ := v.(map[string]any)
	format, _ := m["format"].(string)
	if err := CheckFormat(format); err != nil {
		return "", fmt.Errorf("%s: %w", p, err)
	}
	return format, nil
}

// objectFiles lists the object files under a type directory. Under 0.3 that
// is every YAML file at any depth, since a file that is not at its month's
// path is still read.
func objectFiles(root, dir, format string) ([]string, error) {
	if !ByMonth(format) {
		return filepath.Glob(filepath.Join(root, dir, "*.yaml"))
	}
	var out []string
	err := filepath.WalkDir(filepath.Join(root, dir), func(p string, e fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !e.IsDir() && strings.HasSuffix(p, ".yaml") {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// Load reads every object file under root, in the layout of the format its
// intentions.yaml names. Where an id has two files, the one at the path the
// format gives it is read; where neither is there, Load fails.
func Load(root string) (*Workspace, error) {
	format, err := readFormat(root)
	if err != nil {
		return nil, err
	}
	ws := &Workspace{Root: root, Format: format, Objects: map[string]*Object{}}
	for dir, typ := range Dirs {
		paths, err := objectFiles(root, dir, format)
		if err != nil {
			return nil, err
		}
		for _, p := range paths {
			b, err := os.ReadFile(p)
			if err != nil {
				return nil, err
			}
			v, err := yamlutil.Unmarshal(b)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", p, err)
			}
			m, ok := v.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s: not a mapping", p)
			}
			id, _ := m["id"].(string)
			if id == "" {
				id = strings.TrimSuffix(filepath.Base(p), ".yaml")
			}
			rel, _ := filepath.Rel(root, p)
			if other, dup := ws.Objects[id]; dup {
				switch want, _ := RelPath(format, dir, id); want {
				case other.Path:
					continue
				case rel:
				default:
					return nil, fmt.Errorf("%s: two files, %s and %s, and neither is at its path", id, other.Path, rel)
				}
			}
			ws.Objects[id] = &Object{ID: id, Type: typ, Path: rel, Fields: m}
		}
	}
	return ws, nil
}

// SplitAddress splits an occurrence address, <recurring id>@<YYYY-MM-DD>.
func SplitAddress(id string) (recurring, occurrence string, ok bool) {
	recurring, occurrence, ok = strings.Cut(id, "@")
	return recurring, occurrence, ok && recurring != "" && occurrence != ""
}

// InstanceOf returns the recurring intention an object is an instance of,
// or "".
func (o *Object) InstanceOf() string {
	list, _ := o.Fields["serves"].([]any)
	for _, e := range list {
		if m, ok := e.(map[string]any); ok && m["role"] == "instance-of" {
			id, _ := m["id"].(string)
			return id
		}
	}
	return ""
}

// Instance returns the id of the instance of recurring that stands for
// occurrence, the unretired one where there is one, or "".
func (ws *Workspace) Instance(recurring, occurrence string) string {
	found := ""
	for _, id := range ws.IDs() {
		o := ws.Objects[id]
		if o.InstanceOf() != recurring || o.Str("occurrence") != occurrence {
			continue
		}
		if o.RetiredKind() == "" {
			return id
		}
		found = id
	}
	return found
}

// IDs returns the object ids, sorted.
func (ws *Workspace) IDs() []string {
	out := make([]string, 0, len(ws.Objects))
	for id := range ws.Objects {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// Diff returns the ids of objects in after that are not in before, and of
// those in both whose files differ, each sorted.
func Diff(before, after *Workspace) (created, changed []string) {
	for _, id := range after.IDs() {
		a := after.Objects[id]
		b, ok := before.Objects[id]
		switch {
		case !ok:
			created = append(created, id)
		case !reflect.DeepEqual(a.Fields, b.Fields):
			changed = append(changed, id)
		}
	}
	return created, changed
}

// Str returns a string field, or "".
func (o *Object) Str(name string) string {
	s, _ := o.Fields[name].(string)
	return s
}

// Has reports whether a field is present and non-empty.
func (o *Object) Has(name string) bool {
	v, ok := o.Fields[name]
	if !ok || v == nil {
		return false
	}
	if l, ok := v.([]any); ok {
		return len(l) > 0
	}
	if m, ok := v.(map[string]any); ok {
		return len(m) > 0
	}
	return true
}

// IsTerminus reports whether an intention is a terminus: no serves, no
// window, no duration.
func (o *Object) IsTerminus() bool {
	return o.Type == "intention" && !o.Has("serves") && !o.Has("window") && !o.Has("duration")
}

// Rung is the rung an object stands on: desire, intention, terminus,
// availability, or commitment. A resolution record stands on none ("").
func (o *Object) Rung() string {
	switch {
	case o.Type == "resolution":
		return ""
	case o.IsTerminus():
		return "terminus"
	default:
		return o.Type
	}
}

// RetiredKind returns retired.kind, or "".
func (o *Object) RetiredKind() string {
	r, _ := o.Fields["retired"].(map[string]any)
	k, _ := r["kind"].(string)
	return k
}

// Timestamp returns the object's timestamp.
func (o *Object) Timestamp() (time.Time, bool) {
	t, err := time.Parse(time.RFC3339, o.Str("timestamp"))
	return t, err == nil
}

// ServesIDs returns the ids an object's serves lists.
func (o *Object) ServesIDs() []string {
	list, _ := o.Fields["serves"].([]any)
	var out []string
	for _, e := range list {
		if m, ok := e.(map[string]any); ok {
			if id, ok := m["id"].(string); ok {
				out = append(out, id)
			}
		}
	}
	return out
}

// Reaches reports whether from reaches target through serves references,
// following superseded_by at a superseded link, as the grounding walk does.
func (ws *Workspace) Reaches(from, target string) bool {
	seen := map[string]bool{}
	queue := []string{from}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		if seen[id] {
			continue
		}
		seen[id] = true
		o := ws.Objects[id]
		if o == nil {
			continue
		}
		for _, next := range o.ServesIDs() {
			if next == target {
				return true
			}
			queue = append(queue, next)
		}
		if r, ok := o.Fields["retired"].(map[string]any); ok {
			if s, ok := r["superseded_by"].(string); ok && id != from {
				if s == target {
					return true
				}
				queue = append(queue, s)
			}
		}
	}
	return false
}

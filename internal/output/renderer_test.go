package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

type sampleResource struct {
	ID          string  `jsonapi:"primary,sample"`
	Name        string  `jsonapi:"attr,name"`
	Description *string `jsonapi:"attr,description"`
	Active      bool    `jsonapi:"attr,active"`
	Count       int     `jsonapi:"attr,count"`
	Related     *nested `jsonapi:"relation,nested"`
}

type nested struct {
	ID string `jsonapi:"primary,nested"`
}

func strPtr(s string) *string { return &s }

func singleResource() *sampleResource {
	return &sampleResource{
		ID:          "abc-123",
		Name:        "test-item",
		Description: strPtr("a description"),
		Active:      true,
		Count:       42,
		Related:     &nested{ID: "rel-1"},
	}
}

func resourceSlice() []*sampleResource {
	return []*sampleResource{
		singleResource(),
		{
			ID:     "def-456",
			Name:   "other-item",
			Active: false,
			Count:  0,
		},
	}
}

func TestRenderJSON_Single(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, singleResource(), "json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// JSON output uses JSON:API format: {type, id, attributes: {...}}
	var m map[string]any
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("output is not valid json: %v", err)
	}
	if m["id"] != "abc-123" {
		t.Errorf("expected id abc-123, got %v", m["id"])
	}
	if m["type"] != "sample" {
		t.Errorf("expected type sample, got %v", m["type"])
	}
	attrs, ok := m["attributes"].(map[string]any)
	if !ok {
		t.Fatalf("expected attributes object, got %T", m["attributes"])
	}
	if attrs["name"] != "test-item" {
		t.Errorf("expected name test-item, got %v", attrs["name"])
	}
	if attrs["active"] != true {
		t.Errorf("expected active true, got %v", attrs["active"])
	}
}

func TestRenderJSON_Slice(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, resourceSlice(), "json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// JSON output is a JSON:API array of resource objects
	var items []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &items); err != nil {
		t.Fatalf("output is not valid json array: %v", err)
	}
	if len(items) != 2 {
		t.Errorf("expected 2 items, got %d", len(items))
	}
	if items[0]["id"] != "abc-123" {
		t.Errorf("expected first item id abc-123, got %v", items[0]["id"])
	}
	if items[1]["id"] != "def-456" {
		t.Errorf("expected second item id def-456, got %v", items[1]["id"])
	}
}

func TestRenderYAML_Single(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, singleResource(), "yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "id: abc-123") {
		t.Errorf("expected yaml to contain 'id: abc-123', got:\n%s", out)
	}
	if !strings.Contains(out, "name: test-item") {
		t.Errorf("expected yaml to contain 'name: test-item', got:\n%s", out)
	}
	if !strings.Contains(out, "active: true") {
		t.Errorf("expected yaml to contain 'active: true', got:\n%s", out)
	}
}

func TestRenderYAML_Slice(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, resourceSlice(), "yaml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "abc-123") || !strings.Contains(out, "def-456") {
		t.Errorf("expected yaml to contain both IDs, got:\n%s", out)
	}
}

func TestRenderTable_Single(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, singleResource(), "table")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "abc-123") {
		t.Errorf("expected table to contain ID, got:\n%s", out)
	}
	if !strings.Contains(out, "test-item") {
		t.Errorf("expected table to contain Name, got:\n%s", out)
	}
	// AC-14: a to-one relation shows as a column with the related ID.
	if !strings.Contains(out, "rel-1") {
		t.Errorf("expected table to show the related ID, got:\n%s", out)
	}
}

func TestRenderTable_Slice(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, resourceSlice(), "table")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "abc-123") || !strings.Contains(out, "def-456") {
		t.Errorf("expected table to contain both IDs, got:\n%s", out)
	}
}

func TestRenderTSV_Single(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, singleResource(), "tsv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}
	cols := strings.Split(lines[0], "\t")
	if cols[0] != "abc-123" {
		t.Errorf("expected first column abc-123, got %s", cols[0])
	}
	if cols[1] != "test-item" {
		t.Errorf("expected second column test-item, got %s", cols[1])
	}
}

func TestRenderTSV_Slice(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, resourceSlice(), "tsv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}
}

func TestRenderNone(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, singleResource(), "none")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("expected no output for 'none' format, got %q", buf.String())
	}
}

func TestRenderUnsupportedFormat(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, singleResource(), "xml")
	if err == nil {
		t.Fatal("expected error for unsupported format")
	}
	if !strings.Contains(err.Error(), "unsupported") {
		t.Errorf("expected unsupported error, got: %v", err)
	}
}

func TestRenderTable_NilPointerField(t *testing.T) {
	r := &sampleResource{
		ID:     "nil-ptr",
		Name:   "no-desc",
		Active: false,
	}
	var buf bytes.Buffer
	err := Render(&buf, r, "table")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "nil-ptr") {
		t.Errorf("expected table to contain ID, got:\n%s", out)
	}
}

func TestRenderTSV_BoolFormatting(t *testing.T) {
	var buf bytes.Buffer
	err := Render(&buf, singleResource(), "tsv")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "true") {
		t.Errorf("expected true in tsv output, got:\n%s", out)
	}
}

func TestExtractRows(t *testing.T) {
	rows, headers := extractRows(resourceSlice())

	wantHeaders := []string{"ID", "Name", "Description", "Active", "Count", "Related"}
	if strings.Join(headers, ",") != strings.Join(wantHeaders, ",") {
		t.Errorf("headers = %v, want %v (to-one relations as ID columns, no duplicates)", headers, wantHeaders)
	}
	wantRows := [][]string{
		{"abc-123", "test-item", "a description", "true", "42", "rel-1"},
		{"def-456", "other-item", "", "false", "0", ""},
	}
	if len(rows) != len(wantRows) {
		t.Fatalf("got %d rows, want %d", len(rows), len(wantRows))
	}
	for i := range wantRows {
		if strings.Join(rows[i], ",") != strings.Join(wantRows[i], ",") {
			t.Errorf("row %d = %v, want %v", i, rows[i], wantRows[i])
		}
	}
}

func TestExtractRows_EmptySlice(t *testing.T) {
	rows, headers := extractRows([]*sampleResource{})
	if len(rows) != 0 {
		t.Errorf("expected 0 rows, got %d", len(rows))
	}
	if len(headers) != 1 || headers[0] != "ID" {
		t.Errorf("expected only ID header, got %v", headers)
	}
}

func TestRenderJSON_EmptySlice(t *testing.T) {
	for name, data := range map[string]any{
		"nil":   []*sampleResource(nil),
		"empty": []*sampleResource{},
	} {
		var buf bytes.Buffer
		if err := Render(&buf, data, "json"); err != nil {
			t.Fatalf("%s: unexpected error: %v", name, err)
		}
		if got := strings.TrimSpace(buf.String()); got != "[]" {
			t.Errorf("%s: expected [], got %q", name, got)
		}
	}
}

type linked struct {
	ID           string    `jsonapi:"primary,linked"`
	Name         string    `jsonapi:"attr,name"`
	Organization *nested   `jsonapi:"relation,organization,omitempty"`
	Vcs          *nested   `jsonapi:"relation,vcs,omitempty"`
	Jobs         []*nested `jsonapi:"relation,job,omitempty"`
}

// AC-14: to-one relations become ID columns; the organization (the scope the
// user passed) and to-many relations stay out.
func TestExtractRows_ToOneRelations(t *testing.T) {
	rows, headers := extractRows(&linked{
		ID: "w1", Name: "n", Organization: &nested{ID: "org"}, Vcs: &nested{ID: "vcs-1"},
		Jobs: []*nested{{ID: "j1"}},
	})
	if got := strings.Join(headers, ","); got != "ID,Name,Vcs" {
		t.Errorf("headers = %s", got)
	}
	if got := strings.Join(rows[0], ","); got != "w1,n,vcs-1" {
		t.Errorf("row = %s", got)
	}
}

func TestCompoundInput(t *testing.T) {
	for _, data := range []any{nil, []*sampleResource{}} {
		var b bytes.Buffer
		if err := RenderCompound(&b, data, "nested"); err != nil || b.String() != "{\n    \"data\": [],\n    \"included\": []\n}\n" {
			t.Fatalf("%v %s", err, b.String())
		}
	}
	if err := RenderCompound(new(bytes.Buffer), 42, "nested"); err == nil {
		t.Fatal("expected invalid input error")
	}
}

func TestCompoundPaths(t *testing.T) {
	type group struct {
		ID      string            `jsonapi:"primary,group"`
		Members []*sampleResource `jsonapi:"relation,members"`
		Owner   *nested           `jsonapi:"relation,owner"`
	}
	data := []*group{{ID: "g", Members: []*sampleResource{{ID: "a", Related: &nested{ID: "n"}}, {ID: "b"}}, Owner: &nested{ID: "o"}}}
	old := HideNulls
	defer func() { HideNulls = old }()
	for _, hide := range []bool{false, true} {
		HideNulls = hide
		var b bytes.Buffer
		if err := RenderCompound(&b, data, " members . nested, owner, members "); err != nil {
			t.Fatal(err)
		}
		var doc struct{ Included []struct{ ID string } }
		if err := json.Unmarshal(b.Bytes(), &doc); err != nil || len(doc.Included) != 4 || strings.Contains(b.String(), `"description": null`) == hide {
			t.Fatalf("%v %s", err, b.String())
		}
	}
}

package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/google/jsonapi"
	"github.com/kataras/tablewriter"
	"gopkg.in/yaml.v3"
)

// HideNulls controls whether null values are stripped from JSON output.
// Defaults to true. Set via --hide-nulls flag.
var HideNulls = true

// Render writes data to w in the specified format.
// Supported formats: json, yaml, table, tsv, none.
func Render(w io.Writer, data any, format string) error {
	switch format {
	case "json":
		return renderJSON(w, data)
	case "yaml":
		return renderYAML(w, data)
	case "table":
		return renderTable(w, data)
	case "tsv":
		return renderTSV(w, data)
	case "none":
		return nil
	default:
		return fmt.Errorf("unsupported output format: %q", format)
	}
}

func renderJSON(w io.Writer, data any) error {
	b, err := marshalJSONAPI(data)
	if err != nil {
		return fmt.Errorf("failed to marshal json: %w", err)
	}
	_, err = fmt.Fprintf(w, "%s\n", b)
	return err
}

// marshalJSONAPI serializes data using the JSON:API format for backwards
// compatibility, then unwraps the "data" envelope so the output is just
// the resource array or object (matching the original CLI output).
func marshalJSONAPI(data any) ([]byte, error) {
	v := reflect.ValueOf(data)

	// Empty or nil slices render as an empty JSON array.
	if v.Kind() == reflect.Slice && v.Len() == 0 {
		return []byte("[]"), nil
	}

	if !isJSONAPIStruct(v) {
		return json.MarshalIndent(data, "", "    ")
	}

	// jsonapi.MarshalPayload requires *Struct or []*Struct.
	// If we got a plain struct value, take its address.
	if v.Kind() == reflect.Struct {
		ptr := reflect.New(v.Type())
		ptr.Elem().Set(v)
		data = ptr.Interface()
	}

	var buf bytes.Buffer
	if err := jsonapi.MarshalPayload(&buf, data); err != nil {
		return json.MarshalIndent(data, "", "    ")
	}

	// Unwrap: extract .data from the envelope.
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &envelope); err != nil {
		return json.MarshalIndent(data, "", "    ")
	}

	raw, ok := envelope["data"]
	if !ok || len(raw) == 0 {
		return json.MarshalIndent(data, "", "    ")
	}

	if HideNulls {
		var err2 error
		raw, err2 = stripNulls(raw)
		if err2 != nil {
			return nil, err2
		}
	}

	return json.MarshalIndent(raw, "", "    ")
}

func isJSONAPIStruct(v reflect.Value) bool {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return false
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Slice {
		if v.Len() == 0 {
			return false
		}
		return isJSONAPIStruct(v.Index(0))
	}
	if v.Kind() != reflect.Struct {
		return false
	}
	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		if strings.Contains(t.Field(i).Tag.Get("jsonapi"), "primary") {
			return true
		}
	}
	return false
}

// stripNulls recursively removes null values from JSON objects.
func stripNulls(data json.RawMessage) (json.RawMessage, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return data, err
	}
	cleaned := stripNullsValue(v)
	return json.Marshal(cleaned)
}

func stripNullsValue(v any) any {
	switch val := v.(type) {
	case map[string]any:
		cleaned := make(map[string]any, len(val))
		for k, item := range val {
			if item == nil {
				continue
			}
			cleaned[k] = stripNullsValue(item)
		}
		return cleaned
	case []any:
		cleaned := make([]any, len(val))
		for i, item := range val {
			cleaned[i] = stripNullsValue(item)
		}
		return cleaned
	default:
		return v
	}
}

func renderYAML(w io.Writer, data any) error {
	b, err := yaml.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal yaml: %w", err)
	}
	_, err = w.Write(b)
	return err
}

func renderTable(w io.Writer, data any) error {
	rows, headers := extractRows(data)
	return writeTable(w, headers, rows)
}

func renderTSV(w io.Writer, data any) error {
	rows, _ := extractRows(data)
	return writeTSV(w, rows)
}

// RenderRows writes rows that are already strings as a table (with headers)
// or as tsv (without), for data that is not a resource struct. Other formats
// are an error: callers handle json, yaml and none themselves.
func RenderRows(w io.Writer, headers []string, rows [][]string, format string) error {
	switch format {
	case "table":
		return writeTable(w, headers, rows)
	case "tsv":
		return writeTSV(w, rows)
	default:
		return fmt.Errorf("RenderRows: unsupported format %q", format)
	}
}

func writeTable(w io.Writer, headers []string, rows [][]string) error {
	if len(rows) == 0 {
		return nil
	}
	table := tablewriter.NewWriter(w)
	table.SetHeader(headers)
	table.AppendBulk(rows)
	table.SetBorders(tablewriter.Border{Left: true, Top: false, Right: true, Bottom: false})
	table.SetCaption(true, " ")
	table.SetCenterSeparator("|")
	table.Render()
	return nil
}

func writeTSV(w io.Writer, rows [][]string) error {
	for _, row := range rows {
		if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return nil
}

// extractRows converts a struct or slice of structs into string rows and headers.
// ID is always the first column. A to-one relation (other than organization, the
// scope the user passed) becomes a column with the related ID; to-many relations
// are skipped.
func extractRows(data any) ([][]string, []string) {
	v := reflect.ValueOf(data)
	headers := []string{"ID"}
	var rows [][]string

	if v.Kind() == reflect.Slice {
		for i := 0; i < v.Len(); i++ {
			elem := v.Index(i).Interface()
			d := reflect.Indirect(reflect.ValueOf(elem))
			row := []string{d.FieldByName("ID").String()}
			row, headers = appendFields(d, row, headers, i == 0)
			rows = append(rows, row)
		}
	} else {
		d := reflect.Indirect(v)
		row := []string{d.FieldByName("ID").String()}
		row, headers = appendFields(d, row, headers, true)
		rows = append(rows, row)
	}
	return rows, headers
}

func appendFields(d reflect.Value, row []string, headers []string, buildHeaders bool) ([]string, []string) {
	for j := 0; j < d.NumField(); j++ {
		field := d.Type().Field(j)
		if field.Name == "ID" || !field.IsExported() {
			continue
		}
		tag := field.Tag.Get("jsonapi")
		if strings.HasPrefix(tag, "relation,") {
			// Columns stay aligned across rows: the related ID, or "" when unset.
			name := strings.Split(tag, ",")[1]
			if field.Type.Kind() != reflect.Pointer || name == "organization" {
				continue
			}
			if buildHeaders {
				headers = append(headers, field.Name)
			}
			row = append(row, relatedID(d.Field(j)))
			continue
		}
		if buildHeaders {
			headers = append(headers, field.Name)
		}
		row = append(row, formatFieldValue(d.Field(j)))
	}
	return row, headers
}

// relatedID returns the ID of a to-one relation, or "" when it is unset.
func relatedID(v reflect.Value) string {
	if v.IsNil() {
		return ""
	}
	id := v.Elem().FieldByName("ID")
	if !id.IsValid() || id.Kind() != reflect.String {
		return ""
	}
	return id.String()
}

func formatFieldValue(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Bool:
		return fmt.Sprintf("%t", v.Bool())
	case reflect.Pointer:
		if v.IsNil() {
			return ""
		}
		elem := v.Elem()
		if t, ok := elem.Interface().(time.Time); ok {
			return t.Format(time.RFC3339)
		}
		switch elem.Kind() {
		case reflect.String:
			return elem.String()
		case reflect.Bool:
			return fmt.Sprintf("%t", elem.Bool())
		default:
			return formatFieldValue(elem)
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%d", v.Int())
	case reflect.Slice, reflect.Array:
		// A list joins its items with commas; an empty one is an empty cell.
		items := make([]string, v.Len())
		for i := range items {
			items[i] = formatFieldValue(v.Index(i))
		}
		return strings.Join(items, ",")
	case reflect.Map:
		// key=value pairs sorted by key, so the output is stable.
		pairs := make([]string, 0, v.Len())
		for _, k := range v.MapKeys() {
			pairs = append(pairs, fmt.Sprintf("%v=%s", k.Interface(), formatFieldValue(v.MapIndex(k))))
		}
		sort.Strings(pairs)
		return strings.Join(pairs, ",")
	case reflect.Interface:
		if v.IsNil() {
			return ""
		}
		return formatFieldValue(v.Elem())
	default:
		if v.Kind() == reflect.String {
			return v.String()
		}
		return fmt.Sprintf("%v", v.Interface())
	}
}

// NormalizeInclude canonicalizes relationship paths for the query and rendering.
func NormalizeInclude(include string) string {
	var paths []string
	for _, path := range strings.Split(include, ",") {
		var names []string
		for _, name := range strings.Split(path, ".") {
			if name = strings.TrimSpace(name); name != "" {
				names = append(names, name)
			}
		}
		if len(names) > 0 {
			paths = append(paths, strings.Join(names, "."))
		}
	}
	return strings.Join(paths, ",")
}

// RenderCompound retains only requested paths. The JSON:API encoder also
// emits placeholder nodes for links that only carried an ID.
func RenderCompound(w io.Writer, data any, include string) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "    ")
	v := reflect.ValueOf(data)
	if !v.IsValid() || (v.Kind() == reflect.Slice && v.Len() == 0) {
		return enc.Encode(map[string][]any{"data": {}, "included": {}})
	}
	if v.Kind() != reflect.Slice {
		return fmt.Errorf("compound output requires a slice, got %T", data)
	}
	include = NormalizeInclude(include)
	var buf bytes.Buffer
	if err := jsonapi.MarshalPayload(&buf, data); err != nil {
		return err
	}
	var doc struct {
		Data     []map[string]any `json:"data"`
		Included []map[string]any `json:"included"`
	}
	dec := json.NewDecoder(&buf)
	dec.UseNumber()
	if err := dec.Decode(&doc); err != nil {
		return err
	}
	type key struct{ typ, id any }
	index := map[key]map[string]any{}
	for _, node := range doc.Included {
		index[key{node["type"], node["id"]}] = node
	}
	doc.Included = []map[string]any{}
	seen := map[key]bool{}
	for _, path := range strings.Split(include, ",") {
		parents := doc.Data
		for _, name := range strings.Split(path, ".") {
			var next []map[string]any
			for _, parent := range parents {
				rels, _ := parent["relationships"].(map[string]any)
				rel, _ := rels[name].(map[string]any)
				links, many := rel["data"].([]any)
				if !many {
					links = []any{rel["data"]}
				}
				for _, v := range links {
					link, _ := v.(map[string]any)
					if link == nil {
						continue
					}
					k := key{link["type"], link["id"]}
					if node, ok := index[k]; ok {
						next = append(next, node)
						if !seen[k] {
							seen[k] = true
							doc.Included = append(doc.Included, node)
						}
					}
				}
			}
			parents = next
		}
	}
	if HideNulls {
		for _, nodes := range [][]map[string]any{doc.Data, doc.Included} {
			for i, node := range nodes {
				nodes[i], _ = stripNullsValue(node).(map[string]any)
			}
		}
	}
	return enc.Encode(doc)
}

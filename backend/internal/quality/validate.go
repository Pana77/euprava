package quality

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

type Field struct {
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

type Schema struct {
	Fields map[string]Field `json:"fields"`
}

type Issue struct {
	Code  string `json:"code"`
	Row   int    `json:"row,omitempty"`
	Field string `json:"field,omitempty"`
}

type Report struct {
	Passed bool    `json:"passed"`
	Issues []Issue `json:"issues"`
}

// Validate checks metadata, record shape, field types, and duplicate records.
func Validate(title, description string, schema Schema, records []json.RawMessage) Report {
	report := Report{Issues: []Issue{}}
	add := func(code string, row int, field string) {
		report.Issues = append(report.Issues, Issue{Code: code, Row: row, Field: field})
	}
	if title == "" {
		add("missing_title", 0, "")
	}
	if description == "" {
		add("missing_description", 0, "")
	}
	if len(schema.Fields) == 0 {
		add("missing_schema", 0, "")
	}
	fields := make([]string, 0, len(schema.Fields))
	for name, field := range schema.Fields {
		fields = append(fields, name)
		if name == "" || (field.Type != "string" && field.Type != "number" && field.Type != "boolean") {
			add("invalid_field", 0, name)
		}
	}
	sort.Strings(fields)
	if len(records) == 0 {
		add("missing_records", 0, "")
	}
	seen := map[string]bool{}
	for index, raw := range records {
		var row map[string]any
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if !json.Valid(raw) || decoder.Decode(&row) != nil || row == nil {
			add("invalid_structure", index+1, "")
			continue
		}
		keys := make([]string, 0, len(row))
		for key := range row {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			if _, ok := schema.Fields[key]; !ok {
				add("unknown_field", index+1, key)
			}
		}
		for _, name := range fields {
			field := schema.Fields[name]
			value, ok := row[name]
			if !ok || value == nil || value == "" {
				if field.Required {
					add("missing_value", index+1, name)
				}
				continue
			}
			valid := false
			switch field.Type {
			case "string":
				_, valid = value.(string)
			case "number":
				_, valid = value.(json.Number)
			case "boolean":
				_, valid = value.(bool)
			}
			if !valid {
				add("invalid_type", index+1, name)
			}
		}
		canonical, err := json.Marshal(row)
		if err != nil {
			add("invalid_structure", index+1, "")
			continue
		}
		key := string(canonical)
		if seen[key] {
			add("duplicate_record", index+1, "")
		}
		seen[key] = true
	}
	sort.SliceStable(report.Issues, func(i, j int) bool {
		a, b := report.Issues[i], report.Issues[j]
		return fmt.Sprintf("%08d:%s:%s", a.Row, a.Field, a.Code) < fmt.Sprintf("%08d:%s:%s", b.Row, b.Field, b.Code)
	})
	report.Passed = len(report.Issues) == 0
	return report
}

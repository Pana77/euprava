package quality

import (
	"encoding/json"
	"testing"
)

func TestValidate(t *testing.T) {
	schema := Schema{Fields: map[string]Field{"name": {Type: "string", Required: true}, "count": {Type: "number", Required: true}}}
	good := []json.RawMessage{json.RawMessage(`{"name":"Example","count":12}`)}
	if !Validate("Title", "Description", schema, good).Passed {
		t.Fatal("valid record rejected")
	}
	bad := []json.RawMessage{json.RawMessage(`{"name":"Example","count":"12"}`), json.RawMessage(`{"count":"12","name":"Example"}`), json.RawMessage(`{"extra":true}`), json.RawMessage(`[]`)}
	report := Validate("", "", schema, bad)
	codes := map[string]bool{}
	for _, issue := range report.Issues {
		codes[issue.Code] = true
	}
	for _, code := range []string{"missing_title", "missing_description", "invalid_type", "duplicate_record", "missing_value", "unknown_field", "invalid_structure"} {
		if !codes[code] {
			t.Errorf("missing issue %s", code)
		}
	}
	if report.Passed {
		t.Fatal("invalid records accepted")
	}
}

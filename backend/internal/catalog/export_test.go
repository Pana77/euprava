package catalog

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
)

func TestCSVProtectsSpreadsheetCells(t *testing.T) {
	data, err := encodeCSV([]json.RawMessage{json.RawMessage(`{" =header":"  =1+1","value":"\t@SUM(1)"}`)})
	if err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0][0] != "' =header" || rows[1][0] != "'  =1+1" || rows[1][1] != "'\t@SUM(1)" {
		t.Fatalf("unsafe CSV: %q", rows)
	}
}

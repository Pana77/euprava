package catalog

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

func encodeCSV(rows []json.RawMessage) ([]byte, error) {
	records := make([]map[string]any, 0, len(rows))
	keys := map[string]bool{}
	for _, raw := range rows {
		var row map[string]any
		if err := json.Unmarshal(raw, &row); err != nil {
			return nil, err
		}
		records = append(records, row)
		for key := range row {
			keys[key] = true
		}
	}
	columns := make([]string, 0, len(keys))
	for key := range keys {
		columns = append(columns, key)
	}
	sort.Strings(columns)
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	safe := func(s string) string {
		trimmed := strings.TrimLeftFunc(s, func(r rune) bool { return unicode.IsSpace(r) || r == '\ufeff' })
		if strings.HasPrefix(s, "\t") || strings.HasPrefix(s, "\r") || strings.HasPrefix(s, "\n") ||
			(len(trimmed) > 0 && strings.ContainsRune("=+-@", rune(trimmed[0]))) {
			return "'" + s
		}
		return s
	}
	header := make([]string, len(columns))
	for i, key := range columns {
		header[i] = safe(key)
	}
	if err := writer.Write(header); err != nil {
		return nil, err
	}
	for _, row := range records {
		values := make([]string, len(columns))
		for i, key := range columns {
			if row[key] != nil {
				values[i] = safe(fmt.Sprint(row[key]))
			}
		}
		if err := writer.Write(values); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	return buffer.Bytes(), writer.Error()
}

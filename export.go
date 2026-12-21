package djonggo

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
)

// sanitizeCSVCell guards against spreadsheet formula injection (CWE-1236) by
// prefixing cells that begin with formula trigger characters.
func sanitizeCSVCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	default:
		return s
	}
}

// ToCSV serializes rows as RFC 4180 CSV with formula-injection protection.
func ToCSV(headers []string, rows []map[string]any) string {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	safeHeaders := make([]string, len(headers))
	for i, h := range headers {
		safeHeaders[i] = sanitizeCSVCell(h)
	}
	_ = w.Write(safeHeaders)
	for _, row := range rows {
		rec := make([]string, len(headers))
		for i, h := range headers {
			if val, ok := row[h]; ok && val != nil {
				rec[i] = sanitizeCSVCell(fmt.Sprint(val))
			}
		}
		_ = w.Write(rec)
	}
	w.Flush()
	return buf.String()
}

// ToNDJSON serializes records as newline-delimited JSON (NDJSON).
func ToNDJSON(records []map[string]any) (string, error) {
	var b strings.Builder
	for _, rec := range records {
		raw, err := json.Marshal(rec)
		if err != nil {
			return "", err
		}
		b.Write(raw)
		b.WriteByte('\n')
	}
	return b.String(), nil
}

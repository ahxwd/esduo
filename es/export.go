package es

import (
	"encoding/csv"
	"encoding/json"
	"strings"
)

// ExportSearchJSON returns the pretty raw JSON of a search response.
func ExportSearchJSON(res *SearchResult) []byte {
	if res == nil {
		return nil
	}
	if res.RawJSON != "" {
		return []byte(res.RawJSON)
	}
	if res.Raw != nil {
		if b, err := json.MarshalIndent(res.Raw, "", "  "); err == nil {
			return b
		}
	}
	return []byte("{}")
}

// ExportSearchCSV renders hits as CSV: meta columns followed by _source keys.
func ExportSearchCSV(res *SearchResult, columns []string) ([]byte, error) {
	var b strings.Builder
	w := csv.NewWriter(&b)
	header := []string{"_index", "_type", "_id", "_score"}
	header = append(header, columns...)
	if err := w.Write(header); err != nil {
		return nil, err
	}
	if res != nil {
		for _, h := range res.Hits {
			row := []string{h.Index, h.Type, h.ID, h.Value("_score")}
			flat := FlattenDoc(h.Source)
			for _, col := range columns {
				row = append(row, flat[col])
			}
			if err := w.Write(row); err != nil {
				return nil, err
			}
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return []byte(b.String()), nil
}

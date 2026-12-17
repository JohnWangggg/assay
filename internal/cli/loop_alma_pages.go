package cli

import (
	"bytes"
	"encoding/json/jsontext"
	strict "encoding/json/v2"
)

// Accept the original object or a JSON array of unmodified, ordered exports.
// Never infer the next offset from a short page, or normalize an invalid chain.
func almaPages(inputs [][]byte) ([]jsontext.Value, int) {
	if len(inputs) == 0 || len(inputs) > 64 {
		return nil, 0
	}
	var raw []jsontext.Value
	for _, data := range inputs {
		data = bytes.Trim(data, " \t\r\n")
		if len(data) == 0 {
			return nil, 0
		}
		if len(inputs) == 1 && data[0] == '[' {
			if strict.Unmarshal(data, &raw) != nil || len(raw) < 2 || len(raw) > 64 {
				return nil, 0
			}
		} else {
			raw = append(raw, data)
		}
	}
	var messages []jsontext.Value
	total := 0
	for i, part := range raw {
		p, ok := checkedAlmaPage(part, len(messages), total)
		if !ok || *p.More != (i+1 < len(raw)) {
			return nil, 0
		}
		total = p.Total
		messages = append(messages, p.Messages...)
	}
	return messages, len(raw)
}

func checkedAlmaPage(raw []byte, offset, total int) (almaPageData, bool) {
	var p almaPageData
	var missing []string
	if strict.Unmarshal(raw, &p) != nil || p.Scope != "active-path" || p.Mode != "original" || p.Total < 1 || p.Total > 6400 || total != 0 && p.Total != total ||
		p.Limit != 100 || p.Offset == nil || *p.Offset != offset || p.More == nil || p.Truncated == nil || *p.Truncated ||
		strict.Unmarshal(p.Missing, &missing) != nil || missing == nil || len(missing) != 0 || len(p.Messages) == 0 || len(p.Messages) != min(100, p.Total-offset) {
		return p, false
	}
	end := offset + len(p.Messages)
	if end == p.Total {
		return p, !*p.More && string(p.Next) == "null"
	}
	var next int
	return p, *p.More && strict.Unmarshal(p.Next, &next) == nil && next == end
}

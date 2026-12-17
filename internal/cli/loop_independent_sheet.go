package cli

import strict "encoding/json/v2"

type independentSheet struct {
	Version string           `json:"version"`
	Digest  string           `json:"review_sha256"`
	Minimum int              `json:"minimum"`
	Days    int              `json:"days"`
	Rows    []independentRow `json:"rows"`
}

type independentRow struct {
	Request    int    `json:"request"`
	Case       string `json:"case"`
	Eligible   string `json:"eligible"`
	Reminded   string `json:"reminded"`
	Injected   string `json:"injected"`
	Comparable string `json:"comparable"`
	Risk       string `json:"risk"`
	Exception  string `json:"exception"`
}

func readIndependentSheet(path, digest string, requests []int) *independentSheet {
	if path == "" || path == "-" || !learnDigest.MatchString(digest) || len(requests) == 0 || len(requests) > 128 {
		return nil
	}
	previous := 0
	for _, request := range requests {
		if request <= previous || request > 6400 {
			return nil
		}
		previous = request
	}

	// Every field excludes its zero value, so missing and null values both fail validation.
	var sheet independentSheet
	if strict.Unmarshal(readObservation(path, 256<<10), &sheet, strict.RejectUnknownMembers(true)) != nil ||
		sheet.Version != "v1" || sheet.Digest != digest || sheet.Minimum < 2 || sheet.Minimum > 128 ||
		sheet.Days < 2 || sheet.Days > sheet.Minimum || len(sheet.Rows) != len(requests) {
		return nil
	}
	seen := make(map[string]bool, len(requests))
	for i, row := range sheet.Rows {
		if row.Request != requests[i] || !guideSlug(row.Case) || seen[row.Case] {
			return nil
		}
		seen[row.Case] = true
		for _, answer := range []string{row.Eligible, row.Reminded, row.Injected, row.Comparable, row.Exception} {
			if answer != "yes" && answer != "no" && answer != "unknown" {
				return nil
			}
		}
		if row.Risk != "ordinary" && row.Risk != "high" && row.Risk != "unknown" {
			return nil
		}
	}
	return &sheet
}

package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadIndependentSheet(t *testing.T) {
	digest := strings.Repeat("a", 64)
	const row = `{"request":1,"case":"case-a","eligible":"yes","reminded":"no","injected":"unknown","comparable":"yes","risk":"ordinary","exception":"no"}`
	sheet := func(rows string) string {
		return `{"version":"v1","review_sha256":"` + digest + `","minimum":3,"days":2,"rows":[` + rows + `]}`
	}
	valid := sheet(row)
	path := filepath.Join(t.TempDir(), "sheet.json")
	write := func(body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	one := []int{1}
	write(valid)
	got := readIndependentSheet(path, digest, one)
	if got == nil || got.Version != "v1" || got.Digest != digest || got.Minimum != 3 || got.Days != 2 || len(got.Rows) != 1 {
		t.Fatal("valid sheet did not round-trip")
	}
	r := got.Rows[0]
	if r.Request != 1 || r.Case != "case-a" || r.Eligible != "yes" || r.Reminded != "no" || r.Injected != "unknown" || r.Comparable != "yes" || r.Risk != "ordinary" || r.Exception != "no" {
		t.Fatal("incorrect row fields")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != valid {
		t.Fatal("input changed")
	}
	t.Chdir(t.TempDir())
	if err := os.WriteFile("-", []byte(valid), 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", "-", "missing"} {
		if readIndependentSheet(name, digest, one) != nil {
			t.Error("accepted invalid path")
		}
	}
	check := func(name, body, hash string, requests []int, want bool) {
		t.Helper()
		write(body)
		if (readIndependentSheet(path, hash, requests) != nil) != want {
			t.Errorf("%s: expected acceptance %t", name, want)
		}
	}
	for _, tc := range []struct{ name, from, to string }{
		{"version", `"v1"`, `"v2"`},
		{"duplicate key", `"version"`, `"version":"v1","version"`},
		{"duplicate row key", `"case"`, `"case":"case-a","case"`},
		{"unknown key", `"days"`, `"extra":0,"days"`},
		{"unknown row key", `"risk"`, `"extra":0,"risk"`},
		{"key case", `"days"`, `"Days"`},
		{"row key case", `"request"`, `"Request"`},
		{"null integer", `"days":2`, `"days":null`},
		{"null rows", `[` + row + `]`, `null`},
		{"null row", row, `null`},
		{"null string", `"case-a"`, `null`},
		{"slug", `case-a`, `case/a`},
		{"minimum low", `:3`, `:1`},
		{"minimum high", `:3`, `:129`},
		{"days low", `:2`, `:1`},
		{"days high", `:2`, `:4`},
		{"quoted number", `:3`, `:"3"`},
	} {
		check(tc.name, strings.Replace(valid, tc.from, tc.to, 1), digest, one, false)
	}
	for _, field := range []string{`"eligible":"yes"`, `"reminded":"no"`, `"injected":"unknown"`, `"comparable":"yes"`, `"risk":"ordinary"`, `"exception":"no"`} {
		key, _, _ := strings.Cut(field, ":")
		for _, value := range []string{`null`, `""`, `"YES"`, `true`} {
			check("invalid "+key, strings.Replace(valid, field, key+":"+value, 1), digest, one, false)
		}
		check("missing "+key, strings.Replace(valid, ","+field, "", 1), digest, one, false)
	}
	for _, risk := range []string{"high", "unknown", "yes"} {
		check("risk", strings.Replace(valid, "ordinary", risk, 1), digest, one, risk != "yes")
	}
	check("trailing value", valid+"{}", digest, one, false)
	check("digest mismatch", valid, strings.Repeat("b", 64), one, false)
	for _, hash := range []string{strings.ToUpper(digest), digest[:63], strings.Repeat("g", 64), ""} {
		check("invalid digest", strings.Replace(valid, digest, hash, 1), hash, one, false)
	}
	padded := valid + strings.Repeat(" ", (256<<10)-len(valid))
	check("size limit", padded, digest, one, true)
	check("oversize", padded+" ", digest, one, false)
	check("minimum boundary", strings.Replace(valid, ":3", ":2", 1), digest, one, true)
	check("missing row", valid, digest, []int{1, 2}, false)
	second := strings.Replace(row, ":1", ":6400", 1)
	check("duplicate case", sheet(row+","+second), digest, []int{1, 6400}, false)
	pair := sheet(row + "," + strings.Replace(second, "case-a", "case-b", 1))
	check("sparse requests", pair, digest, []int{1, 6400}, true)
	check("extra row", pair, digest, one, false)
	check("mismatch", pair, digest, []int{1, 2}, false)
	matching := func(requests []int) string {
		var rows []string
		for i, id := range requests {
			s := strings.Replace(row, ":1", fmt.Sprintf(":%d", id), 1)
			rows = append(rows, strings.Replace(s, "case-a", fmt.Sprintf("case-%d", i), 1))
		}
		return sheet(strings.Join(rows, ","))
	}
	for _, ids := range [][]int{nil, {0}, {6401}, {2, 1}, {1, 1}} {
		check("invalid requests", matching(ids), digest, ids, false)
	}
	check("reordered rows", matching([]int{2, 1}), digest, []int{1, 2}, false)
	ids := make([]int, 129)
	for i := range ids {
		ids[i] = i + 1
	}
	check("too many", matching(ids), digest, ids, false)
	check("upper bounds", strings.Replace(matching(ids[:128]), `"minimum":3,"days":2`, `"minimum":128,"days":128`, 1), digest, ids[:128], true)
}

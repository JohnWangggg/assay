package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestDocumentRolesLocations(t *testing.T) {
	source := []byte("\r\n---\r\ndescription: Use when sorting shells\r\n---\r\n\r\nRun the check.\r\nBecause shells vary.\r\n> Run the check.\r\n    Run the check.\r\n---\r\nRun the check.\r\n~~~~\r\n~~~\r\nRun the check.")
	units := indexPassages(source)
	before := slices.Clone(units)
	want := []documentRole{
		{2, 2, 0, "frontmatter", "metadata"},
		{3, 3, 0, "frontmatter", "trigger"},
		{4, 4, 0, "frontmatter", "metadata"},
		{6, 6, 1, "body", "step"},
		{7, 7, 1, "body", "rationale"},
		{8, 8, 0, "quote", "unknown"},
		{9, 9, 0, "indent", "unknown"},
		{10, 10, 0, "separator", "unknown"},
		{11, 11, 2, "body", "step"},
		{12, 12, 0, "fence", "unknown"},
		{13, 13, 0, "fence", "unknown"},
		{14, 14, 0, "fence", "unknown"},
	}
	got := documentRoles(source, units)
	if !slices.Equal(got, want) || !slices.Equal(units, before) {
		t.Fatalf("locations = %+v", got)
	}
	data, err := json.Marshal(got[1])
	if err != nil || string(data) != `{"start":3,"end":3,"unit_id":0,"region":"frontmatter","role":"trigger"}` {
		t.Fatalf("unexpected output %s, %v", data, err)
	}
	if got := documentRoles(source, units[1:]); got[3].UnitID != 0 || got[8].UnitID != 2 {
		t.Fatal("reassigned a missing or non-contiguous ID")
	}
}

func TestDocumentRoles(t *testing.T) {
	for _, tc := range []struct{ text, roles string }{
		{"\r\n \t\n", ""},
		{"Counterexample:\nRule: Always check before labeling.\nRun checks.\n\nRun checks.", "counterexample counterexample counterexample step"},
		{"1.反例：先记录。\n2.运行检查。\n\nE.g. run checks.\nRun checks.", "counterexample counterexample example example"},
		{"1.25 oz\nChecks may fail before sorting.\n`Run checks before editing.`", "unknown unknown unknown"},
		{"Run checks only if dry.\n先称重，仅当标签干燥时。\nDo not edit before checking.\nMaybe edit before checking.", "condition condition principle unknown"},
		{"Example: Run checks.\nWhy: ink fades.\nScenario: wet labels.\nException: wax.\n1. Sort shells.\n2. Label shells.", "example rationale trigger exception step step"},
		{"## Negative examples\nRun checks.\n## 正面示例\n执行检查。\n## Steps\n1. Sort shells.\n2. Label shells.", "heading counterexample heading example heading step step"},
		{"## Description\nCheck weight before sorting.\n## Usage scenarios\nSort shells.\n## Procedure\nCheck weight before sorting.", "heading rationale heading trigger heading step"},
		{"---\ndescription: Shell sorting; use when labeling.\nnotes: Use for sorting\n---", "metadata trigger metadata metadata"},
		{"---\nname: Use for sorting\ndescription: Sort shells before labeling.\n---", "metadata metadata metadata metadata"},
		{"---\ndescription: 'Shells. Use for sorting.'\n---", "metadata trigger metadata"},
		{"---\ndescription: >\n  用于整理贝壳\n---", "metadata metadata trigger metadata"},
		{"---\ndescription: Do not use when wet\nRun the check.", "metadata metadata metadata"},
		{"# Examples\nRun checks.\n## Bad example\n### Steps\n1. Run checks.\n## More\nRun checks.\n# Tools\nRun checks.", "heading example heading heading counterexample heading example heading step"},
		{"## 反例\n> # 步骤\n```\n# 步骤\n```\n先检查再记录。\n## 原则\n保持一致。\n## 其他\n贝壳。", "heading unknown unknown unknown unknown counterexample heading principle heading unknown"},
		{"反例：\n1. 先贴标签。\n2. 再称重。\n\n正例：先称重再贴标签。", "counterexample counterexample counterexample example"},
		{"**Bad example:** Run checks.\n\nFor example, run checks.\n\nAlways keep labels dry.\nIf wet, wait.\nUnless marked, wait.", "counterexample example principle condition exception"},
		{"场景：整理贝壳\n说明：标签有两种。\n原理：水会蒸发。\n为什么：避免褪色。\n如果潮湿，等待。\n除非已标记。\n先称重，再记录。", "trigger rationale rationale rationale condition exception step"},
		{"## When to use\nShell sorting\n## Why\nInk fades.\n## Exceptions\nWet shells\n## Conditions\nDry labels", "heading trigger heading rationale heading exception heading condition"},
		{"Use when sorting.\nCheck weight before labeling.\nMaybe run checks?\n- Blue shells\nSome context.", "trigger step unknown unknown unknown"},
	} {
		source := []byte(tc.text)
		got := documentRoles(source, indexPassages(source))
		var roles []string
		for _, r := range got {
			roles = append(roles, r.Role)
		}
		if strings.Join(roles, " ") != tc.roles {
			t.Errorf("%q: got %v, want %s", tc.text, roles, tc.roles)
		}
	}
}

package cli

import "testing"

const freshVerificationRule = "If you haven't run the verification command in this message, you cannot claim it passes."

func TestFreshVerificationDiscovery(t *testing.T) {
	// Keep the two body statements and their physical positions, without pack metadata.
	guide := "---\nname: demo\ndescription: example\n---\n\n# Review\n\n## Overview\n\n" +
		"**Core principle:** Evidence before claims, always.\n\n\n\n## Rule\n\n```\nexample\n```\n\n" + freshVerificationRule
	c := comparePracticeSources([][]byte{[]byte(guide)}, []string{"demo"}, nil)
	if c == nil {
		t.Fatal("guide rejected")
	}
	r := newDiscovery(c, "claude-code")
	r.match(discoveryPattern{Practice: "verify_before_done"}, 0, 0)
	p := r.Patterns[0]
	if len(p.Anchors) != 1 || p.Anchors[0].Source != 1 || p.Anchors[0].Line != 20 || p.Anchors[0].Stance != "support" {
		t.Fatalf("want one verify_before_done support at 1:L20, got %s %+v", p.Status, p.Anchors)
	}
}

func TestFreshVerificationWording(t *testing.T) {
	for _, line := range []string{"If you have not run the verification command, you cannot claim it passed.", "If you haven’t run the tests in this session, you must not claim they pass.", "If you have not run the check, you can't claim it passed."} {
		c := comparePracticeSources([][]byte{[]byte("# Guidance\n" + line)}, []string{"team"}, nil)
		if c == nil || len(c.Families) != 1 || c.Families[0].Practice != "verify_before_done" || c.Families[0].Leads[0].Line != 2 || c.Families[0].Leads[0].Stance != "support" || c.needsScope[[2]int{1, 2}] {
			t.Error("missed verification prerequisite", line)
		}
	}
}

func TestFreshVerificationExclusions(t *testing.T) {
	for name, guide := range map[string]string{
		"metadata":       "---\ndescription: |\n  " + freshVerificationRule + "\n---\n# Guide",
		"fence":          "```\n" + freshVerificationRule + "\n```",
		"counterexample": "## Bad examples\n" + freshVerificationRule,
		"forbidden":      "## Never\n" + freshVerificationRule,
		"negated":        "Do not follow this rule: " + freshVerificationRule,
		"quote":          "> " + freshVerificationRule,
		"reported":       `They said "` + freshVerificationRule + `"`,
		"permission":     "If you haven't run the verification command in this message, you can claim it passes.",
		"generic":        "Evidence before claims, always.",
		"unrelated":      "If you have not run the check, you cannot claim the review passed.",
		"condition":      "If you have not run the check, you cannot claim it passed for releases.",
		"other":          "If the reviewer has not run the tests, you cannot claim they passed.",
		"restricted":     "## Only for migrations\n" + freshVerificationRule,
	} {
		t.Run(name, func(t *testing.T) {
			c := comparePracticeSources([][]byte{[]byte(guide)}, []string{"demo"}, nil)
			if c == nil {
				t.Fatal("guide rejected")
			}
			r := newDiscovery(c, "claude-code")
			r.match(discoveryPattern{Practice: "verify_before_done"}, 0, 0)
			p := r.Patterns[0]
			if len(p.Anchors) != 0 || (name == "restricted") != (len(p.Conditional) == 1) {
				t.Fatalf("unexpected support %+v or scope %+v", p.Anchors, p.Conditional)
			}
		})
	}
}
